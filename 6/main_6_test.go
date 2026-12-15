package main

import (
	"context"
	"testing"
	"time"
)

func TestRandomIntGenerator_InvalidMax(t *testing.T) {
	for _, maxVal := range []int{0, -1, -100} {
		t.Run("max_le_zero", func(t *testing.T) {
			ctx := context.Background()
			ch, err := RandomIntGenerator(ctx, maxVal)
			if err == nil {
				t.Fatalf("RandomIntGenerator(ctx, %d) error = nil; want error", maxVal)
			}
			if ch != nil {
				t.Errorf("RandomIntGenerator(ctx, %d) channel = %v; want nil", maxVal, ch)
			}
		})
	}
}

func TestRandomIntGenerator_ValuesInRange(t *testing.T) {
	const maxExclusive = 50
	const count = 20

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	ch, err := RandomIntGenerator(ctx, maxExclusive)
	if err != nil {
		t.Fatalf("RandomIntGenerator() unexpected error: %v", err)
	}

	for i := range count {
		select {
		case got, ok := <-ch:
			if !ok {
				t.Fatalf("channel closed unexpectedly after %d values", i)
			}
			if got < 0 || got >= maxExclusive {
				t.Errorf("value #%d = %d; want in [0, %d)", i, got, maxExclusive)
			}
		case <-ctx.Done():
			t.Fatalf("timed out waiting for value #%d: %v", i, ctx.Err())
		}
	}
}

func TestRandomIntGenerator_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	ch, err := RandomIntGenerator(ctx, 10)
	if err != nil {
		t.Fatalf("RandomIntGenerator() unexpected error: %v", err)
	}

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for initial value")
	}

	cancel()

	select {
	case _, ok := <-ch:
		if ok {
			for range ch {
			}
		}
	case <-time.After(time.Second):
		t.Fatal("channel was not closed after context cancellation")
	}
}
