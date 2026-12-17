//go:build df43lab

package main

// DF43 lab harness (research only; copied into the repository root for a run, never committed there).
// TestDF43HeapPeak runs the DF39 integrated workload while sampling the live heap after every GC; whenever the
// post-GC live heap reaches a new maximum it writes an inuse heap profile, so the profile names the owners of
// the peak working set rather than of the end state.

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestDF43Timeline samples VmRSS, the live heap, the heap goal and total heap bytes every 20 ms during the DF39
// workload and writes them to $ZEROS3_DF43_HEAPDIR/timeline.tsv.
func TestDF43Timeline(t *testing.T) {
	out := os.Getenv("ZEROS3_DF43_HEAPDIR")
	if out == "" || os.Getenv("ZEROS3_DF39_PROFILE") == "" {
		t.Skip("set ZEROS3_DF43_HEAPDIR and ZEROS3_DF39_PROFILE")
	}
	f, err := os.Create(filepath.Join(out, "timeline.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	stop, done := make(chan struct{}), make(chan struct{})
	t0 := time.Now()
	go func() {
		defer close(done)
		s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}, {Name: "/gc/heap/goal:bytes"}, {Name: "/memory/classes/heap/objects:bytes"}, {Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/released:bytes"}}
		fmt.Fprintln(f, "ms\trss_kib\tlive\tgoal\tobjects\ttotal\treleased")
		for {
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
			}
			metrics.Read(s)
			rss := ""
			if st, err := os.ReadFile("/proc/self/status"); err == nil {
				for _, l := range strings.Split(string(st), "\n") {
					if strings.HasPrefix(l, "VmRSS:") {
						rss = strings.Fields(l)[1]
					}
				}
			}
			fmt.Fprintf(f, "%d\t%s\t%d\t%d\t%d\t%d\t%d\n", time.Since(t0).Milliseconds(), rss, s[0].Value.Uint64(), s[1].Value.Uint64(), s[2].Value.Uint64(), s[3].Value.Uint64(), s[4].Value.Uint64())
		}
	}()
	TestDF39IntegratedProfile(t)
	close(stop)
	<-done
}

func TestDF43HeapPeak(t *testing.T) {
	out := os.Getenv("ZEROS3_DF43_HEAPDIR")
	if out == "" || os.Getenv("ZEROS3_DF39_PROFILE") == "" {
		t.Skip("set ZEROS3_DF43_HEAPDIR and ZEROS3_DF39_PROFILE")
	}
	runtime.MemProfileRate = 64 << 10
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}, {Name: "/gc/cycles/total:gc-cycles"}}
		var max, lastCyc uint64
		for {
			select {
			case <-stop:
				t.Logf("DF43H max_live=%d", max)
				return
			case <-time.After(5 * time.Millisecond):
			}
			metrics.Read(s)
			live, cyc := s[0].Value.Uint64(), s[1].Value.Uint64()
			if cyc != lastCyc && live > max+max/50 {
				max, lastCyc = live, cyc
				f, err := os.Create(filepath.Join(out, "peak.heap"))
				if err == nil {
					pprof.Lookup("heap").WriteTo(f, 0)
					f.Close()
				}
			}
			lastCyc = cyc
		}
	}()
	TestDF39IntegratedProfile(t)
	close(stop)
	<-done
}

// TestDF43MaintScale (Phase A): online maintenance pass cost against store population and changed fraction.
// ZEROS3_DF43_MAINT=n1,n2,... objects of 8 KiB (distinct random content). Per population: an initial pass, a
// no-op pass, then passes after overwriting 0.1%, 1% and 10% of the objects. Prints one TSV row per pass.
func TestDF43MaintScale(t *testing.T) {
	spec := os.Getenv("ZEROS3_DF43_MAINT")
	if spec == "" {
		t.Skip("set ZEROS3_DF43_MAINT=n1,n2,...")
	}
	fmt.Println("objects\tpass\tchanged\twall_ms\talloc_mib\tscan_ms\tmark_us\tcandidate_packs\tpacks_written\tpacks_retired\tchunks_deleted\tpacks_total")
	for _, f := range strings.Split(spec, ",") {
		var n int
		fmt.Sscan(f, &n)
		dir := t.TempDir()
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		for i := range n {
			_, err := s.PutObject("b", fmt.Sprintf("o%07d", i), genRandomBytes(int64(i)+1, 8<<10), "application/octet-stream", nil)
			mustOK(t, err)
		}
		pass := func(name string, changed int) {
			for i := range changed {
				k := (i * 7919) % n
				_, err := s.PutObject("b", fmt.Sprintf("o%07d", k), genRandomBytes(int64(k)+int64(n)*int64(len(name)+changed), 8<<10), "application/octet-stream", nil)
				mustOK(t, err)
			}
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			t0 := time.Now()
			rep, err := s.maintainOnline(t.Context(), defaultMaintOptions())
			wall := time.Since(t0)
			runtime.ReadMemStats(&m1)
			mustOK(t, err)
			packs, _ := filepath.Glob(filepath.Join(dir, "packs", "*", "*"))
			fmt.Printf("%d\t%s\t%d\t%.1f\t%.1f\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", n, name, changed, float64(wall.Microseconds())/1000,
				float64(m1.TotalAlloc-m0.TotalAlloc)/(1<<20), rep.ScanMS, rep.MarkMicros, rep.CandidatePacks, rep.PacksWritten, rep.PacksRetired, rep.ChunksDeleted, len(packs))
		}
		pass("first", 0)
		pass("noop", 0)
		pass("noop2", 0)
		for _, fr := range []int{1000, 100, 10} {
			pass(fmt.Sprintf("1/%d", fr), max(1, n/fr))
			pass("noop-after", 0)
		}
		mustOK(t, s.Close())
	}
}

