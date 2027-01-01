package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
)

var gear = func() (t [256]uint64) {
	for i := range t {
		h := sha256.Sum256([]byte(fmt.Sprintf("ZeroS3/CDCv1/GearTable/%d", i)))
		t[i] = binary.BigEndian.Uint64(h[:8])
	}
	return
}()

func boundary(p []byte, target int) int {
	min, max := target/4, target*4
	if len(p) <= min {
		return len(p)
	}
	p = p[:minInt(len(p), max)]
	bits := 0
	for v := target; v > 1; v >>= 1 {
		bits++
	}
	small, large := (uint64(1)<<bits)-1, (uint64(1)<<(bits-1))-1
	// Exactly equivalent cut decisions to native v1: starting at min minus max mask width;
	// all older gear contributions are shifted past the tested low bits.
	var h uint64
	start := min - bits
	if start < 0 {
		start = 0
	}
	for i := start; i < len(p); i++ {
		h = h<<1 + gear[p[i]]
		if i < min-1 {
			continue
		}
		mask := large
		if i < target-1 {
			mask = small
		}
		if h&mask == 0 {
			return i + 1
		}
	}
	return len(p)
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func main() {
	if len(os.Args) != 4 {
		os.Exit(2)
	}
	p, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	target, e := strconv.Atoi(os.Args[2])
	if e != nil || target < 16384 {
		panic("target")
	}
	for o := 0; o < len(p); {
		n := minInt(target, len(p)-o)
		if os.Args[3] == "cdc" {
			n = boundary(p[o:], target)
		}
		fmt.Println(n)
		o += n
	}
}
