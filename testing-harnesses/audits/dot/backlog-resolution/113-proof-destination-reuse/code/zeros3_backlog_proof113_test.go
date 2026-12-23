package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

func proof113Pin(t *testing.T, s *Store, data []byte) *authRecord {
	t.Helper()
	r := &authRecord{SHA: sha256.Sum256(data), Size: int64(len(data)), Gen: 1, Form: authFormPin}
	for off := 0; off < len(data); off += 64 << 10 {
		p := data[off:min(off+(64<<10), len(data))]
		id, e := s.casWrite(p)
		if e != nil {
			t.Fatal(e)
		}
		r.Pieces = append(r.Pieces, authPiece{SHA: id, Len: int64(len(p))})
	}
	return r
}
func proof113Check(t *testing.T, s *Store, r *authRecord, raw []byte, probes, reps int, label string) {
	t.Helper()
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	at, cpu := time.Now(), heat93CPU()
	var fetched int64
	var price float64
	for i := 0; i < reps; i++ {
		var out bytes.Buffer
		f, p, e := s.authProveWithOutput(t.Context(), r, nil, probes, &out)
		if e != nil || !bytes.Equal(out.Bytes(), raw) || sha256.Sum256(out.Bytes()) != r.SHA {
			t.Fatal("native proof exact output", label, e)
		}
		if i > 0 && (f != fetched || p != price) {
			t.Fatal("proof quantities changed")
		}
		fetched, price = f, p
	}
	runtime.ReadMemStats(&b)
	t.Logf("label=%s form=%d bytes=%d probes=%d trials=%d fetched=%d probeFetched=%.6f alloc_per=%.1f allocs_per=%.2f cpu=%s wall=%s SHA=%x", label, r.Form, len(raw), probes, reps, fetched, price, float64(b.TotalAlloc-a.TotalAlloc)/float64(reps), float64(b.Mallocs-a.Mallocs)/float64(reps), heat93CPU()-cpu, time.Since(at), r.SHA)
}
func TestBacklogProof113(t *testing.T) {
	root := os.Getenv("ZEROS3_PROOF113_ROOT")
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	sort.Strings(files)
	if len(files) < 4 {
		t.Fatal("historical source fixture")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	raw, e := os.ReadFile(files[0])
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{1, 127, 4096, 4097, 65536, 1 << 20} {
		p := raw[:n]
		r := proof113Pin(t, s, p)
		for _, k := range []int{0, 3, 32} {
			proof113Check(t, s, r, p, k, 3, fmt.Sprintf("pin-%d", n))
		}
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	data := map[[32]byte][]byte{}
	for i, f := range files[:4] {
		p, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		data[sha256.Sum256(p)] = p
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 2, Candidates: 4, Workers: 2, MinSaving: 0.01}, Profile: "archive", Algorithm: "global"}
	if _, e = s.AuthorityOptimize(t.Context(), pol); e != nil {
		t.Fatal(e)
	}
	// Select all actual committed delta records in deterministic input order.
	count := 0
	for _, f := range files[:4] {
		p, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		id := sha256.Sum256(p)
		r, e := s.authLoad(id)
		if e != nil {
			t.Fatal(e)
		}
		if r == nil || r.Form != authFormDelta {
			continue
		}
		count++
		for _, n := range []int{0, 3, 8} {
			proof113Check(t, s, r, data[id], n, 2, "delta")
		}
	}
	if count == 0 {
		t.Fatal("actual native delta coverage")
	}
	heat93Verify(t, s)
}
