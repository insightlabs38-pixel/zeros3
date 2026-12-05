package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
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
