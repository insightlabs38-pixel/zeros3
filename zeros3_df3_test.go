package main

import (
	"bytes"
	"compress/gzip"
	"testing"
)

func df3Gzip(t *testing.T, raw []byte, name string) []byte {
	t.Helper()
	var b bytes.Buffer
	w, err := gzip.NewWriterLevel(&b, 6)
	mustOK(t, err)
	w.Name = name
	_, err = w.Write(raw)
	mustOK(t, err)
	mustOK(t, w.Close())
	return b.Bytes()
}

func TestDF3CompiledOptimizer(t *testing.T) {
	l := newAuthLab(t)
	raw := genRandomBytes(306, 240<<10)
	base := df3Gzip(t, raw, "base")
	target := df3Gzip(t, raw, "target")
	l.put("history/0", base)
	l.put("history/1", target)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, Order: "oldest"}, Profile: "archive", CompiledTransforms: true}
	dry, err := l.s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if len(dry.Changes) == 0 || dry.Applied != 0 {
		t.Fatalf("unexpected compiled dry run: %+v", dry.Changes)
	}
	pol.Apply = true
	apply, err := l.s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if apply.Applied == 0 {
		t.Fatalf("no compiled candidate published: %+v", apply.Changes)
	}
	g, err := l.s.rgBuild(t.Context(), pol.norm())
	mustOK(t, err)
	defer g.close()
	sum, err := decodeHexSHA256(l.man("history/1").ObjectSHA256)
	mustOK(t, err)
	current := g.nodes[g.idx[sum]].opts[0]
	if current.kind != rgKeep || len(current.units) < 2 || len(current.units) != len(current.compiledCPU) {
		t.Fatal("the kept representation must use frame-granular read pricing")
	}
	mustOK(t, l.s.DeleteObject("b", "history/0"))
	delete(l.want, "history/0")
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	l.exact("native compiled survivor")
	l.verifyOK("native compiled survivor")
	if got := gf2SignedReader(t, l)("history/1", 120001, 4096); !bytes.Equal(got, target[120001:124097]) {
		t.Fatal("signed compiled range differs")
	}
	pol.MigrationWeight = 0.25
	next, err := l.s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if next.Options < 2 {
		t.Fatal("survivor reoptimization lacks a direct alternative")
	}
	l.exact("native reoptimization")
}

func TestDF3AllocationThreshold(t *testing.T) {
	makeGraph := func(small bool) *rgGraph {
		return &rgGraph{
			pol:   OptimizePolicy{JointPlacement: true, PackSmall: small}.norm(),
			block: 4096, cprice: []int64{7100, 700, 700, 700}, cpacked: make([]bool, 4),
			cphys: []int64{7100, 700, 700, 700}, clen: []int64{7000, 1000, 1000, 1000},
			csha: [][32]byte{{1}, {2}, {3}, {4}}, ext: make([]int32, 4),
			nodes: []*rgNode{{live: true, opts: []*rgOpt{{kind: rgCDC, comps: []int32{0}}, {kind: rgCDC, comps: []int32{1, 2, 3}}}}},
		}
	}
	for _, small := range []bool{false, true} {
		g := makeGraph(small)
		g.partition()
		e, _ := g.solve("oracle", 0)
		wantBytes, wantOption := int64(8192), int32(0)
		if small {
			wantBytes, wantOption = 4096, 1
		}
		if e.retainedBytes() != wantBytes || e.sel[0] != wantOption {
			t.Fatalf("small=%t got %d %d want %d %d", small, e.retainedBytes(), e.sel[0], wantBytes, wantOption)
		}
	}
}
