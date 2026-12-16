package main

import (
	"io"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func mixedLoop(b *testing.B, pinned bool, r io.Reader) {
	var counter atomic.Int64
	var wg sync.WaitGroup
	// numCPU := runtime.GOMAXPROCS(0)

	wg.Go(func() {
		if pinned {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
		}

		buf := make([]byte, 1024) // blocking read size
		for counter.Load() < int64(b.N) {
			// CPU‑bound segment
			for i := range 1000 {
				_ = i * i
			}
			// Blocking I/O
			r.Read(buf)
			counter.Add(1)
		}
	})
	wg.Wait()
}

func BenchmarkMixed_Unpinned(b *testing.B) {
	r, w, _ := os.Pipe()
	// background writer to unblock reads
	go func() {
		for {
			w.Write([]byte("x"))
		}
	}()
	for i := 0; i < b.N; i++ {
		mixedLoop(b, false, r)
	}
}

func BenchmarkMixed_Pinned(b *testing.B) {
	r, w, _ := os.Pipe()
	go func() {
		for {
			w.Write([]byte("x"))
		}
	}()
	for i := 0; i < b.N; i++ {
		mixedLoop(b, true, r)
	}
}