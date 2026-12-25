package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestBacklogRepFrontier943Bound(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	src := s.newRepSource(nil, nil)
	defer src.close()
	// Distinct verified data and already-owned cache records; no reads are
	// needed for a fully cached next window. Keep exact lengths and coalesced
	// duplicates, and verify generic hint reset remains unchanged.
	src.pre = map[[32]byte][]byte{}
	var keep []repPrefetchEnt
	var retained int
	for i := 0; i < 18; i++ {
		data := bytes.Repeat([]byte{byte(i)}, 512<<10)
		id := sha256.Sum256(data)
		src.pre[id] = data
		src.preB += len(data)
		if i%3 == 0 {
			keep = append(keep, repPrefetchEnt{sum: id, loc: packLoc{logical: uint32(len(data))}})
			retained += len(data)
		}
	}
	keep = append(keep, keep[0])
	if src.preB <= repPrefetchCap/2 {
		t.Fatal("test fixture")
	}
	src.prefetchEnts(keep, true)
	if len(src.pre) != 6 || src.preB != retained {
		t.Fatal("bounded frontier", len(src.pre), src.preB, retained)
	}
	for _, k := range keep {
		v := src.pre[k.sum]
		if len(v) != int(k.loc.logical) || sha256.Sum256(v) != k.sum {
			t.Fatal("cached bytes/identity")
		}
	}
	for i := 0; i < 18; i++ {
		data := bytes.Repeat([]byte{byte(i + 32)}, 512<<10)
		id := sha256.Sum256(data)
		src.pre[id] = data
		src.preB += len(data)
	}
	src.prefetchEnts(nil, false)
	if len(src.pre) != 0 || src.preB != 0 {
		t.Fatal("generic hint reset changed")
	}
}
