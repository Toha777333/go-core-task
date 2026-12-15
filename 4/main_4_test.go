package main

import (
	"slices"
	"testing"
)

func TestDiffStrings(t *testing.T) {
	tests := []struct {
		name    string
		source  []string
		exclude []string
		want    []string
	}{
		{
			name:    "basic difference preserving order",
			source:  []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			exclude: []string{"banana", "date", "fig"},
			want:    []string{"apple", "cherry", "43", "lead", "gno1"},
		},
		{
			name:    "empty source returns nil",
			source:  nil,
			exclude: []string{"banana", "date"},
			want:    nil,
		},
		{
			name:    "empty slice source returns nil",
			source:  []string{},
			exclude: []string{"banana"},
			want:    nil,
		},
		{
			name:    "empty exclude returns copy of source",
			source:  []string{"apple", "banana"},
			exclude: nil,
			want:    []string{"apple", "banana"},
		},
		{
			name:    "all elements excluded",
			source:  []string{"a", "b"},
			exclude: []string{"a", "b", "c"},
			want:    []string{},
		},
		{
			name:    "no common elements",
			source:  []string{"a", "b"},
			exclude: []string{"x", "y"},
			want:    []string{"a", "b"},
		},
		{
			name:    "case sensitive comparison",
			source:  []string{"Apple", "apple", "Banana"},
			exclude: []string{"apple", "banana"},
			want:    []string{"Apple", "Banana"},
		},
		{
			name:    "duplicates in source are preserved",
			source:  []string{"a", "b", "a", "c"},
			exclude: []string{"b"},
			want:    []string{"a", "a", "c"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sourceCopy := slices.Clone(tc.source)
			excludeCopy := slices.Clone(tc.exclude)

			got := diffStrings(tc.source, tc.exclude)

			if !slices.Equal(got, tc.want) {
				t.Errorf("diffStrings(%v, %v) = %v; want %v", tc.source, tc.exclude, got, tc.want)
			}

			if !slices.Equal(tc.source, sourceCopy) {
				t.Errorf("source was mutated: got %v; want %v", tc.source, sourceCopy)
			}
			if !slices.Equal(tc.exclude, excludeCopy) {
				t.Errorf("exclude was mutated: got %v; want %v", tc.exclude, excludeCopy)
			}
		})
	}
}
