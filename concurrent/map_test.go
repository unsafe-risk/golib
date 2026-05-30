package concurrent

import (
	"fmt"
	"testing"
)

func TestConcurrentMap(t *testing.T) {
	m := NewMap[string, int]()

	m.Store("a", 1)
	m.Store("b", 2)

	if v, ok := m.Load("a"); !ok || v != 1 {
		t.Error("Load failed")
	}

	m.Delete("b")
	if _, ok := m.Load("b"); ok {
		t.Error("Delete failed")
	}
}

func TestConcurrentMap_MapValues_Filter(t *testing.T) {
	m := NewMap[string, int]()
	m.Store("one", 1)
	m.Store("two", 2)
	m.Store("three", 3)

	// MapValues
	strMap := m.MapValues(func(v int) string { return fmt.Sprintf("val:%d", v) })
	if v, ok := strMap.Load("one"); !ok || v != "val:1" {
		t.Error("MapValues failed")
	}

	// Filter
	evens := m.Filter(func(k string, v int) bool { return v%2 == 0 })
	if evens.Len() != 1 {
		t.Errorf("Filter len = %d, want 1", evens.Len())
	}
}

func TestConcurrentMap_KeysValues_ForEach(t *testing.T) {
	m := NewMap[string, int]()
	m.Store("a", 10)
	m.Store("b", 20)

	keys := m.Keys()
	if keys.Len() != 2 {
		t.Errorf("Keys len = %d", keys.Len())
	}

	values := m.Values()
	if values.Len() != 2 {
		t.Errorf("Values len = %d", values.Len())
	}

	count := 0
	m.ForEach(func(k string, v int) {
		count++
	})
	if count != 2 {
		t.Error("ForEach count wrong")
	}
}
