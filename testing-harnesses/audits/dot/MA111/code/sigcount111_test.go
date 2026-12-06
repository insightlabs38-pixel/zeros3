package main

import (
	"bytes"
	"math/rand"
	"path/filepath"
	"testing"
)

type ma111Sig struct {
	k byte
	b []byte
}

func ma111Sigs(t testing.TB, path string) []ma111Sig {
	t.Helper()
	d, f, _ := ma111File(t, path)
	s := &repCLclrSource{r: bytes.NewReader(d), size: f.Size, lo: -1}
	c, e := repCLnewCtxAt(f, s, 3)
	if e != nil {
		t.Fatal(e)
	}
	marks := repCLderiveMarksAt(c)
	var out []ma111Sig
	for i, v := range c.Blobs {
		if marks[i] != repCLBlobOpaque {
			out = append(out, ma111Sig{marks[i], c.blob[v.DataOff : v.DataOff+v.Len]})
		}
	}
	return out
}
func TestMA111SignatureCounts(t *testing.T) {
	cases := 0
	check := func(k byte, b []byte, strict bool) {
		v, ok := repCLParseSig(k, b, strict)
		n, nok := repCLCountSig(k, b, strict)
		if ok != nok || len(v) != n {
			t.Fatalf("%d %x strict=%v: %d/%v vs %d/%v", k, b, strict, len(v), ok, n, nok)
		}
		cases++
	}
	for _, p := range ma111Paths(t) {
		for _, x := range ma111Sigs(t, p) {
			check(x.k, x.b, true)
			check(x.k, x.b, false)
		}
	}
	t.Logf("signature111-native\t%d", cases)
	r := rand.New(rand.NewSource(11163))
	for i := range 16000 {
		x := make([]byte, i%24)
		r.Read(x)
		k := byte(i % 10)
		if i%4 == 0 {
			x = []byte{0x12, byte(i%0x7c + 1)}
			k = repCLBlobType
		}
		check(k, x, true)
		check(k, x, false)
	}
	t.Logf("signature111-total\t%d", cases)
}

var ma111Signature int

func BenchmarkMA111Signatures(b *testing.B) {
	for _, p := range ma111Paths(b) {
		stream := ma111Sigs(b, p)
		for _, k := range []string{"materialize", "count"} {
			b.Run(k+"/"+filepath.Base(p), func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					n := 0
					for _, s := range stream {
						if k == "count" {
							c, _ := repCLCountSig(s.k, s.b, false)
							n += c
						} else {
							v, _ := repCLParseSig(s.k, s.b, false)
							n += len(v)
						}
					}
					ma111Signature = n
				}
			})
		}
	}
}
