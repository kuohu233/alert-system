# Database Monitoring Alert System

A Go service that evaluates database-metric alert rules, publishes alert events through Kafka, and persists them to PostgreSQL. Includes Redis-based rate limiting and alert de-duplication, and JWT authentication.

> The metric source is currently a **simulator** (random values). It sits behind a `MetricSource` interface and can be replaced with a Prometheus client.

## Architecture

```mermaid
flowchart LR
    Client -->|HTTP + JWT| API[Gin API]
    API --> RL[Rate limit middleware]
    RL --> H[Handler] --> S[Service] --> R[Repository] --> PG[(PostgreSQL)]
    RL -.-> Redis[(Redis)]

    EV[Evaluator<br/>ticker, 5s] -->|list rules| S
    EV -->|SetNX dedup| Redis
    EV -->|publish, key=cluster_id| K[[Kafka topic: alerts]]
    K --> C[Consumer group<br/>alert-processor]
    C -->|idempotent insert| R
```

Layers depend in one direction only: Handler → Service → Repository. Each layer depends on interfaces, which makes replacing storage or metric sources straightforward.

## Tech Stack

Go, Gin, PostgreSQL, Redis, Kafka (segmentio/kafka-go), Docker / Docker Compose, JWT (golang-jwt)

## Quick Start

```bash
export JWT_SECRET=$(openssl rand -base64 32)
docker-compose up -d --build
```

Tables are created automatically from `migrations/` on first start of an empty volume.

```bash
# login
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"<ADMIN_PASSWORD>"}'

# create a rule (use the returned token)
curl -s -X POST http://localhost:8080/api/v1/rules \
  -H "Content-Type: application/json" -H "Authorization: Bearer <TOKEN>" \
  -d '{"name":"cpu high","cluster_id":"cluster-001","metric_type":"cpu_usage","threshold":80,"duration":60,"enabled":true}'

# list events
curl -s "http://localhost:8080/api/v1/events?limit=20" -H "Authorization: Bearer <TOKEN>"
```

## API

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | /api/v1/auth/login | No | Obtain JWT |
| POST | /api/v1/rules | Yes | Create rule |
| GET | /api/v1/rules | Yes | List rules |
| GET | /api/v1/rules/:id | Yes | Get rule |
| PUT | /api/v1/rules/:id | Yes | Update rule |
| DELETE | /api/v1/rules/:id | Yes | Delete rule |
| GET | /api/v1/events | Yes | List events (`rule_id`, `cluster_id`, `limit` ≤ 100, `offset`) |
| POST | /api/v1/events/trigger | Yes | Manually publish an event (testing) |

## Design Decisions

- **Layered architecture with interface-based DI**: services and the evaluator depend on small interfaces, so dependencies can be faked in tests.
- **Kafka**: events are keyed by `cluster_id`, so events for one cluster stay ordered within a partition. The consumer processes first and commits the offset afterwards (at-least-once); inserts use `ON CONFLICT (id) DO NOTHING`, making redelivery harmless.
- **Redis**: fixed-window rate limiting with atomic `INCR` (fail-open if Redis is down). Alert de-duplication with `SET NX EX` (atomic).
- **Auth**: JWT (HS256) with expiry; the middleware fails closed. Login compares credentials in constant time.
- **Graceful shutdown**: `signal.NotifyContext` + `http.Server.Shutdown`; consumer and evaluator stop via the same context.

## Performance (PostgreSQL 15, 100k rows in `alert_events`)

Measured with `EXPLAIN (ANALYZE)` on a local Docker instance.

| Query | Without index | With index |
|---|---|---|
| `cluster_id = ? ORDER BY fired_at DESC LIMIT 20` | 9.25 ms (Seq Scan) | 0.18 ms (Index Scan) |
| `rule_id = ? ORDER BY fired_at DESC LIMIT 20` | 8.78 ms (Seq Scan) | 0.08 ms (Index Scan) |
| Full sort, no LIMIT | 49 ms, external merge sort spilling to disk | Not fixed by an index; solved by pagination |

Composite indexes: `(rule_id, fired_at DESC)`, `(cluster_id, fired_at DESC)`, `(fired_at DESC)`.

OFFSET pagination degrades with depth, since skipped rows are still scanned:

| Query | Time | Rows scanned |
|---|---|---|
| `LIMIT 20 OFFSET 0` | 0.22 ms | 20 |
| `LIMIT 20 OFFSET 90000` | 27.6 ms | 90,020 |

Keyset pagination is listed under Roadmap.

【待核对】Numbers come from a single local run on synthetic data; rerun before quoting them elsewhere.

## Known Limitations

- Metric source is simulated; no real database metrics are collected.
- No `resolved` state transition; events stay `firing`.
- Evaluator state (`duration` tracking) is in memory, so it restarts from zero and cannot run as multiple instances.
- Dedup key is taken before publishing; if the publish fails, that rule's alert is suppressed until the TTL expires.
- Consumer failures are not retried and there is no dead-letter queue.
- Fixed-window rate limiting allows bursts at window boundaries; `INCR` and `EXPIRE` are not atomic.
- Single-node Kafka, Redis and PostgreSQL (replication factor 1, so `acks=all` gives no real durability here).
- kafka-go readers do not notice partition-count changes; restart the consumer after adding partitions.
- Admin credentials come from environment variables in plaintext; production needs a user table with bcrypt.
- Schema is applied via init scripts; production should use a migration tool such as golang-migrate.
- `depends_on` does not wait for readiness; the app relies on `restart: on-failure`.
- No automated tests yet.

## Roadmap

- Unit tests with fake `MetricSource`, `Deduplicator`, `Publisher`
- `resolved` state transitions
- Keyset pagination
- Split the consumer into a separate `cmd/worker`
- Move evaluator state to Redis and shard by `cluster_id`
- Prometheus as the metric source