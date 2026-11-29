package goprotected_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	goprotected "github.com/peczenyj/go-protected"
)

func ExampleNewAtomic() {
	type Config struct {
		Timeout time.Duration
	}

	cfg := goprotected.NewAtomic(Config{Timeout: time.Second})

	cfg.Update(func(c Config) Config {
		c.Timeout = 2 * time.Second

		return c
	})

	cfg.RUse(func(c Config) {
		fmt.Println("timeout:", c.Timeout)
	})

	// Output:
	// timeout: 2s
}

func ExampleAtomicVar_Swap() {
	counter := goprotected.NewAtomic(1)

	previous := counter.Swap(2)

	fmt.Println("previous:", previous, "current:", counter.Load())

	// Output:
	// previous: 1 current: 2
}

func ExampleNewComparableAtomic() {
	state := goprotected.NewComparableAtomic("idle")

	fmt.Println(state.CompareAndSwap("idle", "running"))
	fmt.Println(state.CompareAndSwap("idle", "running"))
	fmt.Println(state.Load())

	// Output:
	// true
	// false
	// running
}

func TestAtomicVarZeroValue(t *testing.T) {
	t.Parallel()

	var v goprotected.AtomicVar[int]

	if got := v.Load(); got != 0 {
		t.Fatalf("Load on zero value: got %d, want 0", got)
	}

	v.RUse(func(i int) {
		if i != 0 {
			t.Errorf("RUse on zero value: got %d, want 0", i)
		}
	})

	if got := v.Update(func(i int) int { return i + 1 }); got != 1 {
		t.Fatalf("Update on zero value: got %d, want 1", got)
	}

	var s goprotected.AtomicVar[int]

	if got := s.Swap(5); got != 0 {
		t.Fatalf("Swap on zero value: got %d, want 0", got)
	}

	var c goprotected.ComparableAtomicVar[string]

	if c.CompareAndSwap("other", "x") {
		t.Fatal("CompareAndSwap on zero value with non-zero old should fail")
	}

	if !c.CompareAndSwap("", "x") {
		t.Fatal("CompareAndSwap on zero value with zero old should succeed")
	}

	if got := c.Load(); got != "x" {
		t.Fatalf("Load after CompareAndSwap: got %q, want %q", got, "x")
	}
}

func TestAtomicVarConcurrentUpdate(t *testing.T) {
	t.Parallel()

	v := goprotected.NewAtomic(0)

	var (
		wg    sync.WaitGroup
		calls atomic.Int64
	)

	for range goroutines {
		wg.Go(func() {
			for range iterations {
				v.Update(func(i int) int {
					calls.Add(1)

					return i + 1
				})
			}
		})

		wg.Go(func() {
			for range iterations {
				v.RUse(func(i int) { _ = i })
				_ = v.Load()
			}
		})
	}

	wg.Wait()

	if got, want := v.Load(), goroutines*iterations; got != want {
		t.Fatalf("lost updates: got %d, want %d", got, want)
	}

	if got, want := calls.Load(), int64(goroutines*iterations); got != want {
		t.Fatalf("update callback called %d times, want exactly %d", got, want)
	}
}

func TestAtomicVarReadsDoNotBlockDuringUpdate(t *testing.T) {
	t.Parallel()

	v := goprotected.NewAtomic(1)

	v.Update(func(old int) int {
		// a writer holds the mutex: readers must not wait for it.
		done := make(chan int)

		go func() {
			v.RUse(func(i int) { done <- i + v.Load() })
		}()

		select {
		case got := <-done:
			if got != 2 {
				t.Errorf("readers should see the previous value during Update: got %d, want 2", got)
			}
		case <-time.After(timeout):
			t.Error("readers blocked while a writer was running Update")
		}

		return old + 1
	})

	if got := v.Load(); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
}

func TestAtomicVarUnlocksAfterPanic(t *testing.T) {
	t.Parallel()

	v := goprotected.NewAtomic(1)

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected the callback panic to propagate")
			}
		}()

		v.Update(func(int) int { panic("boom") })
	}()

	if got := v.Load(); got != 1 {
		t.Fatalf("value changed by a panicking Update: got %d, want 1", got)
	}

	done := make(chan struct{})

	go func() {
		v.Store(2)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(timeout):
		t.Fatal("writers' mutex still held after a panic in the callback")
	}
}

const versionKey = "version"

func TestAtomicVarConcurrentStoreAndSwap(t *testing.T) {
	t.Parallel()

	v := goprotected.NewAtomic(map[string]int{versionKey: 0})

	var wg sync.WaitGroup

	for i := range goroutines {
		wg.Go(func() {
			for j := range iterations {
				// copy-on-write: always store a new map.
				if j%2 == 0 {
					v.Store(map[string]int{versionKey: i})
				} else {
					_ = v.Swap(map[string]int{versionKey: i})
				}
			}
		})

		wg.Go(func() {
			for range iterations {
				v.RUse(func(m map[string]int) { _ = m[versionKey] })
			}
		})
	}

	wg.Wait()

	if got := v.Load()[versionKey]; got < 0 || got >= goroutines {
		t.Fatalf("unexpected version %d", got)
	}
}

func TestComparableAtomicVarConcurrentCompareAndSwap(t *testing.T) {
	t.Parallel()

	v := goprotected.NewComparableAtomic(0)

	var (
		wg        sync.WaitGroup
		successes atomic.Int64
	)

	// lock-free counter built on CompareAndSwap: if two goroutines could
	// both swap from the same value, increments would be lost.
	for range goroutines {
		wg.Go(func() {
			for range iterations {
				for {
					current := v.Load()
					if v.CompareAndSwap(current, current+1) {
						successes.Add(1)

						break
					}
				}
			}
		})
	}

	wg.Wait()

	if got, want := v.Load(), goroutines*iterations; got != want {
		t.Fatalf("lost updates: got %d, want %d", got, want)
	}

	if got, want := successes.Load(), int64(goroutines*iterations); got != want {
		t.Fatalf("CompareAndSwap succeeded %d times, want %d", got, want)
	}
}

func TestComparableAtomicVarInheritsAtomicVar(t *testing.T) {
	t.Parallel()

	v := goprotected.NewComparableAtomic(1)

	v.Store(2)

	if got := v.Swap(3); got != 2 {
		t.Fatalf("Swap: got %d, want 2", got)
	}

	if got := v.Update(func(i int) int { return i * 10 }); got != 30 {
		t.Fatalf("Update: got %d, want 30", got)
	}

	if v.CompareAndSwap(3, 4) {
		t.Fatal("CompareAndSwap with stale old value should fail")
	}

	if !v.CompareAndSwap(30, 40) {
		t.Fatal("CompareAndSwap with current value should succeed")
	}

	if got := v.Load(); got != 40 {
		t.Fatalf("got %d, want 40", got)
	}
}
