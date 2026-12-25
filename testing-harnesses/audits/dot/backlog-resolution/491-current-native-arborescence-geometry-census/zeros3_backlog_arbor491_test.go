package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogArbor491(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf", "dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-24.dex", "dex111-corpus/calendar-25.dex"}
	var data [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
		t.Logf("source=%s sha=%x bytes=%d", p, sha256.Sum256(b), len(b))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	for i, b := range data {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("ver/%02d", i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	state := ce465Immutable(t, s, len(data)-1)
	p := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, AllowRep: true, Order: "newest", Workers: 2, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{0, 32}}
	var prev OptimizeReport
	for rep := 0; rep < 3; rep++ {
		backlogArbor491Mu.Lock()
		backlogArbor491 = nil
		backlogArbor491Mu.Unlock()
		at := time.Now()
		r, e := s.AuthorityOptimize(t.Context(), p)
		wall := time.Since(at)
		if e != nil || r.Failed != 0 || ce465Immutable(t, s, len(data)-1) != state {
			t.Fatal("valid dry optimizer", e)
		}
		if rep > 0 && (r.Current != prev.Current || r.Planned != prev.Planned || r.Options != prev.Options || !reflect.DeepEqual(r.Changes, prev.Changes)) {
			t.Logf("same-state plan differed rep=%d options=%d/%d bytes=%d/%d", rep, prev.Options, r.Options, prev.Planned.Bytes, r.Planned.Bytes)
		}
		prev = r
		backlogArbor491Mu.Lock()
		ev := slices.Clone(backlogArbor491)
		backlogArbor491Mu.Unlock()
		var n, edges, levels, scans, chosen int
		var ns int64
		for i, x := range ev {
			n = max(n, x.n)
			edges = max(edges, x.edges)
			levels = max(levels, x.levels)
			scans += x.scans
			chosen += x.selected
			ns += x.ns
			t.Logf("rep=%d call=%d n=%d edges=%d levels=%d scanned=%d chosen=%d ns=%d", rep, i, x.n, x.edges, x.levels, x.scans, x.selected, x.ns)
		}
		t.Logf("rep=%d calls=%d max_n=%d max_edges=%d max_levels=%d scans=%d chosen=%d total_solver_ns=%d search_seconds=%.6f candidate_seconds=%.6f wall=%s partitions=%d largest=%d planned=%d options=%d", rep, len(ev), n, edges, levels, scans, chosen, ns, r.SearchSeconds, r.CandidateSeconds, wall, r.Partitions, r.LargestPartition, r.Planned.Bytes, r.Options)
	}
	p.Apply = true
	r, e := s.AuthorityOptimize(t.Context(), p)
	if e != nil || r.Failed != 0 {
		t.Fatal(e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	for i, b := range data {
		o447Check(t, s, fmt.Sprintf("ver/%02d", i), b)
	}
	o447Deep(t, s)
}
