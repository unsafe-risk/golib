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

// ExampleResult_Match shows clean exhaustive handling of success vs error.
func ExampleResult_Match() {
	handle := func(r Result[int, error]) {
		r.Match(
			func(v int) { fmt.Printf("success: %d\n", v) },
			func(e error) { fmt.Printf("error: %v\n", e) },
		)
	}

	handle(Ok[int, error](42))
	handle(Err[int, error](errors.New("failed")))

	// Output:
	// success: 42
	// error: failed
}

// ExampleResult_Fold is useful when you need to reduce the Result to a single value.
func ExampleResult_Fold() {
	status := func(r Result[int, error]) string {
		return r.Fold(
			func(v int) string { return "ok" },
			func(error) string { return "err" },
		)
	}

	fmt.Println(status(Ok[int, error](1)))
	fmt.Println(status(Err[int, error](errors.New("x"))))

	// Output:
	// ok
	// err
}
