package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestMA88MultiBlock(t *testing.T) {
	p, expected := ma88NYC(t, "nyc-frame.zst"), ma88NYC(t, "nyc-frame.raw")
	lim := repPQNewCompressor(repPQCodecZstd, repPQLimits{}).zstdLimits()
	for _, h := range []int64{0, 1, 4096, 65536, int64(len(expected))} {
		lim.shortFrameHint = h
		var b, u, c bytes.Buffer
		r, e := repZSParse(bytes.NewReader(p), &b, &u, repZSOptions{repZSLimits: lim})
		if e != nil || !bytes.Equal(b.Bytes(), expected) {
			t.Fatal(h, "parse", e)
		}
		if len(r.Skeleton.Frames) != 1 || len(r.Skeleton.Frames[0].Blocks) < 3 {
			t.Fatal("expected a real multi-block frame")
		}
		if _, e = repZSReplay(&c, r.Raw, bytes.NewReader(u.Bytes()), bytes.NewReader(b.Bytes()), lim); e != nil || !bytes.Equal(c.Bytes(), p) {
			t.Fatal(h, "replay", e)
		}
		t.Logf("multi hint=%d size=%d blocks=%d code=%x source=%x", h, len(expected), len(r.Skeleton.Frames[0].Blocks), sha256.Sum256(r.Raw), sha256.Sum256(c.Bytes()))
	}
}
