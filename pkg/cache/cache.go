package shard

import (
	"github.com/linvon/cuckoo-filter"
	otter "github.com/maypok86/otter/v2"
	"github.com/maypok86/otter/v2/stats"
)

type CacheManager struct {
	items       *otter.Cache[string, any]
	missing     *otter.Cache[[16]byte, struct{}]
}

var (
	// GlobalShard is the global instance managing all keys and caches.
	Cache = newCache()
)

func newCache() *CacheManager {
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
