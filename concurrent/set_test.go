package concurrent

import "testing"

func TestConcurrentSet(t *testing.T) {
	s := NewSet[int]()

	s.Add(1)
	s.Add(2)
	s.Add(1) // duplicate

	if !s.Contains(1) {
		t.Error("Should contain 1")
	}
	if s.Contains(3) {
		t.Error("Should not contain 3")
	}
	if s.Len() != 2 {
		t.Errorf("Len = %d, want 2", s.Len())
	}

	s.Remove(1)
	if s.Contains(1) {
		t.Error("Remove failed")
	}
}
