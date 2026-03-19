package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements генерирует случайные целые положительные числа
// и записывает их в слайс. При size <= 0 возвращает nil.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Intn(math.MaxInt) + 1
	}
	return data
}

// maximum находит максимальное число в слайсе.
// При пустом слайсе возвращает 0.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks находит максимальное значение, разделяя слайс на 8 частей
// и ища максимум в каждой части в отдельных горутинах.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		chunkSize = 1
	}
	maxValues := make([]int, CHUNKS)
	for i := range maxValues {
		maxValues[i] = math.MinInt
	}
	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		startIndex := i * chunkSize
		endIndex := startIndex + chunkSize
		if i == CHUNKS-1 || endIndex > len(data) {
			endIndex = len(data)
		}
		if startIndex >= len(data) {
			wg.Done()
			continue
		}
		chunk := data[startIndex:endIndex]
		chunkIndex := i
		go func(slice []int, idx int) {
			defer wg.Done()
			if len(slice) > 0 {
				maxValues[idx] = maximum(slice)
			}
		}(chunk, chunkIndex)
	}
	wg.Wait()
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)
	if data == nil {
		fmt.Println("Ошибка: не удалось сгенерировать данные")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	startSingle := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startSingle).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxSingle, elapsedSingle)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startChunks := time.Now()
	maxChunksResult := maxChunks(data)
	elapsedChunks := time.Since(startChunks).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxChunksResult, elapsedChunks)
}
