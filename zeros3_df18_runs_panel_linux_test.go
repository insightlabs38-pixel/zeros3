//go:build linux

package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

const df18FanIn = 64

// df18EvictDir drops the page cache of every file under dir (fadvise
// DONTNEED after fsync), so the next reads come from storage.
func df18EvictDir(t *testing.T, dir string) {
	t.Helper()
	ents, err := os.ReadDir(dir)
	mustOK(t, err)
	for _, e := range ents {
		f, err := os.Open(filepath.Join(dir, e.Name()))
		mustOK(t, err)
		mustOK(t, f.Sync())
		syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
		f.Close()
	}
}

// df18BuildRuns writes one run per pack, then merges df18FanIn runs at a
// time until one remains, and publishes it in a new manifest. It returns
// the bytes of every run it wrote (the construction write volume).
func df18BuildRuns(t *testing.T, root, runDir string) int64 {
	t.Helper()
	files, err := listPackInventory(root, fb06Format(t, root).StoreFormatVersion)
	mustOK(t, err)
	names := make([]string, len(files))
	written := make([]int64, len(files))
	parallelForState(len(files), maintWorkers(), 1, func() *packIndexWorker { return &packIndexWorker{} }, func(*packIndexWorker) {},
		func(w *packIndexWorker, i int) {
			names[i] = fmt.Sprintf("p%06d.run", i)
			rw, err := df18PackRun(filepath.Join(runDir, names[i]), w, files[i])
			mustOK(t, err)
			written[i] = rw.bytes
		})
	total := sumInt64(written)
	for round := 0; len(names) > 1; round++ {
		groups := (len(names) + df18FanIn - 1) / df18FanIn
		next := make([]string, groups)
		sizes := make([]int64, groups)
		parallelFor(groups, maintWorkers(), 1, func(g int) {
			in := names[g*df18FanIn : min(len(names), (g+1)*df18FanIn)]
			runs := make([]*df18Run, len(in))
			for k, name := range in {
				r, err := df18OpenRun(filepath.Join(runDir, name))
				mustOK(t, err)
				runs[k] = r
			}
			next[g] = fmt.Sprintf("m%02d-%06d.run", round, g)
			w, err := df18Merge(filepath.Join(runDir, next[g]), runs, nil, true)
			mustOK(t, err)
			sizes[g] = w.bytes
			for k, r := range runs {
				r.f.Close()
				mustOK(t, os.Remove(filepath.Join(runDir, in[k])))
			}
		})
		total += sumInt64(sizes)
		names = next
	}
	mustOK(t, df18WriteManifest(runDir, df18Manifest{Generation: 1, Runs: names}))
	return total
}

func df18OpenRunsTimed(t *testing.T, root, runDir, temperature string) *df18RunIndex {
	t.Helper()
	if temperature == "cold" {
		df14Evict(t, root)
		df18EvictDir(t, runDir)
	}
	rss := df18Quiet()
	io, cpu, wall := satCounterFile("/proc/self/io"), fb13CPU(), time.Now()
	ix, err := df18OpenIndex(root, runDir, fb06Format(t, root).StoreFormatVersion)
	mustOK(t, err)
	elapsed, cost := time.Since(wall), fb13CPU()-cpu
	reads := satDiff(io, satCounterFile("/proc/self/io"))
	records := len(ix.delta.recs) + len(ix.delta.dups)
	for _, r := range ix.runs {
		records += r.count
	}
	df0Log(t, "DF18_OPEN", map[string]any{"profile": "runs", "temperature": temperature, "records": records, "runs": len(ix.runs),
		"delta_records": len(ix.delta.recs) + len(ix.delta.dups), "elapsed_ns": elapsed.Nanoseconds(), "cpu_ns": cost.Nanoseconds(),
		"io": reads, "rss_delta": df18Quiet() - rss, "resident_arrays": ix.residentBytes(), "status": df18Status()})
	return ix
}

