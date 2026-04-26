package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 { // Проверяем, что размер положительный
		return []int{}
	}
	s := make([]int, size)
	for i := range s {
		s[i] = rand.Intn(10000) // Генерируем случайное число от 0 до 9999
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0 // или можно вернуть ошибку, если массив пустой
	}
	max := data[0] // Инициализируем max первым элементом массива
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0 // или можно вернуть ошибку, если массив пустой
	}

	chunkSize := len(data) / CHUNKS // размер каждой части (SIZE/8)
	maxChan := make([]int, CHUNKS)

	var wg sync.WaitGroup
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize
		chunk := data[start:end] // срез — одна из 8 частей
		idx := i
		go func(part []int) {
			defer wg.Done()
			maxChan[idx] = maximum(part) // ищем максимум в каждой части
		}(chunk)
	}
	wg.Wait() // ждем завершения всех горутин

	return maximum(maxChan) // находим максимум среди максимумов частей
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
