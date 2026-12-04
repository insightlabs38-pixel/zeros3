//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The front ends are optional snapshot-local hints, not digest identities.
// Every selected run uses the stock full-digest lookup, including fallback.
type lr3Route interface {
	candidates(*[32]byte) uint16
	payloadBytes() int
}

type lr3Merged struct {
	prefix uint
	table  []uint32
	keys   []uint16 // 12-bit projected digest suffix, then four-bit run ID
}

func lr3Prefix(runs []*locIndex) uint {
	p := uint(18)
	for _, ix := range runs {
		p = min(p, ix.run.run.nb)
	}
	return p
}

// Existing run metadata already gives nb+16 leading digest bits. Projecting
// these yields the same value as asking the full digest; no metadata rows or
// payloads are loaded to construct this in-memory view.
func lr3Projected(r *locRun, bucket uint32, fp uint16, prefix uint) uint64 {
	return (uint64(bucket)<<16 | uint64(fp)) >> (r.nb - prefix)
}

func lr3BuildMerged(runs []*locIndex) *lr3Merged {
	p := lr3Prefix(runs)
	n := 0
	for _, ix := range runs {
		n += len(ix.run.run.fps)
	}
	view := &lr3Merged{prefix: p, table: make([]uint32, 1<<p+1), keys: make([]uint16, 0, n)}
	for b := uint32(0); b < 1<<p; b++ {
		lo := len(view.keys)
		view.table[b] = uint32(lo)
		for runID, ix := range runs {
			r := ix.run.run
			shift := r.nb - p
			for k := b << shift; k < (b+1)<<shift; k++ {
				for _, fp := range r.fps[r.tbl[k]:r.tbl[k+1]] {
					tag := uint16(lr3Projected(r, k, fp, p)) & 0xfff0
					view.keys = append(view.keys, tag|uint16(runID))
				}
			}
		}
		slices.Sort(view.keys[lo:])
	}
	view.table[len(view.table)-1] = uint32(len(view.keys))
	return view
}

func (v *lr3Merged) candidates(sum *[32]byte) uint16 {
	b, fp := locRunSplit(sum, v.prefix)
	tag := fp & 0xfff0
	keys := v.keys[v.table[b]:v.table[b+1]]
	at, _ := slices.BinarySearch(keys, tag)
	var mask uint16
	for _, k := range keys[at:] {
		if k&0xfff0 != tag {
			break
		}
		mask |= 1 << (k & 15)
	}
	return mask
}

func (v *lr3Merged) payloadBytes() int { return 4*cap(v.table) + 2*cap(v.keys) }

// Per-run Bloom bits are transposed into 16-bit cells. Four probes stay in
// one 32-byte block and bitwise-AND checks every covered run in parallel.
// This is an original blocked-filter implementation, not ZOR or Ribbon.
type lr3Bloom struct {
	prefix uint
	cells  []uint16
}

