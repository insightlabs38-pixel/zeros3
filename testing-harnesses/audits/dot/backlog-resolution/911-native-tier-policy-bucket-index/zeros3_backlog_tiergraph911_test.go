package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogTierGraph911(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_911_ROOT"), "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(s.CreateBucket("b"))
	want := map[string][]byte{}
	put := func(k string, b []byte) {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		must(e)
		want[k] = b
	}
	for i := 0; i < 256; i++ {
		k := fmt.Sprintf("grp/%03d/root", i)
		at := i * 2003 % (len(raw) - 4096)
		put(k, raw[at:at+4096])
	}
	capture := func() {
		entries, e := s.captureSnapshotEntries("b", "")
		must(e)
		must(s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
	}
	capture()
	pol := func(shift int) tierPolicy {
		p := tierPolicy{}
		tiers := []string{"hot", "warm", "cold"}
		for sc := range numScopes {
			p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Tier: tiers[(int(sc)+shift)%3]})
			for i := 0; i < 512; i++ {
				p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Bucket: "b", Prefix: fmt.Sprintf("grp/%03d/", i), Tier: tiers[(i+shift)%3]})
			}
		}
		p.canonicalize()
		return p
	}
	p := pol(0)
	must(saveTierPolicy(dir, p))
	check := func(stage string, reuse bool, expect string) {
		t.Helper()
		s.maintMu.Lock()
		defer s.maintMu.Unlock()
		ep, e := s.maintBegin()
		must(e)
		defer s.maintEnd(ep)
		end, _ := s.journalEnd()
		mans, parts, e := s.journalRoots(ep.jOff, end, ep.jSeq)
		must(e)
		opt := defaultMaintOptions()
		opt.reuse = reuse
		opt.Placement = true
		rep := MaintReport{Placement: &PlacementReport{}}
		tg, _ := s.maintPlacementTargets(rep.Placement)
		if tg == nil {
			t.Fatal(rep.Placement.PolicyError)
		}
		rr, e := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: end}, opt, tg, &rep)
		must(e)
		if !rr.OK() || s.graph == nil || s.graph.tiers == nil || !strings.HasPrefix(rep.GraphMark, expect) {
			t.Fatal("native tier graph", stage, rep.GraphMark, rr.Issues)
		}
		stock := &tierTargets{want: map[string]chunkWant{}}
		full, e := s.computeReachabilityObserved(false, stock.observer(stockResolver911(p)))
		must(e)
		if !full.OK() {
			t.Fatal(full.Issues)
		}
		if why := graphAuditTiers(s.graph, rr.tierTr, stock); why != "" {
			t.Fatal(stage, why)
		}
		for sc := range numScopes {
			if s.graph.tiers.rs.index[sc] == nil {
				t.Fatal("actual large scope index", sc)
			}
		}
		t.Logf("tiergraph911 stage=%s mark=%s livechunks=%d roots=%d history=%d snapshots=%d", stage, rep.GraphMark, len(stock.want), full.CurrentRootCount, full.HistoricalRootCount, full.SnapshotRootCount)
	}
	check("initial", true, "rebuild")
	for i := 0; i < 24; i++ {
		k := fmt.Sprintf("grp/%03d/root", i)
		at := (i*3079 + 4441) % (len(raw) - 4096)
		put(k, raw[at:at+4096])
	}
	capture()
	check("delta", true, "delta")
	check("audit", false, "audit")
	p = pol(1)
	must(saveTierPolicy(dir, p))
	check("policy-replacement", true, "rebuild")
	check("new-policy-delta", true, "delta")
	for k, b := range want {
		_, sm, e := s.headServed("b", k)
		must(e)
		got, e := s.readServedRange(sm, 0, int64(len(b)))
		must(e)
		if !bytes.Equal(got, b) {
			t.Fatal("exact source", k)
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
