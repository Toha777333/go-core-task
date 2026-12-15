package main

import (
	"context"
	"fmt"
	"math/rand/v2"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch, err := RandomIntGenerator(ctx, 100)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	for range 5 {
		fmt.Println(<-ch)
	}
}

func RandomIntGenerator(ctx context.Context, maxExclusive int) (<-chan int, error) {
	if maxExclusive <= 0 {
		return nil, fmt.Errorf("maxExclusive must be positive, got %d", maxExclusive)
	}

	out := make(chan int)

	go func() {
		defer close(out)
		for {
			num := rand.IntN(maxExclusive)
			select {
			case <-ctx.Done():
				return
			case out <- num:
			}
		}
	}()

	return out, nil
}
