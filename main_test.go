package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {

	tests := []struct {
		size   int
		result int
	}{
		{100, 100}, // 100 значений
		{0, 0},     // нулевой размер
		{-100, 0},  // отрицательный размер
	}

	for _, v := range tests {
		data := generateRandomElements(v.size)
		require.Equal(t, v.result, len(data))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		numbers []int
		result  int
	}{
		{[]int{42, 1, 98, 65, 5}, 98},   // Обычный рандом
		{[]int{20, 20, 20, 20, 20}, 20}, // Все одинаковые
		{[]int{77}, 77},                 // Одно значение
		{[]int{}, 0},                    // Пустой слайс
	}

	for _, v := range tests {
		max := maximum(v.numbers)
		require.Equal(t, v.result, max)
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		numbers []int
		result  int
	}{
		{[]int{10, 45, 16, 5, 8, 11, 32, 19, 77, 65, 1, 59, 14, 90, 40, 99}, 99}, // 16 значений, равномерные чанки (2 значения)
		{[]int{10, 45, 16, 5, 8, 11, 32, 19, 77, 65, 1, 59, 14, 90, 40}, 90},     // 15 значений, последний чанк меньшего размера
		{[]int{10, 45, 16, 5, 8, 11, 32, 19}, 45},                                // 8 значений, в каждом чанке 1 значение
		{[]int{10, 45, 16, 5, 8, 11}, 0},                                         // Значений меньше чем чанков
		{[]int{}, 0},                                                             // Пустой слайс
	}

	for _, v := range tests {
		max := maxChunks(v.numbers)
		require.Equal(t, v.result, max)
	}
}

func TestCompareSpeed(t *testing.T) {
	data := generateRandomElements(SIZE)

	start := time.Now()
	maxOneThread := maximum(data)
	speedOneThread := time.Since(start).Microseconds()

	start = time.Now()
	maxMultiThread := maxChunks(data)
	speedMultiThread := time.Since(start).Microseconds()

	require.Equal(t, maxOneThread, maxMultiThread)    // Однопоточные и многопоточные поиски максимума должны выдавать один и тот же результат
	require.Less(t, speedMultiThread, speedOneThread) // Многопоточный поиск должен быть быстрее
}
