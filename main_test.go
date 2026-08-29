package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"zero zise", 0, 0},
		{"negative size", -5, 0},
		{"size 1", 1, 1},
		{"size 10", 10, 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := generateRandomElements(test.size)
			if len(result) != test.wantLen {
				t.Errorf("len = %d, want %d", len(result), test.wantLen)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{6}, 6},
		{"max at start", []int{9, 1, 2, 3}, 9},
		{"max at end", []int{4, 5, 6, 8}, 8},
		{"all zeroes", []int{0, 0, 0, 0}, 0},
		{"all negatives", []int{-4, -1, -2, -3}, -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := maximum(test.data)
			if result != test.want {
				t.Errorf("max(%v) = %d, want %d", test.data, result, test.want)
			}
		})
	}
}
