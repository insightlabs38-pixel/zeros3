package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"
)

// df63N reads ZEROS3_DF63_N (records), default def.
func df63N(def int) int {
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF63_N")); err == nil && v > 0 {
		return v
	}
	return def
}

// df63Entries is n index entries of one pack with uniform random digests;
// every dupEvery-th one repeats a digest of universe (a copy in another pack).
func df63Entries(rng *rand.Rand, n, dupEvery int, universe [][32]byte) []packEntry {
	es := make([]packEntry, n)
	off := uint64(packHeaderSize + packRecordHeaderSizeV2)
	for i := range es {
		e := &es[i]
		if dupEvery > 0 && i%dupEvery == dupEvery-1 && len(universe) > 0 {
			e.sha = universe[rng.Intn(len(universe))]
		} else {
			rng.Read(e.sha[:])
		}
		e.stored, e.logical, e.codec, e.v2 = 512, 512, packCodecRaw, true
		e.off = off
		off += 512 + packRecordHeaderSizeV2
	}
	return es
}

// df63Recs is the records of packs packs of n/packs entries each, in pack
// order (as a reload produces them), with a duplicate every dupEvery records.
func df63Recs(seed int64, n, packs, dupEvery int) []locRec {
	rng := rand.New(rand.NewSource(seed))
	recs := make([]locRec, 0, n)
	var universe [][32]byte
	per := n / packs
	for p := range packs {
		es := df63Entries(rng, per, dupEvery, universe)
		for i := range es {
			recs = append(recs, mkLocRec(&es[i], uint32(p), tierHot))
			if i%64 == 0 {
				universe = append(universe, es[i].sha)
			}
		}
	}
	return recs
}

// BenchmarkDF63Build times buildLocIndexF (group, sort, dedupe, table and
// filter) over ZEROS3_DF63_N records of 5 packs, 1/64 of them repeats.
func BenchmarkDF63Build(b *testing.B) {
	n := df63N(400000)
	src := df63Recs(1, n, 5, 64)
	recs := make([]locRec, n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		recs = append(recs[:0], src...)
		b.StartTimer()
		buildLocIndexF(recs, func(_, _ *locRec) {}, true)
	}
	b.ReportMetric(float64(b.Elapsed())/float64(b.N*n), "ns/rec")
}

// df63State is a resident snapshot: one base level of n records (an open),
// then pubs published packs of per records each (settled as publishes are).
func df63State(tb testing.TB, n, pubs, per int) (*packState, [][32]byte) {
	rng := rand.New(rand.NewSource(7))
	st := &packState{}
	var members [][32]byte
	base := df63Entries(rng, n, 64, nil)
	var err error
	if st, err = st.withPack(packInfo{id: "base", tier: tierHot}, base); err != nil {
		tb.Fatal(err)
	}
	for i := range base {
		members = append(members, base[i].sha)
	}
	for p := range pubs {
		es := df63Entries(rng, per, 64, members)
		if st, err = st.withPack(packInfo{id: fmt.Sprint("p", p), tier: tierHot}, es); err != nil {
			tb.Fatal(err)
		}
		for i := range es {
			members = append(members, es[i].sha)
		}
	}
	return st, members
}

// df63Probes is m digests, a fraction hit/100 of them members.
func df63Probes(seed int64, members [][32]byte, m, hit int) [][32]byte {
	rng := rand.New(rand.NewSource(seed))
	out := make([][32]byte, m)
	for i := range out {
		if rng.Intn(100) < hit {
			out[i] = members[rng.Intn(len(members))]
		} else {
			rng.Read(out[i][:])
		}
	}
	return out
}

