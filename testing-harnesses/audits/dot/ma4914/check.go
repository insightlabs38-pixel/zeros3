package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma4914CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA4914ExactStatsViews(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() { s.Close() }()
	defer statsViewMA4912.Store(0)
	for _, b := range []string{"sets", "other", "empty"} {
		mustOK(t, s.CreateBucket(b))
	}
	put := func(b, k string, data []byte) {
		defer s.beginOp()()
		ing, err := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
		mustOK(t, err)
		_, err = s.commitIngested(b, k, ing, "application/octet-stream", nil, putCondition{})
		mustOK(t, err)
	}
	const rows = 288
	for v := range 9 {
		for i := range rows {
			bucket := "sets"
			if i%3 == 0 {
				bucket = "other"
			}
			key := fmt.Sprintf("g%d/%03d", i%8, i)
			body := bytes.Repeat([]byte{byte(v), byte(i % 7), byte(i % 3)}, 102+v)
			put(bucket, key, body)
		}
	}
	put("sets", "deleted", []byte("delete kept in history"))
	mustOK(t, s.DeleteObject("sets", "deleted"))
	_, e = s.CreateMultipartUpload("sets", "g1/active", "application/octet-stream", nil)
	mustOK(t, e)
	stock, e := s.computeStats(statsScope{})
	mustOK(t, e)
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	s.mu.Lock()
	folded := s.ns.gen != nil && s.ns.hist.dir.Rows > 0 && s.ns.histMut.n == 0
	s.mu.Unlock()
	if !folded {
		t.Fatal("history was not read from a reopened checkpoint")
	}
	after, e := s.computeStats(statsScope{})
	mustOK(t, e)
	if stock.HistoricalVersionCount != after.HistoricalVersionCount || stock.HistoricalVersionLogicalBytes != after.HistoricalVersionLogicalBytes {
		t.Fatal("reopen changed retained history")
	}
	cases := []struct {
		scope                   statsScope
		count, history, buckets int
	}{
		{statsScope{}, rows, rows*3 + 1, 3},
		{statsScope{bucket: "sets", prefix: "g1/"}, 24, 192, 1},
		{statsScope{bucket: "sets", key: "g1/001"}, 1, 8, 1},
		{statsScope{bucket: "empty"}, 0, 0, 1},
		{statsScope{bucket: "missing"}, 0, 0, 0},
	}
	for id, c := range cases {
		var base []byte
		rounds := 5
		if id >= 3 {
			rounds = 1
		}
		for round := -1; round < rounds; round++ {
			for k := range 4 {
				arm := (round + k + 4) % 4
				mode := int64(0)
				if arm == 1 {
					mode = 2
				}
				if arm == 2 {
					mode = 6
				}
				statsViewMA4912.Store(mode)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				cpu, start := ma4914CPU(t), time.Now()
				r, e := s.computeStats(c.scope)
				ns := time.Since(start).Nanoseconds()
				cpu = ma4914CPU(t) - cpu
				runtime.ReadMemStats(&after)
				mustOK(t, e)
				if r.BucketCount != c.buckets || r.CurrentObjectCount != c.count || r.HistoricalVersionCount != int64(c.history) {
					t.Fatalf("unexpected fixture counts case=%d: buckets=%d current=%d history=%d", id, r.BucketCount, r.CurrentObjectCount, r.HistoricalVersionCount)
				}
				body, e := json.Marshal(r)
				mustOK(t, e)
				if base != nil && !bytes.Equal(body, base) {
					t.Fatalf("stats differ at case %d arm %d\ngot %s\nwant %s", id, arm, body, base)
				}
				base = body
				if id < 3 && round >= 0 {
					t.Logf("MA4914 scope=%d r=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d", id, round, arm, len(body), after.TotalAlloc-before.TotalAlloc, cpu, ns)
				}
			}
		}
	}
}
