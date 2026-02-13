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
	// ваш код здесь
	if size <= 0 {
		return nil
	}

	if size >= 200_000_000 {
		// чтобы не было ООМ
		return nil
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	sl := make([]int, size)

	for i := 0; i < size; i++ {
		sl[i] = r.Int()
	}

	return sl

}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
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
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	if len(data) < CHUNKS {
		return maximum(data)
	}
	part := len(data) / CHUNKS

	var wg sync.WaitGroup
	ChRes := make(chan int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * part
		end := start + part
		if i == CHUNKS-1 {
			end = len(data)
		}
		wg.Add(1)

		go func(start, end int) {
			defer wg.Done()
			localMax := data[start]
			for _, v := range data[start:end] {
				if v > localMax {
					localMax = v
				}
			}
			ChRes <- localMax
		}(start, end)
	}
	wg.Wait()
	close(ChRes)
	finalMax := <-ChRes
	for v := range ChRes {
		if v > finalMax {
			finalMax = v
		}
	}
	return finalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	sl := generateRandomElements(SIZE)
	if sl == nil {
		log.Fatalf("generateRandomElements failed for size=%d ", SIZE)
	}
	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь

	start := time.Now()
	max := maximum(sl)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %v \n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(sl)
	elapsed = time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %v \n", max, elapsed)

}
