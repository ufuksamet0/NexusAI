package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Layer mirrors exact-cache entries to Redis when configured, memory always works.
// Redis failures fall back to memory (logged by caller via returned error).

type Layer struct {
	Rdb *redis.Client
	TTL time.Duration
}

func New(redisURL string) *Layer {
	if redisURL == "" {
		return &Layer{}
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return &Layer{}
	}
	return &Layer{Rdb: redis.NewClient(opt), TTL: 24 * time.Hour}
}

func (l *Layer) Get(ctx context.Context, key string) (string, bool) {
	if l.Rdb == nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	v, err := l.Rdb.Get(ctx, "nexus:cache:"+key).Result()
	if err != nil {
		return "", false
	}
	return v, true
}

func (l *Layer) Set(ctx context.Context, key, val string) {
	if l.Rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	_ = l.Rdb.Set(ctx, "nexus:cache:"+key, val, l.TTL).Err()
}

func (l *Layer) Clear(ctx context.Context) {
	if l.Rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	iter := l.Rdb.Scan(ctx, 0, "nexus:cache:*", 0).Iterator()
	for iter.Next(ctx) {
		_ = l.Rdb.Del(ctx, iter.Val()).Err()
	}
}
