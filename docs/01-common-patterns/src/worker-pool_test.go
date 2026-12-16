package perf

import (
	// "log"
	"fmt"
	// "os"
	"runtime"
	"sync"
	"testing"
	"crypto/sha256"
)

const (
	numJobs     = 10000
	workerCount = 10
)

func doWork(n int) [32]byte {
	data := []byte(fmt.Sprintf("payload-%d", n))
	return sha256.Sum256(data)
}

func BenchmarkUnboundedGoroutines(b *testing.B) {
	for b.Loop() {
		var wg sync.WaitGroup

		for j := range numJobs {
			wg.Go(func() {
				_ = doWork(j)
			})
		}
		wg.Wait()
	}
}

func worker(jobs <-chan int, wg *sync.WaitGroup) {
	for job := range jobs {
		_ = doWork(job)
		wg.Done()
	}
}

func BenchmarkWorkerPool(b *testing.B) {
	for b.Loop() {
		var wg sync.WaitGroup
		wg.Add(numJobs)

		jobs := make(chan int, numJobs)
		for range workerCount {
			go worker(jobs, &wg)
		}

		for j := range numJobs {
			jobs <- j
		}

		close(jobs)
		wg.Wait()
	}
}
