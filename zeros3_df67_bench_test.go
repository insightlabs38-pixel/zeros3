package main

// DF67 small-object segment workloads, shared by A/B binaries (they use only
// ingestStream, commitIngested, the segSync seam, the segMgr counters and
// OpenStore, so the baseline engine builds them unchanged).
//
//	DF67_PUT='1,4,64,1000:novel,repeat,edit:1,4,16,64' go test -run TestDF67Put -v
//	DF67_OPEN='2000,20000' go test -run TestDF67Open -v
//
// Each PUT lane opens a fresh store, creates a bucket and runs ops requests
// split across c goroutines, exactly as handlePutObject does after SigV4:
// ingestStream (overlapFlush) then commitIngested. Bodies are generated
// before timing. It reports wall time per op, process CPU per op (all
// goroutines), allocation per op, segment fsyncs per op, mean requests and
// records per segment batch, and p50/p99 request latency.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func df67Ints(s string) []int {
	var out []int
	for _, f := range strings.Split(s, ",") {
		if v, err := strconv.Atoi(strings.TrimSpace(f)); err == nil {
			out = append(out, v)
		}
	}
	return out
}

type df67Lane struct {
	kib  int
	mode string
	conc int
	ops  int
}

func df67RunPut(t testing.TB, l df67Lane) string {
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.CreateBucket("bkt"); err != nil {
		t.Fatal(err)
	}
	size := l.kib << 10
	if l.kib == 1000 {
		size = 1000 << 10
	}
	base := df57Body(uint64(size)^0x67, size)
	ring := min(l.ops, max(64, (256<<20)/size))
	bodies := make([][]byte, ring)
	for i := range bodies {
		switch l.mode {
		case "novel":
			bodies[i] = df57Body(uint64(i)<<24+uint64(size)+0x6700, size)
		case "repeat":
			bodies[i] = base
		case "edit":
			bodies[i] = df59Edit(base, i+1)
		}
	}
	put := func(key string, body []byte) error {
		ing, err := store.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
		if err != nil {
			return err
		}
		_, err = store.commitIngested("bkt", key, ing, "application/octet-stream", map[string]string{}, putCondition{})
		return err
	}
	if l.mode != "novel" {
		if err := put("seed", base); err != nil {
			t.Fatal(err)
		}
	}
	var syncs atomic.Int64
	old := segSync
	segSync = func(f *os.File) error { syncs.Add(1); return old(f) }
	defer func() { segSync = old }()
	m := store.segs
	b0, m0, r0 := m.nBatches.Load(), m.nMembers.Load(), m.nRecords.Load()
	lat := make([]time.Duration, l.ops)
	var next atomic.Int64
	var wg sync.WaitGroup
	runtime.GC()
	var ms0, ms1 runtime.MemStats
	runtime.ReadMemStats(&ms0)
	c0 := df59CPU()
	t0 := time.Now()
	for range l.conc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= l.ops {
					return
				}
				s := time.Now()
				if err := put("k"+strconv.Itoa(i), bodies[i%ring]); err != nil {
					t.Error(err)
					return
				}
				lat[i] = time.Since(s)
			}
		}()
	}
	wg.Wait()
	wall := time.Since(t0)
	cpu := df59CPU() - c0
	runtime.ReadMemStats(&ms1)
	slices.Sort(lat)
	nb := max(1, m.nBatches.Load()-b0)
	ops := float64(l.ops)
	return fmt.Sprintf("DF67PUT size=%dKiB mode=%s c=%d ops=%d wall-us/op=%.1f cpu-us/op=%.1f B/op=%.0f allocs/op=%.1f segsync/op=%.3f mem/batch=%.2f rec/batch=%.2f p50-us=%.0f p99-us=%.0f",
		size>>10, l.mode, l.conc, l.ops, float64(wall.Microseconds())/ops, float64(cpu)/1e3/ops,
		float64(ms1.TotalAlloc-ms0.TotalAlloc)/ops, float64(ms1.Mallocs-ms0.Mallocs)/ops,
		float64(syncs.Load())/ops, float64(m.nMembers.Load()-m0)/float64(nb), float64(m.nRecords.Load()-r0)/float64(nb),
		float64(lat[l.ops/2].Microseconds()), float64(lat[l.ops*99/100].Microseconds()))
}

