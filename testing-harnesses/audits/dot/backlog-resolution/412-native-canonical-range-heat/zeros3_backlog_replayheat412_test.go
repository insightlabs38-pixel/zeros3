package main

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func rh412Trace(t *testing.T, s *Store, objs []heat93Object, mode string, budget int64, form string) {
	t.Helper()
	s.SetWindowCache(0)
	s.SetWindowCache(budget)
	defer s.SetWindowCache(0)
	var hits, misses, decode int64
	var cpu, wall time.Duration
	var coldPred, rollingPred, observed time.Duration
	var training [3]time.Duration
	var count [3]int
	for i := range 144 {
		k := i % len(objs)
		raw := objs[k].raw
		var off int64
		switch mode {
		case "uniform":
			off = int64((i*97123 + 511) % (len(raw) - 4096))
		case "skew":
			if i%5 != 0 {
				off = int64((i%4)*4096 + 32768)
			} else {
				off = int64((i*97123 + 511) % (len(raw) - 4096))
			}
		case "shift":
			if i%5 != 0 {
				base := 32768
				if i >= 72 {
					base = len(raw) / 2
				}
				off = int64(base + (i%4)*4096)
			} else {
				off = int64((i*97123 + 511) % (len(raw) - 4096))
			}
		}
		_, m, e := s.headServed("b", objs[k].key)
		if e != nil {
			t.Fatal(e)
		}
		before := s.WindowCacheStats()
		at, ct := time.Now(), heat93CPU()
		p, e := s.readServedRange(m, off, off+4096)
		u := heat93CPU() - ct
		w := time.Since(at)
		if e != nil || !bytes.Equal(p, raw[off:off+4096]) {
			t.Fatal("exact local range", mode, k, off, e)
		}
		after := s.WindowCacheStats()
		dh := after.Hits - before.Hits + after.SpanHits - before.SpanHits
		dm := after.Misses - before.Misses + after.SpanMisses - before.SpanMisses
		hits += dh
		misses += dm
		decode += after.DecodeNS - before.DecodeNS
		cpu += u
		wall += w
		// Train on earlier requests, score later predictions before updating.
		if i >= 48 {
			if count[k] > 0 {
				rollingPred += training[k] / time.Duration(count[k])
			}
			observed += u
		} else {
			coldPred += u
		}
		training[k] += u
		count[k]++
	}
	t.Logf("mode=%s form=%s budget=%d reads=144 cpu=%s wall=%s hits=%d misses=%d decode_ns=%d train_cpu=%s running_prior_prediction=%s observed_holdout_cpu=%s", mode, form, budget, cpu, wall, hits, misses, decode, coldPred, rollingPred, observed)
}
func TestBacklogReplayHeat412(t *testing.T) {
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
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || r.Failed != 0 {
		t.Fatal(e, r.Failed)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	l, p, e := heat93Allocation(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("native compact logical=%d allocated=%d", l, p)
	for _, o := range objs {
		rec, e := s.authLoad(o.sha)
		if e != nil || rec == nil {
			t.Fatal("native compact record", e)
		}
		t.Logf("actual key=%s bytes=%d form=%d", o.key, len(o.raw), rec.Form)
	}
	for _, mode := range []string{"uniform", "skew", "shift"} {
		for _, budget := range []int64{0, 2 << 20, 16 << 20} {
			rh412Trace(t, s, objs, mode, budget, "archive")
		}
	}
	for _, o := range objs {
		if e = s.AuthorityRevert(o.sha); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	l, p, e = heat93Allocation(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("native materialized logical=%d allocated=%d", l, p)
	for _, mode := range []string{"uniform", "skew", "shift"} {
		for _, budget := range []int64{0, 2 << 20, 16 << 20} {
			rh412Trace(t, s, objs, mode, budget, "materialized")
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
}
