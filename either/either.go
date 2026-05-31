package either

import "github.com/unsafe-risk/golib/option"

// Either represents one of two possible values (Left or Right).
type Either[L any, R any] struct {
	left   L
	right  R
	isLeft bool
}

// Left creates an Either with a Left value.
func Left[L any, R any](value L) Either[L, R] {
	return Either[L, R]{left: value, isLeft: true}
}

// Right creates an Either with a Right value.
func Right[L any, R any](value R) Either[L, R] {
	return Either[L, R]{right: value, isLeft: false}
}

// IsLeft reports whether this holds a Left value.
func (e Either[L, R]) IsLeft() bool {
	return e.isLeft
}

// IsRight reports whether this holds a Right value.
func (e Either[L, R]) IsRight() bool {
	return !e.isLeft
}

// LeftValue returns the Left value (zero value if this is Right).
func (e Either[L, R]) LeftValue() L {
	return e.left
}

// RightValue returns the Right value (zero value if this is Left).
func (e Either[L, R]) RightValue() R {
	return e.right
}

// MapLeft applies a function only to the Left value.
func (e Either[L, R]) MapLeft[L2 any](f func(L) L2) Either[L2, R] {
	if e.isLeft {
		return Left[L2, R](f(e.left))
	}
	return Right[L2, R](e.right)
}

// MapRight applies a function only to the Right value.
func (e Either[L, R]) MapRight[R2 any](f func(R) R2) Either[L, R2] {
	if !e.isLeft {
		return Right[L, R2](f(e.right))
	}
	return Left[L, R2](e.left)
}

// Swap swaps Left and Right.
func (e Either[L, R]) Swap() Either[R, L] {
	if e.isLeft {
		return Right[R, L](e.left)
	}
	return Left[R, L](e.right)
}

// ToOptionLeft converts the Left value to an Option.
func (e Either[L, R]) ToOptionLeft() option.Option[L] {
	if e.isLeft {
		return option.Some(e.left)
	}
	return option.None[L]()
}

// ToOptionRight converts the Right value to an Option.
func (e Either[L, R]) ToOptionRight() option.Option[R] {
	if !e.isLeft {
		return option.Some(e.right)
	}
	return option.None[R]()
}

// BiMap applies different functions to Left and Right.
func (e Either[L, R]) BiMap[L2 any, R2 any](fl func(L) L2, fr func(R) R2) Either[L2, R2] {
	if e.isLeft {
		return Left[L2, R2](fl(e.left))
	}
	return Right[L2, R2](fr(e.right))
}

// Match provides exhaustive pattern matching.
func (e Either[L, R]) Match(onLeft func(L), onRight func(R)) {
	if e.isLeft {
		onLeft(e.left)
	} else {
		onRight(e.right)
	}
}

// Fold reduces the Either to a single value.
func (e Either[L, R]) Fold[U any](onLeft func(L) U, onRight func(R) U) U {
	if e.isLeft {
		return onLeft(e.left)
	}
	return onRight(e.right)
}

// UnwrapLeft returns the Left value. Panics if this is Right.
func (e Either[L, R]) UnwrapLeft() L {
	if !e.isLeft {
		panic("either: UnwrapLeft called on Right")
	}
	return e.left
}

// UnwrapRight returns the Right value. Panics if this is Left.
func (e Either[L, R]) UnwrapRight() R {
	if e.isLeft {
		panic("either: UnwrapRight called on Left")
	}
	return e.right
}

// ExpectLeft is like UnwrapLeft but with a custom panic message.
func (e Either[L, R]) ExpectLeft(msg string) L {
	if !e.isLeft {
		panic(msg)
	}
	return e.left
}

// ExpectRight is like UnwrapRight but with a custom panic message.
func (e Either[L, R]) ExpectRight(msg string) R {
	if e.isLeft {
		panic(msg)
	}
	return e.right
}
