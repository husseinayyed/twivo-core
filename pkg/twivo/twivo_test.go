package twivo

import (
	"testing"
	"time"
	"github.com/husseinayyed/twivo-core/internal/testutil"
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
	
	value, found, err := GetHashCache[User](t.Context(), "testKey")
	if err != nil {
		t.Fatalf("GetHashCache failed: %v", err)
	}
	if !found {
		t.Errorf("Expected value not found")
	}

	if value.Name != "Alice" || value.Age != 30 {
		t.Errorf("Unexpected value from GetHashCache: got %v", value)
	}


}