package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLR809BucketBoundaries(t *testing.T) {
	if os.Getenv("MA2777_ARCHIVES") == "" {
		t.Skip("release corpus absent")
	}
	useLooseLayout(t, "native full-reopen comparison on immutable packs")
	roots := t.TempDir()
	s, e := OpenStore(roots)
	mustOK(t, e)
	storeID := s.formatSnapshot().StoreID
	mustOK(t, s.ensureFeature(packHeaderV2Feature))
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := tierPackDir(roots, tierHot)
	mustOK(t, os.MkdirAll(dir, 0755))
	const width = 64
	const packs = 4352
	const reuse = 256
	if locResidentRecords != 1<<20 {
		t.Fatal("requires the production resident-record threshold", locResidentRecords)
	}
	for i := range packs {
		b, e := s.newPackBuilder(tierHot, nil, reuse)
		mustOK(t, e)
		for j := 0; j < reuse; j++ {
			k := i*reuse + j
			var p [width]byte
			at := (k % ma2777ArchiveN) * width
			copy(p[:], raw[at:at+width])
			binary.LittleEndian.PutUint64(p[:8], uint64(k))
			h := sha256.Sum256(p[:])
			b.Add(h, p[:])

		}
		f, rows, e := b.Finish()
		mustOK(t, e)
		if len(rows) != reuse || !rows[0].v2 {
			t.Fatal("wrong native pack mode")
		}
		mustOK(t, os.Rename(f, filepath.Join(dir, fmt.Sprintf("%x", b.sum)+packFileSuffix)))
	}
	mustOK(t, s.reloadPacks())
	stat := s.LocatorStats()
	if stat.RunRows != packs*reuse || stat.Runs < 2 {
		t.Fatal("store did not create native million-row coverage", stat)
	}
	t.Logf("LR809 default-threshold=%d physical=%d runrows=%d runs=%d", locResidentRecords, packs, stat.RunRows, stat.Runs)
	mustOK(t, s.Close())
	files, e := listPackInventory(roots, storeFormatVersionTiers-1)
	mustOK(t, e)
	if len(files) != packs {
		t.Fatal("wrong physical inventory", len(files))
	}

	seed := newLocRunSet(roots, storeID, false)
	defer seed.close()
	if len(seed.man.Runs) != stat.Runs {
		t.Fatal("wrong naturally persisted runs")
	}
	smallRoot := os.Getenv("LR809_SMALL")
	if smallRoot == "" {
		t.Fatal("native small run fixture absent")
	}
	small := newLocRunSet(smallRoot, "01a27199-fee4-70bc-b917-8bf71c22cb5c", false)
	defer small.close()
	if len(small.man.Runs) != 3 {
		t.Fatal("unexpected small native run inventory", len(small.man.Runs))
	}

	if d8, d16 := lr809Deltas([]uint32{0, 256, 65536}); d8.valid() || d16.valid() {
		t.Fatal("large delta did not force exact wide fallback")
	}
	for _, p := range []struct {
		name string
		rs   *locRunSet
	}{{"natural", seed}, {"small", small}} {
		t.Run(p.name, func(t *testing.T) {
			name := p.rs.man.Runs[0]
			r, e := openLocRun(p.rs.dir, name, &locRunStats{})
			mustOK(t, e)
			defer r.f.Close()
			d8, d16 := lr809Deltas(r.tbl)
			if !d8.valid() || !d16.valid() {
				t.Fatal("ordinary release digest buckets did not fit")
			}
			for i, v := range r.tbl {
				if d8.at(uint32(i)) != v || d16.at(uint32(i)) != v {
					t.Fatal("boundary altered", i)
				}
			}
			t.Logf("LR809 resident lane=%s rows=%d boundaries=%d flat=%d offset8=%d offset16=%d fullstock=%d", p.name, r.count, len(r.tbl), 4*len(r.tbl), d8.bytes(), d16.bytes(), 4*len(r.tbl)+2*len(r.fps))
			query := make([][32]byte, 65536)
			for _, mode := range []string{"absent", "mixed", "existing"} {
				for i := range query {
					if mode == "existing" || mode == "mixed" && i%2 == 0 {
						var row [locRunRow]byte
						_, err := r.f.ReadAt(row[:], int64(locRunHeader)+int64((i*8191+17)%r.count)*locRunRow)
						mustOK(t, err)
						copy(query[i][:], row[:32])
					} else {
						var text [16]byte
						binary.LittleEndian.PutUint64(text[:], uint64(i))
						copy(text[8:], []byte("LR809"))
						query[i] = sha256.Sum256(text[:])
					}
				}
				for _, k := range query {
					b, fp := locRunSplit(&k, r.nb)
					lo, hi := r.span(&k)
					for _, d := range []lr809Table{d8, d16} {
						l, u := r.spanIn(d.at(b), d.at(b+1), fp)
						if l != lo || u != hi {
							t.Fatal("fingerprint span changed")
						}
					}
				}
				compare := func(arm int, k *[32]byte) (uint32, uint32) {
					if arm == 0 {
						return r.span(k)
					}
					b, fp := locRunSplit(k, r.nb)
					if arm == 1 {
						return r.spanIn(d8.at(b), d8.at(b+1), fp)
					}
					return r.spanIn(d16.at(b), d16.at(b+1), fp)
				}
				for pair := range 7 {
					var sum [3]uint64
					for order := range 3 {
						arm := (pair + order) % 3
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						c, w := df72CPU(), time.Now()
						for range 4 {
							for i := range query {
								l, h := compare(arm, &query[i])
								sum[arm] += uint64(l) + uint64(h)*17
							}
						}
						cpu, wall := df72CPU()-c, time.Since(w)
						runtime.ReadMemStats(&z)
						t.Logf("LR809 lane=%s mode=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d exact=%d", p.name, mode, pair, []string{"flat", "offset8", "offset16"}[arm], cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, sum[arm])
					}
					if sum[0] != sum[1] || sum[0] != sum[2] {
						t.Fatal("row span summary differs")
					}
				}
			}
		})
	}
}

type lr809Table struct {
	base []uint32
	d8   []uint8
	d16  []uint16
}

func (d lr809Table) valid() bool { return len(d.base) > 0 }
func (d lr809Table) bytes() int  { return 4*len(d.base) + len(d.d8) + 2*len(d.d16) }
func (d lr809Table) at(i uint32) uint32 {
	b := d.base[i>>5]
	if d.d8 != nil {
		return b + uint32(d.d8[i])
	}
	return b + uint32(d.d16[i])
}
func lr809Deltas(v []uint32) (lr809Table, lr809Table) {
	maxDelta := uint32(0)
	for i, x := range v {
		if i > 0 && x < v[i-1] {
			panic("expected native monotone ends")
		}
		maxDelta = max(maxDelta, x-v[i&^31])
	}
	if maxDelta > math.MaxUint16 {
		return lr809Table{}, lr809Table{}
	}
	base := make([]uint32, (len(v)+31)/32)
	for i := range base {
		base[i] = v[i*32]
	}
	narrow, wide := lr809Table{}, lr809Table{base: base, d16: make([]uint16, len(v))}
	if maxDelta <= math.MaxUint8 {
		narrow = lr809Table{base: base, d8: make([]uint8, len(v))}
	}
	for i, x := range v {
		z := x - v[i&^31]
		if narrow.valid() {
			narrow.d8[i] = uint8(z)
		}
		wide.d16[i] = uint16(z)
	}
	return narrow, wide
}
