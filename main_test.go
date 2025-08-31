package main

import (
	"math/rand"
	"testing"
)

func TestGenerateRandomElements_ZeroSize(t *testing.T) {
	got := generateRandomElements(0)
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got len=%d", len(got))
	}
}

func TestGenerateRandomElements_LengthAndPositive(t *testing.T) {
	// Фиксируем seed для воспроизводимости (хотя функция его не устанавливает).
	rand.Seed(1)

	const n = 1000
	got := generateRandomElements(n)
	if len(got) != n {
		t.Fatalf("expected len=%d, got %d", n, len(got))
	}
	for i, v := range got {
		if v <= 0 {
			t.Fatalf("expected positive value at %d, got %d", i, v)
		}
	}
}

func TestMaximum_Empty(t *testing.T) {
	if _, err := maximum(nil); err == nil {
		t.Fatal("expected error for empty slice, got nil")
	}
	if _, err := maximum([]int{}); err == nil {
		t.Fatal("expected error for empty slice, got nil")
	}
}

func TestMaximum_Single(t *testing.T) {
	v, err := maximum([]int{42})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != 42 {
		t.Fatalf("expected 42, got %d", v)
	}
}

func TestMaximum_General(t *testing.T) {
	nums := []int{1, 3, 2, 7, 5, 6}
	v, err := maximum(nums)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != 7 {
		t.Fatalf("expected 7, got %d", v)
	}
}

func TestMaxChunks_EqualsMaximum(t *testing.T) {
	// небольшой набор данных для проверки согласованности
	rand.Seed(7)
	nums := generateRandomElements(10_000)

	v1, err := maximum(nums)
	if err != nil {
		t.Fatalf("unexpected error in maximum: %v", err)
	}
	v2, err := maxChunks(nums)
	if err != nil {
		t.Fatalf("unexpected error in maxChunks: %v", err)
	}
	if v1 != v2 {
		t.Fatalf("maxChunks=%d != maximum=%d", v2, v1)
	}
}
