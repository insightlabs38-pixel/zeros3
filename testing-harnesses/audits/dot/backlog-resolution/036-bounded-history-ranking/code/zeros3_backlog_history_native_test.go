package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeHistoryPlan(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_HISTORY_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	// Actual source-file windows, not generated scores. Use one same-key
	// history with distinct source regions and a separate nearby-version control.
	for _, shape := range []string{"distinct", "nearby"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const n = 180
			const size = 8192
			for i := range n {
				off := i * size
				if shape == "nearby" {
					off = 0
				}
				data := bytes.Clone(source[off : off+size])
				if shape == "nearby" {
					copy(data[(i*17)%(size-32):], fmt.Sprintf("version-%06d", i))
				}
				if _, e = backlogNativeRankPut(s, data); e != nil {
					t.Fatal(e)
				}
			}
			pol := AuthPolicy{AllowDelta: true, AllowRep: false, Strategy: "mixed", Order: "oldest", Candidates: 4, MaxDepth: 2, MinObject: 4096}
			start := time.Now()
			report, e := s.AuthorityMigrate(pol)
			if e != nil {
				t.Fatal(e)
			}
			body, e := json.Marshal(report.Plans)
			if e != nil {
				t.Fatal(e)
			}
			if report.Objects != n {
				t.Fatalf("want %d objects, got %d", n, report.Objects)
			}
			t.Logf("shape=%s objects=%d admitted=%d pinned=%d kept=%d cdc=%d added=%d exact-plan=%x elapsed=%v", shape, report.Objects, report.Admitted, report.Pinned, report.KeptCDC, report.CDCBytes, report.AddedBytes, sha256.Sum256(body), time.Since(start))
		})
	}
}

func backlogNativeRankPut(s *Store, body []byte) (*objectEntry, error) {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested("b", "k", ing, "application/octet-stream", nil, putCondition{})
}
