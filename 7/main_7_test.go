package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestMergeChannels_AllValuesAndClose(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		defer close(ch1)
		ch1 <- 1
		ch1 <- 2
	}()

	go func() {
		defer close(ch2)
		ch2 <- 10
		ch2 <- 20
	}()

	go func() {
		defer close(ch3)
		ch3 <- 100
	}()

	var got []int
	for v := range MergeChannels(ctx, ch1, ch2, ch3) {
		got = append(got, v)
	}

	want := []int{1, 2, 10, 20, 100}
	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("merged values = %v; want %v", got, want)
	}
}

func TestMergeChannels_ZeroChannels(t *testing.T) {
	ctx := context.Background()

	out := MergeChannels[int](ctx)

	select {
	case val, ok := <-out:
		if ok {
			t.Fatalf("expected closed channel, got value %d", val)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for closed channel")
	}
}

func TestMergeChannels_NilAndEmptyChannels(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	emptyCh := make(chan string)
	close(emptyCh)

	dataCh := make(chan string)
	go func() {
		defer close(dataCh)
		dataCh <- "only"
	}()

	var got []string
	for v := range MergeChannels(ctx, nil, emptyCh, dataCh) {
		got = append(got, v)
	}

	want := []string{"only"}
	if !slices.Equal(got, want) {
		t.Errorf("merged values = %v; want %v", got, want)
	}
}

func TestMergeChannels_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	blockedCh := make(chan int)

	out := MergeChannels(ctx, blockedCh)

	cancel()

	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("expected channel to close upon context cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for output channel to close after cancel")
	}
}
