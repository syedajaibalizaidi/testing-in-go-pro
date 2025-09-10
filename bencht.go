package main

import (
	"math"
	"runtime"
	"sync"
	"testing"
)

// CPU-bound function: Sum of squares
func computeSumSquares(n int, result chan<- float64) {
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += math.Pow(float64(i), 2)
	}
	result <- sum
}

func BenchmarkSumSquaresSequential(b *testing.B) {
	result := make(chan float64)
	for i := 0; i < b.N; i++ {
		go computeSumSquares(10000, result) // 1 goroutine per iteration
		<-result
	}
	close(result)
}

func BenchmarkSumSquaresParallel4(b *testing.B) {
	runtime.GOMAXPROCS(4) // Use 4 cores
	result := make(chan float64, 4)
	var wg sync.WaitGroup
	for i := 0; i < b.N; i++ {
		wg.Add(4)
		for j := 0; j < 4; j++ {
			go func() {
				defer wg.Done()
				computeSumSquares(10000, result)
			}()
		}
		wg.Wait()
		for j := 0; j < 4; j++ {
			<-result
		}
	}
	close(result)
}

func BenchmarkSumSquaresParallel10(b *testing.B) {
	runtime.GOMAXPROCS(4) // Use 4 cores
	result := make(chan float64, 10)
	var wg sync.WaitGroup
	for i := 0; i < b.N; i++ {
		wg.Add(10)
		for j := 0; j < 10; j++ {
			go func() {
				defer wg.Done()
				computeSumSquares(10000, result)
			}()
		}
		wg.Wait()
		for j := 0; j < 10; j++ {
			<-result
		}
	}
	close(result)
}
