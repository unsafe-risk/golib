// Package result provides a Rust-inspired Result[T, E] type.
//
// Like Rust's Result, it represents either success (Ok) containing a value of type T,
// or failure (Err) containing an error of type E (commonly, but not limited to, error).
//
// Generic methods (Go 1.27+) enable very ergonomic chaining:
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
// Zero value is not intended to be used directly; prefer Ok / Err constructors.
type Result[T any, E any] struct {
	value T
	err   E
	isErr bool
}

// Ok creates a successful Result.
func Ok[T any, E any](value T) Result[T, E] {
	return Result[T, E]{value: value, isErr: false}
}

// Err creates a failed Result.
func Err[T any, E any](err E) Result[T, E] {
	return Result[T, E]{err: err, isErr: true}
}

// Errf is a convenience for creating an error result with fmt.Errorf semantics
// when E is error. For other E types, use Err directly.
func Errf[T any](format string, a ...any) Result[T, error] {
	return Err[T, error](fmt.Errorf(format, a...))
}

// Try runs the given function and captures its (value, error) return as a Result.
// This is the most common way to lift existing Go error-returning functions.
func Try[T any](f func() (T, error)) Result[T, error] {
	v, err := f()
	if err != nil {
		return Err[T, error](err)
	}
	return Ok[T, error](v)
}

// FromError converts a classic Go (value, error) pair into a Result.
func FromError[T any](value T, err error) Result[T, error] {
	if err != nil {
		return Err[T, error](err)
	}
	return Ok[T, error](value)
}

// IsOk reports whether the result is successful.
func (r Result[T, E]) IsOk() bool { return !r.isErr }

// IsErr reports whether the result is an error.
func (r Result[T, E]) IsErr() bool { return r.isErr }

// Get returns the value and error (Go idiom style).
// If the result is Ok, the second return is the zero value of E.
func (r Result[T, E]) Get() (T, E) {
	if r.isErr {
		var zeroE E
		return r.value, zeroE // value may be zero or partial; caller should check
	}
	var zeroE E
	return r.value, zeroE
}

// Unwrap returns the successful value.
//
// Panics if the result is an error. Use UnwrapOr / Expect / Match for safer handling.
func (r Result[T, E]) Unwrap() T {
	if r.isErr {
		panic(fmt.Sprintf("result: Unwrap called on Err(%v)", r.err))
	}
	return r.value
}

// UnwrapErr returns the error value.
//
// Panics if the result is Ok.
func (r Result[T, E]) UnwrapErr() E {
	if !r.isErr {
		panic("result: UnwrapErr called on Ok")
	}
	return r.err
}

// Expect is like Unwrap but panics with a custom message on error.
func (r Result[T, E]) Expect(msg string) T {
	if r.isErr {
		panic(fmt.Sprintf("%s: %v", msg, r.err))
	}
	return r.value
}

// UnwrapOr returns the value or the provided default (ignores the error).
func (r Result[T, E]) UnwrapOr(defaultValue T) T {
	if r.isErr {
		return defaultValue
	}
	return r.value
}

// UnwrapOrElse returns the value or computes a default using the error.
func (r Result[T, E]) UnwrapOrElse(fn func(E) T) T {
	if r.isErr {
		return fn(r.err)
	}
	return r.value
}

// Map applies a function to the successful value, producing a new Result
// with a potentially different success type. Errors are passed through unchanged.
func (r Result[T, E]) Map[U any](f func(T) U) Result[U, E] {
	if r.isErr {
		var zeroU U
		return Result[U, E]{err: r.err, isErr: true, value: zeroU}
	}
	return Ok[U, E](f(r.value))
}

// MapErr transforms the error value while keeping a successful result unchanged.
// Extremely useful with generic methods.
func (r Result[T, E]) MapErr[F any](f func(E) F) Result[T, F] {
	if r.isErr {
		return Err[T, F](f(r.err))
	}
	return Ok[T, F](r.value)
}

// AndThen (flat map / bind) chains operations that can also fail.
func (r Result[T, E]) AndThen[U any](f func(T) Result[U, E]) Result[U, E] {
	if r.isErr {
		var zeroU U
		return Result[U, E]{err: r.err, isErr: true, value: zeroU}
	}
	return f(r.value)
}

// FlatMap is an alias for AndThen.
func (r Result[T, E]) FlatMap[U any](f func(T) Result[U, E]) Result[U, E] {
	return r.AndThen(f)
}

