package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func ma1519Histogram(b []byte, lanes int) [256]uint32 {
	var h [256]uint32
	switch lanes {
	case 1:
		for _, c := range b {
			h[c]++
		}
	case 2:
		var g [256]uint32
		i := 0
		for ; i+2 <= len(b); i += 2 {
			_ = b[i+1]
			h[b[i]]++
			g[b[i+1]]++
		}
		for _, c := range b[i:] {
			h[c]++
		}
		for k, x := range g {
			h[k] += x
		}
	case 4:
		var g, j, v [256]uint32
		i := 0
		for ; i+4 <= len(b); i += 4 {
			_ = b[i+3]
			h[b[i]]++
			g[b[i+1]]++
			j[b[i+2]]++
			v[b[i+3]]++
		}
		for _, c := range b[i:] {
			h[c]++
		}
		for k := range h {
			h[k] += g[k] + j[k] + v[k]
		}
	default:
		panic("lanes")
	}
	return h
}
func ma1519Decision(b []byte, lanes int) bool {
	if len(b) < 512 {
		return true
	}
	h := ma1519Histogram(b, lanes)
	n := float64(len(b))
	var bitsTotal float64
	for _, k := range h {
		if k > 0 {
			bitsTotal -= float64(k) * math.Log2(float64(k)/n)
		}
	}
	return bitsTotal/n < 7.9
}

type ma1519Sample struct {
	shape string
	b     []byte
}

func ma1519Samples(t testing.TB) []ma1519Sample {
	w := os.Getenv("MA1519_WORKSPACE")
	text, e := os.ReadFile(filepath.Join(w, "recovery-df7172/src/zeros3.go"))
	mustOKTB(t, e)
	opaque, e := os.ReadFile(filepath.Join(w, "ma1510/corpus/ffmpeg-7.1.6.tar.xz"))
	mustOKTB(t, e)
	var cases []ma1519Sample
	for _, n := range []int{512, 4093, 16387, 65531, 65536} {
		cases = append(cases, ma1519Sample{fmt.Sprintf("source%d", n), text[8252 : 8252+n]})
		cases = append(cases, ma1519Sample{fmt.Sprintf("archive%d", n), opaque[112821 : 112821+n]})
		cases = append(cases, ma1519Sample{fmt.Sprintf("periodic%d", n), make([]byte, n)})
	}
	return cases
}
func TestMA1519ExactParallelHistogram(t *testing.T) {
	n := 0
	for _, r := range ma1519Samples(t) {
		for i := range 7 {
			q := r.b[i:min(len(r.b), len(r.b)-i+1)]
			if len(q) < 1 {
				continue
			}
			ref := ma1519Histogram(q, 1)
			for _, l := range []int{2, 4} {
				if ref != ma1519Histogram(q, l) || lzrcWorthTrying(q) != ma1519Decision(q, l) {
					t.Fatal("counts or entropy admission changed", r.shape, i, l)
				}
				n++
			}
		}
	}
	t.Logf("MA1519 exact comparisons=%d", n)
}

var ma1519Accept bool

func BenchmarkMA1519NativeEntropyHistogram(b *testing.B) {
	for _, r := range ma1519Samples(b) {
		for _, l := range []int{0, 2, 4} {
			b.Run(fmt.Sprintf("%s/lanes%d", r.shape, l), func(b *testing.B) {
				b.SetBytes(int64(len(r.b)))
				b.ReportAllocs()
				if l == 0 {
					for b.Loop() {
						ma1519Accept = lzrcWorthTrying(r.b)
					}
				} else {
					for b.Loop() {
						ma1519Accept = ma1519Decision(r.b, l)
					}
				}
			})
		}
	}
}
