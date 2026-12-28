package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"testing"
	"time"
)

func TestBacklogIncrementalTypedClosure2785(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	v, e := s.VolumeCreate(1<<40, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	type nodeKey struct {
		ref volRef
		geo volGeo
	}
	type nodeState struct {
		links int
		p     volParsed
	}
	type dataState struct {
		n     uint32
		links int
	}
	nodes := map[nodeKey]*nodeState{}
	data := map[[32]byte]dataState{}
	var parses, verified, fullParses int
	var incTime, fullTime time.Duration
	addData := func(k [32]byte, n int64) {
		if n <= 0 || n > 1<<32-1 {
			t.Fatal("length", n)
		}
		x := data[k]
		if x.links == 0 {
			b, e := s.casRead(k)
			must(e)
			if int64(len(b)) != n || sha256.Sum256(b) != k {
				t.Fatal("body proof")
			}
			verified++
			x.n = uint32(n)
		} else if int64(x.n) != n {
			t.Fatal("digest length conflict")
		}
		x.links++
		data[k] = x
	}
	dropData := func(k [32]byte) {
		x, ok := data[k]
		if !ok || x.links <= 0 {
			t.Fatal("missing data link")
		}
		x.links--
		if x.links == 0 {
			delete(data, k)
		} else {
			data[k] = x
		}
	}
	var addNode func(nodeKey)
	addNode = func(k nodeKey) {
		if x := nodes[k]; x != nil {
			x.links++
			return
		}
		p, e := s.volParse(k.ref, k.geo, nil)
		must(e)
		parses++
		nodes[k] = &nodeState{links: 1, p: p}
		addData(k.ref.sum, int64(k.ref.n))
		for _, b := range p.blocks {
			addData(b.sum, b.n)
		}
		for _, r := range p.nodes {
			addNode(nodeKey{r, k.geo})
		}
	}
	var dropNode func(nodeKey)
	dropNode = func(k nodeKey) {
		x := nodes[k]
		if x == nil || x.links <= 0 {
			t.Fatal("missing node link")
		}
		x.links--
		if x.links > 0 {
			return
		}
		delete(nodes, k)
		dropData(k.ref.sum)
		for _, b := range x.p.blocks {
			dropData(b.sum)
		}
		for _, r := range x.p.nodes {
			dropNode(nodeKey{r, k.geo})
		}
	}
	addRoot := func(r *bundleRoot) {
		refs := r.refs()
		for _, x := range refs.refs {
			addNode(nodeKey{x, refs.geo})
		}
	}
	dropRoot := func(r *bundleRoot) {
		refs := r.refs()
		for _, x := range refs.refs {
			dropNode(nodeKey{x, refs.geo})
		}
	}
	var roots []*bundleRoot
	check := func() {
		at := time.Now()
		var rs []volRootRefs
		for _, r := range roots {
			rs = append(rs, r.refs())
		}
		full := map[[32]byte]uint32{}
		add := func(k [32]byte, n uint32) {
			if p, ok := full[k]; ok && p != n {
				t.Fatal("full length conflict")
			}
			full[k] = n
		}
		s.volWalk(&volWalker{}, rs, func(n *volWalkNode, p volParsed, e error) {
			must(e)
			fullParses++
			add(n.ref.sum, n.ref.n)
			for _, b := range p.blocks {
				if b.n <= 0 || b.n > 1<<32-1 {
					t.Fatal("full length")
				}
				add(b.sum, uint32(b.n))
			}
		})
		fullTime += time.Since(at)
		actual := map[[32]byte]uint32{}
		for k, x := range data {
			actual[k] = x.n
		}
		if !maps.Equal(full, actual) {
			t.Fatal("different closure", len(full), len(actual))
		}
	}
	for i := 0; i < 80; i++ {
		vr, e := s.VolumeRootAt(v.Volume, 0)
		must(e)
		tt, e := s.FileTreeRootAt(tr.Tree, 0)
		must(e)
		k := i % 23
		a := i * 4096
		if i%7 == 0 {
			a = 0
		}
		body := raw[a : a+4096]
		q := TransactionRequest{Version: 2, Roots: []TransactionRoot{
			{Volume: v.Volume, Expect: vr.Gen, Commitment: fmt.Sprintf("%x", vr.commit), Write: []TransactionWrite{{Offset: int64(k) * (1 << 30), Ranges: []RootRange{{Data: body}}}}},
			{Tree: tr.Tree, Expect: tt.Gen, Commitment: fmt.Sprintf("%x", tt.Commitment()), Do: []FileTreeOp{{Op: "put", Path: fmt.Sprintf("/state-%02d", k), Data: body}}},
		}}
		_, e = s.Transact(t.Context(), q)
		must(e)
		vv, e := s.typedRoot(volumeKind, v.Volume, 0)
		must(e)
		ts, e := s.typedRoot(fileTreeKind, tr.Tree, 0)
		must(e)
		at := time.Now()
		roots = append(roots, vv, ts)
		addRoot(vv)
		addRoot(ts)
		// A selected scope may retain a moving window independently of native history.
		// This is in-memory scope membership only; no native retirement operation.
		if len(roots) > 24 {
			dropRoot(roots[0])
			dropRoot(roots[1])
			roots = roots[2:]
		}
		incTime += time.Since(at)
		check()
	}
	// Reverse membership removal then exact re-add of one real retained generation.
	at := time.Now()
	for len(roots) > 0 {
		dropRoot(roots[len(roots)-1])
		roots = roots[:len(roots)-1]
	}
	incTime += time.Since(at)
	check()
	if len(nodes) != 0 || len(data) != 0 {
		t.Fatal("leaked group membership")
	}
	vv, e := s.typedRoot(volumeKind, v.Volume, 0)
	must(e)
	roots = append(roots, vv)
	at = time.Now()
	addRoot(vv)
	incTime += time.Since(at)
	check()
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	if parses >= fullParses {
		t.Fatal("no avoided parse", parses, fullParses)
	}
	t.Logf("80 actual compound generations; scope window up to 24 roots, full exact node parses=%d incremental=%d, newly verified components=%d; full walk time=%s incremental time including verification=%s; all 82 exact complete memberships/deep, empty/readd", fullParses, parses, verified, fullTime, incTime)
}
