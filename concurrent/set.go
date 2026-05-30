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

// ForEach executes the function for every element in the set.
func (s *Set[T]) ForEach(f func(v T)) {
	s.m.Range(func(key, _ any) bool {
		f(key.(T))
		return true
	})
}

// Filter creates a new Set containing only the elements that satisfy the predicate.
func (s *Set[T]) Filter(pred func(T) bool) *Set[T] {
	result := NewSet[T]()
	s.m.Range(func(key, _ any) bool {
		v := key.(T)
		if pred(v) {
			result.Add(v)
		}
		return true
	})
	return result
}

// Map creates a new Set by applying the function to every element.
func (s *Set[T]) Map[U comparable](f func(T) U) *Set[U] {
	result := NewSet[U]()
	s.m.Range(func(key, _ any) bool {
		result.Add(f(key.(T)))
		return true
	})
	return result
}

// Partition splits the set into two new sets based on the predicate.
func (s *Set[T]) Partition(pred func(T) bool) (*Set[T], *Set[T]) {
	yes := NewSet[T]()
	no := NewSet[T]()
	s.m.Range(func(key, _ any) bool {
		v := key.(T)
		if pred(v) {
			yes.Add(v)
		} else {
			no.Add(v)
		}
		return true
	})
	return yes, no
}
