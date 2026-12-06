package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"testing"
)

func TestMA160LegacyPrefix(t *testing.T) {
	b := bytes.Repeat([]byte("prefix witness bytes"), 1<<17)
	for _, n := range []int{0, 91, 512 << 10, 2 << 20} {
		got, c, e := journalCheckpointDigest(bytes.NewReader(b), int64(n))
		var c0 uint32
		if n != 0 {
			c0 = binary.BigEndian.Uint32(b[n-4 : n])
		}
		if e != nil || c != c0 || got != sha256.Sum256(b[:n]) {
			t.Fatalf("prefix size %d witness mismatch: %v", n, e)
		}
	}
	if _, _, e := journalCheckpointDigest(bytes.NewReader(b[:4093]), 4096); e != io.EOF {
		t.Fatalf("short CRC probe: %v", e)
	}
}
