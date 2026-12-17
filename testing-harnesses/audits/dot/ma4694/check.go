package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA4694ForkDescriptor(t *testing.T) {
	srv, _, _, closeFn := newForkTestServer(t, "src", "dst")
	defer closeFn()
	data := df121Rand(19, 12<<20)
	put := func(b, k string, d []byte, md map[string]string) {
		t.Helper()
		if _, err := srv.store.PutObject(b, k, d, "application/octet-stream", md); err != nil {
			t.Fatal(err)
		}
	}
	md := map[string]string{"owner": "one", "revision": "four"}
	put("src", "large", data, md)
	put("dst", "same", data, md)
	put("dst", "different", []byte("different"), md)
	put("dst", "meta", data, map[string]string{"owner": "two"})
	tiny := df121Rand(20, 4096)
	put("src", "tiny", tiny, nil)
	put("dst", "tiny", tiny, nil)
	put("src", "empty", nil, nil)
	put("dst", "empty", nil, nil)
	take := func(req nsBatchRequest, f func(nsBatchRequest, *snapshotIndex, int, *nsBatchOutcome) *nsEntry) (*nsEntry, nsBatchOutcome) {
		var out nsBatchOutcome
		e := f(req, nil, 0, &out)
		return e, out
	}
	for _, c := range []struct {
		src, dst, stage string
		skip            bool
	}{
		{"large", "same", "done", true}, {"large", "different", "conflict", true}, {"large", "meta", "conflict", true},
		{"large", "absent", "", true}, {"large", "same", "", false}, {"empty", "empty", "done", true},
		{"missing", "same", "source", true}, {"tiny", "tiny", "done", true}, {"tiny", "tiny-absent", "", true},
	} {
		req := nsBatchRequest{Op: "fork", SourceBucket: "src", DestBucket: "dst", IfUnchanged: c.skip, Items: []nsBatchEntry{{Source: c.src, Dest: c.dst}}}
		a, oa := take(req, srv.nsReadOriginalMA4694)
		b, ob := take(req, srv.nsRead)
		if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(oa, ob) || oa.Stage != c.stage {
			t.Fatalf("%+v: %v != %v", c, oa, ob)
		}
		if c.src == "large" && c.dst == "same" && c.skip && oa.Chunks < 64 {
			t.Fatalf("too few actual source records: %d", oa.Chunks)
		}
		if c.src != "large" && c.src != "tiny" {
			continue
		}
		fs := []func(nsBatchRequest, *snapshotIndex, int, *nsBatchOutcome) *nsEntry{srv.nsReadOriginalMA4694, srv.nsRead, srv.nsReadOriginalMA4694}
		for round := range 3 {
			for offset := range 3 {
				index := (offset + round) % 3
				var m0, m1 runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&m0)
				started := time.Now()
				for range 250 {
					got, o := take(req, fs[index])
					if o.Stage != c.stage || (got != nil) != (a != nil) {
						t.Fatal("different route")
					}
				}
				elapsed := time.Since(started)
				runtime.ReadMemStats(&m1)
				fmt.Printf("MA4694 source=%s dest=%s skip=%t round=%d arm=%d ns=%d alloc_bytes=%d alloc_count=%d\n", c.src, c.dst, c.skip, round, index, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs)
			}
		}
	}
}
