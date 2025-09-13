package bx

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

type memCache struct {
	client *memcache.Client
}

func newMemCache(servers ...string) *memCache {
	return &memCache{
		client: memcache.New(servers...),
	}
}

func (c *memCache) Get(ctx context.Context, key string, target any) error {
	item, err := c.client.Get(key)
	if err != nil {
		return err
	}
	return json.Unmarshal(item.Value, target)
}

func (c *memCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(&memcache.Item{
		Key:        key,
		Value:      data,
		Expiration: int32(ttl.Seconds()),
	})
}

func (c *memCache) Delete(ctx context.Context, key string) error {
	return c.client.Delete(key)
}

func (c *memCache) Exists(ctx context.Context, key string) (bool, error) {
	_, err := c.client.Get(key)
	if err == memcache.ErrCacheMiss {
		return false, nil
	}
	return err == nil, err
}

func (c *memCache) Close() error {
	return nil // gomemcache không có Close
}