// df18RunLookups mirrors df18Lookups for the run index; rows_read counts the
// fingerprint matches that cost a row read (positives, and collisions).
func df18RunLookups(t *testing.T, ix *df18RunIndex, runDir, root, temperature string, population, count int) {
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
			df14Evict(t, root)
			df18EvictDir(t, runDir)
		}
		rows0 := ix.rowsRead()
		io, cpu := satCounterFile("/proc/self/io"), fb13CPU()
		times := make([]int64, len(q))
		for i := range q {
			start := time.Now()
			_, ok, err := ix.lookup(q[i])
			times[i] = time.Since(start).Nanoseconds()
			mustOK(t, err)
			if ok != (kind == "positive") {
				t.Fatalf("runs %s: wrong membership", kind)
			}
		}
		df0Log(t, "DF18_LOOKUP", map[string]any{"profile": "runs", "temperature": temperature, "kind": kind, "count": count,
			"latency": df18Percentiles(times), "cpu_ns": (fb13CPU() - cpu).Nanoseconds(), "rows_read": ix.rowsRead() - rows0,
			"io": satDiff(io, satCounterFile("/proc/self/io"))})
		if temperature == "cold" {
			continue
		}
		for _, workers := range []int{1, 4} {
			var group sync.WaitGroup
			start := time.Now()
			for range workers {
				group.Go(func() {
					for i := range q {
						if _, ok, err := ix.lookup(q[i]); err != nil || ok != (kind == "positive") {
							panic("runs batch: wrong membership")
						}
					}
				})
			}
			group.Wait()
			elapsed := time.Since(start)
			df0Log(t, "DF18_BATCH", map[string]any{"profile": "runs", "kind": kind, "workers": workers, "lookups": workers * len(q),
				"elapsed_ns": elapsed.Nanoseconds(), "ns_per_lookup_wall": float64(elapsed.Nanoseconds()) / float64(workers*len(q))})
		}
	}
}

// df18RunExact reads each sample record through the run index's location
// with the native verifying reader.
func df18RunExact(t *testing.T, ix *df18RunIndex, stage string, ids []int) {
	t.Helper()
	for _, i := range ids {
		loc, ok, err := ix.lookup(df18Digest(i))
		mustOK(t, err)
		if !ok {
			t.Fatalf("%s: record %d undiscoverable", stage, i)
		}
		data, err := ix.st.readPacked(df18Digest(i), loc)
		mustOK(t, err)
		if !bytes.Equal(data, df18Payload(i)) {
			t.Fatalf("%s: record %d read wrong bytes", stage, i)
		}
	}
	df0Log(t, "DF18_EXACT", map[string]any{"stage": stage, "verified": len(ids)})
}

// df18WritePack seals records ids into a new hot pack of root without a
// Store open (the builder needs only the root's staging directory).
func df18WritePack(t *testing.T, root string, ids []int) packInventoryFile {
	t.Helper()
	b, err := (&Store{root: root}).newPackBuilder(tierHot, nil, len(ids))
	mustOK(t, err)
	for _, i := range ids {
		b.Add(df18Digest(i), df18Payload(i))
	}
	tmp, _, err := b.Finish()
	mustOK(t, err)
	name := hex.EncodeToString(b.sum[:]) + packFileSuffix
	path := filepath.Join(tierPackDir(root, tierHot), name)
	mustOK(t, os.Rename(tmp, path))
	mustOK(t, syncDir(filepath.Dir(path)))
	return packInventoryFile{t: tierHot, path: path, name: name}
}

// df18RunsIngest is df18Ingest for the run index: every sealed pack becomes
// a run, and whenever df18TierFanIn runs of one size tier exist they are
// merged (size-tiered compaction). Each change publishes a new manifest and
// swaps an immutable index snapshot that concurrent readers load.
const df18TierFanIn = 8

func df18RunBase(population int) int { return population + 1<<36 }

