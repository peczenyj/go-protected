# go-protected

[![tag](https://img.shields.io/github/tag/peczenyj/go-protected.svg)](https://github.com/peczenyj/go-protected/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/peczenyj/go-protected?label=Go)](./go.mod)
[![GoDoc](https://pkg.go.dev/badge/github.com/peczenyj/go-protected)](http://pkg.go.dev/github.com/peczenyj/go-protected)
[![Go](https://github.com/peczenyj/go-protected/actions/workflows/go.yml/badge.svg?branch=devel)](https://github.com/peczenyj/go-protected/actions/workflows/go.yml?query=branch%3Adevel)
[![Lint](https://github.com/peczenyj/go-protected/actions/workflows/lint.yml/badge.svg?branch=devel)](https://github.com/peczenyj/go-protected/actions/workflows/lint.yml?query=branch%3Adevel)
[![codecov](https://codecov.io/gh/peczenyj/go-protected/branch/devel/graph/badge.svg?token=9y6f3vGgpr)](https://codecov.io/gh/peczenyj/go-protected/tree/devel)
[![Report card](https://goreportcard.com/badge/github.com/peczenyj/go-protected)](https://goreportcard.com/report/github.com/peczenyj/go-protected)
[![CodeQL](https://github.com/peczenyj/go-protected/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/peczenyj/go-protected/actions/workflows/github-code-scanning/codeql)
[![Dependency Review](https://github.com/peczenyj/go-protected/actions/workflows/dependency-review.yml/badge.svg)](https://github.com/peczenyj/go-protected/actions/workflows/dependency-review.yml)
[![License](https://img.shields.io/github/license/peczenyj/go-protected)](./LICENSE)
[![Latest release](https://img.shields.io/github/release/peczenyj/go-protected.svg)](https://github.com/peczenyj/go-protected/releases/latest)
[![GitHub Release Date](https://img.shields.io/github/release-date/peczenyj/go-protected.svg)](https://github.com/peczenyj/go-protected/releases/latest)
[![Last commit](https://img.shields.io/github/last-commit/peczenyj/go-protected.svg)](https://github.com/peczenyj/go-protected/commit/HEAD)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/peczenyj/go-protected/blob/devel/CONTRIBUTING.md#pull-request-process)

Yet another mutex-protected variable in Go.

Instead of keeping a variable and a lock side by side (and hoping everyone remembers to take the lock), wrap the variable and only access it through a callback that runs while the lock is held.

## Installation

```sh
go get github.com/peczenyj/go-protected
```

Requires Go 1.26 or newer.

## Usage

### Mutex-protected variable

`goprotected.New` wraps a value with a [`sync.Mutex`](https://pkg.go.dev/sync#Mutex).

```go
import goprotected "github.com/peczenyj/go-protected"

protectedVar := goprotected.New(new(int))

protectedVar.Use(func(i *int) {
    *i++
})

protectedVar.Use(func(i *int) {
    fmt.Println("got i=", *i)
})

// Output:
// got i= 1
```

### Read-write mutex-protected variable

`goprotected.NewRW` wraps a value with a [`sync.RWMutex`](https://pkg.go.dev/sync#RWMutex): `Use` takes the write lock, `RUse` takes the read lock, so concurrent readers do not block each other.

```go
rwProtectedVar := goprotected.NewRW(new(int))

rwProtectedVar.Use(func(i *int) {
    *i += 5
})

rwProtectedVar.RUse(func(i *int) {
    fmt.Println("[read-only] got i=", *i)
})

// Output:
// [read-only] got i= 5
```

### Lock-free copy-on-write variable

`goprotected.NewAtomic` wraps a value with a [`sync/atomic.Pointer`](https://pkg.go.dev/sync/atomic#Pointer): reads are lock-free and never block, writers are serialized by a mutex used only by writers, and every write stores a new copy of the value. It is a good fit for read-mostly data such as configuration, feature flags or lookup tables.

```go
type Config struct {
    Timeout time.Duration
}

cfg := goprotected.NewAtomic(Config{Timeout: time.Second})

// Update calls the callback exactly once; readers keep seeing the previous value until it returns.
cfg.Update(func(c Config) Config {
    c.Timeout = 2 * time.Second

    return c
})

cfg.RUse(func(c Config) {
    fmt.Println("timeout:", c.Timeout)
})

// Output:
// timeout: 2s
```

`AtomicVar` also offers `Load`, `Store` and `Swap`. For comparable types, `goprotected.NewComparableAtomic` returns a `ComparableAtomicVar`, which adds a `CompareAndSwap` that compares values (not pointers):

```go
state := goprotected.NewComparableAtomic("idle")

if state.CompareAndSwap("idle", "running") {
    // only one goroutine gets here
}
```

Reference types (maps, slices, pointers) must be copied before being modified: readers may still hold the previous value. Callbacks passed to `Update` must not call `Store`, `Swap`, `Update` or `CompareAndSwap` on the same variable (it would deadlock). If writes are frequent, prefer `goprotected.New`.

### Weighted semaphore-protected variable

`semaphore.New` wraps a value with a weighted semaphore from [`golang.org/x/sync/semaphore`](https://pkg.go.dev/golang.org/x/sync/semaphore), so up to `weight` units of concurrent access are allowed and acquisition can be cancelled through a `context.Context`.

Only callbacks that acquire the whole weight (for instance with `weight` 1) get exclusive access to the variable. Requesting a weight less than 1 or greater than `weight` fails immediately: `Use`/`Do` return `semaphore.ErrInvalidWeight` and `TryUse` returns `false`.

```go
import "github.com/peczenyj/go-protected/semaphore"

protectedVar := semaphore.New(new(int), 1) // max combined weight: 1

ctx := context.Background()

// Use blocks until a weight of n is available or ctx is done.
_ = protectedVar.Use(ctx, 1, func(i *int) {
    *i++
})

// TryUse does not block: it returns false if the weight is not available.
_ = protectedVar.TryUse(1, func(i *int) {
    *i++
})

// Do is Use with a weight of 1.
_ = protectedVar.Do(ctx, func(i *int) {
    fmt.Println("got i=", *i)
})

// Output:
// got i= 2
```

The callbacks receive a copy of the protected value, so use a reference type (pointer, map, slice, ...) when they need to modify it, and do not keep it after the callback returns.

See the [package documentation](https://pkg.go.dev/github.com/peczenyj/go-protected) for more examples.

## Contributing

Development happens on the `devel` branch, and `main` only receives releases. Please open Pull Requests against `devel`; see [CONTRIBUTING.md](./CONTRIBUTING.md) for details.

## License

[MIT](./LICENSE)
