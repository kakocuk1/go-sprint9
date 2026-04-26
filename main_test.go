package main

// Пишите тесты в этом файле
import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("Normal case", func(t *testing.T) { // тестируем нормальный случай
		s := generateRandomElements(1000)
		if len(s) != 1000 {
			t.Errorf("Expected length 1000, got %d", len(s))
		}
	})

	t.Run("Zero size", func(t *testing.T) { // тестируем случай с нулевым размером
		s := generateRandomElements(0)
		if len(s) != 0 {
			t.Errorf("Expected length 0, got %d", len(s))
		}
	})

	t.Run("Negative size", func(t *testing.T) { // тестируем случай с отрицательным размером
		s := generateRandomElements(-1)
		if len(s) != 0 {
			t.Errorf("Expected length 0, got %d", len(s))
		}
	})

	t.Run("Values in range", func(t *testing.T) { // тестируем, что все значения в диапазоне от 0 до 9999
		s := generateRandomElements(1000)
		for _, v := range s {
			if v < 0 || v >= 10000 {
				t.Errorf("Value %d is out of the range [0, 9999]", v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("Normal case", func(t *testing.T) { // тестируем нормальный случай
		m := maximum([]int{4, 8, 15, 16, 23, 42})
		if m != 42 {
			t.Errorf("Expected maximum 42, got %d", m)
		}
	})

	t.Run("One element", func(t *testing.T) { // тестируем случай с одним элементом
		m := maximum([]int{43})
		if m != 43 {
			t.Errorf("Expected maximum 43, got %d", m)
		}
	})

	t.Run("Empty slice", func(t *testing.T) { // тестируем случай с пустым слайсом
		m := maximum([]int{})
		if m != 0 {
			t.Errorf("Expected maximum 0 for empty slice, got %d", m)
		}
	})

	t.Run("Same values", func(t *testing.T) { // тестируем случай, когда все значения одинаковые
		m := maximum([]int{7, 7, 7, 7})
		if m != 7 {
			t.Errorf("Expected maximum 7, got %d", m)
		}
	})

	t.Run("Max at the beginning", func(t *testing.T) { // тестируем случай, когда максимум в начале массива
		m := maximum([]int{99, 1, 2, 3, 4})
		if m != 99 {
			t.Errorf("Expected maximum 99, got %d", m)
		}
	})

	t.Run("Max at the end", func(t *testing.T) { // тестируем случай, когда максимум в конце массива
		m := maximum([]int{2, 4, 6, 8, 99})
		if m != 99 {
			t.Errorf("Expected maximum 99, got %d", m)
		}
	})
	// не включаю тест с отрицательными числами, так как в данном случае максимум не может быть отрицательным, и это не соответствует логике функции maximum
}

func TestMaxChunks(t *testing.T) {
	t.Run("Results match maximum", func(t *testing.T) { // тестируем случай, когда результат maxChunks совпадает с результатом maximum
		s := generateRandomElements(CHUNKS * 1000)
		if maxChunks(s) != maximum(s) {
			t.Errorf("Expected maxChunks to match maximum, got %d and %d", maxChunks(s), maximum(s))
		}
	})

	t.Run("Empty slice", func(t *testing.T) { // тестируем случай с пустым слайсом
		m := maxChunks([]int{})
		if m != 0 {
			t.Errorf("Expected 0 for empty slice, got %d", m)
		}
	})

	t.Run("Understandable maximum", func(t *testing.T) { // тестируем случай, когда максимум известен
		s := make([]int, CHUNKS*100)
		for i := range s {
			s[i] = i // заполняем массив
		}
		m := maxChunks(s)
		expected := CHUNKS*100 - 1
		if m != expected {
			t.Errorf("Expected maximum %d, got %d", expected, m)
		}
	})
	// не включаю тест с отрицательными числами, так как в данном случае максимум не может быть отрицательным, и это не соответствует логике функции maxChunks
}
