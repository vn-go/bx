package bx

import (
	"context"
	"strings"
	"sync"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string, target any) error
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	Close() error
}
type cacheType struct {
}

var Caching = &cacheType{}

type initCache struct {
	val  Cache
	err  error
	once sync.Once
}

var cacheInitCache sync.Map

func (c *cacheType) NewBadgerCache(path string) (Cache, error) {
	actully, _ := cacheInitCache.LoadOrStore("newBadgerCache/"+path, &initCache{})
	init := actully.(*initCache)
	init.once.Do(func() {
		init.val, init.err = newBadgerCache(path)
	})
	return init.val, init.err
}
func (c *cacheType) NewInMemoryCache() Cache {
	actully, _ := cacheInitCache.LoadOrStore("NewInMemoryCache/", &initCache{})
	init := actully.(*initCache)
	init.once.Do(func() {
		init.val = newInMemoryCache()
	})
	return init.val
}
func (c *cacheType) NewMemCache(servers ...string) Cache {
	actully, _ := cacheInitCache.LoadOrStore("NewMemCache/"+strings.Join(servers, ","), &initCache{})
	init := actully.(*initCache)
	init.once.Do(func() {
		init.val = newMemCache()
	})
	return init.val
}
