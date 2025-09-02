package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000 // объём данных для замера производительности
	CHUNKS = 8           // количество частей для распараллеливания
)

// generateRandomElements возвращает слайс из size целых чисел.
// При size <= 0 возвращает пустой слайс.
// По замечанию ревьюера используем rand.Int() без дополнительных ограничений.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	out := make([]int, size)
	for i := 0; i < size; i++ {
		out[i] = rand.Int()
	}
	return out
}

// maximum находит максимум в слайсе nums.
// По договорённости интерфейс простой: возвращаем int без ошибки.
// Пустой слайс — возвращаем 0 (без паники).
func maximum(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	max := nums[0]
	for i := 1; i < len(nums); i++ {
		if nums[i] > max {
			max = nums[i]
		}
	}
	return max
}

// maxChunks находит максимум, разделив вход на CHUNKS частей и посчитав
// локальные максимумы в отдельных горутинах.
// Интерфейс не меняем: возвращаем int без ошибки.
func maxChunks(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}

	// Размер части с потолком: последняя часть может быть короче.
	chunkSize := (n + CHUNKS - 1) / CHUNKS

	results := make([]int, CHUNKS)
	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		var slice []int
		if start < n {
			end := min(start+chunkSize, n) // безопасно: start <= end
			slice = nums[start:end]
		} else {
			// пустая часть — отдадим nil; maximum(nil) вернёт 0
			slice = nil
		}

		go func(idx int, part []int) {
			defer wg.Done()
			results[idx] = maximum(part)
		}(i, slice)
	}

	wg.Wait()
	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток...")
	start := time.Now()
	max1 := maximum(data)
	elapsed1 := time.Since(start).Microseconds()
	fmt.Printf("Максимум: %d\nВремя: %d µs\n", max1, elapsed1)

	fmt.Printf("Ищем максимальное значение в %d потоков...\n", CHUNKS)
	start = time.Now()
	max2 := maxChunks(data)
	elapsed2 := time.Since(start).Microseconds()
	fmt.Printf("Максимум: %d\nВремя: %d µs\n", max2, elapsed2)
}
