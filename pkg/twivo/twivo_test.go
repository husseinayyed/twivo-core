package twivo

import (
	"testing"
	"time"

	"github.com/husseinayyed/twivo-core/internal/testutil"
	"github.com/husseinayyed/twivo-core/pkg/cache"
)

type User struct {
	Name   string `redis:"name"`
	Age    int    `redis:"age"`
	secret string `redis:"secret"`
}

func TestSetHashCache(t *testing.T) {
	mr := testutil.SetupRedis(t)
	_ = mr // Clear Redis before the test
	user := User{Name: "Alice", Age: 30, secret: "hidden"}

	SetHashCache(t.Context(), "testKey", 1*time.Minute, user)

	value, found, err := GetHashCache[User](t.Context(), "testKey", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}
	if !found {
		t.Errorf("Expected value not found")
	}

	if value.Name != "Alice" || value.Age != 30 {
		t.Errorf("Unexpected value from GetHashCache: got %v", value)
	}

	failureKey := "test:redis-failure"

	// Force every Redis command to fail.
	mr.SetError("simulated Redis failure")
	t.Cleanup(func() {
		mr.SetError("")
	})
	err2 := SetHashCache(t.Context(), failureKey, 1*time.Minute, user)

	if err2 == nil {
		t.Fatal("expected Redis error, got nil")
	}

	// Verify L1 does NOT contain the value.
	if _, ok := cache.Default.Get(failureKey); ok {
		t.Fatal("L1 was updated despite Redis failure")
	}
}

func TestMissingKey(t *testing.T) {
	testutil.SetupRedis(t)

	value, found, err := GetHashCache[User](t.Context(), "missingKey", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}
	if found {
		t.Errorf("Expected value not to be found for missing key")
	}
	if (value != User{}) {
		t.Errorf("Expected zero value for missing key, got %v", value)
	}
	SetCache(t.Context(), "missingKey", User{Name: "Bob", Age: 25}, 1*time.Minute)

	cache.Default.MarkMissing("missingKey", 30*time.Minute)
	value, found, err = GetHashCache[User](t.Context(), "missingKey", 1*time.Minute)

	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}

	if found {
		t.Errorf("Expected value not to be found after marking it missing")
	}

}
func TestTypeMismatch(t *testing.T) {
	testutil.SetupRedis(t)

	SetHashCache(t.Context(), "testKey", 1*time.Minute, User{Name: "Alice", Age: 30})
	_, found, err := GetHashCache[struct{ Name string }](t.Context(), "testKey", 1*time.Minute)
	if err == nil {
		t.Fatalf("Expected type mismatch error, got nil")
	}
	if found {
		t.Errorf("Expected value not to be found due to type mismatch")
	}
}

func TestExpiredKey(t *testing.T) {
	mr := testutil.SetupRedis(t)
	SetHashCache(t.Context(), "testKey", 1*time.Second, User{Name: "Alice", Age: 30})
	time.Sleep(2 * time.Second) // Wait for the key to expire
	mr.FastForward(1 * time.Minute)
	value, found, err := GetHashCache[User](t.Context(), "testKey", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}
	if found {
		t.Errorf("Expected value not to be found for expired key")
	}
	if (value != User{}) {
		t.Errorf("Expected zero value for expired key, got %v", value)
	}
}

func TestBackfillCache(t *testing.T) {
	mr := testutil.SetupRedis(t)
	SetHashCache(t.Context(), "testKey", 1*time.Minute, User{Name: "Alice", Age: 30})

	// Clear the L1 cache to simulate a cache miss
	cache.Default.Delete("testKey")

	// Now retrieve the value again, which should backfill the L1 cache
	value, found, err := GetHashCache[User](t.Context(), "testKey", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}
	if !found {
		t.Errorf("Expected value to be found after backfill")
	}
	if value.Name != "Alice" || value.Age != 30 {
		t.Errorf("Unexpected value from GetHashCache after backfill: got %v", value)
	}

	// Now check if the L1 cache has been backfilled
	l1Value, l1Found := cache.Default.Get("testKey")
	if !l1Found {
		t.Errorf("Expected L1 cache to be backfilled, but it was not")
	}
	l1User, ok := l1Value.(User)
	if !ok || l1User.Name != "Alice" || l1User.Age != 30 {
		t.Errorf("Unexpected value in L1 cache after backfill: got %v", l1Value)
	}
	// Force every Redis command to fail.
	failureKey := "test:redis-failure"
	mr.SetError("simulated Redis failure")
	t.Cleanup(func() {
		mr.SetError("")
	})
	err2 := SetCache(t.Context(), failureKey, "hello", 1*time.Minute)

	if err2 == nil {
		t.Fatal("expected Redis error, got nil")
	}

	// Verify L1 does NOT contain the value.
	if _, ok := cache.Default.Get(failureKey); ok {
		t.Fatal("L1 was updated despite Redis failure")
	}
}

func TestMarkMissing(t *testing.T) {
	testutil.SetupRedis(t)

	// Mark a key as missing
	cache.Default.MarkMissing("missingKey", 30*time.Minute)

	// Now attempt to retrieve it
	value, found, err := GetHashCache[User](t.Context(), "missingKey", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}
	if found {
		t.Errorf("Expected value not to be found for marked missing key")
	}
	if (value != User{}) {
		t.Errorf("Expected zero value for marked missing key, got %v", value)
	}

	SetHashCache(t.Context(), "missingKey", 1*time.Minute, User{Name: "Bob", Age: 25})

	// Now attempt to retrieve it again
	value, found, err = GetHashCache[User](t.Context(), "missingKey", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}
	if !found {
		t.Errorf("Expected value to be found after setting it")
	}
	if value.Name != "Bob" || value.Age != 25 {
		t.Errorf("Unexpected value from GetHashCache after setting: got %v", value)
	}
}
