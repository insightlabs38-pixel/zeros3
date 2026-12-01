//go:build linux

package main

// DF18 measures the chunk locator's scale curve on native sealed packs.
// Every panel is opt-in (ZEROS3_DF18_*); ordinary `go test` skips them.
// A scale runs in its own process so VmHWM and RSS belong to one population.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

// df18Spec is the pinned workload descriptor of a native locator fixture.
// Record i has the 8-byte payload LE(i) and digest SHA-256(payload), so any
// located copy can be read back and checked exactly. Packs after the first
// repeat dupPermille/1000 of their size as copies of older records: the
// duplicate-location vector a re-stored chunk creates.
type df18Spec struct {
	Records     int    `json:"records"`
	PackRecords int    `json:"pack_records"`
	DupPermille int    `json:"dup_permille"`
	Seed        uint64 `json:"seed"`
}

func df18Payload(i int) []byte {
	var raw [8]byte
	binary.LittleEndian.PutUint64(raw[:], uint64(i))
	return raw[:]
}

func df18Digest(i int) [32]byte { return sha256.Sum256(df18Payload(i)) }

func df18Env(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return def
}

func df18Status() map[string]int64 {
	out := map[string]int64{}
	data, _ := os.ReadFile("/proc/self/status")
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok && (k == "VmHWM" || k == "VmRSS") {
			n, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(v), " kB"), 10, 64)
			out[k] = n << 10
		}
	}
	return out
}

func df18Quiet() int64 {
	runtime.GC()
	debug.FreeOSMemory()
	return df10RSS()
}

// df18Fixture writes (or reuses, when its descriptor matches) the sealed
// packs of spec under dir. The returned digest names the pack inventory.
func df18Fixture(t *testing.T, dir string, spec df18Spec) string {
	t.Helper()
	desc := filepath.Join(dir, "df18-fixture.json")
	if raw, err := os.ReadFile(desc); err == nil {
		var got struct {
			Spec      df18Spec `json:"spec"`
			Inventory string   `json:"inventory"`
		}
		mustOK(t, json.Unmarshal(raw, &got))
		if got.Spec == spec {
			return got.Inventory
		}
		t.Fatalf("%s holds a different fixture", dir)
	}
	mustOK(t, os.MkdirAll(dir, 0755))
	s := b4OpenMaint(t, dir)
	mustOK(t, os.MkdirAll(tierPackDir(dir, tierHot), 0755))
	random := rand.New(rand.NewPCG(spec.Seed, 18))
	inv := sha256.New()
	wall, cpu := time.Now(), fb13CPU()
	for base := 0; base < spec.Records; base += spec.PackRecords {
		k := min(spec.Records-base, spec.PackRecords)
		dups := 0
		if base > 0 {
			dups = k * spec.DupPermille / 1000
		}
		b, err := s.newPackBuilder(tierHot, nil, k+dups)
		mustOK(t, err)
		picked := map[int]bool{} // a pack index may not repeat a chunk
		for len(picked) < dups {
			if i := random.IntN(base); !picked[i] {
				picked[i] = true
				b.Add(df18Digest(i), df18Payload(i))
			}
		}
		for i := base; i < base+k; i++ {
			b.Add(df18Digest(i), df18Payload(i))
		}
		tmp, _, err := b.Finish()
		mustOK(t, err)
		name := hex.EncodeToString(b.sum[:]) + packFileSuffix
		inv.Write([]byte(name))
		mustOK(t, os.Rename(tmp, filepath.Join(tierPackDir(dir, tierHot), name)))
	}
	mustOK(t, s.Close())
	sum := hex.EncodeToString(inv.Sum(nil))
	raw, err := json.Marshal(map[string]any{"spec": spec, "inventory": sum})
	mustOK(t, err)
	mustOK(t, os.WriteFile(desc, raw, 0644))
	df0Log(t, "DF18_FIXTURE", map[string]any{"spec": spec, "inventory": sum, "wall_ns": time.Since(wall).Nanoseconds(),
		"cpu_ns": (fb13CPU() - cpu).Nanoseconds()})
	return sum
}

