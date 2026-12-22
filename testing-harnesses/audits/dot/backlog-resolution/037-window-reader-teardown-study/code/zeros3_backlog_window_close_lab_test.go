package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogWindowCloseLifetime(t *testing.T) {
	src, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_HISTORY_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const size = 34 << 20
	body := make([]byte, size)
	for off := 0; off < size; {
		n := copy(body[off:], src)
		off += n
	}
	for i := 0; i < 4; i++ {
		for j := 0; j < 64; j++ {
			off := (i*791987 + j*517177) % (len(body) - 64)
			copy(body[off:], fmt.Sprintf("source revision %d %d", i, j))
		}
		e = func() error {
			defer s.beginOp()()
			ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
			if e != nil {
				return e
			}
			_, e = s.commitIngested("b", "k", ing, "application/octet-stream", nil, putCondition{})
			return e
		}()
		if e != nil {
			t.Fatal(e)
		}
	}
	body = nil
	src = nil
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	report, e := s.AuthorityMigrate(AuthPolicy{AllowDelta: true, Strategy: "mixed", Order: "oldest", MaxDepth: 2, Candidates: 2, MinSaving: .01, Workers: 2})
	if e != nil {
		t.Fatal(e)
	}
	runtime.ReadMemStats(&after)
	b, e := json.Marshal(report.Plans)
	if e != nil {
		t.Fatal(e)
	}
	if report.Objects != 4 {
		t.Fatalf("history objects %d", report.Objects)
	}
	t.Logf("objects=%d admitted=%d plan=%x before-heap=%d after-heap=%d before-idle=%d after-idle=%d released=%d alloc=%d elapsed=%v", report.Objects, report.Admitted, sha256.Sum256(b), before.HeapAlloc, after.HeapAlloc, before.HeapIdle, after.HeapIdle, after.HeapReleased, after.TotalAlloc-before.TotalAlloc, time.Since(start))
}
