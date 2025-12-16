package main

import (
	"fmt"
	"log"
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
	if size <= 0 {
		return []int{}
	}

	result := make([]int, size)
	for i := 0; i < size; i++ {
		result[i] = rand.Int()
	}

	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		log.Println("Слайс пустой")
		return 0
	}

	if len(data) == 1 {
		log.Println("Слайс состоит из одного элемента")
		return data[0]
	}

	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup

	var sliceMax = make([]int, CHUNKS)

	wg.Add(CHUNKS)
	sizeChunks := len(data) / CHUNKS
	for i := 0; i < CHUNKS; i++ {
		start := i * sizeChunks
		end := start + sizeChunks
		// Для последнего чанка берем все до конца
		if i == CHUNKS-1 {
			end = len(data)
		}

		sliceChunk := data[start:end]

		go func(idx int, slice []int) {
			defer wg.Done()
			sliceMax[idx] = maximum(slice)
		}(i, sliceChunk)
	}

	wg.Wait()
	maxAllChunks := maximum(sliceMax)
	return maxAllChunks
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(slice)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(slice)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
