package concurrent

import (
	"sort"

	"github.com/unsafe-risk/golib/option"
)

// Slice is a generic wrapper around []T that provides many useful
// Rust-inspired methods, taking full advantage of Go 1.27+ generic methods.
type Slice[T any] []T

// SliceOf creates a new Slice from the given elements.
func SliceOf[T any](items ...T) Slice[T] {
	return Slice[T](items)
}

// SliceFrom converts a regular Go slice into a Slice.
func SliceFrom[T any](s []T) Slice[T] {
	return Slice[T](s)
}

// Len returns the number of elements.
func (s Slice[T]) Len() int {
	return len(s)
}

// IsEmpty reports whether the slice is empty.
func (s Slice[T]) IsEmpty() bool {
	return len(s) == 0
}

// Get returns the element at index i if it exists.
func (s Slice[T]) Get(i int) option.Option[T] {
	if i < 0 || i >= len(s) {
		return option.None[T]()
	}
	return option.Some(s[i])
}

// Append adds elements to the end and returns the new Slice.
func (s Slice[T]) Append(items ...T) Slice[T] {
	return append(s, items...)
}

// Prepend adds elements to the beginning.
func (s Slice[T]) Prepend(items ...T) Slice[T] {
	return append(Slice[T](items), s...)
}

// Map transforms each element using the given function.
func (s Slice[T]) Map[U any](f func(T) U) Slice[U] {
	result := make(Slice[U], len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

// Filter keeps only the elements for which the predicate returns true.
func (s Slice[T]) Filter(pred func(T) bool) Slice[T] {
	var result Slice[T]
	for _, v := range s {
		if pred(v) {
			result = append(result, v)
		}
	}
	return result
}

// ForEach executes the function on every element.
func (s Slice[T]) ForEach(f func(T)) {
	for _, v := range s {
		f(v)
	}
}

// Reduce reduces the slice to a single value using the accumulator function.
func (s Slice[T]) Reduce(init T, f func(acc, current T) T) T {
	acc := init
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

// Find returns the first element that satisfies the predicate.
func (s Slice[T]) Find(pred func(T) bool) option.Option[T] {
	for _, v := range s {
		if pred(v) {
			return option.Some(v)
		}
	}
	return option.None[T]()
}

// Any reports whether at least one element satisfies the predicate.
func (s Slice[T]) Any(pred func(T) bool) bool {
	for _, v := range s {
		if pred(v) {
			return true
		}
	}
	return false
}

// All reports whether every element satisfies the predicate.
func (s Slice[T]) All(pred func(T) bool) bool {
	for _, v := range s {
		if !pred(v) {
			return false
		}
	}
	return true
}

// Collect returns the underlying Go slice.
func (s Slice[T]) Collect() []T {
	return []T(s)
}

// Clone returns a shallow copy of the slice.
func (s Slice[T]) Clone() Slice[T] {
	if s == nil {
		return nil
	}
	result := make(Slice[T], len(s))
	copy(result, s)
	return result
}

// Sort returns a new Slice sorted according to the less function.
func (s Slice[T]) Sort(less func(a, b T) bool) Slice[T] {
	result := s.Clone()
	sort.Slice(result, func(i, j int) bool {
		return less(result[i], result[j])
	})
	return result
}

// Partition splits the elements into two slices:
// the first contains elements for which pred returns true,
// the second contains the rest.
func (s Slice[T]) Partition(pred func(T) bool) (Slice[T], Slice[T]) {
	var yes, no Slice[T]
	for _, v := range s {
		if pred(v) {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	return yes, no
}

// GroupBy groups the elements by the key returned from keyFunc.
// It returns a regular map (not concurrent) because grouping is usually a one-time operation.
func GroupBy[T any, K comparable](s Slice[T], keyFunc func(T) K) map[K]Slice[T] {
	groups := make(map[K]Slice[T])
	for _, v := range s {
		k := keyFunc(v)
		groups[k] = append(groups[k], v)
	}
	return groups
}
