# golib

**Rust-inspired `Option[T]` and `Result[T, E]` for modern Go (1.27+)**

This library exists because Go 1.27 finally added **generic methods** — methods that can declare their own type parameters. This unlocks the ergonomic fluent style that Rust developers have enjoyed for years:

```go
name := fetchUser(id).
    Filter(func(u User) bool { return u.Active }).
    Map(func(u User) string { return u.Name }).
    UnwrapOr("anonymous")
```

Before Go 1.27 this pattern either required ugly free functions or was simply impossible with nice method chaining.

## Packages

- `github.com/unsafe-risk/golib/option` — `Option[T]`
- `github.com/unsafe-risk/golib/result` — `Result[T, E]`

Both are zero-dependency, focus on clarity and performance, and take full advantage of generic methods (`Map[U any]`, `AndThen[U any]`, `MapErr`, etc.).

## Quick Example

```go
import (
    "github.com/unsafe-risk/golib/option"
    "github.com/unsafe-risk/golib/result"
)

func main() {
    // Option
    opt := option.Some(42)
    doubled := opt.Map(func(x int) int { return x * 2 })
    fmt.Println(doubled.UnwrapOr(0)) // 84

    // Result (with classic Go error lifting)
    res := result.Try(func() (int, error) {
        return strconv.Atoi("42")
    }).Map(func(i int) int { return i * 2 })

    val := res.UnwrapOr(-1)
    fmt.Println(val) // 84
}
```

## Design Principles

- **Generic methods first**: The API is deliberately written for Go 1.27+ so the signatures stay beautiful.
- **Zero value is safe**: `Option[T]{}` and proper constructors are the only ways to create values.
- **Explicit panics**: `Unwrap` / `Expect` panic with clear messages (like Rust). Use `UnwrapOr*` / `Match` for production paths.
- **Great Go interop**: `Try`, `FromError`, `FromTuple`, JSON later, `errors.Is`/`As` friendly.
- **Thoughtful unsafe (future)**: The org name is `unsafe-risk` for a reason. Size-optimized representations will appear behind opt-in flags with heavy testing.

## Status

Early but usable. Core `Option` and `Result` + the important generic method transformers (`Map`, `AndThen`/`FlatMap`, `Filter`, `MapErr`, etc.) are implemented and well tested.

See the godoc examples in each package for more usage patterns.

## Why not just use `samber/mo`?

`samber/mo` is excellent and more feature-rich. This library is intentionally smaller in scope, strictly 1.27+, and optimized around the new language capabilities + potential unsafe tricks. Choose the one that fits your taste.

## Contributing / Roadmap

See the implementation plan in the session notes (or open an issue). High-value next items:

- `Match` / `Fold`
- Full JSON (un)marshaling
- More Option ↔ Result conversions
- Benchmarks + comparison with raw Go and other libraries
- (Optional) unsafe size optimizations for `Option[*T]`

---

Built with ❤️ for people who miss `?`, `map`, and `unwrap_or` in Go.
