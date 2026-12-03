package testutil

import (
	"sync"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/husseinayyed/twivo-core/pkg/bootstrap"
	"github.com/husseinayyed/twivo-core/pkg/cache"
	"github.com/redis/go-redis/v9"
)

var (
	setupRedisOnce sync.Once
	testRedis      *miniredis.Miniredis
)

func SetupRedis(t testing.TB) *miniredis.Miniredis {
	t.Helper()

	setupRedisOnce.Do(func() {
		var err error
		testRedis, err = miniredis.Run()
		if err != nil {
			t.Fatalf("start Redis test server: %v", err)
		}

		bootstrap.Redis_Client = redis.NewClient(&redis.Options{
			Addr: testRedis.Addr(),
		})
	})

	testRedis.FlushAll()
	cache.Default = cache.NewManager()

	return testRedis
}
