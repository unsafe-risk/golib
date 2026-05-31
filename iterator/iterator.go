package iterator

import "iter"

// Iterator is a wrapper around Go 1.23+'s iter.Seq that provides rich methods.
// It heavily leverages Go 1.27 generic methods.
type Iterator[T any] struct {
	seq iter.Seq[T]
}

// FromSeq creates an Iterator from an iter.Seq.
func FromSeq[T any](seq iter.Seq[T]) Iterator[T] {
	return Iterator[T]{seq: seq}
}

// FromSlice creates an Iterator from a slice.
func FromSlice[T any](slice []T) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		},
	}
}

// Seq returns the underlying iter.Seq (for interoperability with Go's standard iterators).
func (it Iterator[T]) Seq() iter.Seq[T] {
	return it.seq
}

// ForEach executes the given function for each element.
func (it Iterator[T]) ForEach(f func(T)) {
	it.seq(func(v T) bool {
		f(v)
		return true
	})
}

// Map transforms each element and returns a new Iterator.
func (it Iterator[T]) Map[U any](f func(T) U) Iterator[U] {
	return Iterator[U]{
		seq: func(yield func(U) bool) {
			it.seq(func(v T) bool {
				return yield(f(v))
			})
		},
	}
}

// Filter keeps only elements that satisfy the predicate.
func (it Iterator[T]) Filter(pred func(T) bool) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			it.seq(func(v T) bool {
				if pred(v) {
					return yield(v)
				}
				return true
			})
		},
	}
}

// Reduce reduces the iterator to a single value.
func (it Iterator[T]) Reduce(init T, f func(acc, current T) T) T {
	acc := init
	it.seq(func(v T) bool {
		acc = f(acc, v)
		return true
	})
	return acc
}

// Collect gathers all elements into a slice.
func (it Iterator[T]) Collect() []T {
	var result []T
	it.seq(func(v T) bool {
		result = append(result, v)
		return true
	})
	return result
}

// Take returns an Iterator that yields only the first n elements.
func (it Iterator[T]) Take(n int) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			count := 0
			it.seq(func(v T) bool {
				if count >= n {
					return false
				}
				count++
				return yield(v)
			})
		},
	}
}

// Skip returns an Iterator that skips the first n elements.
func (it Iterator[T]) Skip(n int) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			count := 0
			it.seq(func(v T) bool {
				if count < n {
					count++
					return true
				}
				return yield(v)
			})
		},
	}
}

// Any reports whether any element satisfies the predicate.
func (it Iterator[T]) Any(pred func(T) bool) bool {
	found := false
	it.seq(func(v T) bool {
		if pred(v) {
			found = true
			return false
		}
		return true
	})
	return found
}

// All reports whether every element satisfies the predicate.
func (it Iterator[T]) All(pred func(T) bool) bool {
	all := true
	it.seq(func(v T) bool {
		if !pred(v) {
			all = false
			return false
		}
		return true
	})
	return all
}

// Fold is like Reduce but allows a different accumulator type.
func (it Iterator[T]) Fold[U any](init U, f func(U, T) U) U {
	acc := init
	it.seq(func(v T) bool {
		acc = f(acc, v)
		return true
	})
	return acc
}

// Chain concatenates two iterators.
func (it Iterator[T]) Chain(other Iterator[T]) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			stop := false
			it.seq(func(v T) bool {
				if !yield(v) {
					stop = true
					return false
				}
				return true
			})
			if stop {
				return
			}
			other.seq(yield)
		},
	}
}

// Flatten flattens an Iterator of Iterators into a single Iterator.
func Flatten[T any](it Iterator[Iterator[T]]) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			it.seq(func(inner Iterator[T]) bool {
				stop := false
				inner.seq(func(v T) bool {
					if !yield(v) {
						stop = true
						return false
					}
					return true
				})
				return !stop
			})
		},
	}
}

// FromChan creates an Iterator from a channel.
func FromChan[T any](ch <-chan T) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			for v := range ch {
				if !yield(v) {
					return
				}
			}
		},
	}
}

// ToChan sends all elements to a channel and closes it when done.
func (it Iterator[T]) ToChan() <-chan T {
	ch := make(chan T)
	go func() {
		defer close(ch)
		it.seq(func(v T) bool {
			ch <- v
			return true
		})
	}()
	return ch
}

// FlatMap applies a function that returns an Iterator and flattens the result.
func (it Iterator[T]) FlatMap[U any](f func(T) Iterator[U]) Iterator[U] {
	return Iterator[U]{
		seq: func(yield func(U) bool) {
			it.seq(func(v T) bool {
				stop := false
				f(v).seq(func(u U) bool {
					if !yield(u) {
						stop = true
						return false
					}
					return true
				})
				return !stop
			})
		},
	}
}

// Inspect calls the function for each element without modifying the iterator (useful for debugging/logging).
func (it Iterator[T]) Inspect(f func(T)) Iterator[T] {
	return Iterator[T]{
		seq: func(yield func(T) bool) {
			it.seq(func(v T) bool {
				f(v)
				return yield(v)
			})
		},
	}
}

// Find returns the first element that satisfies the predicate.
func (it Iterator[T]) Find(pred func(T) bool) (T, bool) {
	var zero T
	var found bool
	it.seq(func(v T) bool {
		if pred(v) {
			zero = v
			found = true
			return false
		}
		return true
	})
	return zero, found
}

// Count returns the number of elements in the iterator.
func (it Iterator[T]) Count() int {
	count := 0
	it.seq(func(T) bool {
		count++
		return true
	})
	return count
}
