package main

import (
	"context"
	"fmt"
	"sync"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		defer close(ch1)
		for _, n := range []int{1, 2, 3} {
			ch1 <- n
		}
	}()

	go func() {
		defer close(ch2)
		for _, n := range []int{10, 20} {
			ch2 <- n
		}
	}()

	go func() {
		defer close(ch3)
		ch3 <- 100
	}()

	for val := range MergeChannels(ctx, ch1, ch2, ch3) {
		fmt.Println(val)
	}
}

func MergeChannels[T any](ctx context.Context, inputs ...<-chan T) <-chan T {
	out := make(chan T)
	if len(inputs) == 0 {
		close(out)
		return out
	}

	var wg sync.WaitGroup
	wg.Add(len(inputs))

	for _, ch := range inputs {
		go func(src <-chan T) {
			defer wg.Done()
			if src == nil {
				return
			}
			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-src:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case out <- val:
					}
				}
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
