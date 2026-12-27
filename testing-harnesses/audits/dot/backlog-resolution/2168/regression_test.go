package main

import (
	"context"
	"fmt"
	"io"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestBacklogNativeExperimentPool2168(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cred := Credentials{AccessKeyID: "LOCAL2168", SecretAccessKey: "OwnedLocalPoolExperiment"}
	node := func() (*Store, *httptest.Server, syncClientConfig) {
		s, e := OpenStore(t.TempDir())
		must(e)
		srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
		t.Cleanup(func() { srv.Close(); s.Close() })
		return s, srv, syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard, Workers: 2}
	}
	source, _, cfg := node()
	a, aSrv, _ := node()
	b, bSrv, _ := node()
	ctx := context.Background()
	pa, e := source.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2146/plain", "", "")
	must(e)
	ch, e := source.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2146/sharded", "", "")
	must(e)
	makeCap := func(tree, parent string) *CaptureResult {
		req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "experiment-pool-local", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "body", Role: "data"}}, Parent: parent}, Members: []CaptureMember{{Name: "body", Kind: "tree", ID: tree}}}
		x, e := source.CaptureTake(req, nil)
		must(e)
		return x
	}
	name := func(c *CaptureResult) string { return fmt.Sprintf("%s@%d", c.Series, c.Generation) }
	parent := makeCap(pa.Tree, "")
	middle := makeCap(ch.Tree, name(parent))
	child := makeCap(pa.Tree, name(middle))
	oldParent, oldChild := "capture:"+name(parent), "capture:"+name(child)
	target := "experiment:" + name(child)
	r, lin, _, e := poolRootAt(cfg, target)
	must(e)
	if r.Name != target || lin != "experiment:"+child.Series || len(r.Parts) != 5 || r.Parts[4].ID != child.Series {
		t.Fatal(r, lin)
	}
	latest, _, _, e := poolRootAt(cfg, "experiment:"+child.Series)
	must(e)
	if !slices.Equal(r.Parts, latest.Parts) || latest.Name != r.Name {
		t.Fatal("latest must pin exact selected generation")
	}
	p := &poolClient{base: cfg, workers: 2}
	must(p.create("experiment-pool-local", 2, 10, []PoolMember{{Name: "a", Endpoint: aSrv.URL, Domain: "a"}, {Name: "b", Endpoint: bSrv.URL, Domain: "b"}}, true))
	_, e = p.put(cfg, oldParent, false)
	must(e)
	_, e = p.put(cfg, oldChild, false)
	must(e)
	only, _, onlyCfg := node()
	_, e = p.get(onlyCfg, []string{oldChild})
	must(e)
	if _, e := only.ExperimentAt(parent.Series, parent.Generation); e == nil {
		t.Fatal("ordinary capture behavior changed")
	}
	if _, _, _, e := poolRootAt(onlyCfg, target); e == nil {
		t.Fatal("incomplete lineage accepted")
	}
	dry, e := p.put(cfg, target, true)
	must(e)
	if dry.Root != target || p.cat.lineage(lin) != nil {
		t.Fatal("dry wrote catalog")
	}
	put, e := p.put(cfg, target, false)
	must(e)
	if len(put.Members) != 2 {
		t.Fatal(put)
	}
	verify := func(s *Store) {
		for _, cap := range []*CaptureResult{parent, middle, child} {
			x, e := s.ExperimentShow(cap.Series, cap.Generation, true)
			must(e)
			for _, m := range x.Available {
				if !m.Ready {
					t.Fatal("physical member unavailable", m)
				}
			}
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	verify(a)
	verify(b)
	reopened := &poolClient{base: cfg, workers: 2}
	must(reopened.open(aSrv.URL, p.cat.ID))
	status, e := reopened.status(true)
	must(e)
	if status.Whole != 3 {
		t.Fatal("expected three verified explicit/ordinary roots", status)
	}
	recipient, _, recCfg := node()
	mv, e := reopened.get(recCfg, []string{target})
	must(e)
	if len(mv) != 1 {
		t.Fatal(mv)
	}
	verify(recipient)
	must(poolCheckExperimentParts(recCfg, &r))
	// Forget a separately placed ordinary parent and then the separately placed child; both remain needed by the closed root.
	for _, n := range []string{oldParent, oldChild} {
		var lineage string
		must(reopened.change(func(c *PoolCatalog) error {
			for i := range c.Lineages {
				l := &c.Lineages[i]
				if rr := l.root(n); rr != nil {
					rr.Drop = true
					lineage = l.Name
					return nil
				}
			}
			return fmt.Errorf("missing root to forget")
		}))
		must(reopened.sweep(lineage))
		verify(a)
		verify(b)
	}
	_, e = reopened.repair([]string{lin})
	must(e)
	status, e = reopened.status(true)
	must(e)
	if status.Whole != 1 {
		t.Fatal("expected one verified closure", status)
	}
	for _, h := range reopened.holders(reopened.cat.lineage(lin).root(target)) {
		must(poolCheckExperimentParts(reopened.cfg(h), &r))
	}
	t.Logf("actual two local copies and independent get root=%s parts=%d bytes=%d chunks=%d shared ordinary forget/reopen/repair exact", r.Name, len(r.Parts), r.Bytes, r.Chunks)
	// Semantic closure check rejects a mismatched vector even when the actual trees all exist.
	wrong := r
	wrong.Parts = slices.Clone(r.Parts[1:])
	if poolCheckExperimentParts(recCfg, &wrong) == nil {
		t.Fatal("partial semantic closure accepted")
	}
}
