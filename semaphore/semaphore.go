package semaphore

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/semaphore"
)

// ErrInvalidWeight is returned by [ProtectedVar.Use] and [ProtectedVar.Do]
// when the requested weight is less than 1 or greater than the maximum weight
// of the [ProtectedVar].
var ErrInvalidWeight = errors.New("semaphore: invalid weight")

// ProtectedVar is a go protected var but uses a weighted semaphore.
// It is built around [golang.org/x/sync/semaphore].
//
// Callbacks only have exclusive access to the variable when they acquire the
// maximum weight (for instance, with a maximum weight of 1). Otherwise several
// callbacks may run concurrently and must synchronize access themselves.
//
// The callbacks receive a copy of the protected value, so T should be a
// reference type (a pointer, map, slice, channel, ...) if the callbacks need
// to modify it. Callbacks must not retain the value after they return.
//
// A ProtectedVar must be created with [New]: the zero value has a maximum
// weight of 0, so every call fails with [ErrInvalidWeight].
type ProtectedVar[T any] struct {
	variable T
	weighted *semaphore.Weighted
	weight   int64
}

// New creates a new weighted semaphore protected variable with the given
// maximum combined weight for concurrent access.
// A weight less than 1 creates a variable that can never be acquired.
func New[T any](variable T, weight int64) *ProtectedVar[T] {
	weight = max(weight, 0)

	return &ProtectedVar[T]{
		variable: variable,
		weighted: semaphore.NewWeighted(weight),
		weight:   weight,
	}
}

// Use method. Allow access the weighted semaphore protected var in a thread-safe callback.
// The method acquires the semaphore with a weight of n, blocking until resources
// are available or ctx is done. On success, executes the callback and returns nil.
// On failure, returns ctx.Err() and leaves the semaphore unchanged.
// If n is less than 1 or greater than the maximum weight, it returns
// [ErrInvalidWeight] immediately, without executing the callback.
// The semaphore is released even if the callback panics.
func (v *ProtectedVar[T]) Use(ctx context.Context, n int64, callback func(T)) error { //nolint:varnamelen //not needed.
	if !v.isValidWeight(n) {
		return fmt.Errorf("%w: requested %d, maximum weight %d", ErrInvalidWeight, n, v.weight)
	}

	err := v.weighted.Acquire(ctx, n)
	if err != nil {
		return err //nolint:wrapcheck //not needed.
	}

	defer v.weighted.Release(n)

	callback(v.variable)

	return nil
}

// Do is the equivalent of call Use method but with n equal to 1.
func (v *ProtectedVar[T]) Do(ctx context.Context, callback func(T)) error {
	return v.Use(ctx, 1, callback)
}

// TryUse acquires the semaphore with a weight of n without blocking.
// On success, executes the callback and returns true.
// On failure, returns false and leaves the semaphore unchanged.
// If n is less than 1 or greater than the maximum weight, it returns false.
// The semaphore is released even if the callback panics.
func (v *ProtectedVar[T]) TryUse(n int64, callback func(T)) bool {
	if !v.isValidWeight(n) || !v.weighted.TryAcquire(n) {
		return false
	}

	defer v.weighted.Release(n)

	callback(v.variable)

	return true
}

func (v *ProtectedVar[T]) isValidWeight(n int64) bool {
	return n >= 1 && n <= v.weight
}