func df18RunsIngest(t *testing.T, root, runDir string, base *df18RunIndex, population, added, packRecords int) *df18RunIndex {
	t.Helper()
	var cur atomic.Pointer[df18RunIndex]
	cur.Store(base)
	random := rand.New(rand.NewPCG(1818, uint64(population)))
	zipf := rand.NewZipf(random, 1.1, 1, uint64(population-1))
	stop := make(chan struct{})
	var readers sync.WaitGroup
	var lat [2][]int64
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
				if _, ok, err := cur.Load().lookup(df18Digest(i)); err != nil || !ok {
					panic(fmt.Sprintf("record %d undiscoverable during run ingest: %v", i, err))
				}
				lat[r] = append(lat[r], time.Since(start).Nanoseconds())
			}
		})
	}
	m, err := df18ReadManifest(runDir)
	mustOK(t, err)
	// tiers[k] holds the newest runs of size class k (k merges deep).
	var tiers [][]string
	var written, merges int64
	var probe, publish []int64
	runtime.GC()
	heap0 := df18Heap()
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	io, wall, cpu := satCounterFile("/proc/self/io"), time.Now(), fb13CPU()
	swap := func() {
		ix := cur.Load()
		next := &df18RunIndex{delta: ix.delta, st: ix.st, gone: ix.gone}
		byName := map[string]*df18Run{}
		for _, r := range ix.runs {
			byName[filepath.Base(r.path)] = r
		}
		for _, name := range m.Runs {
			r := byName[name]
			if r == nil {
				var err error
				r, err = df18OpenRun(filepath.Join(runDir, name))
				mustOK(t, err)
				where := map[df18PackName]uint32{}
				for i, p := range next.st.packs {
					where[df18PackName{p.tier, filepath.Base(p.path)}] = uint32(i)
				}
				r.bind = make([]uint32, len(r.packs))
				for k, p := range r.packs {
					r.bind[k] = where[p]
				}
			}
			next.runs = append(next.runs, r)
		}
		cur.Store(next)
		// Replaced runs stay open: a reader may still hold the old snapshot.
		// The engine would release them by epoch; the panel keeps them.
	}
	// New records are numbered from df18RunBase so the panel can share a
	// fixture with the native ingest panel's records.
	next := df18RunBase(population)
	for seq := 0; next < df18RunBase(population)+added; seq++ {
		k := min(df18RunBase(population)+added-next, packRecords)
		ids := make([]int, 0, 2*k)
		for range k {
			ids = append(ids, int(zipf.Uint64()))
		}
		for i := next; i < next+k; i++ {
			ids = append(ids, i)
		}
		start := time.Now()
		var fresh []int
		ix := cur.Load()
		seen := map[int]bool{}
		for _, i := range ids {
			_, ok, err := ix.lookup(df18Digest(i))
			mustOK(t, err)
			if ok != (i < population) {
				t.Fatalf("run ingest probe for %d answered %v", i, ok)
			}
			if !ok && !seen[i] {
				seen[i] = true
				fresh = append(fresh, i)
			}
		}
		probe = append(probe, time.Since(start).Nanoseconds())
		f := df18WritePack(t, root, fresh)
		start = time.Now()
		// Register the pack, write its run, and publish both.
		st := &packState{packs: append(slices.Clip(ix.st.packs), packInfo{id: f.name, tier: f.t, path: f.path})}
		nx := &df18RunIndex{runs: ix.runs, delta: ix.delta, st: st, gone: ix.gone}
		cur.Store(nx)
		name := fmt.Sprintf("i%06d.run", seq)
		w, err := df18PackRun(filepath.Join(runDir, name), &packIndexWorker{}, f)
		mustOK(t, err)
		written += w.bytes
		m.Generation++
		m.Runs = append(m.Runs, name)
		if len(tiers) == 0 {
			tiers = append(tiers, nil)
		}
		tiers[0] = append(tiers[0], name)
		mustOK(t, df18WriteManifest(runDir, m))
		swap()
		publish = append(publish, time.Since(start).Nanoseconds())
		for level := 0; level < len(tiers) && len(tiers[level]) >= df18TierFanIn; level++ {
			in := tiers[level]
			runs := make([]*df18Run, len(in))
			byName := map[string]*df18Run{}
			for _, r := range cur.Load().runs {
				byName[filepath.Base(r.path)] = r
			}
			for j, n := range in {
				runs[j] = byName[n]
			}
			out := fmt.Sprintf("t%d-%06d.run", level+1, seq)
			w, err := df18Merge(filepath.Join(runDir, out), runs, nil, true)
			mustOK(t, err)
			written += w.bytes
			merges++
			// The merged run takes the place of its inputs, which are
			// adjacent and oldest-first in the manifest.
			at := slices.Index(m.Runs, in[0])
			m.Runs = slices.Concat(m.Runs[:at], []string{out}, m.Runs[at+len(in):])
			m.Generation++
			mustOK(t, df18WriteManifest(runDir, m))
			swap()
			tiers[level] = nil
			if level+1 == len(tiers) {
				tiers = append(tiers, nil)
			}
			tiers[level+1] = append(tiers[level+1], out)
		}
		next += k
	}
	elapsed, cost := time.Since(wall), fb13CPU()-cpu
	close(done)
	high := <-peak
	close(stop)
	readers.Wait()
	ix := cur.Load()
	df0Log(t, "DF18_INGEST", map[string]any{"profile": "runs", "population": population, "added": added, "pack_records": packRecords,
		"packs": len(publish), "elapsed_ns": elapsed.Nanoseconds(), "cpu_ns": cost.Nanoseconds(),
		"probe_ns_per_chunk": float64(sumInt64(probe)) / float64(2*added), "publish": df18Percentiles(publish),
		"reader": df18Percentiles(slices.Concat(lat[0], lat[1])), "merges": merges, "run_bytes_written": written,
		"write_amplification": float64(written) / float64(added*df18RowSize), "runs_after": len(ix.runs),
		"live_heap_before": heap0, "peak_heap": high, "io": satDiff(io, satCounterFile("/proc/self/io")), "status": df18Status()})
	return ix
}