func lr3Hash(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

func (v *lr3Bloom) indices(normal uint64) (int, uint, uint) {
	h := lr3Hash(normal + 0x9e3779b97f4a7c15)
	hi, _ := bits.Mul64(h, uint64(len(v.cells)/16))
	return int(hi) * 16, uint(h) & 15, (uint(h)>>4)&15 | 1
}

func lr3BuildBloom(runs []*locIndex) *lr3Bloom {
	p := lr3Prefix(runs)
	top := 0
	for _, ix := range runs {
		top = max(top, len(ix.run.run.fps))
	}
	view := &lr3Bloom{p, make([]uint16, ((top*8+15)/16)*16)}
	for id, ix := range runs {
		r := ix.run.run
		flag := uint16(1) << id
		for b := range len(r.tbl) - 1 {
			for _, fp := range r.fps[r.tbl[b]:r.tbl[b+1]] {
				off, a, step := view.indices(lr3Projected(r, uint32(b), fp, p))
				for i := uint(0); i < 4; i++ {
					view.cells[off+int((a+i*step)&15)] |= flag
				}
			}
		}
	}
	return view
}

func (v *lr3Bloom) candidates(sum *[32]byte) uint16 {
	b, fp := locRunSplit(sum, v.prefix)
	o, a, step := v.indices(uint64(b)<<16 | uint64(fp))
	c := v.cells[o : o+16]
	return c[a] & c[(a+step)&15] & c[(a+2*step)&15] & c[(a+3*step)&15]
}

func (v *lr3Bloom) payloadBytes() int { return 2 * cap(v.cells) }

func lr3Best(st *packState, prefixLen int, route lr3Route, sum *[32]byte) *locRec {
	var best *locRec
	for m := route.candidates(sum); m != 0; m &= m - 1 {
		if r := st.find(st.levels[bits.TrailingZeros16(m)], sum); r != nil && (best == nil || r.tier() < best.tier()) {
			best = r
			if r.tier() == tierHot {
				return r
			}
		}
	}
	for _, ix := range st.levels[prefixLen:] {
		if r := st.find(ix, sum); r != nil && (best == nil || r.tier() < best.tier()) {
			best = r
			if r.tier() == tierHot {
				return r
			}
		}
	}
	return best
}

func lr3States(tb testing.TB, count, runLimit int) (*packState, int) {
	tb.Helper()
	// Use the MA4 native sealed-fixture helper, including exact repeated
	// chunks, so st.find still uses real files, checksums and a native cache.
	_, st, _ := ma4Runs(tb, count, 256, runLimit, true)
	if len(st.levels) > 16 {
		tb.Fatalf("test constructed %d runs; 16 maximum", len(st.levels))
	}
	return st, len(st.levels)
}

func TestLR3RunRouting(t *testing.T) {
	for _, batch := range []int{1024, 4096, 8192} {
		st, n := lr3States(t, 8192, batch)
		merged, bloom := lr3BuildMerged(st.levels), lr3BuildBloom(st.levels)
		old := st
		gone := make([]uint64, (len(st.packs)+63)/64)
		gone[0] |= 1 // change retention while keeping the immutable run prefix
		st = &packState{packs: st.packs, levels: slices.Clone(st.levels), gone: gone}
		e := packEntry{logical: 96, stored: 96, off: packHeaderSize + packRecordHeaderSize}
		e.sha = df14Digest(90000)
		r := mkLocRec(&e, 0, tierHot)
		st.levels = append(st.levels, buildLocIndexF([]locRec{r}, func(_, _ *locRec) {}, true))
		st.gone = nil // check uncovered resident contribution, then retirement separately
		retired := &packState{packs: old.packs, levels: old.levels, gone: gone}
		for _, state := range []*packState{old, st, retired} {
			for i := range 16385 {
				if i == 16384 {
					i = 90000
				}
				sum := df14Digest(i)
				want := state.best(&sum)
				for _, candidate := range []lr3Route{merged, bloom} {
					got := lr3Best(state, n, candidate, &sum)
					if (want == nil) != (got == nil) || want != nil && *want != *got {
						t.Fatalf("batch %d, key %d, %T disagrees", batch, i, candidate)
					}
				}
			}
		}
	}
}

func lr3Queries(n, hit int) [][32]byte {
	q := make([][32]byte, 65536)
	for i := range q {
		v := int(lr3Hash(uint64(i)) % uint64(n))
		if i%100 >= hit {
			v += n + i
		}
		q[i] = df14Digest(v)
	}
	return q
}

var lr3Sink uint32

func BenchmarkLR3Routing(b *testing.B) {
	lr3Bench(b, 98304, []int{6656, 24576, 49152, 196608}, "dev")
}

func BenchmarkLR3Holdout(b *testing.B) {
	lr3Bench(b, 786432, []int{56000, 210000}, "scale")
}

func lr3Bench(b *testing.B, n int, limits []int, panel string) {
	for _, runLimit := range limits {
		st, prefix := lr3States(b, n, runLimit)
		merged, bloom := lr3BuildMerged(st.levels), lr3BuildBloom(st.levels)
		b.Run(fmt.Sprintf("%s-runs-%d", panel, prefix), func(b *testing.B) {
			for _, hit := range []int{0, 30, 100} {
				q := lr3Queries(n, hit)
				if panel == "scale" {
					for i := range q {
						want := st.best(&q[i])
						for _, route := range []lr3Route{merged, bloom} {
							got := lr3Best(st, prefix, route, &q[i])
							if (want == nil) != (got == nil) || want != nil && *want != *got {
								b.Fatalf("holdout exact comparison failed: %T at %d", route, i)
							}
						}
					}
				}
				configs := []struct {
					label string
					route lr3Route
				}{{"native", nil}, {"merged", merged}, {"blocked", bloom}}
				if os.Getenv("LR3_REVERSE") == "1" {
					slices.Reverse(configs)
				}
				for _, conf := range configs {
					b.Run(fmt.Sprintf("hit-%d/%s", hit, conf.label), func(b *testing.B) {
						for _, sum := range q {
							if r := st.best(&sum); r != nil {
								lr3Sink += r.pack
							}
						}
						var probes int
						if conf.route != nil {
							for i := range q {
								probes += bits.OnesCount16(conf.route.candidates(&q[i]))
							}
						}
						b.ReportAllocs()
						b.ResetTimer()
						if conf.route != nil {
							b.ReportMetric(float64(probes)/float64(len(q)), "candidates/query")
							b.ReportMetric(float64(conf.route.payloadBytes()), "extra-bytes")
						}
						var acc uint32
						if conf.route == nil {
							for i := range b.N {
								if r := st.best(&q[i&(len(q)-1)]); r != nil {
									acc += r.pack
								}
							}
						} else {
							for i := range b.N {
								if r := lr3Best(st, prefix, conf.route, &q[i&(len(q)-1)]); r != nil {
									acc += r.pack
								}
							}
						}
						lr3Sink = acc
					})
				}
			}
		})
	}
}

func BenchmarkLR3Build(b *testing.B) {
	st, _ := lr3States(b, 98304, 24576)
	for _, conf := range []struct {
		label string
		build func([]*locIndex) lr3Route
	}{
		{"merged", func(r []*locIndex) lr3Route { return lr3BuildMerged(r) }},
		{"blocked", func(r []*locIndex) lr3Route { return lr3BuildBloom(r) }},
	} {
		b.Run(conf.label, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				lr3Sink = uint32(conf.build(st.levels).payloadBytes())
			}
		})
	}
}

