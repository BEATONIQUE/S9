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
func generateRandomElements(size int) []int { // переделать под int32 (positive)
	if size <= 0 {
		return []int{}
	}
	numbers := make([]int, size)
	randomGen := rand.NewSource(time.Now().Unix())
	for i := 0; i < size; i++ {
		random := randomGen.Int63()
		numbers[i] = int(random)
	}
	return numbers
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	max := data[0]
	for i, current := range data {
		if i == 0 {
			continue
		}
		if current > max {
			max = current
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) < CHUNKS {
		return 0
	}
	chunkSize := len(data) / CHUNKS
	maxInChunk := make([]int, CHUNKS)

	var wg sync.WaitGroup

	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		start := chunkSize * i
		end := chunkSize + start
		if i == CHUNKS-1 {
			end = len(data)
		}
		chunk := data[start:end]

		go func(chunk []int) {
			defer wg.Done()
			maxInChunk[i] = maximum(chunk)
		}(chunk)
	}
	wg.Wait()

	return maximum(maxInChunk)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	numbers := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(numbers)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(numbers)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
