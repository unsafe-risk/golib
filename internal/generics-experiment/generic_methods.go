package genericsexperiment

import "fmt"

// Basic generic type (allowed since 1.18)
type Vector[T any] []T

// Regular method on generic type - OK
func (v Vector[T]) Len() int {
	return len(v)
}

// This is the classic "generic method" - method with its own type parameter
// This has been requested for years but was NOT included in 1.18
func (v *Vector[T]) Map[U any](f func(T) U) *Vector[U] {
	result := make(Vector[U], len(*v))
	for i, x := range *v {
		result[i] = f(x)
	}
	return &result
}

// Another form people want: method that is generic over a constraint
func (v Vector[T]) Filter(pred func(T) bool) Vector[T] {
	var result Vector[T]
	for _, x := range v {
		if pred(x) {
			result = append(result, x)
		}
	}
	return result
}

// What about a non-receiver type parameter in a method on a non-generic type?
type Box struct {
	Value any
}

// This would also be a "generic method" on a concrete type
func (b *Box) Unwrap[T any]() (T, bool) {
	if v, ok := b.Value.(T); ok {
		return v, true
	}
	var zero T
	return zero, false
}

func Demo() {
	v := Vector[int]{1, 2, 3, 4, 5}
	mapped := v.Map(func(x int) string {
		return fmt.Sprintf("num:%d", x)
	})
	fmt.Println("Mapped:", *mapped)

	// Test Box
	b := &Box{Value: 42}
	if val, ok := b.Unwrap[int](); ok {
		fmt.Println("Unwrapped int:", val)
	}

	// New experiments
	CallGenericMethodViaAny()
	MethodValueExperiment()
	ContainerGenericMethodDemo()
	GenericMethodExpression()
	GenericContextDemo()
}
