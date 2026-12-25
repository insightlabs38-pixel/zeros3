package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"
	"time"
)

type cv414Receipt struct {
	records map[[32]byte][32]byte
	chunks  int
	bytes   int64
}

func cv414Verify(t *testing.T, s *Store, sha [32]byte) cv414Receipt {
	t.Helper()
	recs, e := s.authClosureOrder(sha, nil)
	if e != nil {
		t.Fatal(e)
	}
	r := cv414Receipt{records: map[[32]byte][32]byte{}}
	seen := map[[32]byte]bool{}
	for _, rec := range recs {
		data, e := rec.marshal()
		if e != nil {
			t.Fatal(e)
		}
		r.records[rec.SHA] = sha256.Sum256(data)
		cs, e := s.authRecordChunks(rec)
		if e != nil {
			t.Fatal(e)
		}
		for _, c := range cs {
			sum, e := decodeHexSHA256(c.SHA256)
			if e != nil {
				t.Fatal(e)
			}
			if seen[sum] {
				continue
			}
			seen[sum] = true
			b, e := s.casRead(sum)
			if e != nil || int64(len(b)) != c.Length || sha256.Sum256(b) != sum {
				t.Fatal("exact immutable component", e)
			}
			r.chunks++
			r.bytes += int64(len(b))
		}
	}
	return r
}
func cv414Same(t *testing.T, a, b cv414Receipt) {
	t.Helper()
	if a.chunks != b.chunks || a.bytes != b.bytes || len(a.records) != len(b.records) {
		t.Fatal("closure size changed")
	}
	for k, h := range a.records {
		if b.records[k] != h {
			t.Fatal("record changed")
		}
	}
}
func TestBacklogClosureVerify414(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	objs := heat93Source(t, root)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	for _, o := range objs {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(o.raw), true, ingestOptions{size: int64(len(o.raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true}
	out, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || out.Failed != 0 {
		t.Fatal(e, out.Failed)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	for _, o := range objs {
		rec, e := s.authLoad(o.sha)
		if e != nil || rec == nil {
			t.Fatal(e)
		}
		s.SetWindowCache(0)
		_, m, e := s.headServed("b", o.key)
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.readServedRange(m, 0, int64(len(o.raw)))
		if e != nil || !bytes.Equal(p, o.raw) {
			t.Fatal("native original full", e)
		}
		expected := cv414Verify(t, s, o.sha)
		for rep := range 5 {
			for i := range 2 {
				verify := (i+rep)%2 == 1
				at, cpu := time.Now(), heat93CPU()
				if verify {
					r := cv414Verify(t, s, o.sha)
					cv414Same(t, expected, r)
				} else {
					if _, _, e = s.authProve(rec, 0); e != nil {
						t.Fatal("native independent full proof", e)
					}
				}
				t.Logf("key=%s form=%d bytes=%d records=%d components=%d closure_bytes=%d rep=%d component_validation=%t cpu=%s wall=%s", o.key, rec.Form, len(o.raw), len(expected.records), expected.chunks, expected.bytes, rep, verify, heat93CPU()-cpu, time.Since(at))
			}
		}
		p, e = s.readServedRange(m, 0, int64(len(o.raw)))
		if e != nil || !bytes.Equal(p, o.raw) {
			t.Fatal("native final full", e)
		}
	}
	heat93Verify(t, s)
}
