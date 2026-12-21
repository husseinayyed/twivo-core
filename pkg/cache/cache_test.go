package cache

import (
	"testing"
	"time"
)

func TestMissing(t *testing.T) {
	cache := NewManager()

	if cache.IsMissing("no") {
		t.Error("new cache should not contain a missing-key marker")
	}
	if !cache.MarkMissing("no", time.Hour) {
		t.Error("MarkMissing should record a new missing key")
	}
	if !cache.IsMissing("no") {
		t.Error("marked key should be reported as missing")
	}
	if !cache.DeleteMissing("no") {
		t.Error("DeleteMissing should remove an existing missing key")
	}
	if cache.IsMissing("no") {
		t.Error("cleared key should not be reported as missing")
	}
	if cache.DeleteMissing("no") {
		t.Error("deleting an unknown missing key should report not found")
	}
}

func TestSetGet(t *testing.T) {
	cache := NewManager()

	cache.Set("name", "hussein", time.Hour)

	value, ok := cache.Get("name")
	if !ok {
		t.Fatal("cached name should be present")
	}
	if value != "hussein" {
		t.Errorf("Get(name) = %#v, want %q", value, "hussein")
	}

	if value, ok := cache.Get("unknown"); ok || value != nil {
		t.Errorf("Get(unknown) = (%#v, %v), want (nil, false)", value, ok)
	}
}

func TestSetDeleteMissingMarker(t *testing.T) {
	cache := NewManager()

	cache.MarkMissing("name", time.Hour)
	if value, ok := cache.Get("name"); ok || value != nil {
		t.Fatalf("Get(name) while marked missing = (%#v, %v), want (nil, false)", value, ok)
	}

	cache.Set("name", "hussein", time.Hour)

	if cache.IsMissing("name") {
		t.Error("Set should clear the missing-key marker")
	}
	value, ok := cache.Get("name")
	if !ok || value != "hussein" {
		t.Errorf("Get(name) after Set = (%#v, %v), want (%q, true)", value, ok, "hussein")
	}
}

func TestExpiration(t *testing.T) {
	cache := NewManager()
	cache.Set("temporary", "value", 20*time.Millisecond)

	if value, ok := cache.Get("temporary"); !ok || value != "value" {
		t.Fatalf("Get(temporary) immediately = (%#v, %v), want (%q, true)", value, ok, "value")
	}

	time.Sleep(50 * time.Millisecond)
	if value, ok := cache.Get("temporary"); ok || value != nil {
		t.Errorf("Get(temporary) after expiration = (%#v, %v), want (nil, false)", value, ok)
	}
}

func TestZeroTTLDoesNotExpire(t *testing.T) {
	cache := NewManager()
	if err := cache.Set("zero", "value", 0); err != nil {
		t.Fatalf("Set(zero) returned error: %v", err)
	}

	if value, ok := cache.Get("zero"); !ok || value != "value" {
		t.Fatalf("Get(zero) = (%#v, %v), want (%q, true)", value, ok, "value")
	}
	entry, ok := cache.items.GetEntry("zero")
	if !ok {
		t.Fatal("zero-TTL entry is missing")
	}
	if entry.ExpiresAfter() <= 200*365*24*time.Hour {
		t.Errorf("zero-TTL expiry = %v, want no expiry", entry.ExpiresAfter())
	}
}

func TestNegativeTTLReturnsError(t *testing.T) {
	cache := NewManager()

	if err := cache.Set("negative", "value", -time.Second); err == nil {
		t.Fatal("Set(negative) returned no error")
	}
	if value, ok := cache.Get("negative"); ok || value != nil {
		t.Errorf("Get(negative) = (%#v, %v), want (nil, false)", value, ok)
	}
}

func TestManagersAreIsolated(t *testing.T) {
	first := NewManager()
	second := NewManager()

	first.Set("name", "first", time.Hour)
	first.MarkMissing("missing", time.Hour)

	if value, ok := second.Get("name"); ok || value != nil {
		t.Errorf("second manager inherited value: (%#v, %v)", value, ok)
	}
	if second.IsMissing("missing") {
		t.Error("second manager inherited a missing-key marker")
	}
}
