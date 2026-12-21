package twivo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/husseinayyed/twivo-core/pkg/bootstrap"
	"github.com/husseinayyed/twivo-core/pkg/breaker"
	"github.com/husseinayyed/twivo-core/pkg/cache"
	goredis "github.com/redis/go-redis/v9"
)

const cacheOperationTimeout = 3 * time.Second
func validateTTL(ttl time.Duration) error {
	if ttl < 0 {
		return errors.New("TTL cannot be negative")
	}
	return nil
}
/*
	 runWithContext executes the provided operation function with a context that has a specified timeout. If the context is nil, a background context is used. The function returns the result of the operation and any error encountered during its execution.
		- Parameters:
			- ctx: The context to use for the operation. If nil, a background context is used.
			- timeout: The duration after which the context will be canceled.
			- operation: A function that takes a context and returns a result and an error.
		- Returns:
			- The result of the operation (if successful) and any error encountered during its execution.
*/
func runWithContext(ctx context.Context, timeout time.Duration, operation func(context.Context) (any, error)) (any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	timerCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	select {
	case <-timerCtx.Done():
		return nil, timerCtx.Err()
	default:
	}

	result, err := operation(timerCtx)
	if timerCtx.Err() != nil {
		return nil, timerCtx.Err()
	}
	return result, err
}

/*
	 SetCache sets a key-value pair in the cache with a specified time-to-live (TTL). It first Sets the value to the local cache and then attempts to set it in Redis. If the Redis operation fails, it returns an error.
		- Parameters:
			- ctx: The context to use for the operation. If nil, a background context is used.
			- key: The key to set in the cache.
			- value: The value to associate with the key.
			- ttl: The time-to-live for the cache entry, in seconds.
		- Returns:
			- An error if the operation fails; otherwise, nil.
*/
func SetCache(ctx context.Context, key string, value any, ttl time.Duration) error {
	if err := validateTTL(ttl); err != nil {
		return err
	}
	_, err := runWithContext(ctx, cacheOperationTimeout, func(ctx context.Context) (any, error) {
		return breaker.Group.Execute("Redis", func() (any, error) {
			return nil, bootstrap.RedisClient.Set(ctx, key, value, ttl).Err()
		})
	})
	if err != nil {
        return err
    }

    if err := cache.Default.Set(key, value, ttl); err != nil {
        return err
    }
    return nil
}

/*
	 GetCache retrieves a value from the cache for a given key. It first checks the local cache for the value; if not found, it attempts to retrieve it from Redis. If the Redis operation fails, it returns an error.
		- Parameters:
			- ctx: The context to use for the operation. If nil, a background context is used.
			- key: The key to retrieve from the cache.
		- Returns:
			- value: The value associated with the key, if found.
			- found: A boolean indicating whether the key was found in the cache.
			- error: An error if the operation fails; otherwise, nil.
*/
func GetCache(ctx context.Context, key string, ttl time.Duration) (any, error) {
	if err := validateTTL(ttl); err != nil {
		return nil, err
	}
	return runWithContext(ctx, cacheOperationTimeout, func(ctx context.Context) (any, error) {
		if cache.Default.IsMissing(key) {
			return nil, nil // Key is marked as missing in L1 cache
		}

		if value, found := cache.Default.Get(key); found {
			return value, nil
		}

		value, err := breaker.Group.Execute("Redis", func() (any, error) {
			val, err := bootstrap.RedisClient.Get(ctx, key).Result()
			if errors.Is(err, goredis.Nil) {
				cache.Default.MarkMissing(key, 30*time.Minute)
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			return val, nil
		})
		if err != nil {
			return nil, err
		}
		if value == nil {
			return nil, nil
		}
		if err := cache.Default.Set(key, value, ttl); err != nil {
			return nil, err
		}
		return value, nil
	})
}

/*
	 SetHashCache sets a key-value pair in the cache with a specified time-to-live (TTL) using Redis hash. It first sets the value to the local cache and then attempts to set it in Redis using HSetEXWithArgs. If the Redis operation fails, it returns an error.
			- Parameters:
				- ctx: The context to use for the operation. If nil, a background context is used.
				- key: The key to set in the cache.
				- ttl: The time-to-live for the cache entry, in seconds.
				- value: The value to associate with the key.

			- Returns:
				- An error if the operation fails; otherwise, nil.
*/
func SetHashCache(ctx context.Context, key string, ttl time.Duration, value any) error {
	if err := validateTTL(ttl); err != nil {
		return err
	}
	_, err := runWithContext(ctx, cacheOperationTimeout, func(ctx context.Context) (any, error) {
		return breaker.Group.Execute("Redis", func() (any, error) {
			_, err := bootstrap.RedisClient.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
				pipe.HSet(ctx, key, value)
				if ttl > 0 {
					pipe.Expire(ctx, key, ttl)
				}
				return nil
			})
			return nil, err
		})
	})
	if err != nil {
        return err
    }

    if err := cache.Default.Set(key, value, ttl); err != nil {
        return err
    }
    return nil
}

/*
	 GetHashCache retrieves a value from the cache for a given key using Redis hash. It first checks the local cache for the value; if not found, it attempts to retrieve it from Redis using HGetAll. If the Redis operation fails, it returns an error.
		- Parameters:
			- ctx: The context to use for the operation. If nil, a background context is used.
			- key: The key to retrieve from the cache.
			- ttl: The time-to-live for the cache entry, in seconds.

		- Returns:
			- value: The value associated with the key, if found.
			- found: A boolean indicating whether the value was found.
			- error: An error if the operation fails; otherwise, nil.
*/
func GetHashCache[T any](ctx context.Context, key string, ttl time.Duration) (T, bool, error) {
	var zero T
	if err := validateTTL(ttl); err != nil {
		return zero, false, err
	}
	value, err := runWithContext(ctx, cacheOperationTimeout, func(ctx context.Context) (any, error) {
		// 1. Check L1 (Otter) cache
		if cache.Default.IsMissing(key) {
			return nil, nil // Key is marked as missing in L1 cache
		}

		if val, found := cache.Default.Get(key); found {
			return val, nil // Return value from L1 cache if found
		}

		// 2. Check L2 (Redis) via Circuit Breaker
		return breaker.Group.Execute("Redis", func() (any, error) {
			cmd := bootstrap.RedisClient.HGetAll(ctx, key)
			if err := cmd.Err(); err != nil {
				return nil, err
			}

			// HGetAll returns an empty map (not goredis.Nil) when key does not exist
			if len(cmd.Val()) == 0 {
				cache.Default.MarkMissing(key, 30*time.Minute)
				return nil, nil
			}

			var result T
			if err := cmd.Scan(&result); err != nil {
				return nil, err // Return error if scanning into the expected type fails
			}

			// backfill L1 cache on Redis hit
			if err := cache.Default.Set(key, result, ttl); err != nil {
				return nil, err
			}

			return result, nil
		})
	})
	if err != nil {
		return zero, false, err // Return error if the operation fails
	}

	// Cache miss (either from L1 MarkMissing or Redis empty hash)
	if value == nil {
		return zero, false, nil // Return zero value and false if the key is not found in either cache
	}

	typedVal, ok := value.(T) // Type assertion to the expected type T
	if !ok {
		// If the type assertion fails, it indicates a type mismatch between the cached value and the expected type T. This could happen if the value was stored in the cache with a different type than what is expected when retrieving it. In such cases, we return an error indicating the type mismatch.
		// Return an error indicating the type mismatch
		return zero, false, fmt.Errorf("cache type mismatch for key %q: got %T, want %T", key, value, zero)
	}

	return typedVal, true, nil // Return the typed value and true if found
}