// Or returns this result if Ok, otherwise returns the other result.
func (r Result[T, E]) Or(other Result[T, E]) Result[T, E] {
	if r.isErr {
		return other
	}
	return r
}

// Match calls onOk with the value if this is Ok, otherwise calls onErr.
// This provides exhaustive, panic-free handling of both success and failure cases.
func (r Result[T, E]) Match(onOk func(T), onErr func(E)) {
	if r.isErr {
		onErr(r.err)
	} else {
		onOk(r.value)
	}
}

// Fold applies onOk or onErr and returns a value. The most powerful control-flow primitive.
func (r Result[T, E]) Fold[U any](onOk func(T) U, onErr func(E) U) U {
	if r.isErr {
		return onErr(r.err)
	}
	return onOk(r.value)
}

// String provides a basic string representation.
func (r Result[T, E]) String() string {
	if r.isErr {
		return fmt.Sprintf("Err(%v)", r.err)
	}
	return fmt.Sprintf("Ok(%v)", r.value)
}

// ToOption converts a successful Result into Some(value) or None on error.
// This is the common "forget the error" conversion (use MapErr or Match if you want to inspect the error).
func (r Result[T, E]) ToOption() option.Option[T] {
	if r.isErr {
		return option.None[T]()
	}
	return option.Some(r.value)
}

// ErrToOption is a variant that turns the error into an Option when the Result failed.
func (r Result[T, E]) ErrToOption() option.Option[E] {
	if r.isErr {
		return option.Some(r.err)
	}
	return option.None[E]()
}

// FromOption converts an Option into a Result using the supplied error value for None.
func FromOption[T any, E any](o option.Option[T], errOnNone E) Result[T, E] {
	if v, ok := o.Get(); ok {
		return Ok[T, E](v)
	}
	return Err[T, E](errOnNone)
}

// --- errors.Is / errors.As support (when E is error) ---

// Error returns the error message for a Result[T, error] that is in the Err state.
// It allows such a Result value to satisfy the error interface.
func Error[T any](r Result[T, error]) string {
	if !r.isErr {
		return ""
	}
	if r.err != nil {
		return r.err.Error()
	}
	return "<nil>"
}

// AsError returns the underlying error (when the error type is error).
// This is the recommended helper for errors.Is and errors.As:
//
//	if errors.Is(result.AsError(myRes), sentinel) { ... }
func AsError[T any](r Result[T, error]) error {
	if r.isErr {
		return r.err
	}
	return nil
}

// Ok returns the success value as an Option (None on error).
func (r Result[T, E]) Ok() option.Option[T] {
	return r.ToOption()
}

// Err returns the error value as an Option (None on success).
func (r Result[T, E]) Err() option.Option[E] {
	return r.ErrToOption()
}

// --- Advanced combinators ---

// And returns the other result if this is Ok, otherwise returns self (propagating the error).
// Logical AND for Results (keeps the first error).
func (r Result[T, E]) And[U any](other Result[U, E]) Result[U, E] {
	if r.isErr {
		var zeroU U
		return Result[U, E]{err: r.err, isErr: true, value: zeroU}
	}
	return other
}

// MapOr applies the function on success or returns the default value.
func (r Result[T, E]) MapOr[U any](defaultValue U, f func(T) U) U {
	if r.isErr {
		return defaultValue
	}
	return f(r.value)
}

// MapOrElse applies the success mapper or the error handler.
func (r Result[T, E]) MapOrElse[U any](defaultFn func(E) U, f func(T) U) U {
	if r.isErr {
		return defaultFn(r.err)
	}
	return f(r.value)
}

// ExpectErr returns the error value or panics with the given message if this is Ok.
func (r Result[T, E]) ExpectErr(msg string) E {
	if !r.isErr {
		panic(fmt.Sprintf("%s: expected Err, got Ok(%v)", msg, r.value))
	}
	return r.err
}

// Flatten converts Result[Result[T, E], E] into Result[T, E].
func Flatten[T any, E any](r Result[Result[T, E], E]) Result[T, E] {
	if r.isErr {
		return Err[T, E](r.err)
	}
	return r.value
}

// Transpose converts Result[Option[T], E] into Option[Result[T, E]].
// This is one of the most useful advanced conversions (Rust's transpose).
func Transpose[T any, E any](r Result[option.Option[T], E]) option.Option[Result[T, E]] {
	if r.isErr {
		return option.Some(Err[T, E](r.err))
	}
	inner := r.value
	if inner.IsNone() {
		return option.None[Result[T, E]]()
	}
	v, _ := inner.Get()
	return option.Some(Ok[T, E](v))
}
