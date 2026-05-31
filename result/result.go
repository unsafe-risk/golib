// Package result provides Result[T], a type that represents either a successful value or an error.
//
// This follows Go conventions by fixing the error side to the built-in error interface.
//
// For a general two-variant sum type, see the either package.
//
// Generic methods (Go 1.27+) enable clean chaining:
//
//	res := Try(doWork).
//	    Map(process).
//	    MapErr(wrapError)
package result

import (
	"fmt"

	"github.com/unsafe-risk/golib/option"
)

// Result represents the result of an operation that can fail.
// The error side is fixed to the built-in error interface, following Go conventions.
//
// For a general two-variant type (not tied to error), see the either package.
type Result[T any] struct {
	value T
	err   error
	isErr bool
}

// Ok creates a successful Result.
func Ok[T any](value T) Result[T] {
	return Result[T]{value: value, isErr: false}
}

// Err creates a failed Result.
func Err[T any](err error) Result[T] {
	return Result[T]{err: err, isErr: true}
}

// Errf is a convenience for creating an error result using fmt.Errorf.
func Errf[T any](format string, a ...any) Result[T] {
	return Err[T](fmt.Errorf(format, a...))
}

// Try runs the given function and captures its (value, error) return as a Result.
func Try[T any](f func() (T, error)) Result[T] {
	v, err := f()
	if err != nil {
		return Err[T](err)
	}
	return Ok(v)
}

// FromError converts a classic Go (value, error) pair into a Result.
func FromError[T any](value T, err error) Result[T] {
	if err != nil {
		return Err[T](err)
	}
	return Ok(value)
}

// IsOk reports whether the result is successful.
func (r Result[T]) IsOk() bool { return !r.isErr }

// IsErr reports whether the result is an error.
func (r Result[T]) IsErr() bool { return r.isErr }

// Get returns the value and error in Go idiom style.
func (r Result[T]) Get() (T, error) {
	if r.isErr {
		return r.value, r.err
	}
	return r.value, nil
}

// Unwrap returns the successful value.
//
// Panics if the result is an error.
func (r Result[T]) Unwrap() T {
	if r.isErr {
		panic(fmt.Sprintf("result: Unwrap called on Err(%v)", r.err))
	}
	return r.value
}

// UnwrapErr returns the error value.
//
// Panics if the result is Ok.
func (r Result[T]) UnwrapErr() error {
	if !r.isErr {
		panic("result: UnwrapErr called on Ok")
	}
	return r.err
}

// Expect is like Unwrap but panics with a custom message on error.
func (r Result[T]) Expect(msg string) T {
	if r.isErr {
		panic(fmt.Sprintf("%s: %v", msg, r.err))
	}
	return r.value
}

// UnwrapOr returns the value or the provided default.
func (r Result[T]) UnwrapOr(defaultValue T) T {
	if r.isErr {
		return defaultValue
	}
	return r.value
}

// UnwrapOrElse returns the value or computes a default using the error.
func (r Result[T]) UnwrapOrElse(fn func(error) T) T {
	if r.isErr {
		return fn(r.err)
	}
	return r.value
}

// Map applies a function to the successful value.
func (r Result[T]) Map[U any](f func(T) U) Result[U] {
	if r.isErr {
		var zeroU U
		return Result[U]{err: r.err, isErr: true, value: zeroU}
	}
	return Ok(f(r.value))
}

// MapErr transforms the error.
func (r Result[T]) MapErr(f func(error) error) Result[T] {
	if r.isErr {
		return Err[T](f(r.err))
	}
	return r
}

// AndThen chains fallible operations.
func (r Result[T]) AndThen[U any](f func(T) Result[U]) Result[U] {
	if r.isErr {
		var zeroU U
		return Result[U]{err: r.err, isErr: true, value: zeroU}
	}
	return f(r.value)
}

// FlatMap is an alias for AndThen.
func (r Result[T]) FlatMap[U any](f func(T) Result[U]) Result[U] {
	return r.AndThen(f)
}

// Or returns this result if Ok, otherwise the other.
func (r Result[T]) Or(other Result[T]) Result[T] {
	if r.isErr {
		return other
	}
	return r
}

// Match provides exhaustive handling.
func (r Result[T]) Match(onOk func(T), onErr func(error)) {
	if r.isErr {
		onErr(r.err)
	} else {
		onOk(r.value)
	}
}

// Fold reduces the Result to a single value.
func (r Result[T]) Fold[U any](onOk func(T) U, onErr func(error) U) U {
	if r.isErr {
		return onErr(r.err)
	}
	return onOk(r.value)
}

// String provides a basic string representation.
func (r Result[T]) String() string {
	if r.isErr {
		return fmt.Sprintf("Err(%v)", r.err)
	}
	return fmt.Sprintf("Ok(%v)", r.value)
}

// ToOption converts success to Some, error to None.
func (r Result[T]) ToOption() option.Option[T] {
	if r.isErr {
		return option.None[T]()
	}
	return option.Some(r.value)
}

// FromOption converts an Option into a Result using the given error for None.
func FromOption[T any](o option.Option[T], errOnNone error) Result[T] {
	if v, ok := o.Get(); ok {
		return Ok(v)
	}
	return Err[T](errOnNone)
}

// --- errors.Is / errors.As support ---

// Error makes Result[T] satisfy the error interface when it is in the Err state.
func (r Result[T]) Error() string {
	if !r.isErr {
		return ""
	}
	if r.err != nil {
		return r.err.Error()
	}
	return "<nil>"
}

// AsError returns the underlying error (or nil). Useful for `errors.Is` / `errors.As`.
func (r Result[T]) AsError() error {
	if r.isErr {
		return r.err
	}
	return nil
}

// Transpose converts Result[Option[T]] into Option[Result[T]].
func Transpose[T any](r Result[option.Option[T]]) option.Option[Result[T]] {
	if r.isErr {
		return option.Some(Err[T](r.err))
	}
	inner := r.value
	if inner.IsNone() {
		return option.None[Result[T]]()
	}
	v := inner.Unwrap()
	return option.Some(Ok(v))
}

// --- Additional combinators ---

// And returns the other result if this is Ok (otherwise propagates the error).
func (r Result[T]) And[U any](other Result[U]) Result[U] {
	if r.isErr {
		var zeroU U
		return Result[U]{err: r.err, isErr: true, value: zeroU}
	}
	return other
}

// MapOr returns the mapped value or the default.
func (r Result[T]) MapOr[U any](defaultValue U, f func(T) U) U {
	if r.isErr {
		return defaultValue
	}
	return f(r.value)
}

// MapOrElse returns the result of the appropriate function.
func (r Result[T]) MapOrElse[U any](onErr func(error) U, onOk func(T) U) U {
	if r.isErr {
		return onErr(r.err)
	}
	return onOk(r.value)
}

// Flatten converts `Result[Result[T]]` into `Result[T]`.
func Flatten[T any](r Result[Result[T]]) Result[T] {
	if r.isErr {
		return Err[T](r.err)
	}
	return r.value
}
