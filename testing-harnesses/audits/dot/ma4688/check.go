package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"slices"
	"testing"
)

func TestMA4688SaturatedPackProof(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	b, err := s.newPackBuilder(tierCold, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	raw := df121Rand(111, maxPackedChunkBytes)
	plain := bytes.Repeat([]byte("abcdefghijklmnop"), maxPackedChunkBytes/16)
	c := newPackCompressor()
	c.blockLog = 14
	coded, ok := c.encodeBlocked(plain)
	if !ok || len(coded) >= len(plain) {
		t.Fatal("fixture did not produce a compressed block")
	}
	b.addEncoded(sha256.Sum256(raw), len(raw), raw, packCodecRaw)
	b.addEncoded(sha256.Sum256(plain), len(plain), coded, packCodecBlocked)
	path, expected, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(path)
	n := 0
	got, entries, err := verifyPackFileWhile(path, func(e packEntry, logical, payload []byte) bool {
		n++
		switch e.codec {
		case packCodecRaw:
			return bytes.Equal(logical, raw) && bytes.Equal(payload, raw)
		case packCodecBlocked:
			return bytes.Equal(logical, plain) && bytes.Equal(payload, coded)
		default:
			return false
		}
	})
	if err != nil || n != 2 || !slices.Equal(expected, entries) || got.id == "" {
		t.Fatalf("saturated proof: %d %+v %v", n, got, err)
	}
}