// TestDF67Put runs the lanes DF67_PUT names: "sizesKiB:modes:concurrencies[:ops]".
func TestDF67Put(t *testing.T) {
	spec := os.Getenv("DF67_PUT")
	if spec == "" {
		t.Skip("DF67_PUT unset")
	}
	p := strings.Split(spec, ":")
	opsWant := 0
	if len(p) > 3 {
		opsWant, _ = strconv.Atoi(p[3])
	}
	for _, kib := range df67Ints(p[0]) {
		for _, mode := range strings.Split(p[1], ",") {
			for _, c := range df67Ints(p[2]) {
				ops := opsWant
				if ops == 0 {
					ops = max(200, min(4000, (64<<20)/(kib<<10)))
				}
				t.Log(df67RunPut(t, df67Lane{kib: kib, mode: mode, conc: c, ops: ops}))
			}
		}
	}
}

// TestDF67Open (DF67_OPEN=N,...) builds a store whose active segment holds N
// small objects (two records each), closes it uncleanly enough to keep the
// segment open (below segMinSealBytes), and times reopen and close.
func TestDF67Open(t *testing.T) {
	spec := os.Getenv("DF67_OPEN")
	if spec == "" {
		t.Skip("DF67_OPEN unset")
	}
	oldMin := segMinSealBytes
	segMinSealBytes = 1 << 40
	defer func() { segMinSealBytes = oldMin }()
	for _, n := range df67Ints(spec) {
		dir := t.TempDir()
		store, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		store.CreateBucket("bkt")
		var wg sync.WaitGroup
		var next atomic.Int64
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					i := int(next.Add(1) - 1)
					if i >= n {
						return
					}
					body := df57Body(uint64(i)+0x67000000, 1024)
					ing, err := store.ingestStream(bytes.NewReader(body), true, ingestOptions{size: 1024, overlapFlush: true})
					if err == nil {
						_, err = store.commitIngested("bkt", "k"+strconv.Itoa(i), ing, "", map[string]string{}, putCondition{})
					}
					if err != nil {
						t.Error(err)
						return
					}
				}
			}()
		}
		wg.Wait()
		store.Close()
		ents, _ := os.ReadDir(filepath.Join(dir, segDirName))
		var segBytes int64
		for _, e := range ents {
			if fi, err := e.Info(); err == nil {
				segBytes += fi.Size()
			}
		}
		rounds := 5
		if pf := os.Getenv("DF67_OPEN_PROF"); pf != "" {
			f, err := os.Create(pf)
			if err != nil {
				t.Fatal(err)
			}
			pprof.StartCPUProfile(f)
			defer func() { pprof.StopCPUProfile(); f.Close() }()
			rounds = 30
		}
		for round := range rounds {
			runtime.GC()
			c0 := df59CPU()
			t0 := time.Now()
			s2, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			wall := time.Since(t0)
			cpu := df59CPU() - c0
			s2.Close()
			t.Logf("DF67OPEN objects=%d segfiles=%d segbytes=%d round=%d open-ms=%.2f cpu-ms=%.2f", n, len(ents), segBytes, round, float64(wall.Microseconds())/1e3, float64(cpu)/1e6)
		}
		// sealing the re-adopted segment (pause: maintenance, reload), on a copy each round
		for round := range 3 {
			cp := t.TempDir()
			mustOKTB(t, os.CopyFS(cp, os.DirFS(dir)))
			s2, err := OpenStore(cp)
			if err != nil {
				t.Fatal(err)
			}
			runtime.GC()
			c0 := df59CPU()
			t0 := time.Now()
			s2.sealSegments()
			t.Logf("DF67SEAL objects=%d round=%d seal-ms=%.2f cpu-ms=%.2f", n, round, float64(time.Since(t0).Microseconds())/1e3, float64(df59CPU()-c0)/1e6)
			s2.Close()
		}
		// the scan alone, as a read-only opener (stats, verify, doctor) runs it
		for round := range 5 {
			for _, e := range ents {
				c0 := df59CPU()
				t0 := time.Now()
				sc, err := scanSegmentFile(filepath.Join(dir, segDirName, e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("DF67SCAN objects=%d records=%d round=%d scan-ms=%.2f cpu-ms=%.2f", n, len(sc.entries), round, float64(time.Since(t0).Microseconds())/1e3, float64(df59CPU()-c0)/1e6)
			}
		}
	}
}
