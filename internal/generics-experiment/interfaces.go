package genericsexperiment

import "fmt"

// Can a type with generic methods satisfy an interface?

type Stringer interface {
	String() string
}

// Regular method - should work
func (v Vector[T]) String() string {
	return fmt.Sprintf("Vector(len=%d)", len(v))
}

// Can we define an interface that requires a "generic method" signature?
// This was one of the hardest problems.

type Mapper[T any, U any] interface {
	// Note: This would be a method with type parameters in the interface
	// This is still likely problematic.
	Map(f func(T) U) *Vector[U] // Non-generic method version first
}

// Let's try a more interesting case: using the generic method through an interface.
// But you can't put generic methods in interfaces (probably still true).

// What about type assertions and generic methods?
func InterfaceExperiment() {
	v := Vector[int]{10, 20, 30}

	// Can we assign to interface?
	var s Stringer = v
	fmt.Println("As Stringer:", s.String())

	// The key question: does having a generic method affect method sets?
	// Let's see if we can call Map on the interface value - no, because Map is not in the interface.

	// More interesting: can a generic method be called via reflection? (later)
}

// Test whether generic methods participate in interface satisfaction in weird ways.
type HasMapMethod interface {
	// We cannot declare a generic method requirement here.
	// But what if the concrete type has extra generic methods? Does it still satisfy?
	Len() int
}

func CheckInterfaceSatisfaction() {
	v := Vector[string]{"a", "b"}
	var h HasMapMethod = v // Should work, Map[U] is extra but not required
	fmt.Println("Satisfies HasMapMethod, len=", h.Len())

	// Now the reverse: can we use a generic method when the value is held as interface?
	// No, because the interface doesn't know about Map[U].
}

// The big question: can interfaces DECLARE generic methods?
// Let's try in a separate type so we can see the error clearly.

// type BadInterface interface {
// 	// This should still fail to compile.
// 	Transform[U any](func(any) U) any
// }

// What if we try to use a generic method from a value typed as interface{} or any?
func CallGenericMethodViaAny() {
	v := &Vector[int]{1, 2, 3}

	// Store as any
	var a any = v

	// We can't directly call .Map on 'any' without type assertion.
	// But can we do a type assertion to the specific instantiation?
	if vec, ok := a.(*Vector[int]); ok {
		mapped := vec.Map(func(x int) float64 { return float64(x) * 1.5 })
		fmt.Println("Via any + type assert then generic method:", *mapped)
	}
}

// Can we pass a generic method as a function value?
// Generic methods can't be used as function values directly because they are generic.
func MethodValueExperiment() {
	v := Vector[int]{100}

	// This would not work:
	// var f = v.Map[string]   // Can't take address of generic method like this easily?

	// Instead, we can wrap it:
	convert := func(x int) string { return fmt.Sprintf("<%d>", x) }
	result := v.Map(convert)
	fmt.Println("Wrapped generic method call:", *result)
}

// The most powerful new capability: generic methods on non-generic types
// combined with type switches / type assertions inside.
type Container struct {
	items []any
}

func (c *Container) Add(v any) {
	c.items = append(c.items, v)
}

// This is now possible thanks to generic methods!
func (c *Container) GetAs[T any](index int) (T, bool) {
	if index < 0 || index >= len(c.items) {
		var zero T
		return zero, false
	}
	if v, ok := c.items[index].(T); ok {
		return v, true
	}
	var zero T
	return zero, false
}

func ContainerGenericMethodDemo() {
	c := &Container{}
	c.Add(42)
	c.Add("hello")
	c.Add(3.14)

	if i, ok := c.GetAs[int](0); ok {
		fmt.Println("Got int:", i)
	}
	if s, ok := c.GetAs[string](1); ok {
		fmt.Println("Got string:", s)
	}
	if f, ok := c.GetAs[float64](2); ok {
		fmt.Println("Got float64:", f)
	}
}

// Can we use a generic method as a method expression or value in clever ways?
func GenericMethodExpression() {
	v := Vector[int]{7, 8, 9}

	// Method expression for a generic method.
	// Syntax: (T).MethodName  -- then instantiate the type params.
	mapFn := (*Vector[int]).Map[string]
	mapped := mapFn(&v, func(x int) string { return fmt.Sprint(x * 10) })
	fmt.Println("Via method expression:", *mapped)
}

// Using generic methods from within other generic functions.
func TransformAll[T any, U any](items []T, f func(T) U) []U {
	vec := Vector[T](items)
	resultVec := vec.Map(f) // Call generic method inside a generic function!
	return *resultVec
}

func GenericContextDemo() {
	nums := []int{1, 2, 3}
	strs := TransformAll(nums, func(x int) string {
		return fmt.Sprintf("[%d]", x)
	})
	fmt.Println("TransformAll result:", strs)
}
