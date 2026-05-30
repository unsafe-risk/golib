package concurrent

import (
	"fmt"
	"testing"
)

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

func TestConcurrentSet_Filter_Map(t *testing.T) {
	s := NewSet[int]()
	s.Add(1)
	s.Add(2)
	s.Add(3)
	s.Add(4)

	// Filter
	evens := s.Filter(func(x int) bool { return x%2 == 0 })
	if evens.Len() != 2 || !evens.Contains(2) {
		t.Error("Filter on Set failed")
	}

	// Map
	strSet := s.Map(func(x int) string { return fmt.Sprintf("n%d", x) })
	if strSet.Len() != 4 || !strSet.Contains("n3") {
		t.Error("Map on Set failed")
	}
}

func TestConcurrentSet_ForEach(t *testing.T) {
	s := NewSet[string]()
	s.Add("a")
	s.Add("b")

	count := 0
	s.ForEach(func(v string) {
		count++
	})
	if count != 2 {
		t.Errorf("ForEach count = %d, want 2", count)
	}
}

func TestConcurrentSet_Partition(t *testing.T) {
	s := NewSet[int]()
	s.Add(1)
	s.Add(2)
	s.Add(3)
	s.Add(4)

	evens, odds := s.Partition(func(x int) bool { return x%2 == 0 })

	if evens.Len() != 2 || odds.Len() != 2 {
		t.Errorf("Partition lengths = %d, %d", evens.Len(), odds.Len())
	}
}
