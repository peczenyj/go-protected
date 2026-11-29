package semaphore_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/peczenyj/go-protected/semaphore"
)

const (
	goroutines = 50
	iterations = 100
	timeout    = time.Second
)

func TestProtectedVarConcurrentDo(t *testing.T) {
	t.Parallel()

	protectedVar := semaphore.New(new(int), 1)
	ctx := context.Background()

	var wg sync.WaitGroup

	for range goroutines {
		wg.Go(func() {
			for range iterations {
				if err := protectedVar.Do(ctx, func(i *int) { *i++ }); err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}

	wg.Wait()

	_ = protectedVar.Do(ctx, func(i *int) {
		if got, want := *i, goroutines*iterations; got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}

func TestProtectedVarInvalidWeight(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		protectedVar *semaphore.ProtectedVar[*int]
		weight       int64
		n            int64
		valid        bool
	}{
		{weight: -1, n: -1},
		{weight: -1, n: 0},
		{weight: -1, n: 1},
		{weight: 0, n: 0},
		{weight: 0, n: 1},
		{weight: 1, n: -1},
		{weight: 1, n: 0},
		{weight: 1, n: 1, valid: true},
		{weight: 1, n: 2},
		{weight: 2, n: 2, valid: true},
		{weight: 2, n: 3},
		{protectedVar: &semaphore.ProtectedVar[*int]{}, n: 1}, // zero value.
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("weight=%d/n=%d", tc.weight, tc.n), func(t *testing.T) {
			t.Parallel()

			protectedVar := tc.protectedVar
			if protectedVar == nil {
				protectedVar = semaphore.New(new(int), tc.weight)
			}

			var calls int

			callback := func(*int) { calls++ }

			errCh := make(chan error, 1)

			go func() { errCh <- protectedVar.Use(context.Background(), tc.n, callback) }()

			select {
			case err := <-errCh:
				if tc.valid != (err == nil) {
					t.Fatalf("Use returned error %v, valid weight: %t", err, tc.valid)
				}

				if !tc.valid && !errors.Is(err, semaphore.ErrInvalidWeight) {
					t.Fatalf("Use returned error %v, want ErrInvalidWeight", err)
				}
			case <-time.After(timeout):
				t.Fatal("Use blocked forever")
			}

			if got := protectedVar.TryUse(tc.n, callback); got != tc.valid {
				t.Fatalf("TryUse returned %t, want %t", got, tc.valid)
			}

			if want := map[bool]int{true: 2, false: 0}[tc.valid]; calls != want {
				t.Fatalf("callback called %d times, want %d", calls, want)
			}
		})
	}
}

func TestProtectedVarReleasesAfterPanic(t *testing.T) {
	t.Parallel()

	protectedVar := semaphore.New(new(int), 1)

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected the callback panic to propagate")
			}
		}()

		_ = protectedVar.Do(context.Background(), func(*int) { panic("boom") })
	}()

	if !protectedVar.TryUse(1, func(*int) {}) {
		t.Fatal("semaphore still held after a panic in the callback")
	}
}
