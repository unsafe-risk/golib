package either

import (
	"testing"

	"github.com/unsafe-risk/golib/option"
)

func TestEitherBasic(t *testing.T) {
	left := Left[int, string](42)
	right := Right[int, string]("hello")

	if !left.IsLeft() || left.IsRight() {
		t.Error("Left should report IsLeft")
	}
	if !right.IsRight() || right.IsLeft() {
		t.Error("Right should report IsRight")
	}
}

func TestEitherMap(t *testing.T) {
	left := Left[int, string](10)
	mapped := left.MapLeft(func(x int) string { return "val" })

	if !mapped.IsLeft() || mapped.LeftValue() != "val" {
		t.Error("MapLeft failed")
	}
}

func TestEitherBiMap(t *testing.T) {
	e := Left[int, string](5)
	result := e.BiMap(
		func(x int) string { return "left:" + string(rune('0'+x)) },
		func(s string) int { return len(s) },
	)

	if !result.IsLeft() || result.LeftValue() != "left:5" {
		t.Error("BiMap on Left failed")
	}
}

func TestEitherMatchFold(t *testing.T) {
	e := Right[int, string]("world")

	var side string
	e.Match(
		func(x int) { side = "left" },
		func(s string) { side = "right:" + s },
	)
	if side != "right:world" {
		t.Error("Match failed")
	}

	folded := e.Fold(
		func(x int) string { return "L" },
		func(s string) string { return "R:" + s },
	)
	if folded != "R:world" {
		t.Error("Fold failed")
	}
}

func TestEitherUnwrap(t *testing.T) {
	left := Left[string, int]("ok")

	if left.UnwrapLeft() != "ok" {
		t.Error("UnwrapLeft failed")
	}

	defer func() {
		if r := recover(); r == nil {
			t.Error("UnwrapRight on Left should panic")
		}
	}()
	left.UnwrapRight()
}

func TestEitherToOption(t *testing.T) {
	e := Left[int, string](99)
	if o := e.ToOptionLeft(); o != option.Some(99) {
		t.Error("ToOptionLeft failed")
	}
	if o := e.ToOptionRight(); o != option.None[string]() {
		t.Error("ToOptionRight should be None")
	}
}