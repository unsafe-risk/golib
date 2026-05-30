package concurrent

import "testing"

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
