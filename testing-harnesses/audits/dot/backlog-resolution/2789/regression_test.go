package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"testing"
)

func TestBacklogTypedOrdinarySharedData2789(t *testing.T) {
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
	values := make([][]byte, 5)
	sums := make([][32]byte, 5)
	for i := range values {
		values[i] = raw[i*4096 : (i+1)*4096]
		sums[i] = sha256.Sum256(values[i])
	}
	for i, b := range []string{"alpha", "beta"} {
		must(s.CreateBucket(b))
		_, e = s.PutObject(b, "shared", values[0], "", nil)
		must(e)
		_, e = s.PutObject(b, "private", values[i+1], "", nil)
		must(e)
	}
	v, e := s.VolumeCreate(1<<40, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{
		{Volume: v.Volume, Expect: v.Gen, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: values[0]}}}, {Offset: (1 << 40) - 4096, Ranges: []RootRange{{Data: values[3]}}}}},
		{Tree: tr.Tree, Expect: tr.Gen, Do: []FileTreeOp{{Op: "put", Path: "/shared", Data: values[0]}, {Op: "put", Path: "/private", Data: values[4]}, {Op: "put", Path: "/inline", Data: raw[100000:100064]}}},
	}})
	must(e)
	type set map[[32]byte]int64
	add := func(m set, k [32]byte, n int64) {
		if p, ok := m[k]; ok && p != n {
			t.Fatal("length disagreement")
		}
		m[k] = n
		b, e := s.casRead(k)
		must(e)
		if int64(len(b)) != n || sha256.Sum256(b) != k {
			t.Fatal("actual body proof")
		}
	}
	currentObject := func(b string) set {
		m := set{}
		for _, key := range []string{"shared", "private"} {
			_, man, e := s.HeadObject(b, key)
			must(e)
			for _, c := range man.Chunks {
				k, e := decodeHexSHA256(c.SHA256)
				must(e)
				add(m, k, c.Length)
			}
		}
		return m
	}
	typed := func(kind *rootKind, id string, all bool) set {
		var r []*bundleRoot
		if all {
			gens, e := s.rootGenerations(kind, id)
			must(e)
			for _, g := range gens {
				x, e := s.typedRoot(kind, id, g)
				must(e)
				r = append(r, x)
			}
		} else {
			x, e := s.typedRoot(kind, id, 0)
			must(e)
			r = append(r, x)
		}
		var rr []volRootRefs
		for _, x := range r {
			rr = append(rr, x.refs())
		}
		m := set{}
		s.volWalk(&volWalker{}, rr, func(_ *volWalkNode, p volParsed, e error) {
			must(e)
			bs := p.blocks
			if p.patch {
				bs = bs[1:]
			}
			for _, b := range bs {
				add(m, b.sum, b.n)
			}
		})
		return m
	}
	scopes := []set{currentObject("alpha"), currentObject("beta"), typed(volumeKind, v.Volume, true), typed(fileTreeKind, tr.Tree, true)}
	// Independent input SHA oracle on exact fixture plus all nonempty scope combinations.
	var membership = map[[32]byte]uint8{}
	for i, m := range scopes {
		want := set{sums[0]: 4096, sums[i+1]: 4096}
		if !maps.Equal(m, want) {
			t.Fatal("data-only fixture", i, len(m), m)
		}
		for k := range m {
			membership[k] |= 1 << i
		}
	}
	combos := 0
	for mask := uint8(1); mask < 16; mask++ {
		union, other := set{}, set{}
		for i, m := range scopes {
			dest := other
			if mask&(1<<i) != 0 {
				dest = union
			}
			for k, n := range m {
				dest[k] = n
			}
		}
		ref, excl := int64(0), int64(0)
		for k, n := range union {
			ref += n
			if _, ok := other[k]; !ok {
				excl += n
			}
		}
		mref, mex := int64(0), int64(0)
		for _, bits := range membership {
			if bits&mask != 0 {
				mref += 4096
				if bits&^mask == 0 {
					mex += 4096
				}
			}
		}
		if ref != mref || excl != mex {
			t.Fatal("scope group union/exclusive", mask, ref, mref, excl, mex)
		}
		combos++
	}
	// Native generation edits replace current references, without removing retained older ones.
	vv, e := s.VolumeRootAt(v.Volume, 0)
	must(e)
	tt, e := s.FileTreeRootAt(tr.Tree, 0)
	must(e)
	_, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Roots: []TransactionRoot{
		{Volume: v.Volume, Expect: vv.Gen, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Zeros: 4096}}}}},
		{Tree: tr.Tree, Expect: tt.Gen, Do: []FileTreeOp{{Op: "remove", Path: "/shared"}}},
	}})
	must(e)
	for i, x := range []struct {
		k  *rootKind
		id string
	}{{volumeKind, v.Volume}, {fileTreeKind, tr.Tree}} {
		old := typed(x.k, x.id, true)
		now := typed(x.k, x.id, false)
		if !maps.Equal(old, scopes[i+2]) || !maps.Equal(now, set{sums[i+3]: 4096}) {
			t.Fatal("retained versus current", i, old, now)
		}
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("%d native scope combinations exact, four data-only referenced sets each8192B; all union20480B vs summed32768B, shared4096B; exclusive of proper subsets excludes shared; actual typed head drops4096B while retained membership unchanged; inline64B not separate CAS body, deep", combos)
}