// df18Open opens dir with one locator profile and reports what the open cost.
func df18Open(t *testing.T, dir, profile, temperature string) *Store {
	t.Helper()
	var ev df0CachePages
	if temperature == "cold" {
		ev = df14Evict(t, dir)
	}
	rss := df18Quiet()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	io, cpu, wall := satCounterFile("/proc/self/io"), fb13CPU(), time.Now()
	s := df14Open(t, dir, profile)
	elapsed, cost := time.Since(wall), fb13CPU()-cpu
	close(done)
	high := <-peak
	reads := satDiff(io, satCounterFile("/proc/self/io"))
	settled := df18Quiet()
	runtime.ReadMemStats(&after)
	st := s.packSnap()
	df0Log(t, "DF18_OPEN", map[string]any{"profile": profile, "temperature": temperature, "records": df18Records(st),
		"distinct": st.distinct(), "packs": len(st.packs), "levels": len(st.levels), "elapsed_ns": elapsed.Nanoseconds(),
		"cpu_ns": cost.Nanoseconds(), "io": reads, "heap_delta": int64(after.HeapAlloc) - int64(before.HeapAlloc),
		"peak_heap_during_open": high, "rss_delta": settled - rss, "resident_arrays": df14LocatorResident(s),
		"filter_bytes": df18FilterBytes(st), "status": df18Status(), "eviction": ev})
	return s
}

func df18Heap() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func df18Records(st *packState) int {
	n := 0
	for _, ix := range st.levels {
		n += ix.size()
	}
	return n
}

func df18FilterBytes(st *packState) int {
	n := 0
	for _, ix := range st.levels {
		n += ix.filter.bytes()
	}
	return n
}

func df18Percentiles(ns []int64) map[string]int64 {
	slices.Sort(ns)
	at := func(q float64) int64 { return ns[min(len(ns)-1, int(q*float64(len(ns))))] }
	return map[string]int64{"p50_ns": at(.50), "p95_ns": at(.95), "p99_ns": at(.99), "p999_ns": at(.999), "max_ns": ns[len(ns)-1]}
}

// df18Lookups times single lookups of positive, absent and near-miss digests
// (a member with its last byte flipped: every prefix-routing step agrees and
// only the full comparison rejects it), then batched throughput.
func df18Lookups(t *testing.T, s *Store, profile, temperature string, population, count int) {
	t.Helper()
	random := rand.New(rand.NewPCG(18, uint64(population)))
	for _, kind := range []string{"positive", "negative", "near-miss"} {
		q := make([][32]byte, count)
		for i := range q {
			x := random.IntN(population)
			if kind == "negative" {
				x += population + 1<<40
			}
			q[i] = df18Digest(x)
			if kind == "near-miss" {
				q[i][31] ^= 1
			}
		}
		if temperature == "cold" {
			df14Evict(t, s.root)
		}
		io, cpu := satCounterFile("/proc/self/io"), fb13CPU()
		times := make([]int64, len(q))
		for i := range q {
			start := time.Now()
			_, ok := s.packLookup(q[i])
			times[i] = time.Since(start).Nanoseconds()
			if ok != (kind == "positive") {
				t.Fatalf("%s %s: wrong membership", profile, kind)
			}
		}
		row := df18Percentiles(times)
		df0Log(t, "DF18_LOOKUP", map[string]any{"profile": profile, "temperature": temperature, "kind": kind, "count": count,
			"latency": row, "cpu_ns": (fb13CPU() - cpu).Nanoseconds(), "io": satDiff(io, satCounterFile("/proc/self/io"))})
		if temperature == "warm" {
			for _, workers := range []int{1, 4} {
				out := make([][]*locRec, workers)
				var group sync.WaitGroup
				start := time.Now()
				for w := range workers {
					group.Go(func() {
						out[w] = make([]*locRec, len(q))
						s.packSnap().bestMany(q, out[w])
					})
				}
				group.Wait()
				elapsed := time.Since(start)
				for _, rows := range out {
					for _, r := range rows {
						if (r != nil) != (kind == "positive") {
							t.Fatalf("%s batched %s: wrong membership", profile, kind)
						}
					}
				}
				df0Log(t, "DF18_BATCH", map[string]any{"profile": profile, "kind": kind, "workers": workers,
					"lookups": workers * len(q), "elapsed_ns": elapsed.Nanoseconds(),
					"ns_per_lookup_wall": float64(elapsed.Nanoseconds()) / float64(workers*len(q))})
			}
		}
	}
}