func df18RunsPanel(t *testing.T, root string, spec df18Spec, lookups int, sample []int) {
	t.Helper()
	runDir := filepath.Join(root, "df18-runs")
	mustOK(t, os.RemoveAll(runDir))
	mustOK(t, os.MkdirAll(runDir, 0755))
	runtime.GC()
	heap0 := df18Heap()
	done, peak := make(chan struct{}), make(chan uint64, 1)
	go df4HeapPeak(done, peak)
	io, cpu, wall := satCounterFile("/proc/self/io"), fb13CPU(), time.Now()
	written := df18BuildRuns(t, root, runDir)
	elapsed, cost := time.Since(wall), fb13CPU()-cpu
	close(done)
	high := <-peak
	m, err := df18ReadManifest(runDir)
	mustOK(t, err)
	info, err := os.Stat(filepath.Join(runDir, m.Runs[0]))
	mustOK(t, err)
	df0Log(t, "DF18_BUILD_RUNS", map[string]any{"records": spec.Records, "fan_in": df18FanIn, "wall_ns": elapsed.Nanoseconds(),
		"cpu_ns": cost.Nanoseconds(), "heap_start": heap0, "peak_heap": high, "run_bytes_written": written, "final_bytes": info.Size(),
		"io": satDiff(io, satCounterFile("/proc/self/io"))})
	for _, temp := range []string{"cold", "warm"} {
		ix := df18OpenRunsTimed(t, root, runDir, temp)
		df18RunLookups(t, ix, runDir, root, temp, spec.Records, map[string]int{"cold": min(lookups, 20000), "warm": lookups}[temp])
		if temp == "warm" {
			df18RunExact(t, ix, "runs-open", sample)
			added := df18Env("ZEROS3_DF18_INGEST", min(spec.Records/4, 4<<20))
			after := df18RunsIngest(t, root, runDir, ix, spec.Records, added, spec.PackRecords)
			random := rand.New(rand.NewPCG(6, 18))
			fresh := make([]int, len(sample))
			for i := range fresh {
				fresh[i] = df18RunBase(spec.Records) + random.IntN(added)
			}
			df18RunExact(t, after, "runs-after-ingest", slices.Concat(sample, fresh))
			after.close()
			reopened := df18OpenRunsTimed(t, root, runDir, "cold")
			df18RunExact(t, reopened, "runs-reopen-after-ingest", slices.Concat(sample, fresh))
			reopened.close()
		}
		ix.close()
	}
}
