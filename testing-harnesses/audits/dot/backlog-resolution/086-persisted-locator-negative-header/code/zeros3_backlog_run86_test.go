package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

// Read-only derived header prototype: never replaces native row verification.
// A missing mask bit returns an empty matching span, not an insertion position.
// All native span consumers interpret an empty span only by equality of bounds.
type run86Header struct {
	r                   *locRun
	words               []uint64
	mode                int
	words32             []uint32
	maskShift           uint
	startMask, maskBits uint32
}

func run86Bits(fp uint16, mode int) uint32 {
	switch mode {
	case 1:
		return 1 << uint(fp>>12)
	case 2:
		return 1 << uint(fp>>11)
	default:
		return 1<<uint(fp>>11) | 1<<uint(fp&31)
	}
}
func makeRun86(r *locRun, mode int) *run86Header {
	h := &run86Header{r: r, mode: mode}
	if mode == 4 {
		h.maskShift = uint(bits.Len32(uint32(r.count)))
		available := 32 - h.maskShift
		if available < 4 {
			return h
		}
		h.maskBits = uint32(1) << uint(bits.Len(uint(available))-1)
		h.startMask = (uint32(1) << h.maskShift) - 1
		h.words32 = make([]uint32, len(r.tbl))
		for b := 0; b < len(r.tbl)-1; b++ {
			lo, end := r.tbl[b], r.tbl[b+1]
			var mask uint32
			for _, fp := range r.fps[lo:end] {
				mask |= 1 << uint(uint32(fp)&(h.maskBits-1))
			}
			h.words32[b] = lo | mask<<h.maskShift
		}
		h.words32[len(h.words32)-1] = uint32(r.count)
		return h
	}
	h.words = make([]uint64, len(r.tbl))
	for b := 0; b < len(r.tbl)-1; b++ {
		lo, end := r.tbl[b], r.tbl[b+1]
		var mask uint32
		for _, fp := range r.fps[lo:end] {
			mask |= run86Bits(fp, mode)
		}
		if mode == 1 {
			h.words[b] = uint64(lo) | uint64(min(end-lo, 65535))<<32 | uint64(mask)<<48
		} else {
			h.words[b] = uint64(lo) | uint64(mask)<<32
		}
	}
	h.words[len(h.words)-1] = uint64(r.tbl[len(r.tbl)-1])
	return h
}
func (h *run86Header) span(sum *[32]byte) (lo, hi uint32) {
	b, fp := locRunSplit(sum, h.r.nb)
	if h.mode == 4 {
		if h.words32 == nil {
			return h.r.span(sum)
		}
		w := h.words32[b]
		if w>>h.maskShift&(1<<uint(uint32(fp)&(h.maskBits-1))) == 0 {
			return 0, 0
		}
		return h.r.spanIn(w&h.startMask, h.words32[b+1]&h.startMask, fp)
	}
	w := h.words[b]
	mask := uint32(w >> 32)
	if h.mode == 1 {
		mask = uint32(w >> 48)
	}
	bits := run86Bits(fp, h.mode)
	if mask&bits != bits {
		return 0, 0
	}
	lo = uint32(w)
	if h.mode == 1 && uint16(w>>32) != 65535 {
		hi = lo + uint32(uint16(w>>32))
	} else {
		hi = uint32(h.words[b+1])
	}
	return h.r.spanIn(lo, hi, fp)
}
func (h *run86Header) spanN(sums []*[32]byte, lo, hi []uint32) {
	var fps [locBatch]uint16
	for k, sum := range sums {
		b, fp := locRunSplit(sum, h.r.nb)
		if h.mode == 4 {
			if h.words32 == nil {
				lo[k], hi[k], fps[k] = h.r.tbl[b], h.r.tbl[b+1], fp
				continue
			}
			w := h.words32[b]
			if w>>h.maskShift&(1<<uint(uint32(fp)&(h.maskBits-1))) == 0 {
				lo[k], hi[k] = 0, 0
				continue
			}
			lo[k], hi[k], fps[k] = w&h.startMask, h.words32[b+1]&h.startMask, fp
			continue
		}
		w := h.words[b]
		mask := uint32(w >> 32)
		if h.mode == 1 {
			mask = uint32(w >> 48)
		}
		bits := run86Bits(fp, h.mode)
		if mask&bits != bits {
			lo[k], hi[k] = 0, 0
			continue
		}
		lo[k] = uint32(w)
		fps[k] = fp
		if h.mode == 1 && uint16(w>>32) != 65535 {
			hi[k] = lo[k] + uint32(uint16(w>>32))
		} else {
			hi[k] = uint32(h.words[b+1])
		}
	}
	for k := range sums {
		if lo[k] != hi[k] {
			lo[k], hi[k] = h.r.spanIn(lo[k], hi[k], fps[k])
		}
	}
}
func run86CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func run86Synthetic(n int) (*locRun, []uint64) {
	rng := rand.New(rand.NewPCG(86, 63))
	keys := make([]uint64, n)
	for i := range keys {
		keys[i] = rng.Uint64()
	}
	slices.Sort(keys)
	nb := locRunBucketBits(n)
	r := &locRun{count: n, distinct: n, nb: nb, tbl: make([]uint32, 1<<nb+1), fps: make([]uint16, n)}
	for i, k := range keys {
		bucket := k >> (64 - nb)
		r.tbl[bucket+1]++
		r.fps[i] = uint16(k << nb >> 48)
	}
	for b := 1; b < len(r.tbl); b++ {
		r.tbl[b] += r.tbl[b-1]
	}
	return r, keys
}
func run86Queries(keys []uint64, n int, hitEvery int) [][32]byte {
	rng := rand.New(rand.NewPCG(63, uint64(hitEvery+1)))
	q := make([][32]byte, n)
	for i := range q {
		x := rng.Uint64()
		if hitEvery > 0 && i%hitEvery == 0 {
			x = keys[rng.IntN(len(keys))]
		}
		binary.BigEndian.PutUint64(q[i][:8], x)
		binary.BigEndian.PutUint64(q[i][8:16], rng.Uint64())
	}
	return q
}
func run86Panel(t *testing.T, r *locRun, keys []uint64) {
	t.Helper()
	hs := make([]*run86Header, 5)
	for mode := 1; mode < 5; mode++ {
		at := time.Now()
		hs[mode] = makeRun86(r, mode)
		extra := len(r.tbl) * 4
		size := len(hs[mode].words) * 8
		if mode == 4 {
			extra = 0
			size = len(hs[mode].words32) * 4
		}
		t.Logf("mode=%d rows=%d buckets=%d derived_bytes=%d build_wall=%s projected_net_table_extra=%d embedded_mask_bits=%d", mode, r.count, len(r.tbl)-1, size, time.Since(at), extra, hs[mode].maskBits)
	}
	for _, hit := range []int{0, 10, 5, 2, 1} {
		t.Run(fmt.Sprintf("hitEvery%d", hit), func(t *testing.T) {
			q := run86Queries(keys, 600000, hit)
			// Check every native fingerprint span. Values of empty insertion positions
			// are not used by the callers; every nonempty span is identical.
			for _, p := range q {
				a, b := r.span(&p)
				for mode := 1; mode < 5; mode++ {
					c, d := hs[mode].span(&p)
					if (a == b) != (c == d) || a != b && (a != c || b != d) {
						t.Fatal("matching native span differs")
					}
				}
			}
			for trial := 0; trial < 3; trial++ {
				for j := 0; j < 5; j++ {
					mode := (trial + j) % 5
					runtime.GC()
					at, cpu := time.Now(), run86CPU()
					var n uint64
					if mode == 0 {
						for i := range q {
							a, b := r.span(&q[i])
							n += uint64(b - a)
						}
					} else {
						for i := range q {
							a, b := hs[mode].span(&q[i])
							n += uint64(b - a)
						}
					}
					t.Logf("scalar trial=%d mode=%d queries=%d matched_fp_rows=%d elapsed=%s cpu=%s", trial, mode, len(q), n, time.Since(at), run86CPU()-cpu)
				}
			}
			var ptrs [locBatch]*[32]byte
			var lo, hi [locBatch]uint32
			var wantLo, wantHi [locBatch]uint32
			for off := 0; off < len(q); off += locBatch {
				n := min(locBatch, len(q)-off)
				for k := range n {
					ptrs[k] = &q[off+k]
				}
				r.spanN(ptrs[:n], wantLo[:n], wantHi[:n])
				for mode := 1; mode < 5; mode++ {
					hs[mode].spanN(ptrs[:n], lo[:n], hi[:n])
					for k := range n {
						a, b := wantLo[k], wantHi[k]
						c, d := lo[k], hi[k]
						if (a == b) != (c == d) || a != b && (a != c || b != d) {
							t.Fatal("batch exact span differs")
						}
					}
				}
			}

			for trial := 0; trial < 3; trial++ {
				for j := 0; j < 5; j++ {
					mode := (trial + j) % 5
					runtime.GC()
					at, cpu := time.Now(), run86CPU()
					var count uint64
					for off := 0; off < len(q); off += locBatch {
						n := min(locBatch, len(q)-off)
						for k := range n {
							ptrs[k] = &q[off+k]
						}
						if mode == 0 {
							r.spanN(ptrs[:n], lo[:n], hi[:n])
						} else {
							hs[mode].spanN(ptrs[:n], lo[:n], hi[:n])
						}
						for k := range n {
							count += uint64(hi[k] - lo[k])
						}
					}
					t.Logf("batch trial=%d mode=%d queries=%d matched_fp_rows=%d elapsed=%s cpu=%s", trial, mode, len(q), count, time.Since(at), run86CPU()-cpu)
				}
			}
			for mode := 1; mode < 5; mode++ {
				skip := 0
				for i := range q {
					b, fp := locRunSplit(&q[i], r.nb)
					if mode == 4 {
						h := hs[mode]
						if h.words32 != nil && h.words32[b]>>h.maskShift&(1<<uint(uint32(fp)&(h.maskBits-1))) == 0 {
							skip++
						}
						continue
					}
					w := hs[mode].words[b]
					m := uint32(w >> 32)
					if mode == 1 {
						m = uint32(w >> 48)
					}
					v := run86Bits(fp, mode)
					if m&v != v {
						skip++
					}
				}
				t.Logf("observed mask skips mode=%d fraction=%.5f", mode, float64(skip)/float64(len(q)))
			}
		})
	}
}
func TestBacklogRun86Synthetic(t *testing.T) {
	for _, n := range []int{2000000, 12000000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) { r, k := run86Synthetic(n); run86Panel(t, r, k) })
	}
}
func TestBacklogRun86RealNative(t *testing.T) {
	root := os.Getenv("ZEROS3_RUN86_ROOT")
	if root == "" {
		t.Fatal("actual source root missing")
	}
	data, e := os.ReadFile(filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const target = 220000
	b, e := s.newPackBuilder(tierHot, nil, target)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	for off := 0; off+64 <= len(data) && b.Records() < target; off += 64 {
		q := data[off : off+64]
		d := sha256.Sum256(q)
		if seen[d] {
			continue
		}
		seen[d] = true
		b.Add(d, q)
	}
	staged, entries, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPack(tierHot, staged, entries)
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(info.path)
	if e != nil {
		t.Fatal(e)
	}
	id, e := readPackIndexIdentity(f, info.size)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	recs := make([]locRec, len(entries))
	for i := range entries {
		recs[i] = mkLocRec(&entries[i], 0, tierHot)
	}
	ix := buildLocIndex(recs, func(*locRec, *locRec) { t.Fatal("unexpected clash") })
	dir := t.TempDir()
	var stats locRunStats
	w, e := newLocRunWriter(dir, len(ix.recs))
	if e != nil {
		t.Fatal(e)
	}
	for i := range ix.recs {
		if e = w.add(&ix.recs[i]); e != nil {
			t.Fatal(e)
		}
	}
	w.packs = []locRunPack{{info: info, indexCRC: id.indexCRC, rows: len(ix.recs)}}
	run, e := w.finish(dir, "r0000000000000001.zlr", &stats)
	if e != nil {
		t.Fatal(e)
	}
	_ = run
	reopened, e := openLocRun(dir, "r0000000000000001.zlr", &stats)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.f.Close()
	keys := make([]uint64, len(ix.recs))
	for i := range ix.recs {
		keys[i] = binary.BigEndian.Uint64(ix.recs[i].sum[:8])
		if i%1000 == 0 {
			var got locRec
			if e = reopened.readRow(uint32(i), &got); e != nil || !bytes.Equal(got.sum[:], ix.recs[i].sum[:]) || got.loc() != ix.recs[i].loc() {
				t.Fatal("actual run row differs", e)
			}
			p, e := s.casRead(got.sum)
			if e != nil || sha256.Sum256(p) != got.sum {
				t.Fatal("actual published pack bytes differ", e)
			}
		}
	}
	t.Logf("actual published native pack bytes=%d persisted run rows=%d", info.size, reopened.count)
	run86Panel(t, reopened, keys)
}
