package option

import (
	"fmt"
	"strconv"
)

// Example basic usage of Some / None / UnwrapOr.
func Example_basic() {
	// A function that may or may not find something.
	findUserName := func(id int) Option[string] {
		if id == 42 {
			return Some("Ada Lovelace")
		}
		return None[string]()
	}

	name := findUserName(42).UnwrapOr("unknown")
	fmt.Println(name)

	name = findUserName(7).UnwrapOr("unknown")
	fmt.Println(name)

	// Output:
	// Ada Lovelace
	// unknown
}

// ExampleMap demonstrates the power of generic methods (Go 1.27+).
// The return type changes cleanly from Option[int] to Option[string].
func ExampleOption_Map() {
	opt := Some(21)

	doubled := opt.Map(func(x int) int { return x * 2 })
	asStr := doubled.Map(func(x int) string { return "value=" + strconv.Itoa(x) })

	fmt.Println(asStr.Unwrap())

	// Output:
	// value=42
}

// ExampleAndThen shows chaining of operations that themselves can fail.
func ExampleOption_AndThen() {
	parse := func(s string) Option[int] {
		i, err := strconv.Atoi(s)
		if err != nil {
			return None[int]()
		}
		return Some(i)
	}

	result := Some("42").
		AndThen(parse).
		Map(func(i int) int { return i * 2 })

	fmt.Println(result.UnwrapOr(-1))

	// A failing chain short-circuits nicely.
	fail := Some("not-a-number").
		AndThen(parse).
		Map(func(i int) int { return i * 2 })

	fmt.Println(fail.UnwrapOr(-1))

	// Output:
	// 84
	// -1
}

// ExampleFilter shows predicate-based refinement.
func ExampleOption_Filter() {
	adult := Some(23).Filter(func(age int) bool { return age >= 18 })
	fmt.Println(adult.IsSome())

	child := Some(15).Filter(func(age int) bool { return age >= 18 })
	fmt.Println(child.IsNone())

	// Output:
	// true
	// true
}

// ExampleOption_Match demonstrates exhaustive handling without panics.
func ExampleOption_Match() {
	printLen := func(o Option[string]) {
		o.Match(
			func(s string) { fmt.Printf("length=%d\n", len(s)) },
			func() { fmt.Println("no value") },
		)
	}

	printLen(Some("hello"))
	printLen(None[string]())

	// Output:
	// length=5
	// no value
}

// ExampleOption_Fold shows turning an Option into another type.
func ExampleOption_Fold() {
	toLen := func(o Option[string]) int {
		return o.Fold(
			func(s string) int { return len(s) },
			func() int { return -1 },
		)
	}

	fmt.Println(toLen(Some("Go")))
	fmt.Println(toLen(None[string]()))

	// Output:
	// 2
	// -1
}
