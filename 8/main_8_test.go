package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestNewSemaphoreWaitGroup_InvalidConcurrency(t *testing.T) {
	for _, n := range []int{0, -1, -10} {
		swg, err := NewSemaphoreWaitGroup(n)
		if err == nil {
			t.Errorf("NewSemaphoreWaitGroup(%d) error = nil; want error", n)
		}
		if swg != nil {
			t.Errorf("NewSemaphoreWaitGroup(%d) = %v; want nil", n, swg)
		}
	}
}

func TestSemaphoreWaitGroup_MaxConcurrencyLimit(t *testing.T) {
	const maxConc = 2
	const totalTasks = 8

	swg, err := NewSemaphoreWaitGroup(maxConc)
	if err != nil {
		t.Fatalf("NewSemaphoreWaitGroup() unexpected error: %v", err)
	}

	var currentRunning atomic.Int32
	var maxObserved atomic.Int32
	var completed atomic.Int32

	for range totalTasks {
		err := swg.Go(func() {
			cur := currentRunning.Add(1)
			for {
				prev := maxObserved.Load()
				if cur <= prev || maxObserved.CompareAndSwap(prev, cur) {
					break
				}
			}

			time.Sleep(25 * time.Millisecond)
			currentRunning.Add(-1)
			completed.Add(1)
		})
		if err != nil {
			t.Fatalf("Go() unexpected error: %v", err)
		}
	}

	swg.Close()

	doneCh := make(chan struct{})
	go func() {
		defer close(doneCh)
		swg.Wait()
	}()

	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait() timed out")
	}

	if got := maxObserved.Load(); got > maxConc {
		t.Errorf("max concurrent goroutines = %d; want <= %d", got, maxConc)
	}
	if got := completed.Load(); got != totalTasks {
		t.Errorf("completed tasks = %d; want %d", got, totalTasks)
	}
}

func TestSemaphoreWaitGroup_CloseAndNilFunc(t *testing.T) {
	swg, err := NewSemaphoreWaitGroup(1)
	if err != nil {
		t.Fatalf("NewSemaphoreWaitGroup() unexpected error: %v", err)
	}

	if err := swg.Go(nil); err == nil {
		t.Error("Go(nil) error = nil; want error")
	}

	swg.Close()
	swg.Wait()

	if err := swg.Go(func() {}); err == nil {
		t.Error("Go() after Close() error = nil; want error")
	}
}
