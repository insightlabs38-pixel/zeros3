//go:build f19

package main

// F19 exploratory arm (after the holdout): does an arrival-time resemblance verdict let the deferred pass skip work?
// Runs one offline authority optimize pass in process on an existing store with the CLI's default optimize policy
// (mixed profile, order newest, depth 2, bases 2, 4 candidates, region discovery, localities 0,32,256, apply), either
// unscoped or scoped to the families listed in F19_SCOPES (one key prefix per line, bucket "b"; the DF27 scope
// mechanism). Excluding the families whose every overwrite the arrival gate scored below 0.05 is the tested rule.
//
//	F19_STORE F19_OUT F19_LABEL [F19_SCOPES]
//
// go test -tags f19 -run TestF19Excl -count=1 -timeout 0

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestF19Excl(t *testing.T) {
	root := os.Getenv("F19_STORE")
	if root == "" {
		t.Skip("F19_STORE unset")
	}
	out, err := os.OpenFile(os.Getenv("F19_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	rec := f19Rec{out}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "newest", MaxDepth: 2, MaxBases: 2, MinSaving: 0.10, Candidates: 4,
		AllowRep: true, AllowDelta: true, Workers: 2, Apply: true}, Profile: "mixed", Algorithm: "global",
		Discovery: "region", AnchorBytes: 8, Locality: []int{0, 32, 256}}
	nscopes := 0
	if p := os.Getenv("F19_SCOPES"); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, ln := range strings.Split(string(b), "\n") {
			if ln = strings.TrimSpace(ln); ln != "" {
				pol.scopes = append(pol.scopes, optScope{Bucket: "b", Prefix: ln})
			}
		}
		nscopes = len(pol.scopes)
	}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	c0, w0 := f19CPU(), time.Now()
	rep, err := s.AuthorityOptimize(context.Background(), pol)
	cpu, wall := f19CPU()-c0, time.Since(w0).Seconds()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	rec.emit(map[string]any{"kind": "F19_EXCL", "label": os.Getenv("F19_LABEL"), "scopes": nscopes, "cpu_s": cpu,
		"wall_s": wall, "rep": f19Summ(rep), "alloc_after": f19Alloc(root)})
}
