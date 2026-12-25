package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type pq301root struct {
	id  [32]byte
	raw []byte
}

func pq301Compact(v any) bool {
	r := reflect.ValueOf(v)
	if !r.IsValid() || r.Kind() != reflect.Pointer || r.IsNil() {
		return false
	}
	r = r.Elem()
	if r.Kind() != reflect.Struct {
		return false
	}
	f := r.FieldByName("compact")
	return f.IsValid() && (f.Kind() == reflect.Pointer || f.Kind() == reflect.Slice) && !f.IsNil()
}
func pq301CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogPQ301(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_301_ROOT"), "*.parquet"))
	if e != nil || len(paths) != 48 {
		t.Fatal("fixtures", len(paths), e)
	}
	storeDir := t.TempDir()
	s, e := OpenStore(storeDir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	desc := map[[32]byte]*repDesc{}
	var roots []pq301root
	seen := map[[32]byte]bool{}
	for i, path := range paths {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		ent, e := seal199Put(s, "b", fmt.Sprintf("p-%02d", i), raw, "application/octet-stream", nil)
		if e != nil {
			t.Fatal(e)
		}
		man, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		r := s.newManifestReaderAt(man)
		b := s.newRepBuilder(int64(len(raw)), nil, nil)
		rep, e := b.encodeStructured(r, int64(len(raw)), repKindParquet)
		if e != nil {
			t.Fatal("native encode", path, e)
		}
		id, e := b.finishRep(rep)
		if e != nil {
			t.Fatal(e)
		}
		if e = b.flush(); e != nil {
			t.Fatal(e)
		}
		if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
			t.Fatal("native proof", path, e)
		}
		for k, v := range b.descs {
			if old := desc[k]; old != nil && old.Size != v.Size {
				t.Fatal("descriptor identity")
			}
			desc[k] = v
		}
		b.close()
		r.close()
		if seen[id] {
			t.Fatal("duplicate root identity", i)
		}
		seen[id] = true
		roots = append(roots, pq301root{id, raw})
		t.Logf("root=%d identity=%x source_bytes=%d", i, id, len(raw))
	}
	s.Close()
	s, e = OpenStore(storeDir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	cache := newRepReadCache(repReadCacheBytes)
	var demand int64
	for _, r := range roots {
		src := s.newRepSource(desc, nil)
		env := repEnv{Src: src, Limits: repProdLimits}
		rep, e := env.loadRep(r.id)
		if e != nil {
			t.Fatal("reopen original native recipe", e)
		}
		c := env.call(r.id, rep, 1, nil, io.Discard)
		p, e := repSCparquetParse(c, false, 0, 0)
		if e != nil {
			t.Fatal(e)
		}
		blob, e := rep.marshal()
		if e != nil {
			t.Fatal(e)
		}
		demand += p.retained(len(c.Rep.Recipe)) + 4*int64(len(blob)) + 256
		src.close()
	}
	if demand <= repReadCacheBytes {
		t.Fatal("workload does not exceed real budget", demand)
	}
	t.Logf("real_cache_budget=%d estimated_native_wide_demand=%d", repReadCacheBytes, demand)
	phase := func(name string, seq []int) {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		at := time.Now()
		cpuStart := pq301CPU()
		var dh, rh, em int
		for step, i := range seq {
			root := roots[i]
			off := (int64(i)*8193 + int64(step)*1031) % int64(len(root.raw)-4096)
			cache.mu.Lock()
			_, d := cache.derived[root.id]
			_, r := cache.reps[root.id]
			cache.mu.Unlock()
			if d {
				dh++
			}
			if r {
				rh++
			}
			src := s.newRepSource(desc, nil)
			env := repEnv{Src: src, Limits: repProdLimits, Cache: cache}
			rep, e := env.loadRep(root.id)
			if e != nil {
				t.Fatal("actual recipe load", e)
			}
			c := env.call(root.id, rep, 1, nil, io.Discard)
			var out bytes.Buffer
			if _, e = repSCParquetRangeTo(c, &out, off, 4096); e != nil || !bytes.Equal(out.Bytes(), root.raw[off:off+4096]) {
				t.Fatal("actual range", name, i, e)
			}
			src.close()
			cache.mu.Lock()
			if _, ok := cache.derived[root.id]; !ok {
				em++
			}
			cache.mu.Unlock()
		}
		wall := time.Since(at)
		cpu := pq301CPU() - cpuStart
		runtime.ReadMemStats(&after)
		cache.mu.Lock()
		cost, dr, rr := cache.cost, len(cache.derived), len(cache.reps)
		compact := 0
		for _, d := range cache.derived {
			if pq301Compact(d.v) {
				compact++
			}
		}
		cache.mu.Unlock()
		if cost > repReadCacheBytes {
			t.Fatal("cap", cost)
		}
		t.Logf("phase=%s reads=%d derived_hits=%d rep_hits=%d no_admit=%d cache_cost=%d derived_resident=%d rep_resident=%d compact=%d alloc=%d heap_inuse=%d wall=%s cpu=%s gc_pause_ns=%d num_gc=%d", name, len(seq), dh, rh, em, cost, dr, rr, compact, after.TotalAlloc-before.TotalAlloc, after.HeapInuse, wall, cpu, after.PauseTotalNs-before.PauseTotalNs, after.NumGC-before.NumGC)
	}
	var first, next, reverse, forward, localized, localized36 []int
	for i := 0; i < 48; i++ {
		if i < 24 {
			first = append(first, i)
		} else {
			next = append(next, i)
		}
		forward = append(forward, i)
		reverse = append(reverse, 47-i)
	}
	for i := 0; i < 96; i++ {
		localized = append(localized, 12+(i*7)%24)
	}
	phase("first", first)
	phase("pressure", next)
	phase("reverse", reverse)
	phase("forward", forward)
	phase("localized", localized)
	for i := 0; i < 144; i++ {
		localized36 = append(localized36, 6+(i*13)%36)
	}
	phase("localized36", localized36)
	// Whole reads from the same pressured cache preserve original bytes.
	for _, i := range []int{0, 17, 31, 47} {
		root := roots[i]
		src := s.newRepSource(desc, nil)
		env := repEnv{Src: src, Limits: repProdLimits, Cache: cache}
		rep, e := env.loadRep(root.id)
		if e != nil {
			t.Fatal(e)
		}
		c := env.call(root.id, rep, 1, nil, io.Discard)
		var out bytes.Buffer
		if _, e = repSCParquetRangeTo(c, &out, 0, int64(len(root.raw))); e != nil || !bytes.Equal(out.Bytes(), root.raw) {
			t.Fatal("whole after pressure", i, e)
		}
		src.close()
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep verify original roots", e, v.Issues)
	}
}
