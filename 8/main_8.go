package main

import (
	"fmt"
	"sync"
	"time"
)

type SemaphoreWaitGroup struct {
	sem  chan struct{}
	done chan struct{}

	mu        sync.Mutex
	active    int
	closed    bool
	closeOnce sync.Once
}

func NewSemaphoreWaitGroup(maxConcurrency int) (*SemaphoreWaitGroup, error) {
	if maxConcurrency <= 0 {
		return nil, fmt.Errorf("maxConcurrency must be positive, got %d", maxConcurrency)
	}
	return &SemaphoreWaitGroup{
		sem:  make(chan struct{}, maxConcurrency),
		done: make(chan struct{}),
	}, nil
}

func (swg *SemaphoreWaitGroup) Go(fn func()) error {
	if fn == nil {
		return fmt.Errorf("fn must not be nil")
	}

	swg.mu.Lock()
	if swg.closed {
		swg.mu.Unlock()
		return fmt.Errorf("SemaphoreWaitGroup is closed")
	}
	swg.active++
	swg.mu.Unlock()

	swg.sem <- struct{}{}

	go func() {
		defer func() {
			<-swg.sem
			swg.finishOne()
		}()
		fn()
	}()

	return nil
}

func (swg *SemaphoreWaitGroup) finishOne() {
	swg.mu.Lock()
	defer swg.mu.Unlock()

	swg.active--
	if swg.closed && swg.active == 0 {
		swg.closeOnce.Do(func() {
			close(swg.done)
		})
	}
}

func (swg *SemaphoreWaitGroup) Close() {
	swg.mu.Lock()
	defer swg.mu.Unlock()

	swg.closed = true
	if swg.active == 0 {
		swg.closeOnce.Do(func() {
			close(swg.done)
		})
	}
}

func (swg *SemaphoreWaitGroup) Wait() {
	<-swg.done
}

func main() {
	swg, err := NewSemaphoreWaitGroup(2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for i := 1; i <= 5; i++ {
		id := i
		if err := swg.Go(func() {
			fmt.Printf("task %d started\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("task %d finished\n", id)
		}); err != nil {
			fmt.Println("Go error:", err)
		}
	}

	swg.Close()
	swg.Wait()
	fmt.Println("All tasks completed")
}
