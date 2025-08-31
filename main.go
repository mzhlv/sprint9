package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000 // объём данных для замера производительности
	CHUNKS = 8           // количество частей для распараллеливания
)

// generateRandomElements возвращает слайс из size целых положительных чисел.
// При size <= 0 возвращается пустой слайс.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	// Используем глобальный rand из math/rand без seed здесь,
	// чтобы результаты были воспроизводимыми в тестах.
	out := make([]int, size)
	for i := 0; i < size; i++ {
		// Диапазон значений условный, главное — положительные числа.
		// Intn требует аргумент > 0.
		out[i] = rand.Intn(1_000_000_000) + 1
	}
	return out
}

// maximum находит максимум в слайсе nums.
// Если nums пуст, возвращается ошибка.
func maximum(nums []int) (int, error) {
	if len(nums) == 0 {
		return 0, errors.New("empty slice")
	}
	max := nums[0]
	for i := 1; i < len(nums); i++ {
		if nums[i] > max {
			max = nums[i]
		}
	}
	return max, nil
}

// maxChunks находит максимум в nums, деля вход на CHUNKS частей и считая
// локальные максимумы в отдельных горутинах. Возвращает ошибку для пустого ввода.
func maxChunks(nums []int) (int, error) {
	n := len(nums)
	if n == 0 {
		return 0, errors.New("empty slice")
	}
	if CHUNKS <= 1 || n < 2 {
		return maximum(nums)
	}

	base := n / CHUNKS
	rem := n % CHUNKS

	type pair struct {
		idx int
		val int
	}

	results := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		// распределяем "хвост" по первым rem частям
		start := i*base + min(i, rem)
		end := start + base
		if i < rem {
			end++
		}

		go func(chunkIndex, s, e int) {
			defer wg.Done()
			if s >= e { // пустой отрезок, что возможно, когда элементов меньше, чем CHUNKS
				results[chunkIndex] = -1 // заведомо меньше положительных чисел
				return
			}
			localMax := nums[s]
			for j := s + 1; j < e; j++ {
				if nums[j] > localMax {
					localMax = nums[j]
				}
			}
			results[chunkIndex] = localMax
		}(i, start, end)
	}

	wg.Wait()

	// Итоговый максимум по массиву частичных максимумов
	finalMax := results[0]
	for i := 1; i < CHUNKS; i++ {
		if results[i] > finalMax {
			finalMax = results[i]
		}
	}
	return finalMax, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток...")
	start := time.Now()
	max1, err := maximum(data)
	elapsed1 := time.Since(start).Microseconds()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Printf("Максимум: %d\nВремя: %d µs\n", max1, elapsed1)

	fmt.Printf("Ищем максимальное значение в %d потоков...\n", CHUNKS)
	start = time.Now()
	max2, err := maxChunks(data)
	elapsed2 := time.Since(start).Microseconds()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Printf("Максимум: %d\nВремя: %d µs\n", max2, elapsed2)
}
