package adapters

import (
	"context"
	"encoding/json"
	"github.com/redis/go-redis/v9"
	"time"
	"user_items/internal/domain/item"
)

type RedisItemsCache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewRedisCache(rdb *redis.Client, ttl time.Duration) *RedisItemsCache {
	return &RedisItemsCache{
		rdb: rdb,
		ttl: ttl,
	}
}

func (cache *RedisItemsCache) Get(c context.Context, key string) ([]item.ResponseItem, error) {
	b, err := cache.rdb.Get(c, key).Bytes()
	if err != nil {
		return nil, err
	}

	var v []item.ResponseItem
	if err := json.Unmarshal(b, &v); err != nil {
		_ = cache.rdb.Del(c, key).Err()
		return nil, err
	}

	return v, err
}

func (cache *RedisItemsCache) Set(c context.Context, key string, value []item.ResponseItem) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return cache.rdb.Set(c, key, b, cache.ttl).Err()
}
