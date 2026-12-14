package main

import (
	"crypto/sha256"
	"testing"
)

func TestMA3228DeriveDeltaBetweenRoutingAndProof(t *testing.T) {
	authEachLayout(t, func(t *testing.T) {
		l := newAuthLab(t)
		a := genRandomBytes(7120, 150000)
		b := authVersion(a, 3)
		l.put("first", a)
		l.put("second", b)
		sa, sb := sha256.Sum256(a), sha256.Sum256(b)
		for _, item := range []struct {
			key  [32]byte
			data []byte
		}{{sa, a}, {sb, b}} {
			p, e := l.s.authWritePieces(t.Context(), item.data)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(&authRecord{SHA: item.key, Size: int64(len(item.data)), Gen: 1, Form: authFormPin, Pieces: p}))
		}
		diff, bases, e := xdEncode([]xdSrc{{sa, a}}, b, 64<<10)
		mustOK(t, e)
		if len(bases) != 1 || bases[0].SHA != sa {
			t.Fatal("not a real retained base")
		}
		dp, e := l.s.authWritePieces(t.Context(), diff)
		mustOK(t, e)
		delta := &authRecord{SHA: sb, Size: int64(len(b)), Gen: 2, Form: authFormDelta, Depth: 1, Bases: bases, Pieces: dp}
		m := l.man("second")
		reads := []byte{}
		handled, e := l.s.ma3228CutAvailable(m, func(k [32]byte) (*authRecord, error) {
			r, e := l.s.authLoad(k)
			if e == nil && r != nil {
				reads = append(reads, r.Form)
			}
			return r, e
		}, func() { mustOK(t, l.s.authPublish(delta)) })
		if !handled || e != nil || len(reads) != 2 || reads[0] != authFormPin || reads[1] != authFormDelta {
			t.Fatal("routing and proved shape cut", handled, e, reads)
		}
		if ok, e := l.s.authAvailable(m); !ok || e != nil {
			t.Fatal("clean delta proof", ok, e)
		}
		l.exact("pin-to-delta prove root after routing")
		t.Logf("MA3228 exact fresh delta proof then full bytes layout=%s", t.Name())
	})
}
