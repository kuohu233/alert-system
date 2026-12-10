package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type Deduplicator struct {
	client *goredis.Client
}

func NewDeduplicator(client *goredis.Client) *Deduplicator {
	return &Deduplicator{client: client}
}

// TryAcquire 返回 true 表示这个 key 之前不存在（可以发告警），false 表示 ttl 内已经发过
func (d *Deduplicator) TryAcquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return d.client.SetNX(ctx, key, 1, ttl).Result()
}

func (d *Deduplicator) Release(ctx context.Context, key string) error {
	return d.client.Del(ctx, key).Err()
}
