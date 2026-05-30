package concurrent

import "testing"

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
