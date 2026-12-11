//go:build linux && amd64

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func discard(f *os.File, n int) {
	const adviseDontNeed = 4
	_, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, uintptr(n), adviseDontNeed, 0, 0)
	runtime.KeepAlive(f)
	if e != 0 {
		panic(e)
	}
}
func resident(f *os.File, n int) int {
	data, e := syscall.Mmap(int(f.Fd()), 0, n, syscall.PROT_READ, syscall.MAP_SHARED)
	must(e)
	defer syscall.Munmap(data)
	v := make([]byte, (n+os.Getpagesize()-1)/os.Getpagesize())
	_, _, eno := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&data[0])), uintptr(n), uintptr(unsafe.Pointer(&v[0])))
	if eno != 0 {
		panic(eno)
	}
	pages := 0
	for _, b := range v {
		pages += int(b & 1)
	}
	runtime.KeepAlive(data)
	runtime.KeepAlive(v)
	runtime.KeepAlive(f)
	return pages
}
func readBytes() int64 {
	b, e := os.ReadFile("/proc/self/io")
	must(e)
	for _, line := range strings.Split(string(b), "\n") {
		if value, ok := strings.CutPrefix(line, "read_bytes:"); ok {
			n, e := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			must(e)
			return n
		}
	}
	panic("process storage accounting unavailable")
}
func main() {
	for _, n := range []int{1 << 20, 16 << 20, 32 << 20} {
		func() {
			f, e := os.CreateTemp("ma1276/tmp", "cooked-")
			must(e)
			defer os.Remove(f.Name())
			defer f.Close()
			random := rand.New(rand.NewPCG(1276, uint64(n)))
			h := sha256.New()
			buf := make([]byte, 64<<10)
			for off := 0; off < n; off += len(buf) {
				for p := range buf {
					buf[p] = byte(random.Uint64())
				}
				nw, e := f.Write(buf)
				must(e)
				if nw != len(buf) {
					panic("fixture write incomplete")
				}
				h.Write(buf)
			}
			want := h.Sum(nil)
			must(f.Sync())
			pages := n / os.Getpagesize()
			proof := func() (int64, int64, int64) {
				b := readBytes()
				s := time.Now()
				hh := sha256.New()
				nn, e := io.CopyBuffer(hh, io.NewSectionReader(f, 0, int64(n)), buf)
				must(e)
				wall := time.Since(s).Nanoseconds()
				a := readBytes()
				if nn != int64(n) || !bytes.Equal(want, hh.Sum(nil)) {
					panic("fixture proof differs")
				}
				return nn, a - b, wall
			}
			for pair := range 4 {
				for i := range 3 {
					mode := (pair + i) % 3
					discard(f, n)
					initial := resident(f, n)
					b, x, t0 := proof()
					mid := resident(f, n)
					ready := mid
					var b2, x2, t2 int64
					if mode > 0 {
						if mode == 2 {
							discard(f, n)
							ready = resident(f, n)
						}
						b2, x2, t2 = proof()
					}
					fmt.Printf("size=%d pair=%d mode=%d pages=%d cold0=%d after1=%d before2=%d logical1=%d logical2=%d read1=%d read2=%d ns1=%d ns2=%d sha=%x\n",
						n, pair, mode, pages, initial, mid, ready, b, b2, x, x2, t0, t2, want)
				}
			}
		}()
	}
}
