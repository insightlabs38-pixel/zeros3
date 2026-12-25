package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogGraph313AuthorityMixed(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	body := raw[:32<<20]
	names := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.appendObject(appendRequest{bucket: "b", key: "stream", size: int64(len(body))}, bytes.NewReader(body)); e != nil {
		t.Fatal(e)
	}
	var keys []string
	tails := map[string][]byte{}
	for i := 0; i < 16; i++ {
		k := fmt.Sprintf("copy/%02d", i)
		keys = append(keys, k)
		if _, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "stream", DstBucket: "b", DstKey: k, Directive: metadataDirectiveCopy}); e != nil {
			t.Fatal(e)
		}
	}
	source := map[string][]byte{}
	for i, n := range names {
		k := fmt.Sprintf("auth/%d", i)
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus", n+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		source[k] = b
		if _, e = seal199Put(s, "b", k, b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "copy/0", Tier: "cold"}, {Scope: "current", Bucket: "b", Prefix: "copy/1", Tier: "warm"}, {Scope: "current", Bucket: "b", Prefix: "auth/", Tier: "warm"}}}); e != nil {
		t.Fatal(e)
	}
	check := func(stage string, rr reachabilityResult, rep MaintReport) {
		t.Helper()
		if s.graph == nil || !strings.HasPrefix(rep.GraphMark, "delta") && stage != "initial" {
			t.Fatal("no graph delta", stage, rep.GraphMark)
		}
		c, m := graph271Sets(rr)
		full, e := s.reachabilityScan(false, nil)
		if e != nil || !full.OK() {
			t.Fatal(e, full.Issues)
		}
		fc, fm := graph271Sets(full)
		if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
			t.Fatal("exact whole side graph sets", stage)
		}
		t.Logf("stage=%s graph=%s reads=%d record_reads=%d counts=%x", stage, rep.GraphMark, rep.GraphReads, rep.GraphRecordReads, graph313Digest(s.graph))
		for k, want := range source {
			ent, sm, e := s.headServed("b", k)
			if e != nil || ent.size != int64(len(want)) {
				t.Fatal(e, k)
			}
			h := sha256.New()
			if e = s.eachServed(sm, 0, ent.size, func(p []byte) { h.Write(p) }); e != nil || !bytes.Equal(h.Sum(nil), sha256SumMixed(want)) {
				t.Fatal("native exact auth root", k, e)
			}
		}
	}
	rr, rep := graph271Mark(t, s, true, true)
	check("initial", rr, rep)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: "auth/", Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "archive", Algorithm: "global"}
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || r.Failed != 0 || r.Applied == 0 {
		t.Fatal("actual authority transition", e, r.Applied, r.Failed)
	}
	var target [32]byte
	for _, b := range source {
		sha := sha256.Sum256(b)
		a, e := s.authLoad(sha)
		if e != nil {
			t.Fatal(e)
		}
		if a != nil && a.Form == authFormDelta {
			target = sha
		}
	}
	if target == ([32]byte{}) {
		t.Fatal("actual native delta not present")
	}
	for phase := 0; phase < 2; phase++ {
		if phase == 1 {
			if e = s.AuthorityRevert(target); e != nil {
				t.Fatal("native authority revert", e)
			}
		}
		for i, k := range keys {
			p := (phase*len(keys) + i) * 2048
			extra := raw[p : p+2048]
			if _, e = s.appendObject(appendRequest{bucket: "b", key: k, off: int64(len(body) + len(tails[k])), size: 2048}, bytes.NewReader(extra)); e != nil {
				t.Fatal(e)
			}
			tails[k] = append(tails[k], extra...)
			zero := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
		}
		rr, rep = graph271Mark(t, s, true, true)
		check(fmt.Sprintf("mixed-%d", phase), rr, rep)
	}
	for _, k := range []string{keys[0], keys[len(keys)-1]} {
		ent, sm, e := s.headServed("b", k)
		if e != nil {
			t.Fatal(e)
		}
		h, w := sha256.New(), sha256.New()
		w.Write(body)
		w.Write(tails[k])
		if e = s.eachServed(sm, 0, ent.size, func(b []byte) { h.Write(b) }); e != nil || !bytes.Equal(h.Sum(nil), w.Sum(nil)) {
			t.Fatal("native exact paged root", e)
		}
	}
	q, e := s.Verify(true)
	if e != nil || !q.OK() {
		t.Fatal("native deep", e, q.Issues)
	}
}
func sha256SumMixed(b []byte) []byte { v := sha256.Sum256(b); return v[:] }
