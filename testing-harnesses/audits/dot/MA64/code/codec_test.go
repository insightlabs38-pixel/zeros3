package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func ma64Graph(n int) *rgGraph {
	g := &rgGraph{nodes: make([]*rgNode, n), idx: map[[32]byte]int32{}, csha: make([][32]byte, n), clen: make([]int64, n), cphys: make([]int64, n)}
	for i := range n {
		var seed [8]byte
		binary.LittleEndian.PutUint64(seed[:], uint64(i+1))
		d := sha256.Sum256(seed[:])
		g.nodes[i] = &rgNode{sha: d, size: 12345 + int64(i)}
		g.idx[d] = int32(i)
		g.csha[i] = d
		g.cphys[i] = int64(64 + i)
		g.clen[i] = int64(128 + i%37)
	}
	return g
}
func ma64Feature(n int, high bool) *rgFeatEntry {
	if n == 0 {
		return &rgFeatEntry{}
	}
	e := &rgFeatEntry{sk: make([]uint64, min(64, n)), feats: make([]rsFeat, n), region: true, lvl: 7, prices: []int64{-1, 0, 63, 128, 8192, math.MinInt64, math.MaxInt64}}
	if n%2 == 0 {
		e.hasSp = true
		e.sparse = make([]uint64, n/16)
	}
	rng := rand.New(rand.NewSource(int64(n + 1)))
	for i := range e.sk {
		e.sk[i] = rng.Uint64()
	}
	for i := range e.feats {
		h := rng.Uint64()
		if !high {
			h &= 127
		}
		p := uint32(i * 341)
		if i%11 == 0 {
			p = 0
		}
		e.feats[i] = rsFeat{h: h, pos: p, lvl: uint8(i % 14)}
	}
	for i := range e.sparse {
		e.sparse[i] = rng.Uint64()
	}
	return e
}
func ma64Layout(n int) *rgOpt {
	o := &rgOpt{kind: rgDelta, label: "phase-exact", bases: []int32{8, 2, 17}, enc: []int32{2, 8}}
	if n == 0 {
		return o
	}
	for i := range n {
		o.pieces = append(o.pieces, int32(i%32))
		o.units = append(o.units, rgUnit{tpos: int64(i * 8163), tend: int64(i*8163 + 192), p0: int32(i), p1: int32(i + 1)})
		if i%2 == 0 {
			o.copies = append(o.copies, rgCopy{tpos: int64(i * 8163), off: int64(i * 181), n: 129, base: int32(i % 3)})
		}
		if i%7 == 3 {
			o.dicts = append(o.dicts, rgCopy{tpos: int64(i * 8163), off: int64(i * 17), n: 53, base: int32(i % 3)})
			o.dictN = append(o.dictN, int64(i))
		}
	}
	for i := range min(8, n) {
		o.hdr = append(o.hdr, o.pieces[i])
	}
	return o
}
func TestMA64Features(t *testing.T) {
	h := sha256.New()
	for _, n := range []int{0, 1, 2, 31, 32, 64, 314, 2048, 8901} {
		for _, high := range []bool{false, true} {
			x := ma64Feature(n, high)
			b := x.encode()
			y, ok := decodeRGFeatEntry(b)
			if !ok || !bytes.Equal(b, y.encode()) {
				t.Fatal("features changed on roundtrip", n, high)
			}
			if !slices.Equal(x.sk, y.sk) || !slices.Equal(x.feats, y.feats) || !slices.Equal(x.prices, y.prices) ||
				!slices.Equal(x.sparse, y.sparse) || x.region != y.region || x.lvl != y.lvl || x.hasSp != y.hasSp ||
				(x.sparse == nil) != (y.sparse == nil) {
				t.Fatal("feature fields changed", n)
			}
			if _, ok := decodeRGFeatEntry(b[:len(b)-1]); ok {
				t.Fatal("truncated scratch format was accepted", n)
			}
			h.Write(b)
		}
	}
	t.Logf("MA64FEAT exact=%x", h.Sum(nil))
}
func TestMA64Nodes(t *testing.T) {
	g := ma64Graph(80)
	all := []rgCandSet{
		{},
		{singles: []int32{17}, multi: [][]int32{{2, 8, 3}}},
		{singles: []int32{73, 2, 57, 8, 19, 3, 72, 0}, multi: [][]int32{{1, 2, 3}, {5, 21, 31}, {2, 1}, {4, 7}}},
		{multi: [][]int32{{}, {1, 0}, {66, 13, 0, 21}}},
	}
	h := sha256.New()
	for _, a := range all {
		b := g.encodeCandSet(a)
		got, ok := g.decodeCandSet(b)
		if !ok || !reflect.DeepEqual(got, a) {
			t.Fatalf("wire order changed: got=%#v want=%#v", got, a)
		}
		g.idx[sha256.Sum256([]byte("unused new source"))] = 13
		if len(a.singles) > 0 {
			lost := a.singles[0]
			k := g.nodes[lost].sha
			delete(g.idx, k)
			if _, ok := g.decodeCandSet(b); ok {
				t.Fatal("old key outside graph did not safely miss")
			}
			g.idx[k] = lost
		}
		if _, ok := g.decodeCandSet(append(slices.Clone(b), 0)); ok {
			t.Fatal("extra scratch byte ignored")
		}
		h.Write(b)
	}
	t.Logf("MA64NODES exact=%x", h.Sum(nil))
}
func TestMA64Layouts(t *testing.T) {
	h := sha256.New()
	for _, n := range []int{0, 1, 2, 16, 64, 317, 2048, 2049, 8912} {
		want := ma64Layout(n)
		var w rgPW
		w.layout(want)
		got := &rgOpt{pieces: want.pieces, bases: want.bases}
		r := rgPR{b: w.b}
		if !r.layout(got) || !r.done() {
			t.Fatal("normal layout rejected", n)
		}
		if !reflect.DeepEqual(want.units, got.units) || !reflect.DeepEqual(want.hdr, got.hdr) ||
			!reflect.DeepEqual(want.copies, got.copies) || !reflect.DeepEqual(want.dicts, got.dicts) || !reflect.DeepEqual(want.dictN, got.dictN) {
			t.Fatal("layout changed", n)
		}
		old := &rgOpt{pieces: want.pieces, bases: want.bases, hdr: []int32{1}, units: []rgUnit{{0, 0, 0, 0}}, copies: []rgCopy{{}}}
		r = rgPR{b: w.b}
		if !r.layout(old) || !r.done() || !slices.Equal(old.hdr, append([]int32{1}, want.hdr...)) ||
			!slices.Equal(old.units, append([]rgUnit{{0, 0, 0, 0}}, want.units...)) || !slices.Equal(old.copies, append([]rgCopy{{}}, want.copies...)) {
			t.Fatal("layout did not preserve preceding receiver data", n)
		}
		h.Write(w.b)
	}
	t.Logf("MA64LAYOUT exact=%x", h.Sum(nil))
}
func TestMA64OptionWire(t *testing.T) {
	g := ma64Graph(40)
	var payload [][]byte
	for _, n := range []int{0, 1, 4, 30, 640} {
		x := ma64Layout(n)
		variant := *x
		variant.enc = nil
		b, ok := g.encodeOptions([]*rgOpt{x, &variant})
		if !ok || len(b) == 0 {
			t.Fatal("valid delta layout failed to encode")
		}
		payload = append(payload, b)
		x.kind = rgRep
		if b, ok := g.encodeOptions([]*rgOpt{x}); ok || b != nil {
			t.Fatal("unsupported representation did not decline")
		}
	}
	sum := sha256.New()
	for _, b := range payload {
		sum.Write(b)
	}
	t.Logf("MA64OPT exact=%x", sum.Sum(nil))
}

