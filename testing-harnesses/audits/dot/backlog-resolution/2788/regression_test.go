package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogStatsSharedNative2788(t *testing.T) {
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
		if i%3 == 0 {
			must(s.KeepVersions(b))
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
		if i%3 == 0 {
			for j := 0; j < 8; j++ {
				_, e = s.PutObject(b, fmt.Sprintf("key-%04d", j), raw[800000+j*64:800064+j*64], "", nil)
				must(e)
			}
		}
	}
	// Actual cross-category root control.
	v, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Volume: v.Volume, Expect: v.Gen, Write: []TransactionWrite{{Offset: 4096, Ranges: []RootRange{{Data: raw[0:4096]}}}}}, {Tree: tr.Tree, Expect: tr.Gen, Do: []FileTreeOp{{Op: "put", Path: "/data", Data: raw[0:4096]}}}}})
	must(e)
	must(s.nsPublishNow(0))
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	equal := func(a, b StatsResult) {
		t.Helper()
		if !reflect.DeepEqual(a, b) {
			x, _ := json.Marshal(a)
			y, _ := json.Marshal(b)
			t.Fatalf("complete stats differ\n%s\n%s", x, y)
		}
	}
	var oracle StatsResult
	for i := 0; i < 6; i++ {
		candidate := i%2 != 0
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		at := time.Now()
		var got StatsResult
		if candidate {
			got, e = s.computeStats(statsScope{})
		} else {
			got, e = s.stockStats2788(statsScope{})
		}
		must(e)
		elapsed := time.Since(at)
		runtime.ReadMemStats(&after)
		if i == 0 {
			oracle = got
		} else {
			equal(oracle, got)
		}
		if got.BucketCount != 36 || got.CurrentObjectCount != 8192 || got.HistoricalVersionCount != 88 {
			t.Fatal("actual counts", got.BucketCount, got.CurrentObjectCount, got.HistoricalVersionCount)
		}
		t.Logf("actual complete native stats candidate=%t wall=%s alloc=%d mallocs=%d", candidate, elapsed, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
	}
	for _, sel := range []statsScope{{bucket: "fixture-00"}, {bucket: "fixture-35"}, {bucket: "missing"}, {bucket: "fixture-00", prefix: "key-00"}, {bucket: "fixture-00", key: "key-0001"}} {
		a, e := s.stockStats2788(sel)
		must(e)
		b, e := s.computeStats(sel)
		must(e)
		equal(a, b)
	}
	// Both paths reject the same namespace error without substituting a partial report.
	sentinel := errors.New("test namespace unavailable")
	s.mu.Lock()
	previous := s.ns.damaged
	s.ns.damaged = sentinel
	s.mu.Unlock()
	_, a := s.stockStats2788(statsScope{})
	_, b := s.computeStats(statsScope{})
	s.mu.Lock()
	s.ns.damaged = previous
	s.mu.Unlock()
	if !errors.Is(a, sentinel) || !errors.Is(b, sentinel) {
		t.Fatal("namespace error class", a, b)
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
}
