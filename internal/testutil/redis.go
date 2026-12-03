package testutil

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/husseinayyed/twivo-core/pkg/bootstrap"
	"github.com/redis/go-redis/v9"
)

func SetupRedis(t testing.TB) (*miniredis.Miniredis) {
	t.Helper()

	mr := miniredis.RunT(t)

	bootstrap.Redis_Client = redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	t.Cleanup(func() {
		_ = bootstrap.Redis_Client.Close()
		bootstrap.Redis_Client = nil
	})

	return mr
}