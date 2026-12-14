package cdc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
)

func TestStableRunState(t *testing.T) {
	rand := rand.New(rand.NewPCG(3389, 899))
	masks := []uint64{0, 1, 15, 255, cdcMaskL, cdcMaskS, 0x7ffff, ^uint64(0)}
	buf := make([]byte, 1537)
	count := 0
	for v := range 256 {
		for n := range 145 {
			for i := range buf {
				if i < n {
					buf[i] = byte(v)
				} else {
					buf[i] = byte(rand.Uint64())
				}
			}
			for _, length := range []int{n, min(n+67, len(buf)), len(buf)} {
				h := rand.Uint64()
				for _, mask := range masks {
					q, x := cdcScan(buf[:length], h, mask)
					for _, scan := range []scanner{prefixGate, eachKiB} {
						got, y := scan(buf[:length], h, mask)
						if got != q || y != x {
							t.Fatalf("byte=%d run=%d length=%d seed=%x mask=%x expected %d/%x got %d/%x", v, n, length, h, mask, q, x, got, y)
						}
						count++
					}
				}
			}
		}
	}
	t.Logf("LR900 exact scan-and-state cases=%d", count)
}

func shapes(tb testing.TB) []struct {
	name string
	body []byte
} {
	tb.Helper()
	n := 4 << 20
	rand := rand.New(rand.NewPCG(999, 88))
	noise := make([]byte, n)
	for i := range noise {
		noise[i] = byte(rand.Uint64())
	}
	mix := bytes.Clone(noise)
	for i := 65511; i+32768 < n; i += 71331 {
		clear(mix[i : i+32768])
	}
	shapes := []struct {
		name string
		body []byte
	}{
		{"zeros", make([]byte, n)}, {"spaces", bytes.Repeat([]byte{' '}, n)}, {"ff", bytes.Repeat([]byte{255}, n)},
		{"random", noise}, {"mixed", mix},
	}
	for _, name := range []string{"curl", "compiler", "sqlite"} {
		file := os.Getenv("LR900_" + name)
		body, e := os.ReadFile(file)
		if e != nil {
			tb.Fatal(e)
		}
		if len(body) > n {
			body = body[:n]
		}
		tb.Logf("LR900 corpus %s bytes=%d sha256=%x", name, len(body), sha256.Sum256(body))
		shapes = append(shapes, struct {
			name string
			body []byte
		}{name, body})
	}
	return shapes
}

type cutter func([]byte, int, uint64) (int, int, uint64)

func stream(body []byte, limit int, cut cutter) ([32]byte, int) {
	var offsets []byte
	total := 0
	for at := 0; at < len(body); {
		i, h := 0, uint64(0)
		maxEnd := min(len(body)-at, cdcMaxChunkSize)
		for end := min(limit, maxEnd); ; end = min(end+limit, maxEnd) {
			n, next, nh := cut(body[at:at+end], i, h)
			if n == 0 && end == maxEnd {
				n = end
			}
			if n != 0 {
				at += n
				offsets = binary.LittleEndian.AppendUint64(offsets, uint64(at))
				total++
				break
			}
			i, h = next, nh
		}
	}
	return sha256.Sum256(offsets), total
}
func with(s scanner) cutter {
	return func(d []byte, i int, h uint64) (int, int, uint64) { return cdcCutUsing(s, d, i, h) }
}
func runCoverage(d []byte) (int, int, int) {
	sizes := []int{16, 32, 80}
	var n [3]int
	for left := 0; left < len(d); {
		right := left + 1
		for right < len(d) && d[right] == d[left] {
			right++
		}
		for i, size := range sizes {
			if right-left >= size {
				n[i] += right - left
			}
		}
		left = right
	}
	return n[0], n[1], n[2]
}

func TestFrozenStreamingBoundaries(t *testing.T) {
	for _, x := range shapes(t) {
		a, b, c := runCoverage(x.body)
		probes, hits := 0, 0
		measured := with(func(p []byte, h, mask uint64) (int, uint64) {
			if len(p) >= 80 && mask>>16 == 0 {
				probes++
				if bytes.Count(p[:32], p[:1]) == 32 {
					hits++
				}
			}
			return prefixGate(p, h, mask)
		})
		_, _ = stream(x.body, cdcMaxChunkSize, measured)
		t.Logf("LR900 repeat geometry corpus=%s bytes=%d repeated16=%d repeated32=%d repeated80=%d eligible_phases=%d prefix_hits=%d", x.name, len(x.body), a, b, c, probes, hits)
		want, n := stream(x.body, cdcMaxChunkSize, cdcCut)
		for _, step := range []int{37, 4096, 65536, cdcMaxChunkSize} {
			for arm, cut := range []cutter{cdcCut, with(prefixGate), with(eachKiB)} {
				got, count := stream(x.body, step, cut)
				if got != want || count != n {
					t.Fatalf("%s step=%d arm=%d chunks=%d/%d digest=%x/%x", x.name, step, arm, count, n, got, want)
				}
			}
		}
		t.Logf("LR900 exact streaming corpus=%s chunks=%d offsets=%x", x.name, n, want)
	}
}

var sink int

func BenchmarkFrozenBoundary(b *testing.B) {
	for _, x := range shapes(b) {
		for arm, c := range []cutter{cdcCut, with(prefixGate), with(eachKiB), with(cdcScan), cdcCut} {
			b.Run(fmt.Sprintf("%s/arm=%d", x.name, arm), func(b *testing.B) {
				b.SetBytes(int64(len(x.body)))
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					nChunks := 0
					for off := 0; off < len(x.body); {
						data := x.body[off:min(off+cdcMaxChunkSize, len(x.body))]
						n, _, _ := c(data, 0, 0)
						if n <= 0 {
							n = len(data)
						}
						off += n
						nChunks++
					}
					sink = nChunks
				}
			})
		}
	}
}