// BenchmarkDF63Lookup times best and bestMany on a resident snapshot of
// ZEROS3_DF63_N base records plus 23 published packs of 1024 records.
func BenchmarkDF63Lookup(b *testing.B) {
	n := df63N(400000)
	st, members := df63State(b, n, 23, 1024)
	b.Logf("levels=%d sizes=%v", len(st.levels), func() (s []int) {
		for _, ix := range st.levels {
			s = append(s, ix.size())
		}
		return
	}())
	for _, hit := range []int{0, 30, 100} {
		probes := df63Probes(int64(hit), members, 1<<16, hit)
		b.Run(fmt.Sprintf("best/hit%d", hit), func(b *testing.B) {
			found := 0
			for i := 0; i < b.N; i++ {
				if st.best(&probes[i&(len(probes)-1)]) != nil {
					found++
				}
			}
		})
		b.Run(fmt.Sprintf("bestMany/hit%d", hit), func(b *testing.B) {
			out := make([]*locRec, 64)
			for i := 0; i < b.N; i += 64 {
				k := i & (len(probes) - 1)
				st.bestMany(probes[k:k+64], out)
			}
		})
	}
}

// BenchmarkDF63Publish times withPack of 4096-record packs (1/64 repeats of
// indexed chunks) onto a resident snapshot of ZEROS3_DF63_N records.
func BenchmarkDF63Publish(b *testing.B) {
	n := df63N(400000)
	st0, members := df63State(b, n, 0, 0)
	rng := rand.New(rand.NewSource(9))
	packs := make([][]packEntry, 64)
	for i := range packs {
		packs[i] = df63Entries(rng, 4096, 64, members)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		st := st0
		for p, es := range packs {
			var err error
			if st, err = st.withPack(packInfo{id: fmt.Sprint("p", i, "-", p), tier: tierHot}, es); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed())/float64(b.N*len(packs)*4096), "ns/rec")
}

// df63Body is the payload of record i of a TestDF63Native store.
func df63Body(i, size int) []byte {
	d := make([]byte, size)
	binary.LittleEndian.PutUint64(d, uint64(i)*0x9e3779b97f4a7c15+63)
	return d
}

