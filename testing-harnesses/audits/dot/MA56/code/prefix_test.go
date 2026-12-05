package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"strings"
	"testing"
)

func ma56PrefixRows(t testing.TB, n int, mode string) (*rgGraph, [][16]byte) {
	g, keys := ma56CacheRows(t, n, strings.TrimSuffix(mode, "-ties"))
	if strings.HasSuffix(mode, "-ties") {
		for i, k := range keys {
			v, used := g.rtab.m[k], g.rtab.used[k]
			delete(g.rtab.m, k)
			delete(g.rtab.used, k)
			k = [16]byte{7}
			binary.BigEndian.PutUint64(k[8:], uint64(i))
			keys[i] = k
			g.rtab.m[k] = v
			if used {
				g.rtab.used[k] = true
			}
		}
	}
	return g, keys
}

func TestMA56SavePrefixExact(t *testing.T) {
	for _, n := range []int{rgReadTabMax + 8192, rgReadTabMax * 3} {
		for _, mode := range []string{"sparse", "dense", "sparse-ties", "dense-ties"} {
			g, keys := ma56PrefixRows(t, n, mode)
			g.saveReadTab()
			raw := g.pc.get('R', g.rtab.k)
			if !bytes.Equal(raw, ma56Wire(g, keys)) {
				t.Fatalf("wrong exact prefix at %d/%s", n, mode)
			}
			t.Logf("MA56PREFIX rows=%d mode=%s digest=%x", n, mode, sha256.Sum256(raw))
		}
	}
}

func BenchmarkMA56Prefix(b *testing.B) {
	for _, mode := range []string{"sparse", "dense", "sparse-ties", "dense-ties"} {
		b.Run(mode, func(b *testing.B) {
			g, _ := ma56PrefixRows(b, 3*rgReadTabMax, mode)
			b.ReportAllocs()
			for b.Loop() {
				g.saveReadTab()
			}
		})
	}
}
