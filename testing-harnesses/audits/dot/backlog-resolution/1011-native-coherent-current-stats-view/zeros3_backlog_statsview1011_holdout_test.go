package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogStatsView1011Holdout(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1011_ROOT"), "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModeOff)
	for _, b := range []string{"a", "b", "empty"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	n := 3072
	if os.Getenv("ZEROS3_1011_SMALL") != "" {
		n = 128
	}
	put := func(b, k string, off, sz int) error {
		q := raw[off : off+sz]
		done := s.beginOp()
		defer done()
		ing, e := s.ingestStream(bytes.NewReader(q), true, ingestOptions{size: int64(sz), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested(b, k, ing, "application/octet-stream", nil, putCondition{})
		}
		return e
	}
	for i := 0; i < n; i++ {
		b := []string{"a", "b"}[i%2]
		k := fmt.Sprintf("family/%03d/%05d", i/128, i)
		if e = put(b, k, (i*1741)%(len(raw)-512), 512); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < n; i += 16 {
		if e = put("a", fmt.Sprintf("family/%03d/%05d", i/128, i), (i*7211+77)%(len(raw)-512), 512); e != nil {
			t.Fatal(e)
		}
	}
	entries, e := s.captureSnapshotEntries("a", "")
	if e != nil {
		t.Fatal(e)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "a", Entries: entries}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	if _, e = s.CreateMultipartUpload("b", "pending", "", nil); e != nil {
		t.Fatal(e)
	}
	s.sealSegments()
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for phase := 0; phase < 2; phase++ {
		if phase == 1 {
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
		}
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("native deep", e, vr.Issues)
		}
		if phase == 0 && n > 128 {
			for _, sel := range []statsScope{{}, {bucket: "a"}, {bucket: "b", prefix: "family/000"}} {
				for trial := 0; trial < 16; trial++ {
					aa := trial%2 == 1
					var ns [2]int64
					for j := 0; j < 2; j++ {
						arm := (j + trial/2) % 2
						runtime.GC()
						at := time.Now()
						for rep := 0; rep < 4; rep++ {
							if aa || arm == 0 {
								_, e = s.computeStatsStock1011(sel)
							} else {
								_, e = s.computeStats(sel)
							}
							if e != nil {
								t.Fatal(e)
							}
						}
						ns[arm] = time.Since(at).Nanoseconds()
					}
					t.Logf("statsview1011_control scope=%+v trial=%d aa=%t first_ns=%d other_ns=%d", sel, trial, aa, ns[0], ns[1])
				}
			}
		}
		for _, sel := range []statsScope{{}, {bucket: "a"}, {bucket: "empty"}, {bucket: "absent"}, {bucket: "b", prefix: "family/000"}, {bucket: "a", key: "family/000/00000"}} {
			for trial := 0; trial < 3; trial++ {
				var res [2]StatsResult
				var dur [2]int64
				var alloc [2]uint64
				for i := 0; i < 2; i++ {
					which := (trial + i) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					if which == 0 {
						res[0], e = s.computeStatsStock1011(sel)
					} else {
						res[1], e = s.computeStats(sel)
					}
					if e != nil {
						t.Fatal(e)
					}
					dur[which] = time.Since(at).Nanoseconds()
					runtime.ReadMemStats(&b)
					alloc[which] = b.TotalAlloc - a.TotalAlloc
				}
				if !reflect.DeepEqual(res[0], res[1]) {
					t.Fatalf("exact stats mismatch phase=%d scope=%+v\nstock=%+v\ncandidate=%+v", phase, sel, res[0], res[1])
				}
				t.Logf("statsview1011 phase=%d count=%d scope=%+v trial=%d stock_ns=%d candidate_ns=%d stock_alloc=%d candidate_alloc=%d buckets=%d current=%d", phase, n, sel, trial, dur[0], dur[1], alloc[0], alloc[1], res[0].BucketCount, res[0].CurrentObjectCount)
			}
		}
	}
	// Coherent capture of current namespace and bucket set during a series of
	// real user-level mutations. Includes both empty and populated transient
	// bucket states; the entire stats report is not claimed to be transactional.
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 24; i++ {
			if e := s.CreateBucket("transient"); e != nil {
				errs <- e
				return
			}
			if e := put("transient", "key", i*1741, 512); e != nil {
				errs <- e
				return
			}
			if e := s.DeleteObject("transient", "key"); e != nil {
				errs <- e
				return
			}
			if e := s.DeleteBucket("transient"); e != nil {
				errs <- e
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 64; i++ {
			set := map[string]bool{}
			objs, e := s.snapshotNamespaceBuckets(set)
			if e != nil {
				errs <- e
				return
			}
			if !set["a"] || !set["b"] || !set["empty"] || len(set) < 3 || len(set) > 4 {
				errs <- fmt.Errorf("bucket capture %v", set)
				return
			}
			for _, o := range objs {
				if !set[o.bucket] {
					errs <- fmt.Errorf("current root outside captured bucket set")
					return
				}
			}
			if i%4 == 0 {
				r, e := s.computeStats(statsScope{bucket: "transient"})
				if e != nil || r.BucketCount > 1 || r.CurrentObjectCount > 1 || r.CurrentObjectCount > 0 && r.BucketCount != 1 {
					errs <- fmt.Errorf("coherent captured current scope: %v %v", r, e)
					return
				}
			}
		}
	}()
	wg.Wait()
	close(errs)
	for e = range errs {
		t.Fatal(e)
	}
}