var ma64Buf []byte
var ma64Opt *rgOpt
var ma64Set rgCandSet

func BenchmarkMA64Features(b *testing.B) {
	for _, n := range []int{8, 64, 256, 2048, 8192} {
		e := ma64Feature(n, true)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma64Buf = e.encode()
			}
			b.ReportMetric(float64(len(ma64Buf)), "wire_B")
		})
	}
}
func BenchmarkMA64Layout(b *testing.B) {
	for _, n := range []int{8, 64, 512, 2048, 8192} {
		t := ma64Layout(n)
		var w rgPW
		w.layout(t)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				a := &rgOpt{pieces: t.pieces, bases: t.bases}
				r := rgPR{b: w.b}
				if !r.layout(a) || !r.done() {
					b.Fatal("unexpected layout miss")
				}
				ma64Opt = a
			}
			b.ReportMetric(float64(len(w.b)), "wire_B")
		})
	}
}
func BenchmarkMA64NodeWire(b *testing.B) {
	g := ma64Graph(80)
	for _, n := range []int{4, 32, 128} {
		q := rgCandSet{singles: []int32{7, 2, 79}}
		for i := range n {
			q.multi = append(q.multi, []int32{int32(i % 30), 37, 5, 18})
		}
		data := g.encodeCandSet(q)
		opt := ma64Layout(n)
		opts := []*rgOpt{opt}
		b.Run(fmt.Sprintf("shortlist-encode/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma64Buf = g.encodeCandSet(q)
			}
		})
		b.Run(fmt.Sprintf("shortlist-decode/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var ok bool
				ma64Set, ok = g.decodeCandSet(data)
				if !ok {
					b.Fatal("unexpected miss")
				}
			}
		})
		b.Run(fmt.Sprintf("options-encode/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var ok bool
				ma64Buf, ok = g.encodeOptions(opts)
				if !ok {
					b.Fatal("unexpected encode refusal")
				}
			}
		})
	}
}
