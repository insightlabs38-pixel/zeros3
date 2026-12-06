package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
)

func TestMA145RemoteVerify(t *testing.T) {
	remote := newDF22Remote(t)
	dir, bodies := df22Store(t, 8, 1200000)
	df22Init(t, dir, remote, "stores/ma145-verify")
	s, e := OpenStore(dir)
	mustOK(t, e)
	o := DefaultRemoteOffloadOptions()
	o.Apply, o.BundleBelow, o.BundleTarget = true, 2<<20, 5<<20
	off, e := s.remoteOffload(o)
	mustOK(t, e)
	if off.Packs < 2 {
		t.Fatal("missing remote pack source", off.Packs)
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	var expected [32]byte
	for i := 0; i < 2; i++ {
		r, e := s.Verify(true)
		mustOK(t, e)
		if !r.OK() || r.ChunksChecked < 80 {
			t.Fatal("remote verify incomplete", r.ChunksChecked, r.Issues)
		}
		j, e := json.Marshal(r)
		mustOK(t, e)
		hash := sha256.Sum256(j)
		if i == 0 {
			expected = hash
		} else if expected != hash {
			t.Fatal("remote verification report changed")
		}
		fmt.Printf("REMOTE145\t%d\t%d\t%x\n", off.Packs, r.ChunksChecked, hash)
	}
	df22ReadAll(t, s, bodies)
}
