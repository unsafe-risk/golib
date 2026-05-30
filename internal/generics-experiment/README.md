# Go Generic Methods Experiment (2026)

This directory contains experiments with **generic methods** using `gotip` (Go development version).

## Status (as of gotip 1.27-dev, May 2026)

**Generic methods are now supported!**

This feature was notably absent from Go 1.18 generics and had been one of the most requested additions for years.

## What Works

### 1. Generic methods on generic types

```go
type Vector[T any] []T

func (v *Vector[T]) Map[U any](f func(T) U) *Vector[U] { ... }
```

### 2. Generic methods on ordinary (non-generic) types

```go
type Box struct { Value any }

func (b *Box) Unwrap[T any]() (T, bool) { ... }

type Container struct { items []any }

func (c *Container) GetAs[T any](index int) (T, bool) { ... }
```

This pattern is especially powerful for heterogeneous containers.

### 3. Method expressions with type parameters

```go
mapFn := (*Vector[int]).Map[string]
result := mapFn(&v, converter)
```

### 4. Calling generic methods from other generic functions

```go
func TransformAll[T, U any](items []T, f func(T) U) []U {
    vec := Vector[T](items)
    return *vec.Map(f)   // works!
}
```

## What Still Doesn't Work

### Generic methods in interfaces (still forbidden)

```go
type Bad interface {
    Transform[U any](func(any) U) any  // compile error:
                                       // "interface method must have no type parameters"
}
```

This remains the fundamental limitation, for the same reasons discussed in the original generics design.

## Running These Experiments

```powershell
gotip run ./cmd/generic-methods-test
```

## Historical Context

- Go 1.18 (2022): Generics introduced, but **no generic methods**.
- The main blocker was interface satisfaction and method sets.
- This gotip build (2026) has finally implemented the feature for concrete method calls.

## Useful Patterns Enabled

The `GetAs[T]()` / `Unwrap[T]()` style on non-generic containers is one of the most immediately useful applications.
