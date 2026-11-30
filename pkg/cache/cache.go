package cache

import (
	"crypto/sha256"
	"time"
	otter "github.com/maypok86/otter/v2"
	"github.com/maypok86/otter/v2/stats"
)

type CacheManager struct {
	items       *otter.Cache[string, any]
	missing     *otter.Cache[[16]byte, struct{}]
}

var (
	// Cache is the global instance managing all keys and caches.
	Cache = NewCache()
)

func NewCache() *CacheManager {
	counter1 := stats.NewCounter()
	counter2 := stats.NewCounter()

	item := otter.Must(&otter.Options[string, any]{
		MaximumSize:       100_000,
		StatsRecorder:     counter1,
	})
	miss := otter.Must(&otter.Options[[16]byte, struct{}]{
		MaximumSize:       100_000,
		StatsRecorder:     counter2,
	})

	manager := &CacheManager{
		items:       item,
		missing: 	miss,
	}
	return manager
}
func fingerprint(key string) [16]byte {
	hash := sha256.Sum256([]byte(key))
	var fp [16]byte
	copy(fp[:],hash[:16])
	return fp
}
func (c *CacheManager) Exists(key string) bool {
	_, ok := c.missing.GetIfPresent(fingerprint(key))
	return ok
}
func (c *CacheManager) DeleteMissing(key string) bool {
	_, ok := c.missing.Invalidate(fingerprint(key))
	return ok
}
func (c *CacheManager) AddMissing(key string) bool {
	_, ok := c.missing.Set(fingerprint(key),struct{}{})
	return ok
}
func (c *CacheManager) Set(key string, value any,ttl time.Duration) {
	if c.Exists(key) {
		c.DeleteMissing(key)
	}	
	c.items.Set(key,value)
	c.items.SetExpiresAfter(key,ttl)
}
func (c *CacheManager) Get(key string, value any,ttl time.Duration) (any, bool) {
	if c.Exists(key) {
		return nil,false
	}
	value, ok := c.items.GetIfPresent(key)
	return value, ok
}