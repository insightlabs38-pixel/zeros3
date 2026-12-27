package main

import (
	"context"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"
)

func TestBacklogActualPoolCapsuleParentClosure2155(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cred := Credentials{AccessKeyID: "LOCAL2155", SecretAccessKey: "OwnedCapsulePoolReference"}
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
	makeCap := func(tree, label, parent string) (*CaptureResult, string) {
		req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: label, Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "body", Role: "data"}}, Parent: parent}, Members: []CaptureMember{{Name: "body", Kind: "tree", ID: tree}}}
		x, e := source.CaptureTake(req, nil)
		must(e)
		return x, fmt.Sprintf("capture:%s@%d", req.Series, x.Generation)
	}
	parent, pname := makeCap(pa.Tree, "parent", "")
	child, cname := makeCap(ch.Tree, "child", fmt.Sprintf("%s@%d", parent.Series, parent.Generation))
	pShow, e := source.ExperimentShow(parent.Series, parent.Generation, true)
	must(e)
	cShow, e := source.ExperimentShow(child.Series, child.Generation, true)
	must(e)
	for _, x := range pShow.Available {
		if !x.Ready {
			t.Fatal("parent exact native source", x)
		}
	}
	for _, x := range cShow.Available {
		if !x.Ready {
			t.Fatal("child exact native source", x)
		}
	}
	if cShow.Parent != fmt.Sprintf("%s@%d", parent.Series, parent.Generation) {
		t.Fatal("actual native parent relation")
	}
	r, lin, _, e := poolRootAt(cfg, cname)
	must(e)
	if lin != "capture:"+child.Series || r.Name != cname {
		t.Fatal("actual pool root identity", r.Name, lin)
	}
	parentPresent := false
	for _, q := range r.Parts {
		if q.ID == parent.Series && q.Generation == parent.Generation {
			parentPresent = true
		}
	}
	t.Logf("actual stock pool child root parts=%d parent-in-closure=%t bytes=%d", len(r.Parts), parentPresent, r.Bytes)
	// Real local loopback pool, intentionally shared physical device. No remote failure claims.
	p := &poolClient{base: cfg}
	must(p.create("capsule-parent-local", 2, 10, []PoolMember{{Name: "a", Endpoint: aSrv.URL, Domain: "a"}, {Name: "b", Endpoint: bSrv.URL, Domain: "b"}}, true))
	put, e := p.put(cfg, cname, false)
	t.Logf("actual child-only pool put root=%s members=%v moved=%d error=%v", put.Root, put.Members, len(put.Moved), e)
	childOnly := e == nil
	for i, s := range []*Store{a, b} {
		x, ce := s.ExperimentShow(child.Series, child.Generation, true)
		_, pe := s.ExperimentAt(parent.Series, parent.Generation)
		ready := ce == nil
		if ready {
			for _, q := range x.Available {
				ready = ready && q.Ready
			}
		}
		v, ve := s.Verify(true)
		deep := ve == nil && v.OK()
		t.Logf("actual child-only member=%d capsule-ready=%t child-error=%v parent-present=%t parent-error=%v deep=%t deep-error=%v", i, ready, ce, pe == nil, pe, deep, ve)
		if childOnly && ce == nil && !ready {
			t.Fatal("child copy showed unavailable member after verified pool put")
		}
	}
	// Explicit parent then child is the scoped reference operation; both native members and a fresh recipient must recover exactly.
	_, e = p.put(cfg, pname, false)
	must(e)
	_, e = p.put(cfg, cname, false)
	must(e)
	for i, s := range []*Store{a, b} {
		for _, cap := range []*CaptureResult{parent, child} {
			x, e := s.ExperimentShow(cap.Series, cap.Generation, true)
			must(e)
			for _, m := range x.Available {
				if !m.Ready {
					t.Fatal("explicit parent closure ready", i, m)
				}
			}
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal("explicit parent closure deep", v.Issues)
		}
	}
	only, _, onlyCfg := node()
	_, e = p.get(onlyCfg, []string{cname})
	_, pe := only.ExperimentAt(parent.Series, parent.Generation)
	x, ce := only.ExperimentShow(child.Series, child.Generation, true)
	ready := ce == nil
	if ready {
		for _, q := range x.Available {
			ready = ready && q.Ready
		}
	}
	t.Logf("actual child-only get after both in pool error=%v parent-present=%t child-ready=%t child-error=%v", e, pe == nil, ready, ce)
	both, _, bothCfg := node()
	_, e = p.get(bothCfg, []string{pname})
	must(e)
	_, e = p.get(bothCfg, []string{cname})
	must(e)
	for _, cap := range []*CaptureResult{parent, child} {
		x, e := both.ExperimentShow(cap.Series, cap.Generation, true)
		must(e)
		for _, m := range x.Available {
			if !m.Ready {
				t.Fatal("explicit dependency recover", m)
			}
		}
	}
	v, e := both.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal("explicit root closure deep", v.Issues)
	}
	t.Logf("actual parent-first explicit closure receiver full deep exact; no native distributed failure claim")
}
