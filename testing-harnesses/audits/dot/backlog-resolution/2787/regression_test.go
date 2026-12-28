package main

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogStatsSharedCapture2787(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	for i := 0; i < 36; i++ {
		b := fmt.Sprintf("fixture-%02d", i)
		must(s.CreateBucket(b))
		if i >= 32 {
			continue
		}
		for j := 0; j < 256; j += 64 {
			var ops []TransactionChange
			for k := j; k < j+64; k++ {
				n := (i*256 + k) * 64
				ops = append(ops, TransactionChange{Put: fmt.Sprintf("s3://%s/key-%04d", b, k), Base64: raw[n : n+64]})
			}
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: ops})
			must(e)
		}
	}
	must(s.nsPublishNow(0))
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	type result struct {
		buckets map[string]bool
		roots   *rootLog
		rows    int
	}
	scan := func(fused bool) (result, error) {
		out := result{buckets: map[string]bool{}, roots: &rootLog{}}
		if !fused {
			if e := s.statsCurrentBuckets(out.buckets); e != nil {
				return out, e
			}
			for _, n := range s.bucketNames() {
				out.buckets[n] = true
			}
		}
		s.mu.Lock()
		view, release, e := s.nsObjectView("")
		if fused {
			for n := range s.buckets {
				out.buckets[n] = true
			}
		}
		s.mu.Unlock()
		if e != nil {
			return out, e
		}
		defer release()
		out.roots.mans.reserve(view.rows())
		for view.next() {
			v, e := view.value()
			if e != nil {
				return out, s.nsFailed(e)
			}
			if fused {
				b, _, _ := bytes.Cut(view.key, []byte{0})
				out.buckets[string(b)] = true
			}
			out.roots.root(scopeCurrent, false, view.key, "", v.manifestUUID, v.manifestSHA256, v.size)
			out.rows++
		}
		return out, s.nsFailed(cmp.Or(view.err, e))
	}
	var oracle result
	for i := 0; i < 6; i++ {
		fused := i%2 != 0
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		at := time.Now()
		r, e := scan(fused)
		must(e)
		elapsed := time.Since(at)
		runtime.ReadMemStats(&after)
		if i == 0 {
			oracle = r
		} else if !maps.Equal(r.buckets, oracle.buckets) || r.rows != oracle.rows || !reflect.DeepEqual(r.roots, oracle.roots) {
			t.Fatal("exact bucket/root-log differed")
		}
		if r.rows != 8192 || len(r.buckets) != 36 {
			t.Fatal("actual membership", r.rows, len(r.buckets))
		}
		t.Logf("actual native current capture fused=%t rows=%d buckets=%d wall=%s alloc=%d mallocs=%d", fused, r.rows, len(r.buckets), elapsed, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
	}
	// Entire native stats oracle includes empty buckets and the same current object set.
	for _, sel := range []statsScope{{}, {bucket: "fixture-00"}, {bucket: "fixture-35"}, {bucket: "missing"}, {bucket: "fixture-00", prefix: "key-00"}} {
		res, e := s.computeStats(sel)
		must(e)
		if sel.bucket == "" {
			if res.BucketCount != 36 || res.CurrentObjectCount != 8192 {
				t.Fatal("complete stats", res.BucketCount, res.CurrentObjectCount)
			}
		} else if sel.bucket == "missing" {
			if res.BucketCount != 0 || res.CurrentObjectCount != 0 {
				t.Fatal("missing bucket")
			}
		} else if res.BucketCount != 1 {
			t.Fatal("scope bucket")
		}
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
}
