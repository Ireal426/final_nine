package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(10)
	if len(data) != 10 {
		t.Fatalf("expected slice size 10, got %d", len(data))
	}

	data = generateRandomElements(0)
	if len(data) != 0 {
		t.Fatalf("expected empty slice")
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"one element", []int{5}, 5},
		{"multiple elements", []int{1, 3, 2, 10, 4}, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 3, 5, 7, 2, 9, 4, 6}
	max := maxChunks(data)

	if max != 9 {
		t.Fatalf("expected 9, got %d", max)
	}

	empty := []int{}
	max = maxChunks(empty)
	if max != 0 {
		t.Fatalf("expected 0 for empty slice")
	}
}

