//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA43SignedArchive(t *testing.T) {
	// Use the same holdout revisions as DF25's real lifecycle test. Select
	// a published xdelta body, not a guessed suffix/key, before serving it.
	v0, v1 := df25Reloc(41, 1<<20)
	v2 := append([]byte(nil), v1...)
	for i := 1000; i < len(v2); i += 9973 {
		v2[i] ^= 0x5a
	}
	l := newAuthLab(t)
	objects := []df0Object{{key: "v0", raw: v0}, {key: "v1", raw: v1}, {key: "v2", raw: v2}}
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
	p.noLZRCFrames = true
	rep := l.optimize(p)
	if rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("native archive optimize: %+v", rep)
	}
	for _, o := range objects {
		sum := sha256.Sum256(o.raw)
		body, e := l.s.authLoad(sum)
		if e != nil {
			t.Fatal(e)
		}
		if body == nil || body.Form != authFormDelta {
			continue
		}
		first, e := l.s.casRead(body.Pieces[0].SHA)
		if e != nil {
			t.Fatal(e)
		}
		if len(first) < 5 || first[4] != xdVersionResid {
			continue
		}
		m := df0SignedRun(t, l, o, df0Queries(len(o.raw), 24, 431125), 2, false)
		m["sha256"] = fmt.Sprintf("%x", sum)
		m["envelope"] = "xd3"
		df0Log(t, "MA43SIGNED", m)
		l.verifyOK("signed version-3 xdelta")
		return
	}
	t.Fatal("no published version-3 xdelta body")
}