// df18Exact resolves sample digests to their located copy and reads the
// payload through the native verifying reader.
func df18Exact(t *testing.T, s *Store, stage string, ids []int) {
	t.Helper()
	st := s.packSnap()
	for _, i := range ids {
		loc, ok := st.lookup(df18Digest(i))
		if !ok {
			t.Fatalf("%s: record %d undiscoverable", stage, i)
		}
		data, err := st.readPacked(df18Digest(i), loc)
		mustOK(t, err)
		if !bytes.Equal(data, df18Payload(i)) {
			t.Fatalf("%s: record %d read wrong bytes", stage, i)
		}
	}
	df0Log(t, "DF18_EXACT", map[string]any{"stage": stage, "verified": len(ids)})
}

// df18Ingest publishes new packs into an open store the way a PUT stream
// does: each batch first asks the locator which chunks exist (dupShare of the
// batch are existing records drawn from a Zipf popularity), then seals the
// misses into a pack and publishes it. Readers run throughout and record
// their tail latency; the merger's counters give the copy amplification.
func df18Ingest(t *testing.T, s *Store, population, added, packRecords int, dupShare float64) int {
	t.Helper()
	random := rand.New(rand.NewPCG(1818, uint64(population)))
	zipf := rand.NewZipf(random, 1.1, 1, uint64(population-1))
	stop := make(chan struct{})
	var readers sync.WaitGroup
	var lat [2][]int64
	var reads atomic.Int64
	for r := range 2 {
		readers.Go(func() {
			rr := rand.New(rand.NewPCG(uint64(r), 7))
			for {
				select {
				case <-stop:
					return
				default:
				}
				i := rr.IntN(population)
				start := time.Now()
				if _, ok := s.packLookup(df18Digest(i)); !ok {
					panic(fmt.Sprintf("acknowledged record %d undiscoverable during ingest", i))
				}
				lat[r] = append(lat[r], time.Since(start).Nanoseconds())
				reads.Add(1)
			}
		})
	}
	base := &s.loc.stats
	in0, merges0, ns0, sync0 := base.RecordsIn.Load(), base.Merges.Load(), base.MergeNS.Load(), locSyncRecordsIn.Load()
	var publish, probe []int64
	runtime.GC()
	heap0 := df18Heap()
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	next, wall, cpu := population, time.Now(), fb13CPU()
	maxLevels := 0
	for next < population+added {
		k := min(population+added-next, packRecords)
		dups := int(float64(k) * dupShare / (1 - dupShare))
		batch := make([][32]byte, 0, k+dups)
		ids := make([]int, 0, k+dups)
		for range dups {
			i := int(zipf.Uint64())
			ids, batch = append(ids, i), append(batch, df18Digest(i))
		}
		for i := next; i < next+k; i++ {
			ids, batch = append(ids, i), append(batch, df18Digest(i))
		}
		random.Shuffle(len(ids), func(a, b int) { ids[a], ids[b] = ids[b], ids[a]; batch[a], batch[b] = batch[b], batch[a] })
		found := make([]*locRec, len(batch))
		start := time.Now()
		s.packSnap().bestMany(batch, found)
		probe = append(probe, time.Since(start).Nanoseconds())
		b, err := s.newPackBuilder(tierHot, nil, k)
		mustOK(t, err)
		for j, r := range found {
			if (r != nil) != (ids[j] < population) {
				t.Fatalf("ingest probe for %d answered %v", ids[j], r != nil)
			}
			if r == nil {
				b.Add(batch[j], df18Payload(ids[j]))
			}
		}
		tmp, entries, err := b.Finish()
		mustOK(t, err)
		start = time.Now()
		_, err = s.publishPack(tierHot, tmp, entries)
		mustOK(t, err)
		publish = append(publish, time.Since(start).Nanoseconds())
		maxLevels = max(maxLevels, len(s.packSnap().levels))
		next += k
	}
	s.locMergeWait()
	elapsed, cost := time.Since(wall), fb13CPU()-cpu
	close(done)
	high := <-peak
	runtime.GC()
	heap1 := df18Heap()
	close(stop)
	readers.Wait()
	all := slices.Concat(lat[0], lat[1])
	var over10, over100 int
	for _, ns := range all {
		if ns > 10e6 {
			over10++
		}
		if ns > 100e6 {
			over100++
		}
	}
	stats := &s.loc.stats
	syncIn := locSyncRecordsIn.Load() - sync0
	df0Log(t, "DF18_INGEST", map[string]any{"population": population, "added": added, "pack_records": packRecords,
		"dup_share": dupShare, "packs": len(publish), "elapsed_ns": elapsed.Nanoseconds(), "cpu_ns": cost.Nanoseconds(),
		"probe_ns_per_chunk": float64(sumInt64(probe)) / float64(added) * (1 - dupShare),
		"publish":            df18Percentiles(publish), "reader_lookups": reads.Load(), "reader": df18Percentiles(all), "reader_over_10ms": over10, "reader_over_100ms": over100,
		"merges": stats.Merges.Load() - merges0, "merge_records_in": stats.RecordsIn.Load() - in0,
		"merge_ns": stats.MergeNS.Load() - ns0, "sync_records_in": syncIn,
		"copy_amplification": float64(stats.RecordsIn.Load()-in0+syncIn) / float64(added),
		"max_levels":         maxLevels, "levels_after": len(s.packSnap().levels), "status": df18Status(),
		"live_heap_before": heap0, "live_heap_after": heap1, "peak_heap": high})
	return population + added
}

