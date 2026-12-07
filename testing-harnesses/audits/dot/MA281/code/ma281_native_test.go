package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA281ActualDuplicateSegmentBatch(t *testing.T) {
	n, e := strconv.Atoi(os.Getenv("MA281_N"))
	if e != nil {
		t.Fatal(e)
	}
	repeated, e := strconv.Atoi(os.Getenv("MA281_REPEAT"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if !s.segmentsEnabled() {
		t.Fatal("segment policy not active")
	}
	all := make([]segRecord, n)
	for i := range all {
		b := []byte(fmt.Sprintf("native populated segment body %d", i))
		all[i] = segRecord{sum: sha256.Sum256(b), data: b}
	}
	if e = s.segs.commit(all); e != nil {
		t.Fatal(e)
	}
	in := append([]segRecord(nil), all...)
	if repeated == 1 {
		for i := range in {
			in[i] = all[i%min(8, len(all))]
		}
	}
	if e = s.segs.commit(in); e != nil {
		t.Fatal(e)
	}
	records := s.segs.nRecords.Load()
	bytes0 := s.segs.nBytes.Load()
	var x, y runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&x)
	start := time.Now()
	const runs = 640
	for range runs {
		if e = s.segs.commit(in); e != nil {
			t.Fatal(e)
		}
	}
	ns := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&y)
	if records != int64(n) || s.segs.nRecords.Load() != records || s.segs.nBytes.Load() != bytes0 {
		t.Fatal("known-body offers unexpectedly wrote")
	}
	for _, r := range all {
		if _, ok := s.packLookup(r.sum); !ok {
			t.Fatal("lost member")
		}
	}
	fmt.Printf("NATIVE281 %d %d %d %d %d %d\n", n, repeated, runs, ns, y.TotalAlloc-x.TotalAlloc, bytes0)
}
