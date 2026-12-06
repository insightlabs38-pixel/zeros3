package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestLR93CounterStress(t *testing.T) {
	for _, lane := range []string{"uniform", "multi-run", "phase-switch", "wide-fallback"} {
		var chunks [][]byte
		for i := 0; i < 48; i++ {
			var x []byte
			switch lane {
			case "uniform":
				x = bytes.Repeat([]byte{32}, 24<<10)
			case "multi-run":
				for j := 0; j < 90; j++ {
					x = append(x, bytes.Repeat([]byte{byte(j%3 + 32)}, 260+(i+j)%11)...)
				}
			case "phase-switch":
				for j := 0; j < 120; j++ {
					x = append(x, bytes.Repeat([]byte{byte((j+i)%7 + 80)}, j%5*63+45)...)
				}
			case "wide-fallback":
				for j := 0; j < 8; j++ {
					x = append(x, bytes.Repeat([]byte{byte((j+i)%7 + 80)}, 386+(i+j)%13)...)
				}
			}
			chunks = append(chunks, x)
		}
		if lane == "wide-fallback" {
			chunks = append(append(chunks, chunks...), append(chunks, chunks...)...)
			chunks = append(chunks, append(chunks[:48], chunks[:48]...)...)
		}
		f := []model193{models193[0], models193[1], models193[2]}
		for rep := 0; rep < 7; rep++ {
			for j := range f {
				m := f[(j+rep)%len(f)]
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				res := m.cover(chunks, 64<<10)
				ms := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("LR93STRESS %s %d %s %d %d %d %x\n", lane, rep, m.name, ms, b.TotalAlloc-a.TotalAlloc, len(res), sha256.Sum256(res))
			}
		}
	}
}