func TestLR3NativeCorpus(t *testing.T) {
	paths := os.Getenv("LR3_NATIVE_INPUT")
	if paths == "" {
		paths = "zeros3.go"
	}
	type piece struct {
		sum  [32]byte
		data []byte
	}
	var pieces []piece
	seen := map[[32]byte]bool{}
	for _, path := range filepath.SplitList(paths) {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		c := newCDCChunker(io.LimitReader(f, 64<<20))
		for {
			data, err := c.next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(data)
			if !seen[sum] {
				seen[sum] = true
				pieces = append(pieces, piece{sum, data})
			}
		}
		c.release()
		f.Close()
	}
	if len(pieces) < 8 {
		t.Fatal("too few native chunks")
	}
	root := t.TempDir()
	for _, dir := range []string{tierPackDir(root, tierHot), tierTmpDir(root, tierHot)} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	stub := &Store{root: root}
	each := max(8, (len(pieces)+23)/24)
	for base := 0; base < len(pieces); base += each {
		b, err := stub.newPackBuilder(tierHot, nil, each+1)
		if err != nil {
			t.Fatal(err)
		}
		if base != 0 {
			b.Add(pieces[0].sum, pieces[0].data)
		}
		for _, p := range pieces[base:min(len(pieces), base+each)] {
			b.Add(p.sum, p.data)
		}
		tmp, _, err := b.Finish()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, filepath.Join(tierPackDir(root, tierHot), hex.EncodeToString(b.sum[:])+packFileSuffix)); err != nil {
			t.Fatal(err)
		}
	}
	orig := locResidentRecords
	locResidentRecords = 4 * (each + 1)
	defer func() { locResidentRecords = orig }()
	files, err := listPackInventory(root, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range files {
		files[i].hint = packRecordHint(files[i].path)
	}
	rs := newLocRunSet(root, "native-cdc", true)
	defer rs.close()
	if err := rs.build(files); err != nil {
		t.Fatal(err)
	}
	st, missing, err := rs.bind(files)
	if err != nil || len(missing) != 0 {
		t.Fatal(err, len(missing))
	}
	merged, bloom := lr3BuildMerged(st.levels), lr3BuildBloom(st.levels)
	for _, p := range pieces {
		want := st.best(&p.sum)
		if want == nil {
			t.Fatal("missing native digest")
		}
		for _, r := range []lr3Route{merged, bloom} {
			got := lr3Best(st, len(st.levels), r, &p.sum)
			if got == nil || *got != *want {
				t.Fatal("native corpus divergence")
			}
			data, err := st.readPacked(p.sum, got.loc())
			if err != nil || sha256.Sum256(data) != p.sum {
				t.Fatal(err)
			}
		}
	}
	t.Logf("exact CDC readback: %d unique chunks, %d packs, %d runs", len(pieces), len(files), len(st.levels))
}
