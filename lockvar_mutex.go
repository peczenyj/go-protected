package goprotected

import (
	"sync"
)

// MutexVar mutex-protected var.
//
// The zero value is ready to use and holds the zero value of T.
//
// The callbacks receive a copy of the protected value, so T should be a
// reference type (a pointer, map, slice, channel, ...) if the callbacks need
// to modify it. Callbacks must not retain the value after they return, and
// must not call methods of the same MutexVar (it would deadlock).
type MutexVar[T any] struct {
	variable T
	mutex    sync.Mutex
}

// New constructor.
// Wraps the variable with a mutex-protected wrapper.
func New[T any](variable T) *MutexVar[T] {
	return &MutexVar[T]{
		variable: variable,
	}
}

// Use method. Allow access the mutex-protected var in a thread-safe callback.
// The mutex is released even if the callback panics.
func (v *MutexVar[T]) Use(fn func(variable T)) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	fn(v.variable)
}
