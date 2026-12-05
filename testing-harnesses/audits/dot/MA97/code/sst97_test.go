package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestMA97ActualSSTRecipes(t *testing.T) {
	path := filepath.Join(os.Getenv("MA86_ASSETS"), "go-snappy-1.sst")
	src, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(src)
	tab, e := repSSOpen(r, int64(len(src)), repSSLimits{})
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	profiles := map[uint8]int{}
	n := 0
	for _, at := range tab.Blocks {
		b, e := repSSReadBlock(r, int64(len(src)), at, tab.Footer.Checksum, true, repSSLimits{})
		if e != nil {
			t.Fatal(e)
		}
		if b.Comp() != repSSCompSnappy {
			continue
		}
		n++
		d, cs := ma97Compared(t, b.Payload, repSNLimits{})
		z := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
		out, rec, e := z.Analyze(b.Payload, int64(len(d)))
		if e != nil || !bytes.Equal(out, d) {
			t.Fatal(e)
		}
		profiles[rec.ID]++
		if rec.ID == repPQCompSnapCmds {
			if !bytes.Equal(repSNMarshal(cs), rec.Cmds) {
				t.Fatal("sst explicit commands not exact")
			}
			_, _ = h.Write(rec.Cmds)
		}
	}
	if n == 0 {
		t.Fatal("no native Snappy data blocks")
	}
	t.Logf("sst data blocks=%d profiles=%v fallback hash=%x", n, profiles, h.Sum(nil))
}
