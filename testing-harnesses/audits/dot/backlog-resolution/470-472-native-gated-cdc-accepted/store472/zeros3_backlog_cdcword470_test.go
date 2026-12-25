package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Exact per-byte state/decision: only four table values and their derived
// prefixes are reused when the next 32-bit word equals the previous one.
// No mask test, byte, or state transition is skipped.
func cdcScan458(p []byte, hash, mask uint64, mode int) (int, uint64) {
	if mode == 3 {
		return cdcScan(p, hash, mask)
	}
	if mode == 0 {
		return backlog470StockScan(p, hash, mask)
	}
	if mode == 2 {
		if len(p) < 256 {
			return backlog470StockScan(p, hash, mask)
		}
		w := binary.LittleEndian.Uint32(p)
		if w != binary.LittleEndian.Uint32(p[16:]) || w != binary.LittleEndian.Uint32(p[64:]) {
			return backlog470StockScan(p, hash, mask)
		}
	}
	var last uint32
	var t0, t1, t2, t3 uint64
	j := 0
	for ; j < len(p)-3; j += 4 {
		w := binary.LittleEndian.Uint32(p[j:])
		if j == 0 || w != last {
			t0 = gearTable[byte(w)]
			t1 = t0<<1 + gearTable[byte(w>>8)]
			t2 = t1<<1 + gearTable[byte(w>>16)]
			t3 = t2<<1 + gearTable[byte(w>>24)]
			last = w
		}
		h0 := hash<<1 + t0
		h1 := hash<<2 + t1
		h2 := hash<<3 + t2
		h3 := hash<<4 + t3
		if h0&mask == 0 {
			return j, h0
		}
		if h1&mask == 0 {
			return j + 1, h1
		}
		if h2&mask == 0 {
			return j + 2, h2
		}
		if h3&mask == 0 {
			return j + 3, h3
		}
		hash = h3
	}
	for ; j < len(p); j++ {
		hash = hash<<1 + gearTable[p[j]]
		if hash&mask == 0 {
			return j, hash
		}
	}
	return -1, hash
}
func cdcCut458(d []byte, i int, hash uint64, mode int) (int, int, uint64) {
	if mode == 3 {
		return cdcCut(d, i, hash)
	}
	if len(d) <= i {
		return 0, i, hash
	}
	if i < cdcMinChunkSize-cdcMaskLookback {
		if len(d) < cdcMinChunkSize {
			return 0, i, hash
		}
		i, hash = cdcMinChunkSize-cdcMaskLookback, 0
		for ; i < cdcMinChunkSize-1; i++ {
			hash = hash<<1 + gearTable[d[i]]
		}
	}
	if i < cdcTargetChunkSize-1 {
		end := min(len(d), cdcTargetChunkSize-1)
		j, h := cdcScan458(d[i:end], hash, cdcMaskS, mode)
		if j >= 0 {
			return i + j + 1, 0, 0
		}
		i, hash = end, h
	}
	j, h := cdcScan458(d[i:], hash, cdcMaskL, mode)
	if j >= 0 {
		return i + j + 1, 0, 0
	}
	if len(d) == cdcMaxChunkSize {
		return len(d), 0, 0
	}
	return 0, len(d), h
}
func TestBacklogCDCWord470Exact(t *testing.T) {
	rng := rand.New(rand.NewPCG(458, 151))
	for i := 0; i < 30000; i++ {
		n := rng.IntN(1100)
		p := make([]byte, n)
		period := 1 + rng.IntN(8)
		for j := range p {
			if i%3 == 0 && j >= period {
				p[j] = p[j%period]
			} else {
				p[j] = byte(rng.Uint32())
			}
		}
		mask := []uint64{cdcMaskS, cdcMaskL, 0, ^uint64(0), rng.Uint64()}[i%5]
		hash := rng.Uint64()
		a, b := backlog470StockScan(p, hash, mask)
		for mode := 1; mode <= 3; mode++ {
			c, d := cdcScan458(p, hash, mask, mode)
			if a != c || b != d {
				t.Fatal("exact index and full rolling state", i, mode, a, c, b, d)
			}
		}
	}
}
func cdc458Whole(p []byte, mode int) (int, uint64) {
	var cuts int
	var sum uint64
	for off := 0; off < len(p); {
		d := p[off:min(len(p), off+cdcMaxChunkSize)]
		n, _, h := cdcCut458(d, 0, 0, mode)
		if n == 0 {
			n = len(d)
		}
		off += n
		cuts++
		sum = sum*1099511628211 + uint64(off) + h
	}
	return cuts, sum
}
func cdc458Stream(t *testing.T, p []byte, mode int) {
	t.Helper()
	rng := rand.New(rand.NewPCG(458, 19))
	off := 0
	for off < len(p) {
		extent := min(len(p)-off, cdcMaxChunkSize)
		at1, at2 := 0, 0
		var h1, h2 uint64
		for end := min(extent, 1+rng.IntN(65536)); ; end = min(extent, end+1+rng.IntN(65536)) {
			d := p[off : off+end]
			a, x, h := cdcCut458(d, at1, h1, 0)
			b, y, k := cdcCut458(d, at2, h2, mode)
			if a != b || x != y || h != k {
				t.Fatal("stream exact", mode, off, end, a, b, x, y, h, k)
			}
			at1, at2, h1, h2 = x, y, h, k
			if a > 0 {
				off += a
				break
			}
			if end == extent {
				off += extent
				break
			}
		}
	}
}
func TestBacklogCDCWord470Actual(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	const size = 4 << 20
	r := rand.New(rand.NewPCG(458, 151))
	random := make([]byte, size)
	two := make([]byte, size)
	sparse := make([]byte, size)
	for i := range random {
		random[i] = byte(r.Uint32())
		two[i] = byte(r.Uint32() & 1)
	}
	for i := 0; i < len(sparse); i += 16381 {
		copy(sparse[i:], random[i:min(len(sparse), i+512)])
	}
	families := []struct {
		name string
		p    []byte
	}{{"zero", make([]byte, size)}, {"period2", bytes.Repeat([]byte{173, 92}, size/2)}, {"period4", bytes.Repeat([]byte{1, 173, 92, 45}, size/4)}, {"period5", bytes.Repeat([]byte{1, 2, 173, 92, 45}, size/5)}, {"two-symbol", two}, {"random", random}, {"sparse", sparse}}
	for _, p := range []struct{ name, path string }{{"Go", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"}, {"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		b, e := os.ReadFile(filepath.Join(root, p.path))
		if e != nil {
			t.Fatal(e)
		}
		families = append(families, struct {
			name string
			p    []byte
		}{p.name, b[:min(size, len(b))]})
	}
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			a, b := cdc458Whole(f.p, 0)
			for mode := 1; mode <= 3; mode++ {
				c, d := cdc458Whole(f.p, mode)
				if a != c || b != d {
					t.Fatal("whole boundary/state", mode)
				}
				cdc458Stream(t, f.p, mode)
			}
			for rep := 0; rep < 5; rep++ {
				for j := 0; j < 2; j++ {
					mode := []int{0, 3}[(rep+j)%2]
					at := time.Now()
					var sum uint64
					var cuts int
					for i := 0; i < 16; i++ {
						c, d := cdc458Whole(f.p, mode)
						cuts += c
						sum += d
					}
					w := time.Since(at)
					if cuts != 16*a || sum != 16*b {
						t.Fatal("same benchmark result")
					}
					t.Logf("family=%s mode=%d rep=%d bytes=%d cuts=%d wall=%s", f.name, mode, rep, len(f.p)*16, cuts, w)
				}
			}
		})
	}
}

