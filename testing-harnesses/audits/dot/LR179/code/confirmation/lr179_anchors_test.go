package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

type lr179Lane struct {
	strong, light []int
	tooDense      bool
}
type lr179Piece struct {
	end    int
	digest [32]byte
}

func lr179Stock(body []byte) []int {
	var out []int
	for pos := 0; pos < len(body); {
		part := body[pos:min(pos+cdcMaxChunkSize, len(body))]
		pos += findCDCBoundary(part, pos+len(part) == len(body))
		out = append(out, pos)
	}
	return out
}

func lr179Stream(body []byte) []lr179Piece {
	c := newCDCChunker(bytes.NewReader(body))
	defer c.release()
	var out []lr179Piece
	pos := 0
	for {
		b, e := c.nextView()
		if e == io.EOF {
			return out
		}
		if e != nil {
			panic(e)
		}
		pos += len(b)
		out = append(out, lr179Piece{pos, sha256.Sum256(b)})
	}
}

// The 16 preceding bytes are only a warmup; candidates before the shard
// start never leak into its output. Overflow falls back to the exact native
// scanner for the whole request, rather than dropping a potentially selected cut.
func lr179Anchors(body []byte, workers, shard, perMaskCap int) ([]int, int, int, bool) {
	n := (len(body) + shard - 1) / shard
	out := make([]lr179Lane, n)
	var wg sync.WaitGroup
	for k := 0; k < min(n, workers); k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := k; i < n; i += workers {
				start, end := i*shard, min((i+1)*shard, len(body))
				l := &out[i]
				var hash uint64
				for j := max(0, start-cdcMaskLookback); j < end; j++ {
					hash = (hash << 1) + gearTable[body[j]]
					if j < start {
						continue
					}
					if hash&cdcMaskS == 0 {
						l.strong = append(l.strong, j)
					}
					if hash&cdcMaskL == 0 {
						l.light = append(l.light, j)
					}
					if len(l.strong) > perMaskCap || len(l.light) > perMaskCap {
						l.tooDense = true
						break
					}
				}
			}
		}()
	}
	wg.Wait()
	var strong, light []int
	for _, l := range out {
		if l.tooDense {
			return lr179Stock(body), 0, 0, false
		}
		strong = append(strong, l.strong...)
		light = append(light, l.light...)
	}
	var result []int
	for pos := 0; pos < len(body); {
		end := min(pos+cdcMaxChunkSize, len(body))
		atLeast := pos + cdcMinChunkSize - 1
		change := min(pos+cdcTargetChunkSize-1, end)
		cut := end
		if q := sort.SearchInts(strong, atLeast); q < len(strong) && strong[q] < change {
			cut = strong[q] + 1
		} else if q := sort.SearchInts(light, max(change, atLeast)); q < len(light) && light[q] < end {
			cut = light[q] + 1
		}
		result = append(result, cut)
		pos = cut
	}
	return result, len(strong), len(light), true
}

func lr179Hash(body []byte, ends []int, workers int) []lr179Piece {
	out := make([]lr179Piece, len(ends))
	if workers == 1 {
		for i, end := range ends {
			start := 0
			if i > 0 {
				start = ends[i-1]
			}
			out[i] = lr179Piece{end, sha256.Sum256(body[start:end])}
		}
		return out
	}
	var wg sync.WaitGroup
	for k := 0; k < min(len(out), workers); k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := k; i < len(out); i += workers {
				start := 0
				if i > 0 {
					start = ends[i-1]
				}
				end := ends[i]
				out[i] = lr179Piece{end, sha256.Sum256(body[start:end])}
			}
		}()
	}
	wg.Wait()
	return out
}

func lr179CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestLR179AnchorsExact(t *testing.T) {
	b := make([]byte, 2<<20)
	r := rand.New(rand.NewSource(179))
	_, _ = r.Read(b)
	for _, n := range []int{0, 1, 15, 16, cdcMinChunkSize - 1, cdcMinChunkSize, cdcMinChunkSize + 1, cdcTargetChunkSize - 1, cdcTargetChunkSize, cdcMaxChunkSize - 1, cdcMaxChunkSize, cdcMaxChunkSize + 1, 699711, len(b)} {
		for _, s := range []int{16 << 10, 63 << 10, 1 << 20} {
			for _, c := range []int{1, 8192} {
				want := lr179Stock(b[:n])
				got, _, _, _ := lr179Anchors(b[:n], 4, s, c)
				if !reflect.DeepEqual(want, got) {
					t.Fatal(n, s, c, "positions")
				}
			}
		}
	}
}

func TestLR179PairedNativeScan(t *testing.T) {
	const n = 12 << 20
	body := make([]byte, n)
	r := rand.New(rand.NewSource(1799))
	_, _ = r.Read(body)
	rep := func(b []byte) []byte {
		out := make([]byte, n)
		for at := 0; at < n; at += len(b) {
			copy(out[at:], b)
		}
		return out
	}
	src, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	bin, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "bin", "go"))
	if e != nil {
		t.Fatal(e)
	}
	mix := bytes.Clone(body)
	for i := 0; i < len(mix); i += 52813 {
		copy(mix[i:], src[:14500])
	}
	for i, b := range [][]byte{body, rep([]byte("archive scanner verification object metadata sharing\n")), rep(src), rep(bin), mix} {
		want := lr179Stream(b)
		fmt.Printf("LR179 Corpus %d %d %x %d\n", i, len(b), sha256.Sum256(b), len(want))
		base := lr179Stock(b)
		a, s, l, good := lr179Anchors(b, 4, 1<<20, 8192)
		if !reflect.DeepEqual(base, a) {
			t.Fatal(i, "anchor geometry")
		}
		fmt.Printf("LR179 Geometry %d %d %d %t\n", i, s, l, good)
		for round := 0; round < 5; round++ {
			for q := 0; q < 7; q++ {
				arm := (round + q) % 7
				var got []lr179Piece
				before := lr179CPU()
				at := time.Now()
				switch arm {
				case 0, 2:
					got = lr179Stream(b)
				case 1:
					got = lr179Hash(b, lr179Stock(b), 1)
				case 6:
					got = lr179Hash(b, lr179Stock(b), 4)
				default:
					workers := 1 << (arm - 3)
					ends, _, _, _ := lr179Anchors(b, workers, 1<<20, 8192)
					got = lr179Hash(b, ends, workers)
				}
				wall := time.Since(at).Nanoseconds()
				cpu := lr179CPU() - before
				if !reflect.DeepEqual(want, got) {
					t.Fatal(i, round, arm, "digest and offsets")
				}
				fmt.Printf("LR179 %d %d %d %d %d\n", i, round, arm, wall, cpu)
			}
		}
	}
}
func lr179Input(b []byte) []byte { return b }
