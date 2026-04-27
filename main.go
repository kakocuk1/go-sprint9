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
		return nil // заменил на nil, вместо []int{}, так как nil более уместен для обозначения отсутствия данных
	}
	s := make([]int, size)
	for i := range s {
		s[i] = rand.Int() // заменил на rand.Int(), так как rand.Intn() требует аргумент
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
	if len(data) < CHUNKS {
		return maximum(data) // Если данных меньше, чем количество чанков, просто ищем максимум в одном потоке
	}

	chunkSize := len(data) / CHUNKS // размер каждой части (SIZE/8)
	maximal := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 { // для последнего чанка, чтобы учесть остаток
			end = len(data)
		}
		idx := i
		go func(part []int) {
			defer wg.Done()
			maximal[idx] = maximum(part)
		}(data[start:end])
	}
	wg.Wait() // ждем завершения всех горутин

	return maximum(maximal)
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
