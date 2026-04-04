package sliceutil

import (
	"reflect"
	"strconv"
	"testing"
)

func TestMap(t *testing.T) {
	tests := []struct {
		name    string
		sources []int
		convert func(int) string
		want    []string
	}{
		{
			name:    "empty slice",
			sources: []int{},
			convert: func(i int) string { return "" },
			want:    []string{},
		},
		{
			name:    "nil slice",
			sources: nil,
			convert: func(i int) string { return "" },
			want:    []string{},
		},
		{
			name:    "converts each element",
			sources: []int{1, 2, 3},
			convert: strconv.Itoa,
			want:    []string{"1", "2", "3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Map(tt.sources, tt.convert)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Map() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterDuplicates(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
		want  []int
	}{
		{
			name:  "empty slice",
			slice: []int{},
			want:  []int{},
		},
		{
			name:  "no duplicates",
			slice: []int{1, 2, 3},
			want:  []int{1, 2, 3},
		},
		{
			name:  "all duplicates",
			slice: []int{1, 1, 1},
			want:  []int{1},
		},
		{
			name:  "mixed duplicates",
			slice: []int{1, 2, 1, 3, 2},
			want:  []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterDuplicates(tt.slice)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FilterDuplicates() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterDuplicatesString(t *testing.T) {
	tests := []struct {
		name  string
		slice []string
		want  []string
	}{
		{
			name:  "no duplicates",
			slice: []string{"a", "b", "c"},
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "with duplicates",
			slice: []string{"a", "b", "a"},
			want:  []string{"a", "b"},
		},
		{
			name:  "all duplicates",
			slice: []string{"x", "x", "x"},
			want:  []string{"x"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterDuplicates(tt.slice)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FilterDuplicates() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name      string
		slice     []int
		condition func(int) bool
		want      []int
	}{
		{
			name:      "empty slice",
			slice:     []int{},
			condition: func(i int) bool { return i > 0 },
			want:      []int{},
		},
		{
			name:      "nil slice",
			slice:     nil,
			condition: func(i int) bool { return i > 0 },
			want:      []int{},
		},
		{
			name:      "keeps matching elements",
			slice:     []int{1, 2, 3, 4, 5},
			condition: func(i int) bool { return i%2 == 0 },
			want:      []int{2, 4},
		},
		{
			name:      "all match",
			slice:     []int{2, 4, 6},
			condition: func(i int) bool { return i%2 == 0 },
			want:      []int{2, 4, 6},
		},
		{
			name:      "none match",
			slice:     []int{1, 3, 5},
			condition: func(i int) bool { return i%2 == 0 },
			want:      []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Filter(tt.slice, tt.condition)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Filter() = %v, want %v", got, tt.want)
			}
		})
	}
}
