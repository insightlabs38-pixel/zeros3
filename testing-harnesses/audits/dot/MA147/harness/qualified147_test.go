package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA147RemoteBlockedProof(t *testing.T) {
	endpoint := newDF22Remote(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must147(t, e)
	var keys [][32]byte
	for j := 0; j < 3; j++ {
		keys = append(keys, native147Fixture(t, s, tierCold, 256<<10, 16, true, 40000+j*10000, 8)...)
	}
	must147(t, s.Close())
	df22Init(t, dir, endpoint, "stores/ma147-blocks")
	s, e = OpenStore(dir)
	must147(t, e)
	o := DefaultRemoteOffloadOptions()
	o.Apply, o.BundleBelow, o.BundleTarget = true, 2<<20, 5<<20
	r, e := s.remoteOffload(o)
	must147(t, e)
	if r.Packs < 3 {
		t.Fatal("remote fixture did not contain all the blocked packs", r.Packs)
	}
	must147(t, s.Close())
	s, e = OpenStore(dir)
	must147(t, e)
	defer s.Close()
	h := &packHandles{}
	defer h.close()
	st := s.packSnap()
	tbl := newDigestTable(len(keys))
	for _, k := range keys {
		tbl.put(k, 256<<10)
	}
	for _, k := range keys {
		v, ok := st.lookup(k)
		if !ok || v.codec != packCodecBlocked || remoteBodyAt(st.packs[v.pack].path) == nil {
			t.Fatal("not a remote blocked record")
		}
		must147(t, s.copyAtTierH(k, tierCold, nil, h))
		want, e := s.casReadH(k, nil, h)
		must147(t, e)
		must147(t, s.casProofH(k, nil, h))
		if sha256.Sum256(want) != k {
			t.Fatal("escaped output changed")
		}
	}
	if faults := s.checkChunksParallel(tbl, true); len(faults) != 0 {
		t.Fatal("remote proof result differs", faults[0])
	}
	if h.proof == nil || cap(h.proof.decoded) != 64<<10 {
		t.Fatal("native streaming proof did not use one block")
	}
	fmt.Printf("REMOTE147\t%d\t%d\t%d\n", r.Packs, len(keys), cap(h.proof.decoded))
}

func TestMA147NativeCorruptionFallback(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	must147(t, e)
	defer s.Close()
	keys := native147Fixture(t, s, tierWarm, 256<<10, 16, true, 1000, 6)
	r := native147Fixture(t, s, tierWarm, 256<<10, 16, true, 1000, 7)
	if keys[3] != r[3] {
		t.Fatal("duplicate fixture lost")
	}
	k := keys[3]
	locs := s.packSnap().appendLocs(nil, k)
	if len(locs) != 2 {
		t.Fatal("duplicate fixture not packed")
	}
	skip := map[int32]bool{locs[1].pack: true}
	flipPackedByte(t, s, k)
	h := &packHandles{}
	defer h.close()
	must147(t, s.copyAtTierH(k, tierWarm, nil, h))
	x, y := s.copyAtTierH(k, tierWarm, skip, nil), s.copyAtTierH(k, tierWarm, skip, h)
	if x == nil || y == nil || x.Error() != y.Error() {
		t.Fatal("corrupt-only proof diagnostic differed", x, y)
	}
	must147(t, s.casProofH(k, nil, h))
}
