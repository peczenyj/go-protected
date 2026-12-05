package semaphore_test

import (
	"context"
	"fmt"
	"time"

	"github.com/peczenyj/go-protected/semaphore"
)

func ExampleNew() {
	protectedVar := semaphore.New(new(int), 1)

	ctx := context.Background()

	_ = protectedVar.Use(ctx, 1, func(i *int) {
		*i++
	})

	protectedVar.TryUse(1, func(i *int) {
		*i++
	})

	_ = protectedVar.Do(ctx, func(i *int) {
		fmt.Println("got i=", *i)
	})

	// Output:
	// got i= 2
}

func ExampleProtectedVar_TryUse() {
	protectedVar := semaphore.New(new(int), 1)

	success := protectedVar.TryUse(10, func(i *int) {
		fmt.Println("got i=", *i) // will never be called
	})

	fmt.Printf("TryUse method returns: %t", success)

	// Output:
	// TryUse method returns: false
}

func ExampleProtectedVar_Use() {
	protectedVar := semaphore.New(new(int), 1)

	// while the semaphore is held, Use blocks until ctx is done.
	protectedVar.TryUse(1, func(*int) {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		err := protectedVar.Use(ctx, 1, func(i *int) {
			fmt.Println("got i=", *i) // will never be called
		})

		fmt.Printf("Use method returns error: %v", err)
	})

	// Output:
	// Use method returns error: context deadline exceeded
}

func ExampleProtectedVar_Use_invalidWeight() {
	protectedVar := semaphore.New(new(int), 1)

	err := protectedVar.Use(context.Background(), 10, func(i *int) {
		fmt.Println("got i=", *i) // will never be called
	})

	fmt.Printf("Use method returns error: %v", err)

	// Output:
	// Use method returns error: semaphore: invalid weight: requested 10, maximum weight 1
}
