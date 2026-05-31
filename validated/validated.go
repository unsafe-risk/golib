package validated

import (
	"github.com/unsafe-risk/golib/option"
	"github.com/unsafe-risk/golib/result"
)

// Validated accumulates multiple validation results.
// The error side is fixed to []error.
type Validated[T any] struct {
	value T
	errs  []error
}

// Valid creates a successful Validated.
func Valid[T any](value T) Validated[T] {
	return Validated[T]{value: value}
}

// Invalid creates a failed Validated with errors.
func Invalid[T any](errs ...error) Validated[T] {
	return Validated[T]{errs: errs}
}

// IsValid reports whether validation succeeded.
func (v Validated[T]) IsValid() bool {
	return len(v.errs) == 0
}

// IsInvalid reports whether validation failed.
func (v Validated[T]) IsInvalid() bool {
	return len(v.errs) > 0
}

// Value returns the value (zero value if invalid).
func (v Validated[T]) Value() T {
	return v.value
}

// Errors returns the collected errors.
func (v Validated[T]) Errors() []error {
	return v.errs
}

// Map applies a function only on success.
func (v Validated[T]) Map[U any](f func(T) U) Validated[U] {
	if v.IsInvalid() {
		return Validated[U]{errs: v.errs}
	}
	return Valid[U](f(v.value))
}

// MapErr allows transforming the error list (useful for changing accumulation strategy).
func (v Validated[T]) MapErr(f func([]error) []error) Validated[T] {
	if v.IsValid() {
		return v
	}
	return Validated[T]{
		errs: f(v.errs),
	}
}

// ToOption converts to Option (Some on success, None on failure).
func (v Validated[T]) ToOption() option.Option[T] {
	if v.IsValid() {
		return option.Some(v.value)
	}
	return option.None[T]()
}

// ToResult converts to Result using the first error (if any).
func (v Validated[T]) ToResult() result.Result[T] {
	if v.IsValid() {
		return result.Ok(v.value)
	}
	if len(v.errs) > 0 {
		return result.Err[T](v.errs[0])
	}
	return result.Err[T](nil)
}
