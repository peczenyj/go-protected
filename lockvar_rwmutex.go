package goprotected

import (
	"sync"
)

// RWMutexVar read-write mutex-protected var.
//
// The zero value is ready to use and holds the zero value of T.
//
// The callbacks receive a copy of the protected value, so T should be a
// reference type (a pointer, map, slice, channel, ...) if the callbacks need
// to modify it. Callbacks must not retain the value after they return, and
// must not call methods of the same RWMutexVar (it would deadlock).
type RWMutexVar[T any] struct {
	variable T
	mutex    sync.RWMutex
}

// NewRW constructor.
// Wraps the variable with a read-write mutex-protected wrapper.
func NewRW[T any](variable T) *RWMutexVar[T] {
	return &RWMutexVar[T]{
		variable: variable,
	}
}

// Use method. Allow access the read-write mutex-protected var in a thread-safe callback for writing.
// The write lock is released even if the callback panics.
func (v *RWMutexVar[T]) Use(fn func(variable T)) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	fn(v.variable)
}

// RUse method. Allow access the read-write mutex-protected var in a thread-safe callback for reading.
// Several RUse callbacks may run concurrently, so they must not modify the value.
// The read lock is released even if the callback panics.
func (v *RWMutexVar[T]) RUse(fn func(variable T)) {
	v.mutex.RLock()
	defer v.mutex.RUnlock()

	fn(v.variable)
}
