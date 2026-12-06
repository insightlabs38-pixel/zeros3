package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type lr63View struct {
	raw, packed, meta []byte
	groups            [][]byte
}

func lr63ReadPacked(t *testing.T, v, raw []byte) lr63View {
	f := lr63View{raw: raw, packed: v}
	pop := func() int {
		n, k := binary.Uvarint(v)
		if k < 1 || n > 32<<20 {
			t.Fatal("frame length")
		}
		v = v[k:]
		return int(n)
	}
	take := func(n int) []byte {
		if n > len(v) {
			t.Fatal("short frame")
		}
		r := v[:n]
		v = v[n:]
		return r
	}
	f.meta = take(pop())
	n := pop()
	if n > len(v) {
		t.Fatal("groups")
	}
	for range n {
		f.groups = append(f.groups, take(pop()))
	}
	if len(v) != 0 {
		t.Fatal("trailing frame")
	}
	return f
}
func lr63Make(t *testing.T, b, x []byte, span int64) []byte {
	sum := sha256.Sum256(x)
	bs := xdSrc{sha: sha256.Sum256(b), data: b}
	idx, e := dwDcoreBuildIndex([][]byte{b}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	op := xdFromDw(idx.Match(x))
	r, _, e := xdEncodeOpsPol([]xdSrc{bs}, op, x, sum, xdEncOpts{span: span, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func lr63Replay(t *testing.T, blob, b []byte) ([]byte, int, int64, int64) {
	h, more, e := xdParseHeader(blob)
	if more || e != nil || h.total != int64(len(blob)) || h.size > 32<<20 {
		t.Fatal(e, more)
	}
	if len(h.bases) > 1 || (len(h.bases) == 1 && (h.bases[0].Size != int64(len(b)) || h.bases[0].SHA != sha256.Sum256(b))) {
		t.Fatal("basis receipt")
	}
	got := make([]byte, 0, h.size)
	var maxSpan, maxBase int64
	for i, f := range h.frames {
		ops, e := xdDecodeFrame(&h, i, blob[f.poff:f.poff+f.plen])
		if e != nil {
			t.Fatal(e)
		}
		var baseN int64
		for _, o := range ops {
			if o.tpos != int64(len(got)) {
				t.Fatal("target address")
			}
			if o.base < 0 {
				got = append(got, o.lit...)
				continue
			}
			if o.base != 0 || o.off < 0 || o.n > int64(len(b))-o.off {
				t.Fatal("basis address")
			}
			r := b[o.off : o.off+o.n]
			baseN += o.n
			if len(o.res) == 0 {
				got = append(got, r...)
			} else {
				for j, v := range r {
					got = append(got, v+o.res[j])
				}
			}
		}
		maxSpan = max(maxSpan, f.span)
		maxBase = max(maxBase, baseN)
	}
	if int64(len(got)) != h.size || sha256.Sum256(got) != h.sha {
		t.Fatal("target receipt")
	}
	return got, len(h.frames), maxSpan, maxBase
}
func lr63CLR(t *testing.T, v lr63View) []byte {
	r, e := repCLDecode(v.meta, v.groups)
	if e != nil || !bytes.Equal(r, v.raw) {
		t.Fatal(e, "exact CLR")
	}
	return r
}
func TestLR63StorePrice(t *testing.T) {
	root := os.Getenv("LR63_OUTPUT")
	for _, p := range [][2]string{
		{"Newtonsoft.Json-13.0.2", "Newtonsoft.Json-13.0.3"}, {"Newtonsoft.Json-13.0.3", "Newtonsoft.Json-13.0.4"},
		{"System.Collections.Immutable-9.0.3", "System.Collections.Immutable-9.0.4"}, {"System.Collections.Immutable-10.0.3", "System.Collections.Immutable-10.0.4"},
		{"System.Collections.Immutable-9.0.4", "System.Collections.Immutable-10.0.4"},
	} {
		load := func(name string) lr63View {
			rd := func(k string) []byte {
				b, e := os.ReadFile(filepath.Join(root, name+".dll", k))
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			return lr63ReadPacked(t, rd("packed"), rd("raw"))
		}
		b, x := load(p[0]), load(p[1])
		ids := map[[32]byte]bool{}
		for _, g := range b.groups {
			ids[sha256.Sum256(g)] = true
		}
		newGroup, bestGroup := int64(0), int64(0)
		var known, newN, used int
		var node []byte
		start := time.Now()
		for i, g := range x.groups {
			h := sha256.Sum256(g)
			node = append(node, h[:]...)
			if ids[h] {
				known++
				continue
			}
			ids[h] = true
			price := packPriceLen(g)
			newN++
			newGroup += price
			var picked []byte
			var pb []byte
			for j := max(0, i-1); j < min(i+2, len(b.groups)); j++ {
				if len(b.groups[j]) < 64 || len(g) < 64 {
					continue
				}
				z := lr63Make(t, b.groups[j], g, 64<<10)
				if n := int64(len(z)) + 1; n < price {
					price = n
					picked = z
					pb = b.groups[j]
				}
			}
			if picked != nil {
				r, _, _, _ := lr63Replay(t, picked, pb)
				if !bytes.Equal(r, g) {
					t.Fatal("group output")
				}
				used++
			}
			bestGroup += price
		}
		nodePrice := int64(0)
		for i := 0; i < len(node); i += 8192 {
			nodePrice += packPriceLen(node[i:min(i+8192, len(node))])
		}
		overhead := packPriceLen(x.meta) + nodePrice
		t.Logf("groups\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d", p[0], p[1], known, newN, used, newGroup+overhead, bestGroup+overhead, overhead, time.Since(start).Microseconds())
		for _, option := range []struct {
			name         string
			base, target []byte
		}{{"raw", b.raw, x.raw}, {"packed", b.packed, x.packed}} {
			for _, span := range []int64{65536, 262144} {
				start := time.Now()
				z := lr63Make(t, option.base, option.target, span)
				enc := time.Since(start)
				var samples [7]int64
				var n int
				var m, r int64
				for i := range samples {
					start = time.Now()
					d, nn, mm, rr := lr63Replay(t, z, option.base)
					if option.name == "packed" {
						lr63CLR(t, lr63ReadPacked(t, d, x.raw))
					} else if !bytes.Equal(d, x.raw) {
						t.Fatal("raw")
					}
					n, m, r = nn, mm, rr
					samples[i] = time.Since(start).Microseconds()
				}
				sort.Slice(samples[:], func(i, j int) bool { return samples[i] < samples[j] })
				t.Logf("cross\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d", p[0], p[1], option.name, span, len(z), n, m, r, enc.Microseconds(), samples[len(samples)/2])
				if e := os.WriteFile(filepath.Join(root, fmt.Sprintf("%s-%s-%s-%d.cross", p[0], p[1], option.name, span)), z, 0644); e != nil {
					t.Fatal(e)
				}
			}
		}
		var samples [7]int64
		for i := range samples {
			t0 := time.Now()
			lr63CLR(t, x)
			samples[i] = time.Since(t0).Microseconds()
		}
		sort.Slice(samples[:], func(i, j int) bool { return samples[i] < samples[j] })
		t.Logf("plain\t%s\t%d", p[1], samples[len(samples)/2])
	}
}
