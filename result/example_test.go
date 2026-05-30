package result

import (
	"errors"
	"fmt"
	"strconv"
)

// ExampleTry shows the most common way to lift Go functions that return (T, error).
func ExampleTry() {
	parse := func(s string) Result[int, error] {
		return Try(func() (int, error) {
			return strconv.Atoi(s)
		})
	}

	r := parse("42").Map(func(i int) int { return i * 2 })
	fmt.Println(r.UnwrapOr(-1))

	bad := parse("not-a-number")
	fmt.Println(bad.IsErr())

	// Output:
	// 84
	// true
}

// ExampleMapErr demonstrates transforming only the error side (very common with generic methods).
func ExampleResult_MapErr() {
	sentinel := errors.New("db timeout")

	wrap := func(e error) error {
		return fmt.Errorf("myapp: %w", e)
	}

	r := Err[int](sentinel).MapErr(wrap)
	fmt.Println(r.IsErr())

	// Because we used %w, the original sentinel is still detectable.
	fmt.Println(errors.Is(r.UnwrapErr(), sentinel))

	// Output:
	// true
	// true
}