func sumInt64(v []int64) int64 {
	var n int64
	for _, x := range v {
		n += x
	}
	return n
}

// df18Retire retires three in ten original packs from the locator, lets the
// merger purge, and checks that survivors stay discoverable and records held
// only by retired packs disappear.
func df18Retire(t *testing.T, s *Store, spec df18Spec) {
	t.Helper()
	st := s.packSnap()
	var idx []int32
	for i, p := range st.packs {
		if i%10 < 3 && p.records > 0 {
			idx = append(idx, int32(i))
		}
	}
	gone := map[uint32]bool{}
	for _, i := range idx {
		gone[uint32(i)] = true
	}
	stats := &s.loc.stats
	in0, purges0, ns0 := stats.RecordsIn.Load(), stats.Purges.Load(), stats.MergeNS.Load()
	runtime.GC()
	heap0 := df18Heap()
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	wall, cpu := time.Now(), fb13CPU()
	s.packMu.Lock()
	next := s.packSnap().withoutPacks(idx)
	s.packSt.Store(next)
	s.packMu.Unlock()
	s.loc.purge.Store(true)
	s.locMergeKick()
	s.locMergeWait()
	elapsed, cost := time.Since(wall), fb13CPU()-cpu
	close(done)
	high := <-peak
	after := s.packSnap()
	random := rand.New(rand.NewPCG(3, 18))
	checked, absent := 0, 0
	for range 20000 {
		i := random.IntN(spec.Records)
		// The original pack of record i (packs are in name order, not
		// generation order, so ask the pre-retirement snapshot).
		var live bool
		for _, l := range st.appendLocs(nil, df18Digest(i)) {
			live = live || !gone[uint32(l.pack)]
		}
		_, ok := after.lookup(df18Digest(i))
		if ok != live {
			t.Fatalf("record %d: retired view says %v, want %v", i, ok, live)
		}
		checked++
		if !live {
			absent++
		}
	}
	df0Log(t, "DF18_RETIRE", map[string]any{"retired_packs": len(idx), "elapsed_ns": elapsed.Nanoseconds(), "cpu_ns": cost.Nanoseconds(),
		"purge_records_in": stats.RecordsIn.Load() - in0, "purges": stats.Purges.Load() - purges0, "merge_ns": stats.MergeNS.Load() - ns0,
		"records_after": df18Records(after), "live_heap_before": heap0, "peak_heap": high, "checked": checked, "now_absent": absent, "levels": len(after.levels)})
}

