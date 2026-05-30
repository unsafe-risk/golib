package concurrent

import "sync"

// Map is a generic, concurrent map based on sync.Map.
// It provides type-safe access with generics.
type Map[K comparable, V any] struct {
	m sync.Map
}

// NewMap creates a new concurrent Map.
func NewMap[K comparable, V any]() *Map[K, V] {
	return &Map[K, V]{}
}

// Store sets the value for a key.
func (m *Map[K, V]) Store(key K, value V) {
	m.m.Store(key, value)
}

// Load returns the value for a key.
func (m *Map[K, V]) Load(key K) (V, bool) {
	val, ok := m.m.Load(key)
	if !ok {
		var zero V
		return zero, false
	}
	return val.(V), true
}

// LoadOrStore returns the existing value if present.
// Otherwise, it stores and returns the given value.
func (m *Map[K, V]) LoadOrStore(key K, value V) (V, bool) {
	actual, loaded := m.m.LoadOrStore(key, value)
	return actual.(V), loaded
}

// Delete removes a key.
func (m *Map[K, V]) Delete(key K) {
	m.m.Delete(key)
}

// Range calls f for each key/value pair.
func (m *Map[K, V]) Range(f func(key K, value V) bool) {
	m.m.Range(func(k, v any) bool {
		return f(k.(K), v.(V))
	})
}

// Len returns the approximate number of items (requires full scan).
// Note: sync.Map does not track length efficiently.
func (m *Map[K, V]) Len() int {
	count := 0
	m.m.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

// ForEach executes the function for every key-value pair.
func (m *Map[K, V]) ForEach(f func(key K, value V)) {
	m.m.Range(func(k, v any) bool {
		f(k.(K), v.(V))
		return true
	})
}

// MapValues creates a new Map by applying the function to every value (keys stay the same).
func (m *Map[K, V]) MapValues[U any](f func(V) U) *Map[K, U] {
	result := NewMap[K, U]()
	m.m.Range(func(k, v any) bool {
		key := k.(K)
		val := v.(V)
		result.Store(key, f(val))
		return true
	})
	return result
}

// Filter creates a new Map containing only the entries that satisfy the predicate.
func (m *Map[K, V]) Filter(pred func(key K, value V) bool) *Map[K, V] {
	result := NewMap[K, V]()
	m.m.Range(func(k, v any) bool {
		key := k.(K)
		val := v.(V)
		if pred(key, val) {
			result.Store(key, val)
		}
		return true
	})
	return result
}

// Keys returns all keys as a Slice.
func (m *Map[K, V]) Keys() Slice[K] {
	var keys Slice[K]
	m.m.Range(func(k, _ any) bool {
		keys = append(keys, k.(K))
		return true
	})
	return keys
}

// Values returns all values as a Slice.
func (m *Map[K, V]) Values() Slice[V] {
	var values Slice[V]
	m.m.Range(func(_, v any) bool {
		values = append(values, v.(V))
		return true
	})
	return values
}
