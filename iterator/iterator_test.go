package iterator

import "testing"

func TestIteratorMapFilter(t *testing.T) {
	it := FromSlice([]int{1, 2, 3, 4, 5})

	result := it.
		Filter(func(x int) bool { return x%2 == 0 }).
		Map(func(x int) int { return x * 10 }).
		Collect()

	if len(result) != 2 || result[0] != 20 || result[1] != 40 {
		t.Errorf("unexpected result: %v", result)
	}
}

func TestIteratorReduce(t *testing.T) {
	it := FromSlice([]int{1, 2, 3, 4})
	sum := it.Reduce(0, func(a, b int) int { return a + b })

	if sum != 10 {
		t.Errorf("expected 10, got %d", sum)
	}
}

func TestIteratorTakeSkip(t *testing.T) {
	it := FromSlice([]int{1, 2, 3, 4, 5})

	result := it.Skip(1).Take(3).Collect()
	expected := []int{2, 3, 4}

	if len(result) != len(expected) {
		t.Fatalf("length mismatch")
	}
	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("mismatch at %d: got %d, want %d", i, result[i], expected[i])
		}
	}
}

func TestIteratorAnyAll(t *testing.T) {
	it := FromSlice([]int{1, 2, 3, 4})

	if !it.Any(func(x int) bool { return x > 3 }) {
		t.Error("Any should return true")
	}
	if it.All(func(x int) bool { return x > 10 }) {
		t.Error("All should return false")
	}
}

func TestIteratorFlatMap(t *testing.T) {
	it := FromSlice([]int{1, 2})

	result := it.FlatMap(func(x int) Iterator[int] {
		return FromSlice([]int{x, x * 10})
	}).Collect()

	expected := []int{1, 10, 2, 20}
	if len(result) != len(expected) {
		t.Fatalf("unexpected length: %v", result)
	}
	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("mismatch at %d", i)
		}
	}
}

func TestIteratorInspect(t *testing.T) {
	it := FromSlice([]int{1, 2, 3})
	var seen []int

	result := it.Inspect(func(x int) {
		seen = append(seen, x)
	}).Map(func(x int) int {
		return x * 2
	}).Collect()

	if len(seen) != 3 || seen[1] != 2 {
		t.Errorf("Inspect not called correctly: %v", seen)
	}
	if result[2] != 6 {
		t.Error("Map after Inspect failed")
	}
}

func TestIteratorFindAndCount(t *testing.T) {
	it := FromSlice([]int{10, 20, 30, 40})

	val, ok := it.Find(func(x int) bool { return x > 25 })
	if !ok || val != 30 {
		t.Errorf("Find failed: got %d, ok=%v", val, ok)
	}

	count := it.Count()
	if count != 4 {
		t.Errorf("Count = %d, want 4", count)
	}
}
