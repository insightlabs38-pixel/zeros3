package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma2820Equal(t *testing.T, c []compactCandidate, goal, minSize int64) {
	t.Helper()
	want, tail := ma2820PlanCopies(c, goal, minSize)
	got, d := planPackBatches(c, goal, minSize)
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(d, tail) {
		t.Fatalf("batch plan differs for n=%d target=%d min=%d", len(c), goal, minSize)
	}
	if !ma2820Views {
		return
	}
	for _, g := range got {
		if cap(g) != len(g) {
			t.Fatal("batch view can overwrite neighbor")
		}
	}
	if cap(d) != len(d) {
		t.Fatal("deferred view has spare capacity")
	}
}

func TestMA2820Views(t *testing.T) {
	// Deterministic exhaustive small-case geometry, varied record sizes,
	// including exact closing, empty, tail deferral and last-batch merging.
	var input [32]compactCandidate
	for i := range input {
		input[i] = compactCandidate{sum: [32]byte{byte(i + 1)}, size: int64(1 + (i*17)%127)}
	}
	for n := 0; n <= len(input); n++ {
		for _, goal := range []int64{1, 44, 193, 427, 1024, 8192} {
			for _, minSize := range []int64{0, 44, 199, 512, 8192} {
				ma2820Equal(t, input[:n], goal, minSize)
			}
		}
	}
}

func TestMA2820PlannerCosts(t *testing.T) {
	if os.Getenv("MA2820_SHAPE") == "" {
		t.Skip("planner diagnostic")
	}
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	var unique []compactCandidate
	seen := map[[32]byte]bool{}
	for len(raw) > 0 {
		n := findCDCBoundary(raw)
		d := sha256.Sum256(raw[:n])
		if !seen[d] {
			seen[d] = true
			unique = append(unique, compactCandidate{sum: d, size: int64(n)})
		}
		raw = raw[n:]
	}
	if len(unique) < 32 {
		t.Fatal("insufficient source-derived boundaries", len(unique))
	}
	var c []compactCandidate
	switch os.Getenv("MA2820_SHAPE") {
	case "archive":
		c = unique
	case "replicated-widths", "spare-cap":
		n := 65536
		capacity := n + n/8
		if os.Getenv("MA2820_SHAPE") == "spare-cap" {
			capacity = 2 * n
		}
		c = make([]compactCandidate, n, capacity)
		for i := range c {
			x := unique[i%len(unique)]
			binary.LittleEndian.PutUint64(x.sum[24:], uint64(i))
			c[i] = x
		}
	default:
		t.Fatal("unknown shape")
	}
	const target, minSize int64 = 8 << 20, 1 << 20
	ma2820Equal(t, c, target, minSize)
	reps := 64
	if len(c) > 10000 {
		reps = 12
	}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	cpu0 := df72CPU()
	var res [][]compactCandidate
	var rest []compactCandidate
	for i := 0; i < reps; i++ {
		res, rest = planPackBatches(c, target, minSize)
	}
	cpu := df72CPU() - cpu0
	runtime.ReadMemStats(&z)
	n := len(rest)
	footprint := cap(rest)
	for _, b := range res {
		n += len(b)
		footprint += cap(b)
	}
	if n != len(c) {
		t.Fatal("row count", n, len(c))
	}
	// Compare row slots kept by the plan alone if the input dies; not RSS or total lifetime.
	if ma2820Views {
		footprint = cap(c)
	}
	t.Logf("MA2820 shape=%s arm=%s pair=%s rows=%d batches=%d tail=%d reps=%d slots=%d alloc=%d cpu=%d", os.Getenv("MA2820_SHAPE"), os.Getenv("MA2820_MODE"), os.Getenv("MA2820_PAIR"), len(c), len(res), len(rest), reps, footprint, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds())
}

// Price actual applied compaction separately from row planning and setup.
func TestMA2820Applied(t *testing.T) {
	if os.Getenv("MA2820_APPLY") != "1" {
		t.Skip("applied compaction diagnostic")
	}
	useLooseLayout(t, "price ordinary loose-to-pack compaction")
	raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	const objects = 8
	for i := range objects {
		_, e := s.PutObject("audit", fmt.Sprintf("release-%d", i), raw[i<<20:(i+1)<<20], "application/octet-stream", nil)
		mustOK(t, e)
	}
	mustOK(t, s.Close())
	j := filepath.Join(dir, "journal", "visibility.log")
	b0, e := os.ReadFile(j)
	mustOK(t, e)
	opt := defaultCompactOptions()
	opt.TargetBytes, opt.MinBytes, opt.Compress = 1<<20, 1<<17, false
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c0, w0 := df72CPU(), time.Now()
	rep, e := compactStore(dir, opt)
	c, w := df72CPU()-c0, time.Since(w0)
	runtime.ReadMemStats(&z)
	mustOK(t, e)
	if rep.PacksWritten < 2 || rep.ChunksPacked != rep.LooseRemoved {
		t.Fatalf("not a native compaction: %+v", rep)
	}
	b1, e := os.ReadFile(j)
	mustOK(t, e)
	if !bytes.Equal(b0, b1) {
		t.Fatal("journal changed by compaction")
	}
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	vr, e := re.Verify(true)
	mustOK(t, e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	srv, signer := newTestServerAndSignerFor(t, re)
	for i := range objects {
		req, path, query := mustAuthTestRequest("GET", fmt.Sprintf("/audit/release-%d", i), nil)
		const off, n = 3001, 4096
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+n-1))
		signTestRequest(t, req, signer, path, query, nil, time.Now(), nil)
		r := httptest.NewRecorder()
		srv.ServeHTTP(r, req)
		start := (i << 20) + off
		if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), raw[start:start+n]) {
			t.Fatal("signed range differs", i, r.Code)
		}
	}
	t.Logf("MA2820 apply=1 arm=%s pair=%s rows=%d packs=%d bytes=%d id=%s signed=%d alloc=%d cpu=%d wall=%d",
		os.Getenv("MA2820_MODE"), os.Getenv("MA2820_PAIR"), rep.ChunksPacked, rep.PacksWritten, rep.PackBytes,
		hashTree(t, filepath.Join(dir, "packs")), objects, z.TotalAlloc-a.TotalAlloc, c.Nanoseconds(), w.Nanoseconds())
}
