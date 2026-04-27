package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"Normal size", 100, 100},
		{"Zero size", 0, 0},
		{"Negative size", -5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := generateRandomElements(tt.size)

			assert.Len(t, s, tt.want, "Expected length %d for size %d", tt.want, tt.size)

			for i, v := range s {
				assert.GreaterOrEqual(t, v, 0, "Expected non-negative value at index %d, got %d", i, v)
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
		{"normal slice", []int{4, 8, 15, 16, 23, 42}, 42},
		{"one element", []int{43}, 43},
		{"empty slice", []int{}, 0},
		{"same values", []int{7, 7, 7}, 7},
		{"max at beginning", []int{99, 1, 2, 3}, 99},
		{"max at end", []int{1, 2, 3, 99}, 99},
		{"negative values", []int{-5, -1, -3}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, maximum(tt.data), "Expected maximum %v", tt.data)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"normal case", []int{4, 8, 15, 16, 23, 42}, 42},
		{"one element", []int{43}, 43},
		{"empty slice", []int{}, 0},
		{"same values", []int{7, 7, 7, 7}, 7},
		{"max at beginning", []int{99, 1, 2, 3, 4}, 99},
		{"max at end", []int{2, 4, 6, 8, 99}, 99},
		{"negative values", []int{-5, -2, -10}, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, maxChunks(tt.data), "maxChunks(%v)", tt.data)
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	data := generateRandomElements(CHUNKS * 1000)
	got := maxChunks(data)
	want := maximum(data)
	assert.Equal(t, want, got, "Expected %d, got %d", want, got)
}