// TestDF63Native builds or probes a native store's locator.
// ZEROS3_DF63_STORE=<dir>; ZEROS3_DF63_BUILD=<packs>:<records>:<size> fills
// it through the pack builder. Otherwise the store is opened and probed with
// ZEROS3_DF63_PROBES lookups (default 200000) per hit mix, single-threaded
// (best and bestMany) and from 4 concurrent readers.
func TestDF63Native(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF63_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF63_STORE")
	}
	if spec := os.Getenv("ZEROS3_DF63_BUILD"); spec != "" {
		var packs, records, size int
		fmt.Sscanf(spec, "%d:%d:%d", &packs, &records, &size)
		s, err := OpenStore(dir)
		mustOK(t, err)
		for p := range packs {
			b, err := s.newPackBuilder(tierHot, nil, records)
			mustOK(t, err)
			for r := range records {
				d := df63Body(p*records+r, size)
				b.Add(sha256.Sum256(d), d)
			}
			staged, entries, err := b.Finish()
			mustOK(t, err)
			_, err = s.publishPackExact(tierHot, staged, entries, &b.sum)
			mustOK(t, err)
		}
		s.locMergeWait()
		t.Logf("DF63BUILD %+v", s.LocatorStats())
		mustOK(t, s.Close())
		return
	}
	if os.Getenv("ZEROS3_DF63_COLD") != "" {
		// Evict the run files from the page cache: rows are then read cold.
		names, _ := filepath.Glob(filepath.Join(dir, locRunDirName, "*"+locRunSuffix))
		for _, name := range names {
			f, err := os.Open(name)
			mustOK(t, err)
			mustOK(t, f.Sync())
			syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0) // POSIX_FADV_DONTNEED
			f.Close()
		}
	}
	c0, w0 := df61CPU(), time.Now()
	s, err := OpenStore(dir)
	mustOK(t, err)
	t.Logf("DF63OPEN cpu_us=%d wall_us=%d", (df61CPU() - c0).Microseconds(), time.Since(w0).Microseconds())
	defer s.Close()
	s.locMergeWait()
	_, records, _ := s.packTotals()
	if os.Getenv("ZEROS3_DF63_MERGE") != "" {
		// One merge of every run, as the background would write it; the
		// output is discarded (the manifest never names it).
		st := s.packSnap()
		nr := 0
		for nr < len(st.levels) && st.levels[nr].run != nil {
			nr++
		}
		rows0 := 0
		for _, ix := range st.levels[:nr] {
			rows0 += ix.size()
		}
		var ms0, ms1 runtime.MemStats
		runtime.ReadMemStats(&ms0)
		c0, w0 := df61CPU(), time.Now()
		out, err := s.writeLocRunOp(st, locRunOp{kind: "merge", a: 0, b: nr - 1}, st.levels[:nr])
		mustOK(t, err)
		cpu, wall := df61CPU()-c0, time.Since(w0)
		runtime.ReadMemStats(&ms1)
		t.Logf("DF63MERGE runs=%d rows=%d cpu_ns_per_row=%.0f wall_ns_per_row=%.0f alloc_B=%d", nr, rows0,
			float64(cpu)/float64(rows0), float64(wall)/float64(rows0), ms1.TotalAlloc-ms0.TotalAlloc)
		mustOK(t, os.Remove(filepath.Join(s.locRuns.dir, out.run.name)))
		return
	}
	m := 200000
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF63_PROBES")); err == nil && v > 0 {
		m = v
	}
	st := s.packSnap()
	ls := s.LocatorStats()
	rng := rand.New(rand.NewSource(int64(os.Getpid())))
	for _, hit := range []int{0, 30, 100} {
		probes := make([][32]byte, m)
		for i := range probes {
			if rng.Intn(100) < hit {
				probes[i] = sha256.Sum256(df63Body(rng.Intn(records), 64))
			} else {
				rng.Read(probes[i][:])
			}
		}
		rows0 := s.LocatorStats().RowsRead
		c0, w0 = df61CPU(), time.Now()
		found := 0
		for i := range probes {
			if st.best(&probes[i]) != nil {
				found++
			}
		}
		cpu, wall := df61CPU()-c0, time.Since(w0)
		rows1 := s.LocatorStats().RowsRead
		out := make([]*locRec, 64)
		c0, w0 = df61CPU(), time.Now()
		for i := 0; i+64 <= len(probes); i += 64 {
			st.bestMany(probes[i:i+64], out)
		}
		mcpu, mwall := df61CPU()-c0, time.Since(w0)
		var wg sync.WaitGroup
		w0 = time.Now()
		for g := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := g; i < len(probes); i += 4 {
					st.best(&probes[i])
				}
			}()
		}
		wg.Wait()
		pwall := time.Since(w0)
		t.Logf("DF63LOOKUP records=%d levels=%d runs=%d hit=%d found=%d best_ns=%.0f best_cpu_ns=%.0f rows_per=%.3f many_ns=%.0f many_cpu_ns=%.0f par4_ns=%.0f",
			records, ls.Levels, ls.Runs, hit, found, float64(wall)/float64(m), float64(cpu)/float64(m), float64(rows1-rows0)/float64(m),
			float64(mwall)/float64(m), float64(mcpu)/float64(m), float64(pwall)/float64(m))
	}
	// Publication onto the loaded snapshot: 16 packs of 4096 new records
	// (1/64 repeats of indexed chunks), clash probes and publish merges.
	prng := rand.New(rand.NewSource(5))
	var pubs [][]packEntry
	for range 16 {
		es := df63Entries(prng, 4096, 0, nil)
		for i := 63; i < len(es); i += 64 {
			es[i].sha = sha256.Sum256(df63Body(prng.Intn(records), 64))
			es[i].logical, es[i].stored = 64, 64
		}
		pubs = append(pubs, es)
	}
	c0, w0 = df61CPU(), time.Now()
	for p, es := range pubs {
		if st, err = st.withPack(packInfo{id: fmt.Sprint("df63-", p), tier: tierHot}, es); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("DF63PUBLISH records=%d pub_ns_per_rec=%.0f pub_cpu_ns_per_rec=%.0f", records,
		float64(time.Since(w0))/float64(16*4096), float64(df61CPU()-c0)/float64(16*4096))
}
