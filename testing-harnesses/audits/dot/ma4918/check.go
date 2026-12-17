package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma4918CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4918ReachHistoryGroups(t *testing.T) {
	for _, versions := range []int{1, 12} {
		t.Run(fmt.Sprint(versions), func(t *testing.T) { ma4918Reach(t, versions) })
	}
}
func ma4918Reach(t *testing.T, versions int) {
	srv, _, cfg, close := newSnapshotTestServer(t, "b")
	defer close()
	defer compactReachHistoryMA4918.Store(false)
	s := srv.store
	for v := 0; v <= versions; v++ {
		for i := range 224 {
			key := fmt.Sprintf("objects/g%d/%04d", i%4, i)
			data := bytes.Repeat([]byte{byte(i % 17), byte(v)}, 123+v)
			func() {
				defer s.beginOp()()
				ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
				mustOK(t, e)
				_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
			}()
		}
		if v == 1 {
			sn, e := createSnapshotRemote(cfg, "b", "objects/g1/")
			mustOK(t, e)
			if sn.ObjectCount != 56 {
				t.Fatalf("unexpected signed snapshot size: %d", sn.ObjectCount)
			}
		}
	}
	u, e := s.CreateMultipartUpload("b", "part", "application/octet-stream", nil)
	mustOK(t, e)
	func() {
		defer s.beginOp()()
		data := bytes.Repeat([]byte("part"), 441)
		ing, err := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data))})
		mustOK(t, err)
		_, err = s.commitPart("b", "part", u, 1, ing)
		mustOK(t, err)
	}()
	mustOK(t, s.nsConsolidate(false))
	var baseline []byte
	var sums [][32]byte
	var lengths []int64
	for r := -1; r < 5; r++ {
		for j := range 3 {
			arm := (r + j + 3) % 3
			compactReachHistoryMA4918.Store(arm == 1)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, start := ma4918CPU(t), time.Now()
			x, err := s.computeReachability(false)
			elapsed := time.Since(start).Nanoseconds()
			cpu = ma4918CPU(t) - cpu
			runtime.ReadMemStats(&b)
			mustOK(t, err)
			if !x.OK() || x.HistoricalRootCount != 224*versions || x.MultipartRootCount != 1 || x.SnapshotRootCount != 56 {
				t.Fatal("wrong fixture reachability")
			}
			data, err := json.Marshal(x)
			mustOK(t, err)
			if baseline != nil && (!bytes.Equal(data, baseline) || !slices.Equal(sums, x.tbl.keys) || !slices.Equal(lengths, x.tbl.lens)) {
				t.Fatal("reachability data or digest order differs")
			}
			if baseline == nil {
				baseline = data
				sums = slices.Clone(x.tbl.keys)
				lengths = slices.Clone(x.tbl.lens)
			}
			if r >= 0 {
				t.Logf("MA4918 versions=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d", versions, r, arm, b.TotalAlloc-a.TotalAlloc, cpu, elapsed)
			}
		}
	}

	// An observer retains the stock ordering even when the switch is on.
	changes := make([][]string, 2)
	for i := range 2 {
		compactReachHistoryMA4918.Store(i == 1)
		_, err := s.computeReachabilityObserved(false, func(sc rootScope, b, k string, refs []chunkRef) {
			changes[i] = append(changes[i], fmt.Sprint(sc, "/", b, "/", k, "/", refs))
		})
		mustOK(t, err)
	}
	if len(changes[0]) == 0 || !slices.Equal(changes[0], changes[1]) {
		t.Fatal("ordered observer changed")
	}
}
