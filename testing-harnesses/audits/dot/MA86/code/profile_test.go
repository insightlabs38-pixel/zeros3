package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func ma86ZstdBlock(t testing.TB) []byte {
	t.Helper()
	p, e := os.ReadFile(filepath.Join(os.Getenv("MA86_ASSETS"), "sqlite-zstd-1.sst"))
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(p)
	lim := repStructuredSSTLimits()
	table, e := repSSOpen(r, int64(len(p)), lim)
	if e != nil {
		t.Fatal(e)
	}
	for _, h := range table.Blocks {
		rb, e := repSSReadBlock(r, int64(len(p)), h, table.Footer.Checksum, true, lim)
		if e != nil {
			t.Fatal(e)
		}
		if rb.Comp() == repSSCompZstd {
			return rb.Payload
		}
	}
	t.Fatal("fixture lacks Zstd")
	return nil
}
func TestMA86FrameInfo(t *testing.T) {
	p := ma86ZstdBlock(t)
	n, k := binary.Uvarint(p)
	h0 := p[k+4]
	span := repZSfhdLen(h0)
	h, e := repZSparseFrameHeader(p[k+4:k+4+span], repSSzstdLimits(repStructuredSSTLimits()))
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("native frame payload=%d decoded=%d window=%d", len(p), n, h.window)
}
func BenchmarkMA86Profile(b *testing.B) {
	p := ma86ZstdBlock(b)
	lim := repStructuredSSTLimits()
	body, recipe, e := repSSanalyzeZstdBlock(p, lim)
	if e != nil {
		b.Fatal(e)
	}
	for _, name := range []string{"analyze", "replay"} {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for k := 0; k < b.N; k++ {
				if name == "analyze" {
					got, rr, e := repSSanalyzeZstdBlock(p, lim)
					if e != nil || len(rr) != len(recipe) || len(got) != len(body) {
						b.Fatal(fmt.Sprint(e))
					}
				} else {
					if e := repSSreplayZstdBlock(io.Discard, recipe, body, lim); e != nil {
						b.Fatal(e)
					}
				}
			}
		})
	}
}
