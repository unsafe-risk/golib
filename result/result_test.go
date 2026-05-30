package result

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/unsafe-risk/golib/option"
)

func TestResult_OkErrBasics(t *testing.T) {
	ok := Ok[int, error](42)
	if !ok.IsOk() || ok.IsErr() {
		t.Error("Ok should report IsOk")
	}

	er := Err[int, error](errors.New("boom"))
	if !er.IsErr() || er.IsOk() {
		t.Error("Err should report IsErr")
	}
}

func TestTry(t *testing.T) {
	ok := Try(func() (int, error) { return 7, nil })
	if v := ok.Unwrap(); v != 7 {
		t.Errorf("Try success = %d; want 7", v)
	}

	er := Try(func() (string, error) { return "", errors.New("nope") })
	if !er.IsErr() {
		t.Error("Try failure should be Err")
	}
}

func TestFromError(t *testing.T) {
	r := FromError(99, nil)
	if v := r.Unwrap(); v != 99 {
		t.Error("FromError success wrong")
	}

	r = FromError(0, errors.New("bad"))
	if !r.IsErr() {
		t.Error("FromError error case wrong")
	}
}

func TestUnwrap_PanicsOnErr(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Unwrap on Err must panic")
		}
	}()
	Err[int, string]("failed").Unwrap()
}

func TestUnwrapErr_PanicsOnOk(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("UnwrapErr on Ok must panic")
		}
	}()
	Ok[string, error]("fine").UnwrapErr()
}

func TestMap_MapErr(t *testing.T) {
	ok := Ok[int, error](10)
	doubled := ok.Map(func(x int) int { return x * 2 })
	if v := doubled.Unwrap(); v != 20 {
		t.Errorf("Map = %d; want 20", v)
	}

	// Error passes through
	er := Err[int, error](errors.New("x"))
	mappedErr := er.Map(func(x int) string { return "never" })
	if !mappedErr.IsErr() {
		t.Error("Map on Err must stay Err")
	}

	// MapErr
	wrapped := Ok[int, error](5).MapErr(func(e error) string { return "wrapped: " + e.Error() })
	if wrapped.IsErr() {
		t.Error("MapErr on Ok should stay Ok")
	}

	changedErr := Err[int, error](errors.New("boom")).MapErr(func(e error) string { return "wrapped" })
	if !changedErr.IsErr() {
		t.Error("MapErr on Err should produce Err")
	}
}

func TestAndThen(t *testing.T) {
	doubleIfPositive := func(x int) Result[int, error] {
		if x > 0 {
			return Ok[int, error](x * 2)
		}
		return Err[int, error](errors.New("non-positive"))
	}

	r := Ok[int, error](21).AndThen(doubleIfPositive)
	if v := r.Unwrap(); v != 42 {
		t.Errorf("AndThen = %d; want 42", v)
	}

	// Error short circuit
	r = Err[int, error](errors.New("start")).AndThen(doubleIfPositive)
	if !r.IsErr() {
		t.Error("AndThen must short-circuit on initial Err")
	}
}

func TestUnwrapOr_UnwrapOrElse(t *testing.T) {
	if got := Ok[int, error](7).UnwrapOr(99); got != 7 {
		t.Error("Ok.UnwrapOr wrong")
	}
	if got := Err[int, error](errors.New("x")).UnwrapOr(99); got != 99 {
		t.Error("Err.UnwrapOr wrong")
	}
}

func TestString(t *testing.T) {
	if Ok[int, error](42).String() != "Ok(42)" {
		t.Error("Ok.String wrong")
	}
	if Err[int, string]("bad").String() != "Err(bad)" {
		t.Error("Err.String wrong")
	}
}

func TestMatch(t *testing.T) {
	var outcome string

	Ok[int, error](42).Match(
		func(v int) { outcome = "ok:" + strconv.Itoa(v) },
		func(e error) { outcome = "err:" + e.Error() },
	)
	if outcome != "ok:42" {
		t.Errorf("Match Ok = %s; want ok:42", outcome)
	}

	Err[int, error](errors.New("boom")).Match(
		func(v int) { outcome = "ok:" + strconv.Itoa(v) },
		func(e error) { outcome = "err:" + e.Error() },
	)
	if outcome != "err:boom" {
		t.Errorf("Match Err = %s; want err:boom", outcome)
	}
}

func TestFold(t *testing.T) {
	// Common use: turn Result into a single value (e.g. for logging or HTTP response)
	toString := func(r Result[int, error]) string {
		return r.Fold(
			func(v int) string { return "success:" + strconv.Itoa(v) },
			func(e error) string { return "failure:" + e.Error() },
		)
	}

	if s := toString(Ok[int, error](7)); s != "success:7" {
		t.Errorf("Fold Ok = %s", s)
	}
	if s := toString(Err[int, error](errors.New("x"))); s != "failure:x" {
		t.Errorf("Fold Err = %s", s)
	}
}

