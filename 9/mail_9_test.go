package main

import (
	"context"
	"math"
	"testing"
	"time"
)

func TestCubePipeline_TransformsAndCloses(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	in := make(chan uint8)
	out := CubePipeline(ctx, in)

	inputs := []uint8{0, 1, 2, 3, 4, 10}
	want := []float64{0, 1, 8, 27, 64, 1000}

	go func() {
		defer close(in)
		for _, v := range inputs {
			in <- v
		}
	}()

	var got []float64
	for v := range out {
		got = append(got, v)
	}

	if len(got) != len(want) {
		t.Fatalf("got %d results (%v); want %d results (%v)", len(got), got, len(want), want)
	}

	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("result[%d] = %v; want %v", i, got[i], want[i])
		}
	}
}

func TestCubePipeline_EmptyInputChannel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	in := make(chan uint8)
	close(in)

	out := CubePipeline(ctx, in)

	select {
	case val, ok := <-out:
		if ok {
			t.Fatalf("expected closed channel for empty input, got %v", val)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for closed output channel")
	}
}

func TestCubePipeline_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	in := make(chan uint8)
	out := CubePipeline(ctx, in)

	cancel()

	select {
	case val, ok := <-out:
		if ok {
			t.Fatalf("expected closed channel after context cancellation, got %v", val)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for output channel to close after cancel")
	}
}
