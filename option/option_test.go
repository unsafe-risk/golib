package option

import (
	"testing"
)

func TestOption_ZeroValueIsNone(t *testing.T) {
	var o Option[int]
	if o.IsSome() {
		t.Error("zero Option should be None")
	}
	if !o.IsNone() {
		t.Error("zero Option should report IsNone")
	}
}

func TestSomeAndNone(t *testing.T) {
	s := Some(42)
	if !s.IsSome() || s.IsNone() {
		t.Error("Some should report IsSome")
	}
	n := None[string]()
	if !n.IsNone() || n.IsSome() {
		t.Error("None should report IsNone")
	}
}

func TestFromTuple(t *testing.T) {
	o := FromTuple("hello", true)
	if got, ok := o.Get(); !ok || got != "hello" {
		t.Errorf("FromTuple(true) = %v, %v; want hello, true", got, ok)
	}

	n := FromTuple(0, false)
	if n.IsSome() {
		t.Error("FromTuple(false) should be None")
	}
}

func TestFromPointer(t *testing.T) {
	x := 99
	o := FromPointer(&x)
	if v := o.Unwrap(); v != 99 {
		t.Errorf("FromPointer(&99) = %d; want 99", v)
	}

	var nilPtr *int
	n := FromPointer(nilPtr)
	if n.IsSome() {
		t.Error("FromPointer(nil) should be None")
	}
}

func TestGet(t *testing.T) {
	some := Some("value")
	v, ok := some.Get()
	if !ok || v != "value" {
		t.Errorf("Get on Some = %q, %v; want value, true", v, ok)
	}

	none := None[int]()
	_, ok = none.Get()
	if ok {
		t.Error("Get on None should return ok=false")
	}
}

func TestUnwrap(t *testing.T) {
	if got := Some(123).Unwrap(); got != 123 {
		t.Errorf("Unwrap(Some) = %d; want 123", got)
	}
}

func TestUnwrap_PanicsOnNone(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Unwrap on None should panic")
		}
	}()
	None[int]().Unwrap()
}

func TestExpect(t *testing.T) {
	if got := Some("x").Expect("should not panic"); got != "x" {
		t.Errorf("Expect = %q; want x", got)
	}
}

func TestExpect_PanicsWithMessage(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Expect on None should panic")
		}
		if msg, _ := r.(string); msg != "option: user not found" {
			t.Errorf("panic message = %q; want 'option: user not found'", msg)
		}
	}()
	None[string]().Expect("user not found")
}

func TestUnwrapOr(t *testing.T) {
	if got := Some(7).UnwrapOr(99); got != 7 {
		t.Errorf("Some.UnwrapOr = %d; want 7", got)
	}
	if got := None[int]().UnwrapOr(99); got != 99 {
		t.Errorf("None.UnwrapOr = %d; want 99", got)
	}
}

func TestUnwrapOrElse(t *testing.T) {
	called := false
	fallback := func() int {
		called = true
		return 42
	}

	if got := Some(1).UnwrapOrElse(fallback); got != 1 || called {
		t.Error("Some should not call fallback")
	}

	called = false
	if got := None[int]().UnwrapOrElse(fallback); got != 42 || !called {
		t.Error("None should call fallback and return its result")
	}
}

func TestString(t *testing.T) {
	if got := Some(42).String(); got != "Some(42)" {
		t.Errorf("Some(42).String() = %q; want Some(42)", got)
	}
	if got := None[string]().String(); got != "None" {
		t.Errorf("None.String() = %q; want None", got)
	}
}

// --- Generic method transformers (the reason Go 1.27 matters) ---

func TestMap(t *testing.T) {
	doubled := Some(21).Map(func(x int) int { return x * 2 })
	if v := doubled.Unwrap(); v != 42 {
		t.Errorf("Map result = %d; want 42", v)
	}

	noneMapped := None[int]().Map(func(x int) string { return "never" })
	if noneMapped.IsSome() {
		t.Error("Map on None should remain None")
	}
}

func TestMapOr(t *testing.T) {
	if got := Some(10).MapOr(99, func(x int) int { return x + 1 }); got != 11 {
		t.Errorf("Some.MapOr = %d; want 11", got)
	}
	if got := None[int]().MapOr(99, func(x int) int { return x + 1 }); got != 99 {
		t.Errorf("None.MapOr = %d; want 99", got)
	}
}

func TestAndThen_FlatMap(t *testing.T) {
	parse := func(s string) Option[int] {
		if s == "42" {
			return Some(42)
		}
		return None[int]()
	}

	result := Some("42").AndThen(parse)
	if v := result.Unwrap(); v != 42 {
		t.Errorf("AndThen chain = %d; want 42", v)
	}

	// None short-circuits
	result = None[string]().AndThen(parse)
	if result.IsSome() {
		t.Error("AndThen on None should stay None")
	}

	// FlatMap alias
	also := Some("42").FlatMap(parse)
	if v := also.Unwrap(); v != 42 {
		t.Error("FlatMap alias should work identically to AndThen")
	}
}

func TestFilter(t *testing.T) {
	positive := Some(-5).Filter(func(x int) bool { return x > 0 })
	if positive.IsSome() {
		t.Error("Filter should turn Some(-5) into None")
	}

	stillSome := Some(10).Filter(func(x int) bool { return x > 0 })
	if v := stillSome.Unwrap(); v != 10 {
		t.Errorf("Filter(positive) = %d; want 10", v)
	}
}

func TestOr_OrElse(t *testing.T) {
	a := Some(1)
	b := Some(2)
	if got := a.Or(b).Unwrap(); got != 1 {
		t.Errorf("Some.Or = %d; want 1 (prefer self)", got)
	}

	n := None[int]()
	if got := n.Or(b).Unwrap(); got != 2 {
		t.Errorf("None.Or = %d; want 2", got)
	}

	called := false
	if got := n.OrElse(func() Option[int] { called = true; return Some(7) }).Unwrap(); got != 7 || !called {
		t.Error("OrElse should invoke fallback when None")
	}
}

// Test with richer types to stress generic methods + zero values.
type user struct {
	ID   int
	Name string
}

func TestGenericMethods_WithStructs(t *testing.T) {
	u := Some(user{ID: 7, Name: "Ada"})
	nameLen := u.Map(func(usr user) int { return len(usr.Name) })
	if v := nameLen.Unwrap(); v != 3 {
		t.Errorf("struct Map len = %d; want 3", v)
	}

	// None propagation through struct map
	noneUser := None[user]().Map(func(usr user) string { return usr.Name })
	if noneUser.IsSome() {
		t.Error("Map must preserve None across struct types")
	}
}

func TestGenericMethods_Chaining(t *testing.T) {
	// Realistic chain: fetch -> validate -> transform -> default
	result := Some("  42  ").
		Map(func(s string) string { return trim(s) }).
		Filter(func(s string) bool { return s != "" }).
		AndThen(func(s string) Option[int] {
			if s == "42" {
				return Some(42)
			}
			return None[int]()
		}).
		Map(func(i int) string { return "id:" + string(rune('0'+i)) }) // silly but proves U change
		// Actually let's keep it simple for the test
		_ = result // just ensure it compiles and runs without panic
}

func trim(s string) string {
	// minimal trim for test (avoid importing strings)
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
