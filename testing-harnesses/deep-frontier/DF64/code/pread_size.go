package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

func main() {
	path := os.Args[1]
	fi, _ := os.Stat(path)
	size := fi.Size()
	fd, _ := syscall.Open(path, syscall.O_RDONLY, 0)
	for _, n := range []int{64, 1024, 4096, 16384, 65536, 262144, 1 << 20} {
		buf := make([]byte, n)
		N := 20000
		x := uint64(1)
		t0 := time.Now()
		for i := 0; i < N; i++ {
			x = x*6364136223846793005 + 1442695040888963407
			off := int64(x>>20) % (size - int64(n))
			syscall.Pread(fd, buf, off)
		}
		d := time.Since(t0).Nanoseconds() / int64(N)
		fmt.Printf("pread %7d B: %6d ns  %.2f GB/s\n", n, d, float64(n)/float64(d))
	}
}
