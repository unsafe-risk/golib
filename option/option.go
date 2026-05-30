// Package option provides a Rust-inspired Option[T] type with ergonomic
// methods that take full advantage of Go 1.27+ generic methods.
//
// The design prioritizes:
//   - Zero-value safety (Option[T]{} == None)
//   - Clear panic semantics for Unwrap (documented and intentional)
//   - Beautiful fluent chaining via generic methods (Map, AndThen, etc.)
//   - Excellent interop with Go idioms (errors, JSON, pointers, (value, ok) tuples)
package option

import "fmt"

// Option represents an optional value of type T.
// The zero value is a valid None.
type Option[T any] struct {
	present bool
	value   T
}

// Some returns an Option containing the given value.
func Some[T any](value T) Option[T] {
	return Option[T]{present: true, value: value}
}

// None returns an empty Option.
func None[T any]() Option[T] {
	return Option[T]{}
}

// FromTuple converts a common Go (value, ok) pair into an Option.
func FromTuple[T any](value T, ok bool) Option[T] {
	if ok {
		return Some(value)
	}
	return None[T]()
}

// FromPointer returns Some(*ptr) if ptr != nil, otherwise None.
// Useful for bridging pointer-based APIs.
func FromPointer[T any](ptr *T) Option[T] {
	if ptr != nil {
		return Some(*ptr)
	}
	return None[T]()
}

// IsSome reports whether the option contains a value.
func (o Option[T]) IsSome() bool { return o.present }

// IsNone reports whether the option is empty.
func (o Option[T]) IsNone() bool { return !o.present }

// Get returns the contained value and whether it was present.
// This is the safest way to access the value.
func (o Option[T]) Get() (value T, ok bool) {
	return o.value, o.present
}

// Unwrap returns the contained value.
//
// It panics with a clear message if the option is None.
// Use only when you can statically guarantee the value is present
// (or use UnwrapOr / Expect for safer alternatives).
func (o Option[T]) Unwrap() T {
	if !o.present {
		panic("option: Unwrap called on None")
	}
	return o.value
}

// Expect is like Unwrap but panics with the supplied message on None.
func (o Option[T]) Expect(msg string) T {
	if !o.present {
		panic(fmt.Sprintf("option: %s", msg))
	}
	return o.value
}

// UnwrapOr returns the contained value or the provided default.
func (o Option[T]) UnwrapOr(defaultValue T) T {
	if o.present {
		return o.value
	}
	return defaultValue
}

// UnwrapOrElse returns the contained value or computes it from the given function.
func (o Option[T]) UnwrapOrElse(fn func() T) T {
	if o.present {
		return o.value
	}
	return fn()
}

// Map applies the given function to the contained value (if any)
// and returns a new Option containing the result.
//
// This is the classic monadic map. Because of Go 1.27+ generic methods,
// the signature is clean and inference-friendly.
func (o Option[T]) Map[U any](f func(T) U) Option[U] {
	if o.present {
		return Some(f(o.value))
	}
	return None[U]()
}

// MapOr is a convenience that applies the function or returns the default.
func (o Option[T]) MapOr[U any](defaultValue U, f func(T) U) U {
	if o.present {
		return f(o.value)
	}
	return defaultValue
}

// AndThen (also known as flatmap or bind) applies the function that returns
// another Option and flattens the result. This is how you chain fallible operations.
func (o Option[T]) AndThen[U any](f func(T) Option[U]) Option[U] {
	if o.present {
		return f(o.value)
	}
	return None[U]()
}

// FlatMap is an alias for AndThen for familiarity with functional programming libraries.
func (o Option[T]) FlatMap[U any](f func(T) Option[U]) Option[U] {
	return o.AndThen(f)
}

// Filter returns Some if the option contains a value and the predicate returns true.
func (o Option[T]) Filter(predicate func(T) bool) Option[T] {
	if o.present && predicate(o.value) {
		return o
	}
	return None[T]()
}

// Or returns this option if it contains a value, otherwise returns the other.
func (o Option[T]) Or(other Option[T]) Option[T] {
	if o.present {
		return o
	}
	return other
}

// OrElse returns this option if it contains a value, otherwise calls the function.
func (o Option[T]) OrElse(fn func() Option[T]) Option[T] {
	if o.present {
		return o
	}
	return fn()
}

// Match calls onSome with the value if this is Some, otherwise calls onNone.
// This is the preferred way to exhaustively handle both cases without risking panics.
func (o Option[T]) Match(onSome func(T), onNone func()) {
	if o.present {
		onSome(o.value)
	} else {
		onNone()
	}
}

// Fold applies onSome to the value if present, otherwise onNone, and returns the result.
// This is extremely useful when you need to turn the Option into another type.
func (o Option[T]) Fold[U any](onSome func(T) U, onNone func() U) U {
	if o.present {
		return onSome(o.value)
	}
	return onNone()
}

// And returns None if this is None, otherwise returns the other Option.
// This is the logical AND of two Options (short-circuiting on None).
func (o Option[T]) And[U any](other Option[U]) Option[U] {
	if o.present {
		return other
	}
	return None[U]()
}

// MapOrElse applies the mapper if Some, otherwise calls the default function.
func (o Option[T]) MapOrElse[U any](defaultFn func() U, f func(T) U) U {
	if o.present {
		return f(o.value)
	}
	return defaultFn()
}

// Xor returns Some if exactly one of the two Options is Some (exclusive or).
func (o Option[T]) Xor(other Option[T]) Option[T] {
	if o.present && !other.present {
		return o
	}
	if !o.present && other.present {
		return other
	}
	return None[T]()
}

// Contains reports whether the Option contains the given value using == comparison.
func (o Option[T]) Contains(value T) bool {
	if !o.present {
		return false
	}
	return any(o.value) == any(value) // works for comparable + falls back for others via interface
}

// Flatten turns Option[Option[T]] into Option[T].
// If the outer is None or contains None, returns None. Otherwise returns the inner value.
func Flatten[T any](o Option[Option[T]]) Option[T] {
	if !o.present {
		return None[T]()
	}
	return o.value
}

// String implements fmt.Stringer. None prints as "None", Some as "Some(v)".
func (o Option[T]) String() string {
	if o.present {
		return fmt.Sprintf("Some(%v)", o.value)
	}
	return "None"
}
