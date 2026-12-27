package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// DF225: an explicit pass compares the live graph with its full scan. Snapshots published or removed between the
// scan's listing and the graph's are not a difference of the two (DF204 saw the graph dropped 9 to 14 times in 1.5 s).
func TestDF225GraphAuditSnapshotCut(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // as DF49's: the graph is compared with an oracle that counts no records
	df49Verify(t)
	s, _ := df48Store(t)
	defer s.Close()
	put := func(k string, i int) {
		_, err := s.PutObject("b", k, b4Body(i, 700), "application/octet-stream", nil)
		mustOK(t, err)
	}
	snap := func() string {
		id := newUUIDv7()
		_, err := s.publishSnapshotRetry(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b"})
		mustOK(t, err)
		return id
	}
	for i := range 8 {
		put(fmt.Sprintf("k%d", i), i)
	}
	old := snap() // the only root of k0's first version, once k0 changes
	put("k0", 100)
	df49Mark(t, s, true)
	if _, rep := df49Mark(t, s, true); rep.GraphMark != "delta" {
		t.Fatalf("second mark: %q", rep.GraphMark)
	}
	young := snap() // published after the graph's last mark: new to it
	put("k1", 101)
	step := 0
	cases := []struct {
		name  string
		after func()
		audit string // the pass's GraphAudit
	}{
		{"published after the scan", func() { put("k2", 102); snap() }, ""},
		{"counted, removed after the scan", func() { mustOK(t, s.deleteSnapshot(old)) }, ""},
		{"listed by the scan only", func() { mustOK(t, s.deleteSnapshot(young)) }, "inconclusive"},
	}
	for _, c := range cases {
		if c.name == "listed by the scan only" { // a snapshot the graph has not counted yet
			put("k3", 103)
			young = snap()
		}
		testHook = func(p string) {
			if p == "graph audit" {
				c.after()
				step++
			}
		}
		_, rep := df49Mark(t, s, false)
		testHook = nil
		if rep.GraphMark != "audit" || !strings.HasPrefix(rep.GraphAudit, c.audit) || (c.audit == "") != (rep.GraphAudit == "") {
			t.Fatalf("%s: graph %q, audit %q", c.name, rep.GraphMark, rep.GraphAudit)
		}
		rr, rep := df49Mark(t, s, true)
		if rep.GraphMark != "delta" {
			t.Fatalf("%s, the next mark: %q", c.name, rep.GraphMark)
		}
		df49Check(t, s, c.name+", the next mark", rr)
	}
	if step != len(cases) {
		t.Fatalf("the hook ran %d times", step)
	}
}
