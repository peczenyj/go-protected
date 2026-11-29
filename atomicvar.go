package goprotected

import (
	"sync/atomic"
)

// AtomicVar is a lock-free, copy-on-write protected var built around
// [sync/atomic.Pointer]. Readers never block, which makes it a good fit for
// read-mostly data such as configuration, feature flags or lookup tables.
//
// The zero value is ready to use and holds the zero value of T.
//
// Every write stores a pointer to a new copy of the value. Value types
// (structs, strings, numbers) work naturally. Reference types (maps, slices,
// pointers) must be copied before being modified: readers may still hold the
// previous value, so modifying it in place is a data race.
//
// If updates are expensive or frequent, prefer [MutexVar].
type AtomicVar[T any] struct {
	ptr atomic.Pointer[T]
}

// NewAtomic constructor.
// Wraps the variable with a lock-free, copy-on-write wrapper.
func NewAtomic[T any](variable T) *AtomicVar[T] {
	v := &AtomicVar[T]{}
	v.ptr.Store(&variable)

	return v
}

// Load returns the current value.
func (v *AtomicVar[T]) Load() T {
	return deref(v.ptr.Load())
}

// RUse method. Allow access the current value in a lock-free callback for reading.
// The callback must not modify the value.
func (v *AtomicVar[T]) RUse(fn func(variable T)) {
	fn(v.Load())
}

// Store replaces the value.
func (v *AtomicVar[T]) Store(variable T) {
	v.ptr.Store(&variable)
}

// Swap replaces the value and returns the previous one.
func (v *AtomicVar[T]) Swap(variable T) T {
	return deref(v.ptr.Swap(&variable))
}

// Update builds a new value from the current one and installs it, retrying if
// another writer changed the value in the meantime. It returns the value that
// was installed.
//
// The callback may be called more than once, so it must be cheap and must not
// have side effects. It must not modify the old value in place: return a
// modified copy instead.
func (v *AtomicVar[T]) Update(fn func(old T) T) T {
	for {
		oldPtr := v.ptr.Load()
		newValue := fn(deref(oldPtr))

		if v.ptr.CompareAndSwap(oldPtr, &newValue) {
			return newValue
		}
	}
}

// ComparableAtomicVar is an [AtomicVar] for comparable types, which adds
// [ComparableAtomicVar.CompareAndSwap].
//
// The zero value is ready to use and holds the zero value of T.
type ComparableAtomicVar[T comparable] struct {
	AtomicVar[T]
}

// NewComparableAtomic constructor.
// Wraps the comparable variable with a lock-free, copy-on-write wrapper.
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
	for {
		currentPtr := v.ptr.Load()
		if deref(currentPtr) != oldValue {
			return false
		}

		// the pointer only changes if another writer stored a new value
		// since the comparison: in that case, compare again.
		if v.ptr.CompareAndSwap(currentPtr, &newValue) {
			return true
		}
	}
}

// deref returns the value pointed by ptr, or the zero value of T if ptr is nil.
func deref[T any](ptr *T) T {
	if ptr == nil {
		var zero T

		return zero
	}

	return *ptr
}
