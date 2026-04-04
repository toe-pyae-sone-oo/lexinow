package maputil

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		maps []map[string]int
		want map[string]int
	}{
		{
			name: "no maps",
			maps: []map[string]int{},
			want: map[string]int{},
		},
		{
			name: "single map",
			maps: []map[string]int{{"a": 1, "b": 2}},
			want: map[string]int{"a": 1, "b": 2},
		},
		{
			name: "two disjoint maps",
			maps: []map[string]int{{"a": 1}, {"b": 2}},
			want: map[string]int{"a": 1, "b": 2},
		},
		{
			name: "later map overrides earlier on duplicate key",
			maps: []map[string]int{{"a": 1}, {"a": 99}},
			want: map[string]int{"a": 99},
		},
		{
			name: "three maps merged in order",
			maps: []map[string]int{{"a": 1}, {"b": 2}, {"c": 3}},
			want: map[string]int{"a": 1, "b": 2, "c": 3},
		},
		{
			name: "empty maps are ignored",
			maps: []map[string]int{{}, {"a": 1}, {}},
			want: map[string]int{"a": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Merge(tt.maps...)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Merge() = %v, want %v", got, tt.want)
			}
		})
	}
}
