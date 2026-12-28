package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"testing"
)

func TestBacklogProspectiveTypedClosure2784(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	v, e := s.VolumeCreate(1<<40, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	type closure map[[32]byte]uint32
	add := func(m closure, k [32]byte, n uint32) {
		if p, ok := m[k]; ok && p != n {
			t.Fatal("length conflict", k, p, n)
		}
		m[k] = n
	}
	total := func(m closure) (n int64) {
		for _, v := range m {
			n += int64(v)
		}
		return
	}
	walk := func(roots []*bundleRoot) closure {
		var r []volRootRefs
		for _, x := range roots {
			r = append(r, x.refs())
		}
		m := closure{}
		s.volWalk(&volWalker{}, r, func(n *volWalkNode, p volParsed, e error) {
			must(e)
			add(m, n.ref.sum, n.ref.n)
			for _, b := range p.blocks {
				if b.n < 0 || b.n > 1<<32-1 {
					t.Fatal("component size", b.n)
				}
				add(m, b.sum, uint32(b.n))
			}
		})
		for k, l := range m {
			b, e := s.casRead(k)
			must(e)
			if len(b) != int(l) || sha256.Sum256(b) != k {
				t.Fatal("unverified component", k, l)
			}
		}
		return m
	}
	retained := func() []*bundleRoot {
		var r []*bundleRoot
		vs, e := s.VolumeGenerations(v.Volume)
		must(e)
		ts, e := s.FileTreeGenerations(tr.Tree)
		must(e)
		for _, g := range vs {
			x, e := s.typedRoot(volumeKind, v.Volume, g)
			must(e)
			r = append(r, x)
		}
		for _, g := range ts {
			x, e := s.typedRoot(fileTreeKind, tr.Tree, g)
			must(e)
			r = append(r, x)
		}
		return r
	}
	request := func(i int) TransactionRequest {
		vr, e := s.VolumeRootAt(v.Volume, 0)
		must(e)
		tt, e := s.FileTreeRootAt(tr.Tree, 0)
		must(e)
		body := source[i*4096 : (i+1)*4096]
		return TransactionRequest{Version: 2, Roots: []TransactionRoot{
			{Volume: v.Volume, Expect: vr.Gen, Commitment: fmt.Sprintf("%x", vr.commit), Write: []TransactionWrite{{Offset: int64(i%3) * ((1 << 40) - 4096) / 3 / 4096 * 4096, Ranges: []RootRange{{Data: body}}}}},
			{Tree: tr.Tree, Expect: tt.Gen, Commitment: fmt.Sprintf("%x", tt.Commitment()), Do: []FileTreeOp{{Op: "put", Path: "/state", Data: body, Mtime: "@1800000000.000000000"}}},
		}}
	}
	for i := 0; i < 6; i++ {
		_, e := s.Transact(t.Context(), request(i))
		must(e)
	}
	roots := retained()
	baseline := walk(roots)
	newestV, e := s.typedRoot(volumeKind, v.Volume, 0)
	must(e)
	newestT, e := s.typedRoot(fileTreeKind, tr.Tree, 0)
	must(e)
	current := walk([]*bundleRoot{newestV, newestT})
	if total(baseline) <= total(current) {
		t.Fatal("expected distinct retained vs visible closure")
	}
	end, seq := s.journalEnd()
	q := request(6)
	q.DryRun = true
	x, e := s.stageRoots(t.Context(), &q)
	must(e)
	defer func() {
		if x != nil {
			x.end()
		}
	}()
	nr := append([]*bundleRoot{}, roots...)
	for _, p := range x.parts {
		if p.next == nil {
			t.Fatal("missing staged root")
		}
		nr = append(nr, p.next)
	}
	projected := walk(nr)
	added := closure{}
	for k, l := range projected {
		if old, ok := baseline[k]; !ok {
			added[k] = l
		} else if old != l {
			t.Fatal("old length changed")
		}
	}
	if total(added) == 0 || total(projected) != total(baseline)+total(added) {
		t.Fatal("union charge")
	}
	// Separate descriptor oracle on each staged root. A closure may include
	// patched map bases beyond export; every native full export component must exist.
	for _, p := range x.parts {
		var d []bundleChunkDesc
		if p.next.vol != nil {
			d, e = s.volNeeds(p.next.vol, nil)
		} else {
			d, e = s.ftNeeds(p.next.tree, nil)
		}
		must(e)
		for _, c := range d {
			if projected[c.sha] != c.length {
				t.Fatal("native descriptor absent", c.sha)
			}
		}
	}
	limit := total(projected) - 1
	if total(baseline) > limit || total(projected) <= limit {
		t.Fatal("model boundary")
	}
	x.end()
	x = nil
	e2, s2 := s.journalEnd()
	if e2 != end || s2 != seq {
		t.Fatal("dry durability changed", end, seq, e2, s2)
	}
	if !maps.Equal(walk(retained()), baseline) {
		t.Fatal("retained closure changed after hypothetical denial")
	}
	vv, e := s.typedRoot(volumeKind, v.Volume, 0)
	must(e)
	tt, e := s.typedRoot(fileTreeKind, tr.Tree, 0)
	must(e)
	if vv.commit != newestV.commit || tt.commit != newestT.commit {
		t.Fatal("head changed")
	}
	// Native public path accepts the same content with no hypothetical budget.
	q.DryRun = false
	_, e = s.Transact(t.Context(), q)
	must(e)
	after := walk(retained())
	for k, l := range baseline {
		if after[k] != l {
			t.Fatal("old retained data lost")
		}
	}
	newestV, e = s.typedRoot(volumeKind, v.Volume, 0)
	must(e)
	newestT, e = s.typedRoot(fileTreeKind, tr.Tree, 0)
	must(e)
	endHead := walk([]*bundleRoot{newestV, newestT})
	expected := sha256.Sum256(source[6*4096 : 7*4096])
	if endHead[expected] != 4096 || projected[expected] != 4096 {
		t.Fatal("same actual new shared body absent")
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("actual 1TiB sparse volume+tree: retained generations=%d prior=%d components/%d bytes head=%d/%d; staged=%d/%d added=%d/%d hypothetical limit=%d; actual committed=%d/%d same closure=%t and exact source body/deep; denial unchanged heads/journal", len(roots), len(baseline), total(baseline), len(current), total(current), len(projected), total(projected), len(added), total(added), limit, len(after), total(after), maps.Equal(projected, after))
}
