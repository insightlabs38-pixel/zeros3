package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sort"
	"testing"
)

type lr211Span struct{ wire, plain, size int64 }
type lr211Scan struct{ spans []lr211Span }

func (*lr211Scan) BeginBlock(*repDFBlock) error { return nil }
func (*lr211Scan) Token(repDFToken) error       { return nil }
func (*lr211Scan) StoredData([]byte) error      { return nil }
func (s *lr211Scan) EndBlock(b *repDFBlock, _ int) error {
	if b.Kind != repDFStored || b.PlainLen == 0 {
		return nil
	}
	if b.EndBit%8 != 0 {
		return fmt.Errorf("stored block end not aligned")
	}
	n := int64(b.PlainLen)
	s.spans = append(s.spans, lr211Span{b.EndBit/8 - n, int64(b.PlainOff), n})
	return nil
}
func (s *lr211Scan) marshal() []byte {
	var p []byte
	var a, b int64
	for _, v := range s.spans {
		p = binary.AppendUvarint(p, uint64(v.wire-a))
		p = binary.AppendUvarint(p, uint64(v.plain-b))
		p = binary.AppendUvarint(p, uint64(v.size))
		a, b = v.wire, v.plain
	}
	return p
}
func (s *lr211Scan) seek(a, b int64) (int64, bool) {
	i := sort.Search(len(s.spans), func(i int) bool { return s.spans[i].wire > a }) - 1
	if i >= 0 {
		v := s.spans[i]
		if b <= v.wire+v.size {
			return v.plain + (a - v.wire), true
		}
	}
	return 0, false
}
func TestLR211StoredBlockRange(t *testing.T) {
	for _, shape := range []string{"text", "mixed", "mostly-stored"} {
		t.Run(shape, func(t *testing.T) {
			raw := b5Text(2110, 2<<20)
			random := b7Rand(2111, len(raw))
			for i := 0; i < len(raw); i += 64 << 10 {
				if shape == "mostly-stored" || shape == "mixed" && i%(256<<10) == 0 {
					copy(raw[i:i+64<<10], random[i:i+64<<10])
				}
			}
			if shape == "mostly-stored" {
				copy(raw[512<<10:], b5Text(2112, 32<<10))
			}
			var buf bytes.Buffer
			zw, e := flate.NewWriter(&buf, 6)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = zw.Write(raw); e != nil {
				t.Fatal(e)
			}
			if e = zw.Close(); e != nil {
				t.Fatal(e)
			}
			bits := buf.Bytes()
			reader := &lr211Scan{}
			info, e := repDFStreamParse(bytes.NewReader(bits), repDFNewWindow(32<<10), reader, repDFOptions{})
			if e != nil || info.Plain != int64(len(raw)) || info.Consumed != int64(len(bits)) {
				t.Fatal("original parse differs", e)
			}
			for _, v := range reader.spans {
				if !bytes.Equal(bits[v.wire:v.wire+v.size], raw[v.plain:v.plain+v.size]) {
					t.Fatal("stored mapping not exact")
				}
			}
			sink := &zipPlainSink{}
			stats, rest, e := repIREncodeStream(bytes.NewReader(bits), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1}, sink)
			if e != nil || len(rest) != 0 || !bytes.Equal(sink.plain, raw) {
				t.Fatal("exact recipe mismatch", e)
			}
			ix, e := stats.Index()
			if e != nil {
				t.Fatal(e)
			}
			unit := func(i int) ([]byte, error) {
				if i < 0 || i >= len(sink.units) {
					return nil, fmt.Errorf("unit %d out of range", i)
				}
				return sink.units[i], nil
			}
			rand := rand.New(rand.NewPCG(211, 2))
			var orig, projected, requested int64
			var direct int
			total := 48
			for i := range total {
				a := int64(rand.IntN(len(bits)))
				if i == 0 {
					a = 0
				}
				if i == 1 {
					a = int64(len(bits)) - 1
				}
				b := min(int64(len(bits)), a+4096)
				before := orig
				at := func(x, y int64) ([]byte, error) {
					if x < 0 || y < x || y > int64(len(raw)) {
						return nil, fmt.Errorf("bounds")
					}
					orig += y - x
					return raw[x:y], nil
				}
				baseline, _, e := repIRMaterializeRange(stats.Skeleton, ix, 1, unit, at, a, b)
				if e != nil || !bytes.Equal(baseline, bits[a:b]) {
					t.Fatal("native materializer mismatch", i, e)
				}
				n := b - a
				requested += n
				if x, ok := reader.seek(a, b); ok {
					if !bytes.Equal(raw[x:x+n], baseline) {
						t.Fatal("direct projection mismatch", i)
					}
					projected += n
					direct++
				} else {
					projected += orig - before
				}
			}
			t.Logf("LR211 shape %s ranges %d exact_direct %d exact_fallback %d index_B %d entries %d requested_B %d unit_only_plain_B %d projected_plain_B %d",
				shape, total, direct, total-direct, len(reader.marshal()), len(reader.spans), requested, orig, projected)
		})
	}
}
