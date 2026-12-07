package main

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"
	"time"
)

var keep166 uint64

func TestLR166OrderedStageService(t *testing.T) {
	source, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	const N = 8 << 20
	for family := range 3 {
		body := make([]byte, N)
		r := rand.New(rand.NewPCG(16646, 73))
		for i := range body {
			if family == 0 {
				body[i] = byte(r.Uint32())
			}
			if family == 1 {
				body[i] = source[i%len(source)]
			}
		}
		var cuts []int
		for i := 0; i < len(body); {
			i += findCDCBoundary(body[i:], true)
			cuts = append(cuts, i)
		}
		for rep := range 9 {
			for q := range 4 {
				arm := (rep + q) % 4
				runtime.GC()
				start := time.Now()
				for range 7 {
					switch arm {
					case 0:
						for i := 0; i < len(body); {
							i += findCDCBoundary(body[i:], true)
							keep166 += uint64(i)
						}
					case 1:
						h := sha256.New()
						for i := 0; i < len(body); i += 512 << 10 {
							_, _ = h.Write(body[i:min(i+512<<10, len(body))])
						}
						keep166 += uint64(h.Sum(nil)[0])
					case 2:
						h := md5.New()
						for i := 0; i < len(body); i += 512 << 10 {
							_, _ = h.Write(body[i:min(i+512<<10, len(body))])
						}
						keep166 += uint64(h.Sum(nil)[0])
					case 3:
						n := 0
						for _, end := range cuts {
							d := sha256.Sum256(body[n:end])
							n = end
							keep166 += uint64(d[0])
						}
					}
				}
				fmt.Printf("LR166 %d %d %d %d %d %d %d\n", family, N, rep, arm, 7, len(cuts), time.Since(start).Nanoseconds())
			}
		}
	}
}