func TestErrorsIs_As_Support(t *testing.T) {
	sentinel := errors.New("sentinel error")
	wrapped := fmt.Errorf("wrapped: %w", sentinel)

	r := Err[int, error](wrapped)

	// Recommended way: use the free function AsError()
	if !errors.Is(AsError(r), sentinel) {
		t.Error("errors.Is(AsError(r), sentinel) should work")
	}

	// Direct on UnwrapErr also works (always has)
	if !errors.Is(r.UnwrapErr(), sentinel) {
		t.Error("errors.Is on UnwrapErr should work")
	}

	// Error() function (makes Result satisfy error interface when Err)
	if Error(r) != wrapped.Error() {
		t.Error("result.Error(r) should return the underlying error message when Err")
	}

	// As support via AsError()
	custom := &myErr{msg: "custom"}
	r2 := Err[int, error](fmt.Errorf("wrapped custom: %w", custom))

	var target *myErr
	if !errors.As(AsError(r2), &target) {
		t.Error("errors.As via AsError() should succeed for proper error types")
	}
	if target.msg != "custom" {
		t.Error("errors.As did not populate the target correctly")
	}
}

func TestOk_Err_Conversions(t *testing.T) {
	r := Ok[int, error](42)

	o := r.Ok()
	if !o.IsSome() || o.Unwrap() != 42 {
		t.Error("Result.Ok() failed")
	}

	e := r.Err()
	if e.IsSome() {
		t.Error("Result.Err() on Ok should be None")
	}

	rErr := Err[int, error](errors.New("fail"))
	if !rErr.Err().IsSome() {
		t.Error("Result.Err() on Err should be Some")
	}
}

// ============================================================
// Advanced Conversions & Combinators Tests (Result)
// ============================================================

func TestResult_And(t *testing.T) {
	ok1 := Ok[int, error](10)
	ok2 := Ok[string, error]("world")

	res := ok1.And(ok2)
	if !res.IsOk() || res.Unwrap() != "world" {
		t.Error("Ok.And(Ok) should return the other")
	}

	errRes := Err[int, error](errors.New("fail"))
	res = errRes.And(ok2)
	if !res.IsErr() {
		t.Error("Err.And should propagate error")
	}
}

func TestResult_MapOr_MapOrElse(t *testing.T) {
	r := Ok[int, error](5)
	if got := r.MapOr(99, func(x int) int { return x * 2 }); got != 10 {
		t.Errorf("MapOr Ok = %d; want 10", got)
	}

	r = Err[int, error](errors.New("x"))
	if got := r.MapOr(99, func(x int) int { return x * 2 }); got != 99 {
		t.Errorf("MapOr Err = %d; want 99", got)
	}

	// MapOrElse
	got := r.MapOrElse(
		func(e error) int { return 42 },
		func(x int) int { return x * 10 },
	)
	if got != 42 {
		t.Errorf("MapOrElse Err = %d; want 42", got)
	}
}

func TestResult_ExpectErr(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("ExpectErr on Ok should panic")
		}
	}()
	Ok[int, error](99).ExpectErr("should have been error")
}

func TestResult_Flatten(t *testing.T) {
	inner := Ok[int, error](777)
	nested := Ok[Result[int, error], error](inner)

	flat := Flatten(nested)
	if !flat.IsOk() || flat.Unwrap() != 777 {
		t.Error("Flatten(Ok(Ok(x))) failed")
	}

	nestedErr := Err[Result[int, error], error](errors.New("outer"))
	flat = Flatten(nestedErr)
	if !flat.IsErr() {
		t.Error("Flatten(Err) should stay Err")
	}
}

func TestResult_Transpose(t *testing.T) {
	// Result[Some, E] → Some(Ok)
	r := Ok[option.Option[int], error](option.Some(42))
	trans := Transpose(r)
	if !trans.IsSome() {
		t.Fatal("expected Some")
	}
	inner := trans.Unwrap()
	if !inner.IsOk() || inner.Unwrap() != 42 {
		t.Error("Transpose(Some) → Some(Ok) failed")
	}

	// Result[None, E] → None
	r = Ok[option.Option[int], error](option.None[int]())
	trans = Transpose(r)
	if trans.IsSome() {
		t.Error("Transpose(None) should produce None")
	}

	// Err case → Some(Err)
	r = Err[option.Option[int], error](errors.New("bad"))
	trans = Transpose(r)
	if !trans.IsSome() || !trans.Unwrap().IsErr() {
		t.Error("Transpose(Err) should be Some(Err)")
	}
}

// ============================================================
// Extra Stress Tests
// ============================================================

func TestResult_LongChain(t *testing.T) {
	res := Ok[int, error](1).
		Map(func(x int) int { return x + 1 }).
		AndThen(func(x int) Result[int, error] {
			if x > 0 {
				return Ok[int, error](x * 10)
			}
			return Err[int, error](errors.New("negative"))
		}).
		MapOr(0, func(x int) int { return x + 5 })

	if res != 25 {
		t.Errorf("long chain result = %d; want 25", res)
	}
}

func TestResult_WithCustomErrorType(t *testing.T) {
	type myErr struct{ code int }

	r := Err[string, *myErr](&myErr{code: 404})

	if !r.IsErr() || r.UnwrapErr().code != 404 {
		t.Error("custom error type in Result failed")
	}

	// MapErr should work with custom type
	mapped := r.MapErr(func(e *myErr) string { return fmt.Sprintf("ERR-%d", e.code) })
	if !mapped.IsErr() || mapped.UnwrapErr() != "ERR-404" {
		t.Error("MapErr with custom error type failed")
	}
}

// myErr is a proper error type for testing errors.As
type myErr struct {
	msg string
}

func (e *myErr) Error() string { return e.msg }