// TestDF43MergeLab: protected-set construction, DF38 path (decode every root to entries, concatenate, sort,
// compact; replicated here verbatim) against the engine's builder, on fresh random layouts:
// ZEROS3_DF43_MERGE=seed. Roots of n ids each with random offsets in a 2n..4n id space and both kinds; the unions
// must be identical (ids, sizes of the first root, has() on members and non-members). Prints ms and MiB allocated.
func TestDF43MergeLab(t *testing.T) {
	spec := os.Getenv("ZEROS3_DF43_MERGE")
	if spec == "" {
		t.Skip("set ZEROS3_DF43_MERGE=seed")
	}
	var seed uint64
	fmt.Sscan(spec, &seed)
	rng := rand.New(rand.NewPCG(seed, 4343))
	fmt.Println("seed\tids\troots\tunion\tdf38_ms\tdf38_mib\tdf43_ms\tdf43_mib\texact")
	for _, n := range []int{100_000, 1_000_000} {
		for _, nroots := range []int{1, 3, 10} {
			if n == 1_000_000 && nroots == 10 {
				continue // 730 MB of manifests
			}
			space := 2*n + rng.IntN(2*n)
			id := func(i int) (b [32]byte) {
				x := uint64(i)*0x9e3779b97f4a7c15 + seed
				for k := range 4 {
					binary.BigEndian.PutUint64(b[8*k:], x)
					x = x*6364136223846793005 + 1442695040888963407
				}
				return
			}
			roots := make([][]byte, nroots)
			for r := range nroots {
				off := rng.IntN(space - n + 1)
				es := make([]remoteRootEntry, 0, n)
				for i := off; i < off+n; i++ {
					e := remoteRootEntry{Kind: byte(1 + i%2), ID: id(i), Size: int64(1 + i%4096)}
					if e.Kind == 2 {
						e.SHA256 = e.ID
					} else {
						e.SHA256 = id(i + space)
					}
					es = append(es, e)
				}
				slices.SortFunc(es, func(a, b remoteRootEntry) int { return a.less(b) })
				m := remoteRootManifest{Repository: strings.Repeat("a", 32), Backup: fmt.Sprintf("20261206-0400%02d-0123456789abcdef", r), StoreID: "s", Created: time.Unix(1, 0), InventoryBytes: 1, Entries: es}
				b, err := m.encode()
				mustOK(t, err)
				roots[r] = b
			}
			measure := func(f func()) (float64, float64) {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				t0 := time.Now()
				f()
				d := time.Since(t0)
				runtime.ReadMemStats(&m1)
				return float64(d.Microseconds()) / 1000, float64(m1.TotalAlloc-m0.TotalAlloc) / (1 << 20)
			}
			var old []remoteRootEntry
			oms, omib := measure(func() {
				for _, b := range roots {
					m, err := decodeRemoteRootManifest(b)
					mustOK(t, err)
					old = append(old, m.Entries...)
				}
				slices.SortFunc(old, func(a, b remoteRootEntry) int { return a.less(b) })
				old = slices.CompactFunc(old, func(a, b remoteRootEntry) bool { return a.less(b) == 0 })
			})
			var p *remoteProtectedSet
			nms, nmib := measure(func() {
				var pb remoteProtectedBuilder
				for _, b := range roots {
					_, err := pb.decode(b)
					mustOK(t, err)
				}
				p = pb.finish(nroots)
			})
			exact := p.objects() == len(old)
			k := [3]int{}
			for _, e := range old {
				if !exact {
					break
				}
				g := p.ids[e.Kind][k[e.Kind]]
				k[e.Kind]++
				exact = g.ID == e.ID // sizes are a function of the id here, so any root's size is the first root's
				exact = exact && g.Size == e.Size
			}
			for q := 0; exact && q < 20000; q++ {
				i := rng.IntN(space + 100)
				e := remoteRootEntry{Kind: byte(1 + rng.IntN(2)), ID: id(i)}
				_, in := slices.BinarySearchFunc(old, e, func(a, b remoteRootEntry) int { return a.less(b) })
				exact = p.has(e.key()) == in
			}
			fmt.Printf("%d\t%d\t%d\t%d\t%.1f\t%.1f\t%.1f\t%.1f\t%v\n", seed, n, nroots, len(old), oms, omib, nms, nmib, exact)
			if !exact {
				t.Errorf("seed %d n %d roots %d: unions differ", seed, n, nroots)
			}
			old, p, roots = nil, nil, nil
		}
	}
}
