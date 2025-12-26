package main

import (
	"context"
	"fmt"
	"time"
)

// BASIC CONTEXT

func operation(ctx context.Context) {
	select {
	case <-time.After(2 * time.Second):
		fmt.Println("operation completed")
	case <-ctx.Done():
		fmt.Println("operation cancelled:", ctx.Err())
	}
}

func basicContext() {
	ctx := context.Background()
	operation(ctx)
}

// CONTEXT WITH TIMEOUT

func withTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	
	operation(ctx)
}

// CONTEXT WITH CANCEL

func withCancel() {
	ctx, cancel := context.WithCancel(context.Background())
	
	go func() {
		time.Sleep(500 * time.Millisecond)
		cancel()
	}()
	
	operation(ctx)
}

// CONTEXT WITH VALUE

func processRequest(ctx context.Context) {
	userID := ctx.Value("userID")
	fmt.Println("Processing request for user:", userID)
}

func withValue() {
	ctx := context.WithValue(context.Background(), "userID", 12345)
	processRequest(ctx)
}

func main() {
	basicContext()
	withTimeout()
	withCancel()
	withValue()
}
