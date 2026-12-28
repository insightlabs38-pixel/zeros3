package main

import (
	"bytes"
	"cmp"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"
)

// Exact stock presence contract; only aggregation moves from each loose row
// to each 256-row task. Stock sorts bad rows but not loose rows.
func presenceBatch2679(s *Store, tbl *digestTable) (bad []chunkFailure, st *packState, loose []uint32) {
	const part = 256
	st = s.packSnap()
	n := tbl.len()
	var mu sync.Mutex
	parallelForState((n+part-1)/part, maintWorkers(), 1, func() []*locRec { return make([]*locRec, part) }, func([]*locRec) {},
		func(recs []*locRec, k int) {
			lo := k * part
			hi := min(lo+part, n)
			if recs = recs[:hi-lo]; testHook != nil {
				clear(recs)
			} else {
				st.bestMany(tbl.keys[lo:hi], recs)
			}
			var local [part]uint32
			l := local[:0]
			var issues []chunkFailure
			for i, r := range recs {
				i += lo
				if r != nil {
					if loc := r.loc(); int64(loc.logical) == tbl.lens[i] {
						continue
					}
				}
				kind, detail := s.checkChunk(tbl.keys[i], tbl.lens[i], false, nil)
				l = append(l, uint32(i))
				if kind != "" {
					issues = append(issues, chunkFailure{uint32(i), kind, detail})
				}
			}
			if len(l) > 0 {
				mu.Lock()
				loose = append(loose, l...)
				bad = append(bad, issues...)
				mu.Unlock()
			}
		})
	slices.SortFunc(bad, func(a, b chunkFailure) int { return cmp.Compare(a.idx, b.idx) })
	return
}
func TestBacklogLoosePresenceBatch2679(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	const n = 4096
	const size = 2048
	data := make([][]byte, n)
	sums := make([][32]byte, n)
	tbl := newDigestTable(n)
	batch := s.newCASBatch()
	defer batch.Abort()
	for i := 0; i < n; i++ {
		data[i] = src[i*size : (i+1)*size]
		// duplicate content is legitimate; actual native table dedups.
		sums[i], e = batch.Add(data[i])
		must(e)
		tbl.put(sums[i], size)
	}
	must(batch.Flush())
	for i := 0; i < n; i++ {
		d := md5.Sum(data[i])
		m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(sums[i][:]), Length: size}}, size, sums[i], hex.EncodeToString(d[:]), "application/octet-stream", nil)
		_, _, e := s.publish(publicationIntent{bucket: "fixture", key: fmt.Sprintf("src/%04d", i), man: m})
		must(e)
	}
	unique := map[[32]byte]bool{}
	for _, x := range sums {
		unique[x] = true
	}
	if tbl.len() < 3500 {
		t.Fatal("actual unique fixture", tbl.len())
	}
	packRange := func(a, b int) {
		builder, e := s.newPackBuilder(tierCold, nil, b-a)
		must(e)
		added := map[[32]byte]bool{}
		for i := a; i < b; i++ {
			if !added[sums[i]] {
				builder.addEncoded(sums[i], len(data[i]), data[i], packCodecRaw)
				added[sums[i]] = true
			}
		}
		path, entries, e := builder.Finish()
		must(e)
		_, _, e = verifyPackFile(path)
		must(e)
		_, e = s.publishPack(tierCold, path, entries)
		must(e)
	}
	for _, percent := range []int{0, 50, 100} {
		if percent == 50 {
			packRange(0, n/2)
		} else if percent == 100 {
			packRange(n/2, n)
		}
		for _, w := range []int{1, 2, 8} {
			t.Setenv("ZEROS3_MAINT_WORKERS", fmt.Sprint(w))
			stockBad, ss, stockLoose := s.checkChunksPresent(tbl)
			altBad, as, altLoose := presenceBatch2679(s, tbl)
			sort.Slice(stockLoose, func(i, j int) bool { return stockLoose[i] < stockLoose[j] })
			sort.Slice(altLoose, func(i, j int) bool { return altLoose[i] < altLoose[j] })
			if ss != as || len(stockBad) != 0 || len(altBad) != 0 || !slices.Equal(stockLoose, altLoose) {
				t.Fatal("exact presence", percent, w, len(stockBad), len(altBad))
			}
			if percent == 0 && len(stockLoose) != tbl.len() || percent == 100 && len(stockLoose) != 0 {
				t.Fatal("actual physical cohort", percent, len(stockLoose))
			}
			for rep := 0; rep < 5; rep++ {
				for a0 := 0; a0 < 2; a0++ {
					a := (a0 + rep) % 2
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					for iter := 0; iter < 8; iter++ {
						var bad []chunkFailure
						var loose []uint32
						if a == 0 {
							bad, _, loose = s.checkChunksPresent(tbl)
						} else {
							bad, _, loose = presenceBatch2679(s, tbl)
						}
						if len(bad) != 0 || len(loose) != len(stockLoose) {
							t.Fatal("actual check mismatch")
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&m1)
					t.Logf("actual packed=%d workers=%d rows=%d loose=%d rep=%d arm=%d wall=%s alloc=%d", percent, w, tbl.len(), len(stockLoose), rep, a, wall, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		}
	}
	for i := range data {
		_, v, e := s.GetObject("fixture", fmt.Sprintf("src/%04d", i))
		must(e)
		if !bytes.Equal(v, data[i]) {
			t.Fatal("actual current", i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
