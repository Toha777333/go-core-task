package main

import (
	"slices"
	"testing"
)

func TestIntersections(t *testing.T) {
	tests := []struct {
		name     string
		a        []int
		b        []int
		wantOK   bool
		wantList []int
	}{
		{
			name:     "basic intersection",
			a:        []int{65, 3, 58, 678, 64},
			b:        []int{64, 2, 3, 43},
			wantOK:   true,
			wantList: []int{64, 3},
		},
		{
			name:     "no intersection returns false and empty slice",
			a:        []int{1, 2, 3},
			b:        []int{4, 5, 6},
			wantOK:   false,
			wantList: []int{},
		},
		{
			name:     "first slice is empty",
			a:        []int{},
			b:        []int{1, 2, 3},
			wantOK:   false,
			wantList: []int{},
		},
		{
			name:     "second slice is nil",
			a:        []int{1, 2, 3},
			b:        nil,
			wantOK:   false,
			wantList: []int{},
		},
		{
			name:     "both slices empty",
			a:        nil,
			b:        []int{},
			wantOK:   false,
			wantList: []int{},
		},
		{
			name:     "negative numbers and zero",
			a:        []int{-10, 0, 5, -10},
			b:        []int{0, -10, 100},
			wantOK:   true,
			wantList: []int{0, -10},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			aCopy := slices.Clone(tc.a)
			bCopy := slices.Clone(tc.b)

			gotOK, gotList := intersections(tc.a, tc.b)

			if gotOK != tc.wantOK {
				t.Errorf("intersectInts(%v, %v) ok = %v; want %v", tc.a, tc.b, gotOK, tc.wantOK)
			}

			if !slices.Equal(gotList, tc.wantList) {
				t.Errorf("intersectInts(%v, %v) list = %v; want %v", tc.a, tc.b, gotList, tc.wantList)
			}

			if gotList == nil {
				t.Errorf("intersectInts(%v, %v) returned nil slice; want non-nil empty slice", tc.a, tc.b)
			}

			if !slices.Equal(tc.a, aCopy) {
				t.Errorf("slice a was mutated: got %v; want %v", tc.a, aCopy)
			}
			if !slices.Equal(tc.b, bCopy) {
				t.Errorf("slice b was mutated: got %v; want %v", tc.b, bCopy)
			}
		})
	}
}
