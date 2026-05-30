package concurrent

import (
	"testing"

	"github.com/unsafe-risk/golib/option"
)

func TestSliceOfAndLen(t *testing.T) {
	s := SliceOf(1, 2, 3)
	if s.Len() != 3 {
		t.Errorf("Len = %d, want 3", s.Len())
	}
}

func TestSliceMap(t *testing.T) {
	s := SliceOf(1, 2, 3)
	doubled := s.Map(func(x int) int { return x * 2 })

	if doubled.Len() != 3 || doubled[1] != 4 {
		t.Errorf("Map result = %v, want [2 4 6]", doubled.Collect())
	}
}

func TestSliceFilter(t *testing.T) {
	s := SliceOf(1, 2, 3, 4, 5)
	evens := s.Filter(func(x int) bool { return x%2 == 0 })

	if evens.Len() != 2 || evens[0] != 2 || evens[1] != 4 {
		t.Errorf("Filter evens = %v", evens.Collect())
	}
}

func TestSliceFind(t *testing.T) {
	s := SliceOf("apple", "banana", "cherry")

	found := s.Find(func(s string) bool { return len(s) > 5 })
	if !found.IsSome() || found.Unwrap() != "banana" {
		t.Error("Find failed")
	}

	notFound := s.Find(func(s string) bool { return len(s) > 20 })
	if notFound != option.None[string]() {
		t.Error("Find should return None when not found")
	}
}

func TestSliceAnyAll(t *testing.T) {
	s := SliceOf(1, 2, 3)

	if !s.Any(func(x int) bool { return x > 2 }) {
		t.Error("Any should be true")
	}
	if s.Any(func(x int) bool { return x > 10 }) {
		t.Error("Any should be false")
	}
	if !s.All(func(x int) bool { return x > 0 }) {
		t.Error("All should be true")
	}
}

func TestSliceReduce(t *testing.T) {
	s := SliceOf(1, 2, 3, 4)
	sum := s.Reduce(0, func(a, b int) int { return a + b })
	if sum != 10 {
		t.Errorf("Reduce sum = %d, want 10", sum)
	}
}

func TestSliceClone(t *testing.T) {
	original := SliceOf(1, 2, 3)
	cloned := original.Clone()

	cloned[0] = 99

	if original[0] == 99 {
		t.Error("Clone should be independent")
	}
}
