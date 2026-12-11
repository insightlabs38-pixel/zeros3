package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

type ma1484Fixture struct {
	tag           string
	code          byte
	input, stored []byte
	rows          int
}

func ma1484Fixtures(t testing.TB) []ma1484Fixture {
	var out []ma1484Fixture
	for _, codec := range []byte{packCodecBlocked, packCodecNative} {
		for i, c := range []struct {
			n   int
			log uint8
		}{{66000, 16}, {220000, 16}, {220000, 15}, {136000, 12}, {258000, 12}} {
			in := df72Text(8107+i*3, c.n)
			pc := newBlockCompressor(true, c.log)
			var data []byte
			var ok bool
			if codec == packCodecNative {
				data, ok = pc.encodeNative(in)
			} else {
				data, ok = pc.encodeBlocked(in)
			}
			if !ok {
				t.Fatal("fixture did not encode", codec, c)
			}
			x, e := parsePackBlocksCodec(codec, data, len(data), uint32(len(in)))
			if e != nil {
				t.Fatal(e)
			}
			out = append(out, ma1484Fixture{fmt.Sprintf("codec%d/n%d", codec, len(x.lens)), codec, in, data, len(x.lens)})
		}
	}
	return out
}
func TestMA1484CompactTable(t *testing.T) {
	for _, f := range ma1484Fixtures(t) {
		for _, part := range [][]byte{f.stored, f.stored[:packBlockHeader+f.rows*packBlockEntry]} {
			a, e := parsePackBlocksCodec(f.code, part, len(f.stored), uint32(len(f.input)))
			if e != nil {
				t.Fatal(e)
			}
			b, e := ma1484Parse(f.code, part, len(f.stored), uint32(len(f.input)))
			if e != nil {
				t.Fatal(e)
			}
			if b.log != a.log || b.coder != a.coder || b.dict != a.dict {
				t.Fatal("table header differs", f.tag)
			}
			for k := range f.rows {
				l, s, o := b.entry(k)
				lo, hi := a.blockSpan(k, uint32(len(f.input)))
				if l != a.lens[k] || o != a.offs[k] || s != a.sums[k] || s != sha256.Sum256(f.input[lo:hi]) {
					t.Fatal("block data differs", f.tag, k)
				}
			}
		}
		out, e := decodePackPayloadD(f.code, f.stored, uint32(len(f.input)), sha256.Sum256(f.input), nil, nil, true)
		if e != nil || !bytes.Equal(out, f.input) {
			t.Fatal("production round trip differs", f.tag, e)
		}
	}
}

var ma1484Keep int

func BenchmarkMA1484Metadata(b *testing.B) {
	for _, f := range ma1484Fixtures(b) {
		header := f.stored[:packBlockHeader+f.rows*packBlockEntry]
		for _, consume := range []string{"one", "all"} {
			b.Run(f.tag+"/"+consume, func(b *testing.B) {
				for _, arm := range []string{"stock", "compact"} {
					b.Run(arm, func(b *testing.B) {
						b.ReportAllocs()
						total := 0
						for b.Loop() {
							n := 1
							if consume == "all" {
								n = f.rows
							}
							if arm == "stock" {
								a, e := parsePackBlocksCodec(f.code, header, len(f.stored), uint32(len(f.input)))
								if e != nil {
									b.Fatal(e)
								}
								for i := range n {
									j := f.rows - 1 - i
									total += a.offs[j] + int(a.lens[j]) + int(a.sums[j][0])
								}
							} else {
								a, e := ma1484Parse(f.code, header, len(f.stored), uint32(len(f.input)))
								if e != nil {
									b.Fatal(e)
								}
								for i := range n {
									l, s, o := a.entry(f.rows - 1 - i)
									total += o + int(l) + int(s[0])
								}
							}
						}
						ma1484Keep = total
					})
				}
			})
		}
	}
}
