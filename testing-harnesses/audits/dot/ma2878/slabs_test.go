package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA2878IDSlabs(t *testing.T) {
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
	t.Logf("MA2878 default-threshold=%d physical=%d runrows=%d runs=%d", locResidentRecords, packs, stat.RunRows, stat.Runs)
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
	smallRoot := os.Getenv("MA2878_SMALL")
	if smallRoot == "" {
		t.Fatal("native small run fixture absent")
	}
	small := newLocRunSet(smallRoot, "01a27199-fee4-70bc-b917-8bf71c22cb5c", false)
	defer small.close()
	if len(small.man.Runs) != 3 {
		t.Fatal("unexpected small native run inventory", len(small.man.Runs))
	}
	for _, p := range []struct {
		name string
		rs   *locRunSet
	}{{"natural", seed}, {"small", small}} {
		t.Run(p.name, func(t *testing.T) {
			for _, name := range p.rs.man.Runs {
				x, e := ma2874OpenLocRun(p.rs.dir, name, &locRunStats{}, 5)
				mustOK(t, e)
				for arm := 1; arm <= 3; arm++ {
					y, e := ma2878OpenLocRun(p.rs.dir, name, &locRunStats{}, 5, []int{0, 8, 32, 128}[arm])
					mustOK(t, e)
					if x.nb != y.nb || x.count != y.count || x.distinct != y.distinct || !slices.Equal(x.tbl, y.tbl) || !slices.Equal(x.fps, y.fps) || !reflect.DeepEqual(x.packs, y.packs) {
						t.Fatal("run metadata differs", name, arm)
					}
					mustOK(t, y.f.Close())
				}
				for _, g := range []int{8, 32, 128} {
					count := len(x.packs)
					active := 0
					for i := 0; i < count; i += g {
						active += min(g, count-i) * 64
					}
					t.Logf("MA2878 slab lane=%s descriptors=%d width=%d full=%d one-per-group-live=%d stock-one-per-group-live=%d", p.name, count, g, count*64, active, ((count+g-1)/g)*64)
				}
				mustOK(t, x.f.Close())
			}
			for pair := range 7 {
				for order := range 4 {
					arm := (pair + order) % 4
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := df72CPU(), time.Now()
					hold := 0
					for range 3 {
						for _, name := range p.rs.man.Runs {
							var r *locRun
							var e error
							if arm == 0 {
								r, e = ma2874OpenLocRun(p.rs.dir, name, &locRunStats{}, 5)
							} else {
								r, e = ma2878OpenLocRun(p.rs.dir, name, &locRunStats{}, 5, []int{0, 8, 32, 128}[arm])
							}
							mustOK(t, e)
							hold += r.count
							mustOK(t, r.f.Close())
						}
					}
					cpu, wall := df72CPU()-c, time.Since(w)
					runtime.ReadMemStats(&z)
					t.Logf("MA2878 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d rows=%d", p.name, pair, []string{"borrow", "ids8", "ids32", "ids128"}[arm], cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, hold)
				}
			}
		})
	}
}
