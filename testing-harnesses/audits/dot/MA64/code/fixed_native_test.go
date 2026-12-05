package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"
	"time"
)

func TestMA64FixedNativeMatchesPrototype(t *testing.T) {
	h := sha256.New()
	for _, n := range []int{0, 1, 4, 31, 32, 64, 111, 257, 2048, 9936} {
		for _, high := range []bool{false, true} {
			e := ma64Feature(n, high)
			want := ma64FeatWire(e, 1)
			b := e.encodeFeatureWire(true)
			if !bytes.Equal(b, want) {
				t.Fatal("native choice diverged from fixed-wire proof", n, high)
			}
			q, ok := decodeRGFeatWire(b, true)
			if !ok || !bytes.Equal(q.encode(), e.encode()) {
				t.Fatal("failed fixed schema roundtrip", n, high)
			}
			if _, ok := decodeRGFeatWire(b[:len(b)-1], true); ok {
				t.Fatal("incomplete local entry accepted", n, high)
			}
			h.Write(b)
		}
	}
	t.Logf("MA64FIXNATIVE exact=%x", h.Sum(nil))
}

func TestMA64FeatureNamespaces(t *testing.T) {
	pc := &rgPlanCache{dir: t.TempDir(), budget: 1 << 20, start: time.Now(), used: map[string]bool{}}
	fixture := ma64Feature(128, true)
	component := []byte("same generated feature input")
	old, new := pc.key('F', component), pc.key(rgFixedFeatureKind, component)
	if old == new || rgFixedFeatureKind == 'F' {
		t.Fatal("disposable feature namespaces alias")
	}
	f, q := fixture.encode(), fixture.encodeFeatureWire(true)
	pc.put('F', old, f)
	if !bytes.Equal(pc.get('F', old), f) {
		t.Fatal("old entry failed")
	}
	if b := pc.get(rgFixedFeatureKind, new); b != nil || pc.st.Corrupt != 0 {
		t.Fatal("cold Q was not an ordinary miss")
	}
	pc.put(rgFixedFeatureKind, new, q)
	if !bytes.Equal(pc.get('F', old), f) || !bytes.Equal(pc.get(rgFixedFeatureKind, new), q) {
		t.Fatal("F and Q did not coexist")
	}
	for _, c := range []struct {
		kind byte
		key  [32]byte
	}{{'F', old}, {rgFixedFeatureKind, new}} {
		b, err := os.ReadFile(pc.path(c.key))
		if err != nil {
			t.Fatal(err)
		}
		other := byte('F')
		if c.kind == 'F' {
			other = rgFixedFeatureKind
		}
		if _, ok := rgPlanCacheOpen(b, other, c.key); ok {
			t.Fatal("wrong kind accepted")
		}
	}
	t.Log("legacy F valid, first Q a clean miss, coexistence and mismatched-kind checks passed")
}
