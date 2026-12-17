package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"
)

func main() {
	path := os.Args[1]
	fi, _ := os.Stat(path)
	size := fi.Size()
	for _, mode := range []string{"shared", "own", "shared+sha", "own+sha", "sha-only"} {
		for _, w := range []int{1, 4} {
			shared, _ := syscall.Open(path, syscall.O_RDONLY, 0)
			const N = 400000
			var wg sync.WaitGroup
			t0 := time.Now()
			for g := 0; g < w; g++ {
				wg.Add(1)
				go func(g int) {
					defer wg.Done()
					fd := shared
					if mode[:3] == "own" {
						fd, _ = syscall.Open(path, syscall.O_RDONLY, 0)
					}
					buf := make([]byte, 1024)
					x := uint64(g*7919 + 1)
					for i := 0; i < N/w; i++ {
						x = x*6364136223846793005 + 1442695040888963407
						off := int64(x>>20) % (size - 1024)
						if mode != "sha-only" {
							syscall.Pread(fd, buf, off)
						}
						if len(mode) > 6 && mode[len(mode)-3:] == "sha" {
							sha256.Sum256(buf)
						}
					}
				}(g)
			}
			wg.Wait()
			fmt.Printf("%-11s w=%d %6.0f ns/op (aggregate)\n", mode, w, float64(time.Since(t0).Nanoseconds())/N)
		}
	}
}
