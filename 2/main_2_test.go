package main

import (
	"slices"
	"testing"
)

// func sliceExample(slice []int) []int {
func TestSliceExample(t *testing.T) {
	input := []int{0, 1, 2, 3, 4, 5, 6}
	got := sliceExample(input)
	want := []int{0, 2, 4, 6}

	if !slices.Equal(got, want) {
		t.Errorf("Expected %v, got %v", want, got)
	}
}

// func addElements(slice []int, num int) []int {
func TestAddElements(t *testing.T) {
	input := []int{0, 1, 2, 3, 4, 5, 6}
	got := addElements(input, 99)
	want := []int{0, 1, 2, 3, 4, 5, 6, 99}

	if !slices.Equal(got, want) {
		t.Errorf("Expected %v, got %v", want, got)
	}
}

// func copySlice(slice []int) []int {
func TestCopySlice(t *testing.T) {
	input := []int{0, 1, 2, 3, 4, 5, 6}
	got := copySlice(input)

	if !slices.Equal(got, input) {
		t.Errorf("Expected %v, got %v", input, got)
	}

	input[0] = 66
	if slices.Equal(got, input) {
		t.Errorf("Expected %v, got %v", got, input)
	}
}

// func removeElement(slice []int, index int) []int {
func TestRemoveElement(t *testing.T) {
	input := []int{0, 1, 2, 3, 4, 5, 6}
	got := removeElement(input, 2)
	want := []int{0, 1, 3, 4, 5, 6}

	if !slices.Equal(got, want) {
		t.Errorf("Expected %v, got %v", want, got)
	}
}
