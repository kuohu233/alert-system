CREATE TABLE IF NOT EXISTS alert_rules (
                                           id          VARCHAR(36) PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    cluster_id  VARCHAR(36) NOT NULL,
    metric_type VARCHAR(50) NOT NULL,
    threshold   DECIMAL(10,2) NOT NULL,
    duration    INT NOT NULL DEFAULT 60,
    enabled     BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP NOT NULL DEFAULT NOW()
    );

CREATE TABLE IF NOT EXISTS alert_events (
                                            id           VARCHAR(36) PRIMARY KEY,
    rule_id      VARCHAR(36) NOT NULL,
    cluster_id   VARCHAR(36) NOT NULL,
    metric_type  VARCHAR(50) NOT NULL,
    metric_value DECIMAL(10,2) NOT NULL,
    threshold    DECIMAL(10,2) NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'firing',
    fired_at     TIMESTAMP NOT NULL DEFAULT NOW(),
    resolved_at  TIMESTAMP
    );

CREATE TABLE IF NOT EXISTS database_clusters (
                                                 id      VARCHAR(36) PRIMARY KEY,
    name    VARCHAR(255) NOT NULL,
    type    VARCHAR(50) NOT NULL,
    host    VARCHAR(255) NOT NULL,
    port    INT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT true
    );

-- 插入一些测试数据
INSERT INTO database_clusters (id, name, type, host, port) VALUES
                                                               ('cluster-001', 'mysql-prod-01', 'mysql', '10.0.0.1', 3306),
                                                               ('cluster-002', 'clickhouse-prod-01', 'clickhouse', '10.0.0.2', 9000),
                                                               ('cluster-003', 'mysql-prod-02', 'mysql', '10.0.0.3', 3306)
    ON CONFLICT (id) DO NOTHING;