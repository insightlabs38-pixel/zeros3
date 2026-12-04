package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

// Bounded, exploratory maintenance in a single-owner test store. Rebuilds
// only the owning index, never rewrites a verified live node body. Callers
// must provide exclusive ownership around refresh/publication/GC; this is
// not a qualified online maintenance command.
func lr21Resect(t *testing.T, s *Store, man manifestV1, root *repRoot) (*repRoot, int64) {
	t.Helper()
	oldSrc := s.newRepSource(root.Descs, nil)
	defer oldSrc.close()
	env := &repEnv{Src: oldSrc, Limits: repProdLimits}
	c, e := env.open(root.Rep)
	if e != nil || c.Rep.Kind != repKindMerkle || len(c.Rep.Indexes) == 0 {
		t.Fatalf("requires a live owning Merkle representation: %v", e)
	}
	ms, e := newMerkleDec(c)
	if e != nil {
		t.Fatal(e)
	}
	pairs := make(map[string][32]byte, len(ms.nodes))
	if e := merkleWalk(ms, ms.root, func(native string, _ []byte) error {
		sha, ok := ms.sha[native] // get above checked the stored digest and native identity
		if !ok {
			return errRepMismatch
		}
		pairs[native] = sha
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	raw, num, e := repBuildIndex(len(ms.root), pairs)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(raw)
	repr := *c.Rep
	repr.Indexes = []repIndex{{KeyWidth: len(ms.root), Count: num, Ref: sum, Owns: true}}
	descById := func(id [32]byte) *repDesc {
		if d := root.Descs[id]; d != nil {
			return d
		}
		return s.repDescLookup(id)
	}
	b := s.newRepBuilder(man.TotalLength, descById, nil)
	defer b.close()
	if id, e := b.putBlob(raw); e != nil || id != sum {
		t.Fatalf("new owning section: %x %v", id, e)
	}
	id, e := b.finishRep(&repr)
	if e != nil {
		t.Fatal(e)
	}
	if e = b.flush(); e != nil {
		t.Fatal(e)
	}
	if e = b.proof(id, root.ObjSize, root.ObjSHA); e != nil {
		t.Fatalf("candidate proof: %v", e)
	}
	reach, e := b.env.reachable(id)
	if e != nil {
		t.Fatal(e)
	}
	out := &repRoot{ManifestUUID: root.ManifestUUID, ObjSHA: root.ObjSHA, ObjSize: root.ObjSize, Rep: id, Descs: map[[32]byte]*repDesc{}}
	for _, id := range reach.Order {
		if x := b.src.desc(id); x != nil {
			out.Descs[id] = x
		}
	}
	recipeWire, e := repr.marshal()
	if e != nil {
		t.Fatal(e)
	}
	if e = s.publishRepRoot(out); e != nil {
		t.Fatal(e)
	}
	return out, int64(len(raw) + len(recipeWire))
}

func TestLR21ResectionAfterPrune(t *testing.T) {
	part := os.Getenv("LR21_CORPUS")
	p := lr21GitFixture(t, 1, part)
	l := newRepLab(t, repModePrefer)
	for i, raw := range p {
		l.put(fmt.Sprintf("r%03d", i), raw)
	}
	last := len(p) - 1
	for i := range last {
		key := fmt.Sprintf("r%03d", i)
		if e := l.s.DeleteObject("b", key); e != nil {
			t.Fatal(e)
		}
		delete(l.want, key)
	}
	l.offline(func() {
		zero := 0
		for i := range last {
			if _, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: fmt.Sprintf("r%03d", i), KeepLast: &zero}, true); e != nil {
				t.Fatal(e)
			}
		}
		if g, e := gcCollect(l.dir, true); e != nil || !g.LiveSetOK {
			t.Fatalf("initial native GC: %+v %v", g, e)
		}
	})
	key := fmt.Sprintf("r%03d", last)
	_, man := l.manifest(key)
	m, e := scanMerkle(bytes.NewReader(p[last]), int64(len(p[last])))
	if e != nil {
		t.Fatal(e)
	}
	old := lr21ReadRoot(t, l, key, p[last], m)
	lr21Union(t, "before", []lr21Root{old})
	lr21Physical(t, l, "before")
	t0 := time.Now()
	fresh, writtenWire := lr21Resect(t, l.s, man, old.root)
	t.Logf("LR21RESECTION component_wireB=%d elapsedNs=%d recipeChanged=%t", writtenWire, time.Since(t0).Nanoseconds(), old.root.Rep != fresh.Rep)
	l.offline(func() {
		g, e := gcCollect(l.dir, true)
		if e != nil || !g.LiveSetOK {
			t.Fatalf("after replacement GC: %+v %v", g, e)
		}
		t.Logf("LR21RESECTION reclaimLogicalB=%d reclaimDiskB=%d", g.ReclaimablePayloadBytes, g.ReclaimableDiskBytes)
	})
	end := lr21ReadRoot(t, l, key, p[last], m)
	if end.root.Rep != fresh.Rep {
		t.Fatal("new proven recipe did not survive GC and restart")
	}
	l.exact("resection after durable restart")
	lr21Union(t, "after", []lr21Root{end})
	lr21Physical(t, l, "after")
}
