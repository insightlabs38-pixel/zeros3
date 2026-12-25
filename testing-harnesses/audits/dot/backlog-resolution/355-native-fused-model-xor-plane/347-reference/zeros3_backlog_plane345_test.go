package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func r342CPU() time.Duration {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}
func r342Safe(a, b []byte, dtype string, width int) []byte {
	h := map[string]any{"stable": map[string]any{"dtype": dtype, "shape": []int{len(a) / width}, "data_offsets": []int{0, len(a)}}, "updated": map[string]any{"dtype": dtype, "shape": []int{len(b) / width}, "data_offsets": []int{len(a), len(a) + len(b)}}}
	q, _ := json.Marshal(h)
	for len(q)%8 != 0 {
		q = append(q, ' ')
	}
	p := binary.LittleEndian.AppendUint64(nil, uint64(len(q)))
	p = append(p, q...)
	p = append(p, a...)
	return append(p, b...)
}
func r342Put(s *Store, bucket, key string, body []byte) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return nil, e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
}
func p345Panel(t *testing.T, name, dtype string, width int, data []byte, mode string, rep int) {
	const n = 1 << 20
	fixed, moving := bytes.Clone(data[:n]), bytes.Clone(data[n:2*n])
	var bodies [][]byte
	var shas [][32]byte
	for r := 0; r < 5; r++ {
		if mode != "late" {
			for k := r * 400; k < len(moving); k += 4096 {
				moving[k] ^= byte(r + 1)
			}
		}
		if mode == "changed" {
			for k := r * 200; k < len(fixed); k += 2048 {
				fixed[k] ^= byte(r + 1)
			}
		}
		if mode == "late" {
			// Late mismatch in every full model window, while the remaining
			// leading bytes are identical to previous version.
			for o := repModelWindow - 1; o < len(fixed); o += repModelWindow {
				fixed[o] ^= byte(r + 1)
			}
			for o := repModelWindow - 2; o < len(moving); o += repModelWindow {
				moving[o] ^= byte(r + 1)
			}
		}
		bodies = append(bodies, r342Safe(fixed, moving, dtype, width))
		shas = append(shas, sha256.Sum256(fixed))
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	unique := map[string]int64{}
	ids := map[[32]byte]bool{}
	maxHops := 0
	var logical int64
	var putCPU time.Duration
	var alloc uint64
	rh := sha256.New()
	for i, p := range bodies {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		at := r342CPU()
		ent, e := r342Put(s, "b", fmt.Sprintf("v/%d", i), p)
		d := r342CPU() - at
		runtime.ReadMemStats(&after)
		if i > 0 {
			putCPU += d
			alloc += after.TotalAlloc - before.TotalAlloc
		}
		if e != nil {
			t.Fatal(e)
		}
		rr, e := s.loadRepRoot(ent.manifestUUID)
		if e != nil {
			t.Fatal(e)
		}
		rh.Write(rr.Rep[:])
		cl, e := s.repClosureOf(rr)
		if e != nil {
			t.Fatal(e)
		}
		for _, c := range cl.chunks {
			if _, ok := unique[c.SHA256]; !ok {
				unique[c.SHA256] = c.Length
				logical += c.Length
			}
		}
		src := s.newRepSource(rr.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		call, e := env.open(rr.Rep)
		if e != nil || call.Rep.Kind != repKindModel {
			t.Fatal(e)
		}
		seen := 0
		for j, m := range call.Rep.Members {
			if m.Role != repDerived || m.SHA != shas[i] {
				continue
			}
			seen++
			c, e := call.child(j)
			if e != nil {
				t.Fatal(e)
			}
			h, e := repModelHops(c)
			if e != nil {
				t.Fatal(e)
			}
			ids[m.Child] = true
			maxHops = max(maxHops, h)
		}
		if seen != 1 {
			t.Fatal("native tensor identity", seen)
		}
		src.close()
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	_, records, packBytes := s.packTotals()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	var wholeCPU, rangeCPU time.Duration
	for round := 0; round < 3; round++ {
		s.purgeReadCaches()
		for i, p := range bodies {
			ent, m, e := s.headServed("b", fmt.Sprintf("v/%d", i))
			if e != nil {
				t.Fatal(e)
			}
			at := r342CPU()
			got, e := s.readServedRange(m, 0, ent.size)
			wholeCPU += r342CPU() - at
			if e != nil || !bytes.Equal(got, p) {
				t.Fatal("native full", e)
			}
			spans, e := repModelLayout(bytes.NewReader(p), int64(len(p)))
			if e != nil {
				t.Fatal(e)
			}
			for _, span := range spans {
				if span.name != "stable" {
					continue
				}
				for _, o := range []int64{4096, 128 << 10, 512 << 10, 900 << 10} {
					a := span.begin + o
					at = r342CPU()
					got, e := s.readServedRange(m, a, a+4096)
					rangeCPU += r342CPU() - at
					if e != nil || !bytes.Equal(got, p[a:a+4096]) {
						t.Fatal("native range", e)
					}
				}
			}
		}
	}
	// Exact live graph after removing former model roots; their dependent
	// tensor children remain reachable only through retained model closures.
	for i := 0; i < len(bodies)-1; i++ {
		if e = s.DeleteObject("b", fmt.Sprintf("v/%d", i)); e != nil {
			t.Fatal(e)
		}
	}
	keep := 0
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	if e != nil || len(pr.Versions) != 4 {
		t.Fatal("prune", e, len(pr.Versions))
	}
	if e = s.ApplyHistoryPrune(&pr); e != nil {
		t.Fatal(e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	_, _, retained := s.packTotals()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	ent, m, e := s.headServed("b", "v/4")
	if e != nil {
		t.Fatal(e)
	}
	got, e := s.readServedRange(m, 0, ent.size)
	if e != nil || !bytes.Equal(got, bodies[4]) {
		t.Fatal("exact retained model", e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
	t.Logf("family=%s rep=%d mode=%s native_rep_sha=%x put_cpu=%s put_alloc=%d fixed_unique_children=%d fixed_max_hops=%d closure=%d physical_all=%d records=%d retained_physical=%d whole_cpu=%s range_cpu=%s latest_sha=%x", name, rep, mode, rh.Sum(nil), putCPU, alloc, len(ids), maxHops, logical, packBytes, records, retained, wholeCPU, rangeCPU, sha256.Sum256(bodies[4]))
}
func TestBacklogPlane345(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name, path, dtype string
		width             int
	}{{"ersst", "ersst-sst-dev-4-180.bin", "F32", 4}, {"ncep", "ncep-air-dev-2-53.bin", "I16", 2}, {"rasm", "rasm-tair-dev-8-275.bin", "F64", 8}} {
		b, e := os.ReadFile(filepath.Join(root, "arrays108/fixtures", f.path))
		if e != nil || len(b) < 2<<20 {
			t.Fatal(e)
		}
		for rep := 0; rep < 2; rep++ {
			t.Run(fmt.Sprintf("%s/stable/%d", f.name, rep), func(t *testing.T) { p345Panel(t, f.name, f.dtype, f.width, b, "stable", rep) })
		}
		for _, mode := range []string{"changed", "late"} {
			t.Run(f.name+"/"+mode, func(t *testing.T) { p345Panel(t, f.name, f.dtype, f.width, b, mode, 0) })
		}
	}
}
