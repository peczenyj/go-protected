package goprotected_test

import (
	"sync"
	"testing"
	"time"

	goprotected "github.com/peczenyj/go-protected"
)

const (
	goroutines = 50
	iterations = 100
	timeout    = time.Second
)

func TestMutexVarConcurrentUse(t *testing.T) {
	t.Parallel()

	protectedVar := goprotected.New(new(int))

	var wg sync.WaitGroup

	for range goroutines {
		wg.Go(func() {
			for range iterations {
				protectedVar.Use(func(i *int) { *i++ })
			}
		})
	}

	wg.Wait()

	protectedVar.Use(func(i *int) {
		if got, want := *i, goroutines*iterations; got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}

func TestRWMutexVarConcurrentUseAndRUse(t *testing.T) {
	t.Parallel()

	protectedVar := goprotected.NewRW(map[string]int{})

	var wg sync.WaitGroup

	for range goroutines {
		wg.Go(func() {
			for range iterations {
				protectedVar.Use(func(m map[string]int) { m["counter"]++ })
			}
		})

		wg.Go(func() {
			for range iterations {
				protectedVar.RUse(func(m map[string]int) { _ = m["counter"] })
			}
		})
	}

	wg.Wait()

	protectedVar.RUse(func(m map[string]int) {
		if got, want := m["counter"], goroutines*iterations; got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}

func TestUnlocksAfterPanic(t *testing.T) {
	t.Parallel()

	type useFunc = func(fn func(*int))

	// each test case creates its own variable, so a leaked lock can't block other test cases.
	testCases := []struct {
		setup func() (panicking, use useFunc)
		name  string
	}{
		{
			setup: func() (useFunc, useFunc) {
				v := goprotected.New(new(int))

				return v.Use, v.Use
			},
			name: "MutexVar.Use",
		},
		{
			setup: func() (useFunc, useFunc) {
				v := goprotected.NewRW(new(int))

				return v.Use, v.Use
			},
			name: "RWMutexVar.Use",
		},
		{
			setup: func() (useFunc, useFunc) {
				v := goprotected.NewRW(new(int))

				return v.RUse, v.Use
			},
			name: "RWMutexVar.RUse",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			panicking, use := tc.setup()

			callbackPanics(t, panicking)

			done := make(chan struct{})

			go use(func(*int) { close(done) })

			select {
			case <-done:
			case <-time.After(timeout):
				t.Fatal("lock still held after a panic in the callback")
			}
		})
	}
}

func callbackPanics(t *testing.T, use func(fn func(*int))) {
	t.Helper()

	defer func() {
		if recover() == nil {
			t.Fatal("expected the callback panic to propagate")
		}
	}()

	use(func(*int) { panic("boom") })
}
