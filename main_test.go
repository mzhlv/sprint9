package main

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements_Table(t *testing.T) {
	tests := []struct {
		name string
		n    int
	}{
		{"zero", 0},
		{"one", 1},
		{"small", 5},
		{"bigger", 1000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rand.Seed(1) // воспроизводимость
			got := generateRandomElements(tt.n)
			require.Equal(t, tt.n, len(got), "length mismatch")
			for i, v := range got {
				require.GreaterOrEqualf(t, v, 0, "value should be non-negative at %d", i)
			}
		})
	}
}

func TestMaximum_Table(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{42}, 42},
		{"general", []int{1, 3, 2, 7, 5, 6}, 7},
		{"zeros", []int{0, 0, 0}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.in)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestMaxChunks_EqualsMaximum(t *testing.T) {
	rand.Seed(7)
	nums := generateRandomElements(10_000)
	require.Equal(t, maximum(nums), maxChunks(nums))
}

func TestMaxChunks_ShorterThanChunks(t *testing.T) {
	// Меньше 8 элементов, убедимся что всё корректно.
	data := []int{5, 1, 9}
	require.Equal(t, 9, maxChunks(data))
}
