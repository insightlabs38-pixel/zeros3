package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

func ma62SigFixture(n int) (*rgGraph, []int32) {
	g := ma62Graph(n, false)
	g.pc = &rgPlanCache{params: sha256.Sum256([]byte("MA62 stable input"))}
	part := make([]int32, n)
	for i, nd := range g.nodes {
		part[n-i-1] = int32(i)
		nd.size += int64(i % 23)
		for j, o := range nd.opts {
			var q [8]byte
			binary.LittleEndian.PutUint64(q[:], uint64(i*4+j+1))
			o.id = sha256.Sum256(q[:])
		}
	}
	return g, part
}
func TestMA62SettledSignature(t *testing.T) {
	for _, n := range []int{4, 31, 1216, 8192} {
		g, p := ma62SigFixture(n)
		a, ok := g.partSig(p)
		if !ok {
			t.Fatal("eligible signature declined")
		}
		slices.Reverse(p)
		b, ok := g.partSig(p)
		if !ok || a != b {
			t.Fatal("ordinal-independent signature", a, b)
		}
		o := g.nodes[n-1].opts[0]
		c := o.comps[0]
		g.ext[c]++
		d, ok := g.partSig(p)
		if !ok || d == a {
			t.Fatal("outside holder count not keyed")
		}
		g.ext[c]--
		g.cphys[c] += 4096
		w, ok := g.partSig(p)
		if !ok || w == a {
			t.Fatal("component price not keyed")
		}
		g.cphys[c] -= 4096
		id := o.id
		o.id = [32]byte{}
		if bad, ok := g.partSig(p); ok || bad != ([32]byte{}) {
			t.Fatal("missing option admitted")
		}
		o.id = id
		r, ok := g.partSig(p)
		if !ok || r != a {
			t.Fatal("existing signature not recovered")
		}
		t.Logf("MA62SIG nodes=%d stable=%x ext=%x price=%x", n, a, d, w)
	}
}

var ma62SigSink [32]byte

func BenchmarkMA62SettledSignature(b *testing.B) {
	for _, n := range []int{4, 32, 512, 8192} {
		g, p := ma62SigFixture(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var ok bool
				ma62SigSink, ok = g.partSig(p)
				if !ok {
					b.Fatal("signature unexpectedly declined")
				}
			}
		})
	}
}
