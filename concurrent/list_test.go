package concurrent

import (
	"fmt"
	"testing"
)

func TestListPushPop(t *testing.T) {
	l := NewList[int]()

	l.PushBack(1)
	l.PushBack(2)
	l.PushFront(0)

	if l.Len() != 3 {
		t.Fatalf("Len = %d, want 3", l.Len())
	}

	if v := l.PopFront().Unwrap(); v != 0 {
		t.Errorf("PopFront = %d, want 0", v)
	}
	if v := l.PopBack().Unwrap(); v != 2 {
		t.Errorf("PopBack = %d, want 2", v)
	}
}

func TestListForEach(t *testing.T) {
	l := NewList[string]()
	l.PushBack("a")
	l.PushBack("b")
	l.PushBack("c")

	var result []string
	l.ForEach(func(s string) {
		result = append(result, s)
	})

	if len(result) != 3 || result[1] != "b" {
		t.Errorf("ForEach result = %v", result)
	}
}

func TestListMap(t *testing.T) {
	l := NewList[int]()
	l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)

	mapped := l.Map(func(x int) string { return fmt.Sprintf("v:%d", x) })

	if mapped.Len() != 3 {
		t.Fatalf("mapped len = %d", mapped.Len())
	}
	if v := mapped.Front().Unwrap().Value; v != "v:1" {
		t.Errorf("first mapped = %s", v)
	}
}

func TestListFilter(t *testing.T) {
	l := NewList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}

	evens := l.Filter(func(x int) bool { return x%2 == 0 })

	if evens.Len() != 2 {
		t.Errorf("filtered len = %d, want 2", evens.Len())
	}
}

func TestListFindAnyAllReduce(t *testing.T) {
	l := NewList[int]()
	l.PushBack(10)
	l.PushBack(20)
	l.PushBack(30)

	if found := l.Find(func(x int) bool { return x > 15 }); !found.IsSome() || found.Unwrap() != 20 {
		t.Error("Find failed")
	}

	if !l.Any(func(x int) bool { return x > 25 }) {
		t.Error("Any should be true")
	}
	if l.All(func(x int) bool { return x > 100 }) {
		t.Error("All should be false")
	}

	sum := l.Reduce(0, func(a, b int) int { return a + b })
	if sum != 60 {
		t.Errorf("Reduce = %d, want 60", sum)
	}
}

func TestListToSlice(t *testing.T) {
	l := NewList[string]()
	l.PushBack("x")
	l.PushBack("y")

	s := l.ToSlice()
	if len(s) != 2 || s[0] != "x" || s[1] != "y" {
		t.Errorf("ToSlice = %v", s)
	}
}

func TestListPartition(t *testing.T) {
	l := NewList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}

	evens, odds := l.Partition(func(x int) bool { return x%2 == 0 })

	if evens.Len() != 2 || odds.Len() != 3 {
		t.Errorf("Partition lengths = %d, %d", evens.Len(), odds.Len())
	}
}

func TestGroupByList(t *testing.T) {
	l := NewList[string]()
	l.PushBack("apple")
	l.PushBack("apricot")
	l.PushBack("banana")

	groups := GroupByList(l, func(s string) rune { return []rune(s)[0] })

	if groups['a'].Len() != 2 || groups['b'].Len() != 1 {
		t.Errorf("GroupByList result has wrong group sizes")
	}
}
