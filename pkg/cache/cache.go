package cache

import (
	"crypto/sha256"
	"errors"
	"time"

	otter "github.com/maypok86/otter/v2"
	"github.com/maypok86/otter/v2/stats"
)

const noExpiry = time.Duration(1<<63 - 1)

// Manager stores values and tracks keys known to be missing.
type Manager struct {
	items   *otter.Cache[string, any]
	missing *otter.Cache[[16]byte, struct{}]
}

// Default is the shared cache manager used by the application.
var Default = NewManager()

// NewManager creates an isolated cache manager.
func NewManager() *Manager {
	counter1 := stats.NewCounter()
	counter2 := stats.NewCounter()

	item := otter.Must(&otter.Options[string, any]{
		MaximumSize:      100_000,
		ExpiryCalculator: otter.ExpiryWriting[string, any](24 * time.Hour),
		StatsRecorder:    counter1,
	})
	miss := otter.Must(&otter.Options[[16]byte, struct{}]{
		MaximumSize:      100_000,
		ExpiryCalculator: otter.ExpiryWriting[[16]byte, struct{}](24 * time.Hour),
		StatsRecorder:    counter2,
	})

	return &Manager{
		items:   item,
		missing: miss,
	}
}

func fingerprint(key string) [16]byte {
	hash := sha256.Sum256([]byte(key))
	var fp [16]byte
	copy(fp[:], hash[:16])
	return fp
}

// IsMissing reports whether a key is marked as missing.
func (m *Manager) IsMissing(key string) bool {
	_, ok := m.missing.GetIfPresent(fingerprint(key))
	return ok
}

func (m *Manager) Exists(key string) bool {
	_, ok := m.items.GetIfPresent(key)
	return ok
}

// DeleteMissing removes a key from the missing-key cache.
func (m *Manager) DeleteMissing(key string) bool {
	_, ok := m.missing.Invalidate(fingerprint(key))
	return ok
}

// Delete removes a key from the item-key cache.
func (m *Manager) Delete(key string) bool {
	_, ok := m.items.Invalidate(key)
	return ok
}

// MarkMissing records that a key was not found.
func (m *Manager) MarkMissing(key string, ttl time.Duration) bool {
	if ttl <= 0 {
		return false
	}
	m.Delete(key)

	fp := fingerprint(key)
	_, ok := m.missing.Set(fp, struct{}{})
	m.missing.SetExpiresAfter(fp, ttl)
	return ok
}

// Set stores a value for the supplied TTL and clears any missing-key marker.
func (m *Manager) Set(key string, value any, ttl time.Duration) error {
	if ttl < 0 {
		return errors.New("TTL cannot be negative")
	}
	if m.IsMissing(key) {
		m.DeleteMissing(key)
	}
	m.items.Set(key, value)
	if ttl == 0 {
		ttl = noExpiry
	}
	m.items.SetExpiresAfter(key, ttl)
	return nil
}

// Get returns a cached value and whether it is present.
func (m *Manager) Get(key string) (any, bool) {
	if m.IsMissing(key) {
		return nil, false
	}
	value, ok := m.items.GetIfPresent(key)
	return value, ok
}