func TestDF18Scale(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF18_DIR")
	if dir == "" {
		t.Skip("set ZEROS3_DF18_DIR (outside Git) and ZEROS3_DF18_RECORDS for the native scale panel")
	}
	spec := df18Spec{Records: df18Env("ZEROS3_DF18_RECORDS", 1<<20), PackRecords: df18Env("ZEROS3_DF18_PACK_RECORDS", 16384),
		DupPermille: df18Env("ZEROS3_DF18_DUP_PERMILLE", 10), Seed: 18}
	lookups := df18Env("ZEROS3_DF18_LOOKUPS", 200000)
	inventory := df18Fixture(t, dir, spec)
	df0Log(t, "DF18_RUN", map[string]any{"spec": spec, "inventory": inventory, "gomaxprocs": runtime.GOMAXPROCS(0),
		"locRec_bytes": unsafe.Sizeof(locRec{}), "status": df18Status()})
	profiles := strings.Split(os.Getenv("ZEROS3_DF18_PROFILES"), ",")
	if profiles[0] == "" {
		profiles = []string{"canonical", "ordinals"}
	}
	random := rand.New(rand.NewPCG(5, 18))
	sample := make([]int, 20000)
	for i := range sample {
		sample[i] = random.IntN(spec.Records)
	}
	for _, profile := range profiles {
		switch profile {
		case "canonical":
			for _, temp := range []string{"cold", "warm"} {
				s := df18Open(t, dir, "canonical", temp)
				if temp == "warm" {
					df18Lookups(t, s, profile, temp, spec.Records, lookups)
					df18Exact(t, s, "canonical-open", sample)
				}
				mustOK(t, s.Close())
			}
		case "ingest":
			// Mutates the fixture: run it last, and only on a scratch copy.
			s := df18Open(t, dir, "canonical", "warm")
			added := df18Env("ZEROS3_DF18_INGEST", min(spec.Records/4, 4<<20))
			total := df18Ingest(t, s, spec.Records, added, spec.PackRecords, 0.5)
			fresh := make([]int, 20000)
			for i := range fresh {
				fresh[i] = spec.Records + random.IntN(total-spec.Records)
			}
			df18Exact(t, s, "after-ingest", slices.Concat(sample, fresh))
			df18Retire(t, s, spec)
			mustOK(t, s.Close())
			s = df18Open(t, dir, "canonical", "cold")
			df18Exact(t, s, "reopen-after-ingest", slices.Concat(sample, fresh))
			mustOK(t, s.Close())
		case "ordinals":
			df14OrdinalBuildReceipt(t, dir, fmt.Sprint(spec.Records), "df18", locatorOrdinalRunRecords)
			for _, temp := range []string{"cold", "warm"} {
				s := df18Open(t, dir, "ordinals", temp)
				df18Lookups(t, s, profile, temp, spec.Records, min(lookups, map[string]int{"cold": 20000, "warm": lookups}[temp]))
				if temp == "warm" {
					df18Exact(t, s, "ordinal-open", sample)
				}
				mustOK(t, s.Close())
			}
		case "runs":
			df18RunsPanel(t, dir, spec, lookups, sample)
		case "runs-lookup":
			// Open the runs an earlier "runs" panel left and only look up:
			// the panel the bounded-memory (cgroup) lane runs.
			runDir := filepath.Join(dir, "df18-runs")
			for _, temp := range []string{"cold", "warm"} {
				ix := df18OpenRunsTimed(t, dir, runDir, temp)
				df18RunLookups(t, ix, runDir, dir, temp, spec.Records, min(lookups, map[string]int{"cold": 20000, "warm": lookups}[temp]))
				if temp == "warm" {
					// The same queries again: rows the first pass faulted in
					// are now cached as far as the memory bound allows.
					df18RunLookups(t, ix, runDir, dir, "repeat", spec.Records, lookups)
				}
				df18RunExact(t, ix, "runs-bounded-"+temp, sample)
				ix.close()
			}
		default:
			t.Fatalf("unknown profile %q", profile)
		}
	}
}
