package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	in := make(chan uint8)
	out := CubePipeline(ctx, in)

	go func() {
		defer close(in)
		inputs := []uint8{0, 1, 2, 3, 5, 10}
		for _, n := range inputs {
			select {
			case <-ctx.Done():
				return
			case in <- n:
			}
		}
	}()

	for res := range out {
		fmt.Printf("%.0f\n", res)
	}
}

func CubePipeline(ctx context.Context, in <-chan uint8) <-chan float64 {
	out := make(chan float64)

	go func() {
		defer close(out)
		if in == nil {
			<-ctx.Done()
			return
		}

		for {
			select {
			case <-ctx.Done():
				return
			case num, ok := <-in:
				if !ok {
					return
				}
				f := float64(num)
				cubed := f * f * f

				select {
				case <-ctx.Done():
					return
				case out <- cubed:
				}
			}
		}
	}()

	return out
}
