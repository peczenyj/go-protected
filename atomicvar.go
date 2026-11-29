package goprotected

import (
	"sync"
	"sync/atomic"
)

// AtomicVar is a copy-on-write protected var built around
// [sync/atomic.Pointer]. Reads are lock-free and never block, which makes it a
// good fit for read-mostly data such as configuration, feature flags or lookup
// tables. Writes are serialized by a mutex used only by writers.
//
// The zero value is ready to use and holds the zero value of T.
//
// Every write stores a pointer to a new copy of the value. Value types
// (structs, strings, numbers) work naturally. Reference types (maps, slices,
// pointers) must be copied before being modified: readers may still hold the
// previous value, so modifying it in place is a data race.
//
// If writes are frequent, prefer [MutexVar].
type AtomicVar[T any] struct {
	ptr atomic.Pointer[T]
	mu  sync.Mutex // used only by writers.
}

// NewAtomic constructor.
// Wraps the variable with a copy-on-write wrapper with lock-free reads.
func NewAtomic[T any](variable T) *AtomicVar[T] {
	v := &AtomicVar[T]{}
	v.ptr.Store(&variable)

	return v
}

// Load returns the current value. It never blocks.
func (v *AtomicVar[T]) Load() T {
	return deref(v.ptr.Load())
}

// RUse method. Allow access the current value in a lock-free callback for reading.
// It never blocks. The callback must not modify the value.
func (v *AtomicVar[T]) RUse(fn func(variable T)) {
	fn(v.Load())
}

// Store replaces the value.
func (v *AtomicVar[T]) Store(variable T) {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.ptr.Store(&variable)
}

// Swap replaces the value and returns the previous one.
func (v *AtomicVar[T]) Swap(variable T) T {
	v.mu.Lock()
	defer v.mu.Unlock()

	return deref(v.ptr.Swap(&variable))
}

// Update builds a new value from the current one and installs it. It returns
// the value that was installed.
//
// Writers are serialized, so the callback is called exactly once, and readers
// keep seeing the previous value until it returns. The callback must not
// modify the old value in place (return a modified copy instead), and must
// not call Store, Swap, Update or CompareAndSwap on the same variable (it
// would deadlock). The writers' mutex is released even if the callback panics.
func (v *AtomicVar[T]) Update(fn func(old T) T) T {
	v.mu.Lock()
	defer v.mu.Unlock()

	newValue := fn(v.Load())
	v.ptr.Store(&newValue)

	return newValue
}

// ComparableAtomicVar is an [AtomicVar] for comparable types, which adds
// [ComparableAtomicVar.CompareAndSwap].
//
// The zero value is ready to use and holds the zero value of T.
type ComparableAtomicVar[T comparable] struct {
	AtomicVar[T]
}

// NewComparableAtomic constructor.
// Wraps the comparable variable with a copy-on-write wrapper with lock-free reads.
func NewComparableAtomic[T comparable](variable T) *ComparableAtomicVar[T] {
	v := &ComparableAtomicVar[T]{}
	v.ptr.Store(&variable)

	return v
}

// CompareAndSwap stores newValue if the current value is equal to oldValue,
// and reports whether the swap happened. Values are compared with ==, not by
// pointer.
//
// If T is an interface type, == panics when the dynamic type of the values is
// not comparable. A NaN oldValue never matches.
func (v *ComparableAtomicVar[T]) CompareAndSwap(oldValue, newValue T) bool {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.Load() != oldValue {
		return false
	}

	v.ptr.Store(&newValue)

	return true
}

// deref returns the value pointed by ptr, or the zero value of T if ptr is nil.
func deref[T any](ptr *T) T {
	if ptr == nil {
		var zero T

		return zero
	}

	return *ptr
}
