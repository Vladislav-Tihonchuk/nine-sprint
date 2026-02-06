package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100000000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size < 1 {
		return []int{}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	out := make([]int, size)
	for i := range out {
		out[i] = rng.Int()
	}
	return out
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxVal := data[0]
	for _, v := range data[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

func maxChunks(data []int) int {
	n := len(data)
	if n == 0 {
		return 0
	}
	if n < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	results := make([]int, CHUNKS)
	size := n / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		go func(idx int) {
			start := idx * size
			end := start + size
			if idx == CHUNKS-1 {
				end = n
			}

			chunkMax := data[start]
			for j := start + 1; j < end; j++ {
				if data[j] > chunkMax {
					chunkMax = data[j]
				}
			}

			results[idx] = chunkMax
			wg.Done()
		}(i)
	}

	wg.Wait()

	finalMax := results[0]
	for _, v := range results[1:] {
		if v > finalMax {
			finalMax = v
		}
	}
	return finalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start1 := time.Now()
	max1 := maximum(data)
	elapsed1 := time.Since(start1).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max1, elapsed1)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start2 := time.Now()
	max2 := maxChunks(data)
	elapsed2 := time.Since(start2).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max2, elapsed2)
}
