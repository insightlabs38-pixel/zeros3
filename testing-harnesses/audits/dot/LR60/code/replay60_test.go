package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"strings"
	"testing"
)

type lr60PackedPiece struct {
	kind byte
	data []byte
	hash [32]byte
}
type lr60Packed struct {
	parts []lr60PackedPiece
	sum   [32]byte
	size  int
}

func lr60PackBytes(b []byte, c *packCompressor) lr60Packed {
	out := lr60Packed{sum: sha256.Sum256(b), size: len(b)}
	put := func(x []byte) {
		z, kind := c.encode(x)
		out.parts = append(out.parts, lr60PackedPiece{kind, bytes.Clone(z), sha256.Sum256(x)})
	}
	if len(b) <= repDirectMax {
		put(b)
	} else {
		in := newCDCChunker(bytes.NewReader(b))
		for {
			raw, e := in.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				panic(e)
			}
			put(raw)
		}
	}
	return out
}
func lr60Unpack(p lr60Packed) ([]byte, error) {
	var out []byte
	for _, a := range p.parts {
		b := a.data
		if a.kind == packCodecDeflate {
			r := flate.NewReader(bytes.NewReader(b))
			z, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				return nil, e
			}
			b = z
		} else if a.kind != packCodecRaw {
			return nil, fmt.Errorf("pack codec")
		}
		if sha256.Sum256(b) != a.hash {
			return nil, fmt.Errorf("piece hash")
		}
		if len(p.parts) == 1 {
			return b, nil
		}
		out = append(out, b...)
	}
	if len(out) != p.size || sha256.Sum256(out) != p.sum {
		return nil, fmt.Errorf("original bundle hash")
	}
	return out, nil
}

type lr60Addr struct{ bundle, piece int }

func lr60ColdBaseline(f lr60File, c *packCompressor) []lr60Packed {
	r := make([]lr60Packed, len(f.groups))
	for i, g := range f.groups {
		r[i] = lr60PackBytes(g.raw, c)
	}
	return r
}
func lr60ColdBundles(f lr60File, target int, c *packCompressor) ([]lr60Packed, []lr60Addr) {
	b := lr60Bundler(f.groups, target, 64<<10, true, true)
	r := make([]lr60Packed, len(b))
	idx := make([]lr60Addr, len(f.groups))
	for i, x := range b {
		r[i] = lr60PackBytes(x.data, c)
		for j := 0; j < x.n; j++ {
			idx[x.first+j] = lr60Addr{i, j}
		}
	}
	return r, idx
}

var lr60Sink []byte

func BenchmarkLR60RealReplay(b *testing.B) {
	all := lr60Load(b)
	c := newPackCompressor()
	for _, f := range all {
		if !strings.HasPrefix(f.name, "loop-") && !strings.HasPrefix(f.name, "calendar24-") && !strings.HasPrefix(f.name, "newtonsoft.") {
			continue
		}
		nstreams := len(f.groups[0].rows)
		stock := lr60ColdBaseline(f, c)
		seq := make([]int, 2048)
		rng := rand.New(rand.NewSource(6060))
		for i := range seq {
			seq[i] = rng.Intn(len(stock))
		}
		for _, target := range []int{1, 2, 4, 8, 16} {
			p := stock
			var idx []lr60Addr
			if target != 1 {
				p, idx = lr60ColdBundles(f, target, c)
			}
			cold := func(k int) ([]byte, error) {
				if target == 1 {
					return lr60Unpack(p[k])
				}
				a := idx[k]
				data, e := lr60Unpack(p[a.bundle])
				if e != nil {
					return nil, e
				}
				v, e := lr60BundleDecode(data, nstreams, true)
				if e != nil {
					return nil, e
				}
				return v[a.piece], nil
			}
			for _, k := range seq[:64] {
				a, e := cold(k)
				if e != nil || !bytes.Equal(a, f.groups[k].raw) {
					b.Fatal(f.name, target, k, e)
				}
			}
			b.Run(fmt.Sprintf("group/%s/target=%d", f.name, target), func(b *testing.B) {
				b.ReportAllocs()
				i := 0
				for b.Loop() {
					x, e := cold(seq[i%len(seq)])
					if e != nil {
						b.Fatal(e)
					}
					lr60Sink = x
					i++
				}
			})
			if target != 1 && target != 4 && target != 8 {
				continue
			}
			b.Run(fmt.Sprintf("whole/%s/target=%d", f.name, target), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var out [][]byte
					for _, piece := range p {
						raw, e := lr60Unpack(piece)
						if e != nil {
							b.Fatal(e)
						}
						if target == 1 {
							out = append(out, raw)
						} else {
							xs, e := lr60BundleDecode(raw, nstreams, true)
							if e != nil {
								b.Fatal(e)
							}
							out = append(out, xs...)
						}
					}
					dec, e := ma100Decode(f.name, f.meta, out)
					if e != nil {
						b.Fatal(e)
					}
					lr60Sink = dec
				}
			})
		}
	}
}
