package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA144RemoteProof(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 8, 1200000)
	df22Init(t, dir, r, "stores/ma144-proof")
	s, e := OpenStore(dir)
	mustOK(t, e)
	o := DefaultRemoteOffloadOptions()
	o.Apply, o.BundleBelow, o.BundleTarget = true, 2<<20, 5<<20
	result, e := s.remoteOffload(o)
	mustOK(t, e)
	if result.Packs < 2 {
		t.Fatal("too few remote packs", result.Packs)
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	var keys [][32]byte
	seen := map[[32]byte]bool{}
	for _, pack := range s.packSnap().packs {
		if pack.open || pack.tier != tierCold || remoteBodyAt(pack.path) == nil {
			continue
		}
		_, entries, e := loadPackFile(pack.path)
		mustOK(t, e)
		for _, en := range entries {
			if !seen[en.sha] && !isPackDict(en.codec) {
				seen[en.sha] = true
				keys = append(keys, en.sha)
			}
		}
	}
	if len(keys) < 80 {
		t.Fatal("short remote fixture", len(keys))
	}
	es := make([]error, len(keys))
	parallelForState(len(keys), 2, 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,
		func(h *packHandles, i int) { es[i] = s.copyAtTierH(keys[i], tierCold, nil, h) })
	for _, err := range es {
		mustOK(t, err)
	}
	h := &packHandles{}
	defer h.close()
	first, e := s.casReadH(keys[0], nil, h)
	mustOK(t, e)
	for _, k := range keys {
		mustOK(t, s.copyAtTierH(k, tierCold, nil, h))
	}
	if sha256.Sum256(first) != keys[0] {
		t.Fatal("proof displaced an escaped reader result")
	}
	df22ReadAll(t, s, bodies)
	fmt.Printf("REMOTE144\t%d\t%d\n", result.Packs, len(keys))
}

func TestMA144ScratchBound(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	h := &packHandles{}
	defer h.close()

	upper, _ := fixture144(t, s, 90000, 2, maxPackedChunkBytes, "blocked")
	mustOK(t, s.copyAtTierH(upper[0], tierWarm, nil, h))
	if h.proof != nil {
		t.Fatal("upper-tail record activated scratch")
	}
	for j, codec := range []string{"raw", "deflate", "blocked"} {
		for i, width := range []int{4096, 65536, 256 << 10} {
			if codec == "blocked" && width == 4096 {
				width = 8192
			}
			sums, _ := fixture144(t, s, 10000+j*1000+i*10, 2, width, codec)
			mustOK(t, s.copyAtTierH(sums[0], tierWarm, nil, h))
			if h.proof == nil || cap(h.proof.stored) > packProofScratchLimit+packRecordHeaderSize || cap(h.proof.decoded) > packProofScratchLimit {
				t.Fatal("synchronous proof retained unbounded scratch")
			}
			fmt.Printf("BOUND144\t%s\t%d\t%d\t%d\n", codec, width, cap(h.proof.stored), cap(h.proof.decoded))
		}
	}
}
