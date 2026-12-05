package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"testing"
)

func lr28FrameCases(t testing.TB) [4]struct {
	name     string
	z, plain []byte
} {
	t.Helper()
	a, a0 := lr28Read(t, "lua.tar.zst"), lr28Read(t, "lua.tar")
	b, b0 := lr28Read(t, "nginx.tar.zst"), lr28Read(t, "nginx.tar")
	r, r0 := lr28Read(t, "synthetic-raw-frame.tar.zst"), lr28Read(t, "synthetic-raw-frame.tar")
	return [4]struct {
		name     string
		z, plain []byte
	}{
		{"single", a, a0},
		{"same", bytes.Join([][]byte{a, a, a}, nil), bytes.Join([][]byte{a0, a0, a0}, nil)},
		{"mixed", bytes.Join([][]byte{a, b, a}, nil), bytes.Join([][]byte{a0, b0, a0}, nil)},
		{"rawtail", bytes.Join([][]byte{a, r}, nil), bytes.Join([][]byte{a0, r0}, nil)},
	}
}

func TestLR28FrameReset(t *testing.T) {
	win := func(name string) int64 {
		b := lr28Read(t, name)
		if len(b) < 5 {
			t.Fatal("incomplete fixture header")
		}
		n := repZSfhdLen(b[4])
		if len(b) < 4+n {
			t.Fatal("incomplete fixture header")
		}
		h, e := repZSparseFrameHeader(b[4:4+n], repZSDefaultLimits())
		if e != nil {
			t.Fatal(e)
		}
		return h.window
	}
	lw, nw, rw := win("lua.tar.zst"), win("nginx.tar.zst"), win("synthetic-raw-frame.tar.zst")
	if lw != rw || lw == nw {
		t.Fatalf("window control changed lua=%d nginx=%d raw=%d", lw, nw, rw)
	}
	r, e := repZSParse(bytes.NewReader(lr28Read(t, "synthetic-raw-frame.tar.zst")), io.Discard, io.Discard, repZSOptions{})
	if e != nil || r.Stats.Blocks[repZSBlockRaw] == 0 || r.Stats.Blocks[repZSBlockRLE] != 0 || r.Stats.Blocks[repZSBlockCompressed] != 0 || r.Stats.Blocks[repZSBlockFallback] != 0 {
		t.Fatalf("expected raw-only frame: %v", e)
	}
	for _, c := range lr28FrameCases(t) {
		t.Run(c.name, func(t *testing.T) {
			var plain, units, out bytes.Buffer
			x, e := repZSParse(bytes.NewReader(c.z), &plain, &units, repZSOptions{CheckpointEvery: 2})
			if e != nil || !bytes.Equal(plain.Bytes(), c.plain) {
				t.Fatalf("independent plaintext: %v", e)
			}
			_, e = repZSReplay(&out, x.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(c.plain), repZSDefaultLimits())
			if e != nil || !bytes.Equal(out.Bytes(), c.z) {
				t.Fatalf("exact framed replay: %v", e)
			}
			st, e := json.Marshal(x.Stats)
			if e != nil {
				t.Fatal(e)
			}
			seq, e := json.Marshal(x.UnitSizes)
			if e != nil {
				t.Fatal(e)
			}
			ck, e := json.Marshal(x.Checkpoints)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("LR28FRAME layout=%s frames=%d bytes=%x skeleton=%x units=%x sizes=%x ck=%x stats=%x", c.name, x.Stats.Frames, sha256.Sum256(c.z), sha256.Sum256(x.Raw), sha256.Sum256(units.Bytes()), sha256.Sum256(seq), sha256.Sum256(ck), sha256.Sum256(st))
		})
	}
}
func BenchmarkLR28Frame(b *testing.B) {
	for _, c := range lr28FrameCases(b) {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(c.z)))
			for b.Loop() {
				if _, e := repZSParse(bytes.NewReader(c.z), io.Discard, io.Discard, repZSOptions{}); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
