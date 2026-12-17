package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestConsolidationRootReplacementFIFO(t *testing.T) {
	c := newRepReadCache(8 << 10)
	old := &repRoot{ManifestUUID: "same"}
	now := &repRoot{ManifestUUID: "same"}
	older := &repRoot{ManifestUUID: "older"}
	c.putRoot(old, 0, repFileSignature{ino: 1})
	c.putRoot(older, 0, repFileSignature{ino: 2})
	c.putRoot(now, 0, repFileSignature{ino: 3})
	for i := range 15 {
		c.putRoot(&repRoot{ManifestUUID: fmt.Sprintf("next-%d", i)}, 0, repFileSignature{})
	}
	if c.getRoot("older", repFileSignature{ino: 2}) != nil ||
		c.getRoot("same", repFileSignature{ino: 3}) != now ||
		c.getRoot("same", repFileSignature{ino: 1}) != nil {
		t.Fatal("an obsolete FIFO ticket evicted its still-current replacement")
	}
	for i := range 4_096 {
		c.putRoot(now, 0, repFileSignature{ino: uint64(4 + i)})
	}
	if c.cost > c.max || len(c.order) > 2*len(c.roots)+256 {
		t.Fatalf("unbounded root churn: cost %d, tickets %d, roots %d", c.cost, len(c.order), len(c.roots))
	}
}

func TestConsolidationSQLiteNodeScopes(t *testing.T) {
	var b []byte
	const n = 37
	for i := range n {
		if i%3 == 0 {
			b = append(b, 1)
			b = binary.AppendUvarint(b, uint64(i*2))
		} else {
			b = append(b, 0)
		}
		b = append(b, bytes.Repeat([]byte{byte(i)}, 32)...)
	}
	for lo := int64(0); lo <= n; lo++ {
		for hi := lo; hi <= n; hi++ {
			got, err := parseSQLiteScopedNode(b, n, lo, hi)
			if err != nil || int64(len(got)) != hi-lo {
				t.Fatalf("scope [%d,%d): %v", lo, hi, err)
			}
			for i, e := range got {
				at := lo + int64(i)
				if e.split != (at%3 == 0) || (e.split && e.delta != at) || !bytes.Equal(e.id[:], bytes.Repeat([]byte{byte(at)}, 32)) {
					t.Fatalf("wrong scoped page %d: %+v", at, e)
				}
			}
		}
	}
	if _, err := parseSQLiteScopedNode(b[:len(b)-1], n, 0, 1); err == nil {
		t.Fatal("truncated unselected page accepted")
	}
	if _, err := parseSQLiteScopedNode(append(b, 0), n, 0, 1); err == nil {
		t.Fatal("unexpected trailing bytes accepted")
	}
}

func TestConsolidationCARWidths(t *testing.T) {
	var buf [10]byte
	for i := range 64 {
		p := uint64(1) << i
		for _, v := range []uint64{p - 1, p, p + 1, ^uint64(0)} {
			if carUvarintWidth(v) != binary.PutUvarint(buf[:], v) {
				t.Fatalf("incorrect CID width at %d", v)
			}
		}
	}
}
func TestConsolidationSaturatedPackProof(t *testing.T) {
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
