package concurrent

import "github.com/unsafe-risk/golib/option"

// Element is a node in the linked list.
type Element[T any] struct {
	Value T
	next  *Element[T]
	prev  *Element[T]
	list  *List[T]
}

// Next returns the next element or None.
func (e *Element[T]) Next() option.Option[*Element[T]] {
	if e.next == nil || e.next == &e.list.root {
		return option.None[*Element[T]]()
	}
	return option.Some(e.next)
}

// Prev returns the previous element or None.
func (e *Element[T]) Prev() option.Option[*Element[T]] {
	if e.prev == nil || e.prev == &e.list.root {
		return option.None[*Element[T]]()
	}
	return option.Some(e.prev)
}

// List is a generic doubly linked list.
type List[T any] struct {
	root Element[T] // sentinel node (root.next = first, root.prev = last)
	len  int
}

// NewList creates an empty linked list.
func NewList[T any]() *List[T] {
	l := &List[T]{}
	l.root.next = &l.root
	l.root.prev = &l.root
	return l
}

// Len returns the number of elements in the list.
func (l *List[T]) Len() int {
	return l.len
}

// IsEmpty reports whether the list is empty.
func (l *List[T]) IsEmpty() bool {
	return l.len == 0
}

// PushBack inserts a new element at the back of the list.
func (l *List[T]) PushBack(v T) *Element[T] {
	e := &Element[T]{Value: v, list: l}
	e.prev = l.root.prev
	e.next = &l.root
	l.root.prev.next = e
	l.root.prev = e
	l.len++
	return e
}

// PushFront inserts a new element at the front of the list.
func (l *List[T]) PushFront(v T) *Element[T] {
	e := &Element[T]{Value: v, list: l}
	e.next = l.root.next
	e.prev = &l.root
	l.root.next.prev = e
	l.root.next = e
	l.len++
	return e
}

// Front returns the first element or None.
func (l *List[T]) Front() option.Option[*Element[T]] {
	if l.len == 0 {
		return option.None[*Element[T]]()
	}
	return option.Some(l.root.next)
}

// Back returns the last element or None.
func (l *List[T]) Back() option.Option[*Element[T]] {
	if l.len == 0 {
		return option.None[*Element[T]]()
	}
	return option.Some(l.root.prev)
}

// PopFront removes and returns the first element.
func (l *List[T]) PopFront() option.Option[T] {
	if l.len == 0 {
		return option.None[T]()
	}
	e := l.root.next
	l.remove(e)
	return option.Some(e.Value)
}

// PopBack removes and returns the last element.
func (l *List[T]) PopBack() option.Option[T] {
	if l.len == 0 {
		return option.None[T]()
	}
	e := l.root.prev
	l.remove(e)
	return option.Some(e.Value)
}

// Remove removes the given element from the list.
func (l *List[T]) Remove(e *Element[T]) {
	if e.list == l {
		l.remove(e)
	}
}

func (l *List[T]) remove(e *Element[T]) {
	e.prev.next = e.next
	e.next.prev = e.prev
	e.next = nil
	e.prev = nil
	e.list = nil
	l.len--
}

// Clear removes all elements from the list.
func (l *List[T]) Clear() {
	l.root.next = &l.root
	l.root.prev = &l.root
	l.len = 0
}

// ForEach iterates over all elements from front to back.
func (l *List[T]) ForEach(f func(T)) {
	for e := l.root.next; e != &l.root; e = e.next {
		f(e.Value)
	}
}
