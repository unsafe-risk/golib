package result

import (
	"errors"
	"testing"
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
