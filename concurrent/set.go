package concurrent

import "sync"

// Set is a generic concurrent set based on sync.Map.
type Set[T comparable] struct {
	m sync.Map
}

// NewSet creates a new concurrent Set.
func NewSet[T comparable]() *Set[T] {
	return &Set[T]{}
}

// Add inserts an element into the set.
func (s *Set[T]) Add(v T) {
	s.m.Store(v, struct{}{})
}

// Remove deletes an element from the set.
func (s *Set[T]) Remove(v T) {
	s.m.Delete(v)
}

// Contains reports whether the set contains the element.
func (s *Set[T]) Contains(v T) bool {
	_, ok := s.m.Load(v)
	return ok
}

// Len returns the approximate number of elements.
func (s *Set[T]) Len() int {
	count := 0
	s.m.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

// Range iterates over all elements in the set.
func (s *Set[T]) Range(f func(v T) bool) {
	s.m.Range(func(key, _ any) bool {
		return f(key.(T))
	})
}

// Clear removes all elements from the set.
func (s *Set[T]) Clear() {
	s.m.Range(func(key, _ any) bool {
		s.m.Delete(key)
		return true
	})
}