func backlog470StockScan(p []byte, hash, mask uint64) (int, uint64) {
	j := 0
	for ; j < len(p)-3; j += 4 {
		g0, g1, g2, g3 := gearTable[p[j]], gearTable[p[j+1]], gearTable[p[j+2]], gearTable[p[j+3]]
		t1 := g0<<1 + g1
		t2 := t1<<1 + g2
		t3 := t2<<1 + g3
		h0 := hash<<1 + g0
		h1 := hash<<2 + t1
		h2 := hash<<3 + t2
		h3 := hash<<4 + t3
		if h0&mask == 0 {
			return j, h0
		}
		if h1&mask == 0 {
			return j + 1, h1
		}
		if h2&mask == 0 {
			return j + 2, h2
		}
		if h3&mask == 0 {
			return j + 3, h3
		}
		hash = h3
	}
	for ; j < len(p); j++ {
		hash = hash<<1 + gearTable[p[j]]
		if hash&mask == 0 {
			return j, hash
		}
	}
	return -1, hash
}

// Exercise the actual streaming reader, not only the cut function emulator.
type backlog470FragmentReader struct {
	r     *bytes.Reader
	steps []int
	i     int
}

func (f *backlog470FragmentReader) Read(p []byte) (int, error) {
	n := f.steps[f.i%len(f.steps)]
	f.i++
	return f.r.Read(p[:min(len(p), n)])
}
func TestBacklogCDCWord470NativeChunkerHoldout(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := []string{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "elf116-corpus/rg-14.1.1.elf", "dex111-corpus/calendar-24.dex", "arrays108/fixtures/ncep-air-hold-2-53.bin"}
	var data [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	for i, b := range data {
		var want [][32]byte
		var lens []int
		for off := 0; off < len(b); {
			d := b[off:min(len(b), off+cdcMaxChunkSize)]
			n, _, _ := cdcCut458(d, 0, 0, 0)
			if n == 0 {
				n = len(d)
			}
			want = append(want, sha256.Sum256(d[:n]))
			lens = append(lens, n)
			off += n
		}
		for _, steps := range [][]int{{1, 7, 31, 257, 4093, 65536}, {3, 79, 511, 16379}, {1 << 20}} {
			chunker := newCDCChunker(&backlog470FragmentReader{r: bytes.NewReader(b), steps: steps})
			idx := 0
			for {
				chunk, e := chunker.nextView()
				if e == io.EOF {
					break
				}
				if e != nil || idx >= len(want) || len(chunk) != lens[idx] || sha256.Sum256(chunk) != want[idx] {
					chunker.release()
					t.Fatal("actual fragmented reader mismatch", i, idx, e)
				}
				idx++
			}
			chunker.release()
			if idx != len(want) {
				t.Fatal("chunk count", i, idx, len(want))
			}
			t.Logf("holdout=%d bytes=%d exact_chunks=%d fragmentation=%v sha=%x", i, len(b), idx, steps, sha256.Sum256(b))
		}
	}
}
