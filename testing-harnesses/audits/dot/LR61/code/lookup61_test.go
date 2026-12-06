package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"reflect"
	"strings"
	"testing"
)

type lr61Lookup struct {
	p         *repIXPrefixIndex
	mode      string
	lane      []uint32
	cells     []uint64
	mapper    map[uint32]uint32
	bands     []uint32
	shift     uint
	groupMask uint32
	cache     []uint32
	placed    int
}

func lr61Key(b []byte, k int) uint32 {
	switch k {
	case 1:
		return uint32(b[0]) << 24
	case 2:
		return uint32(binary.BigEndian.Uint16(b)) << 16
	case 3:
		return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8
	default:
		return binary.BigEndian.Uint32(b)
	}
}

func lr61Mix(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ (x >> 16)
}

var lr61Modes = []string{"base", "last", "cache256", "cache1024", "project", "project-bands", "map", "linear", "group16", "group16-compact"}

func lr61New(p *repIXPrefixIndex, mode string) *lr61Lookup {
	d := &lr61Lookup{p: p, mode: mode}
	n := len(p.ids)
	short := n - p.collisions
	switch mode {
	case "last":
		d.cache = make([]uint32, 1)
	case "cache256":
		d.cache = make([]uint32, 256)
	case "cache1024":
		d.cache = make([]uint32, 1024)
	case "project", "project-bands":
		if n < 128 {
			return d
		}
		d.lane = make([]uint32, n)
		for j, i := range p.order {
			d.lane[j] = lr61Key(p.ids[i][:], p.k0)
		}
		if mode == "project-bands" {
			b := min(16, 8*p.k0, max(8, bits.Len(uint(n/8))))
			d.shift = uint(32 - b)
			d.bands = make([]uint32, (1<<b)+1)
			j := 0
			for i := range d.bands {
				for j < n && d.lane[j]>>d.shift < uint32(i) {
					j++
				}
				d.bands[i] = uint32(j)
			}
		}
	case "map":
		if short < 128 {
			return d
		}
		d.mapper = make(map[uint32]uint32, short)
		for i, w := range p.widths {
			if int(w) == p.k0 {
				d.mapper[lr61Key(p.ids[i][:], p.k0)] = uint32(i) + 1
				d.placed++
			}
		}
	case "linear":
		if short < 128 {
			return d
		}
		m := 1 << bits.Len(uint((short*3+1)/2)-1)
		d.cells = make([]uint64, m)
		d.groupMask = uint32(m - 1)
		for i, w := range p.widths {
			if int(w) != p.k0 {
				continue
			}
			key := lr61Key(p.ids[i][:], p.k0)
			j := lr61Mix(key) & d.groupMask
			for x := 0; x < 16; x++ {
				if d.cells[j] == 0 {
					d.cells[j] = uint64(key)<<32 | uint64(i+1)
					d.placed++
					break
				}
				j = (j + 1) & d.groupMask
			}
		}
	case "group16", "group16-compact":
		if short < 128 {
			return d
		}
		// Single home group. Omitted overflow always uses the original lookup.
		// Compact entries use original high-prefix partition tagging and 16-bit ordinals;
		// retain the wide exact representation if their geometry does not fit.
		g := 1 << bits.Len(uint(max(1, short/10)))
		d.groupMask = uint32(g - 1)
		compact := mode == "group16-compact" && p.k0 <= 3 && n <= 65535 && g >= 256
		if compact {
			d.lane = make([]uint32, g*16)
		} else {
			d.cells = make([]uint64, g*16)
		}
		for i, w := range p.widths {
			if int(w) != p.k0 {
				continue
			}
			key := lr61Key(p.ids[i][:], p.k0)
			j := (lr61Mix(key) & d.groupMask) * 16
			if compact {
				// Use any 16 key bits for prefiltering, but validate the *entire* width.
				v := ((key>>8)&0xffff)<<16 | uint32(i+1)
				for x := j; x < j+16; x++ {
					if d.lane[x] == 0 {
						d.lane[x] = v
						d.placed++
						break
					}
				}
			} else {
				v := uint64(key)<<32 | uint64(i+1)
				for x := j; x < j+16; x++ {
					if d.cells[x] == 0 {
						d.cells[x] = v
						d.placed++
						break
					}
				}
			}
		}
	}
	return d
}

func (d *lr61Lookup) get(b []byte) (uint32, []byte, error) {
	p := d.p
	k := p.k0
	if len(b) < k || k < 1 || k > 4 {
		return p.Get(b)
	}
	switch d.mode {
	case "last", "cache256", "cache1024":
		j := lr61Mix(lr61Key(b, k)) & uint32(len(d.cache)-1)
		if v := d.cache[j]; v != 0 {
			i := v - 1
			n := int(p.widths[i])
			if n <= len(b) && bytes.Equal(p.ids[i][:n], b[:n]) {
				return i, b[n:], nil
			}
		}
		i, r, e := p.Get(b)
		if e == nil {
			d.cache[j] = i + 1
		}
		return i, r, e
	case "project", "project-bands":
		if len(d.lane) == 0 {
			break
		}
		key := lr61Key(b, k)
		l, h := 0, len(d.lane)
		if len(d.bands) != 0 {
			j := key >> d.shift
			l, h = int(d.bands[j]), int(d.bands[j+1])
		} else if len(p.bucket) != 0 {
			j := b[0]
			l, h = int(p.bucket[j]), int(p.bucket[int(j)+1])
		}
		for l < h {
			m := (l + h) >> 1
			if d.lane[m] < key {
				l = m + 1
			} else {
				h = m
			}
		}
		if l < len(d.lane) && d.lane[l] == key {
			i := p.order[l]
			if int(p.widths[i]) == k {
				return i, b[k:], nil
			}
		}
	case "map":
		if d.mapper != nil {
			if v := d.mapper[lr61Key(b, k)]; v != 0 {
				return v - 1, b[k:], nil
			}
		}
	case "linear":
		if len(d.cells) == 0 {
			break
		}
		key := lr61Key(b, k)
		j := lr61Mix(key) & d.groupMask
		for x := 0; x < 16; x++ {
			v := d.cells[j]
			if v == 0 {
				break
			}
			if uint32(v>>32) == key {
				return uint32(v) - 1, b[k:], nil
			}
			j = (j + 1) & d.groupMask
		}
	case "group16", "group16-compact":
		key := lr61Key(b, k)
		j := (lr61Mix(key) & d.groupMask) * 16
		if len(d.lane) != 0 {
			tag := uint16(key >> 8)
			for _, v := range d.lane[j : j+16] {
				if v == 0 {
					break
				}
				if uint16(v>>16) == tag {
					i := uint32(uint16(v)) - 1
					if lr61Key(p.ids[i][:], k) == key {
						return i, b[k:], nil
					}
				}
			}
		} else if len(d.cells) != 0 {
			for _, v := range d.cells[j : j+16] {
				if v == 0 {
					break
				}
				if uint32(v>>32) == key {
					return uint32(v) - 1, b[k:], nil
				}
			}
		}
	}
	return p.Get(b)
}

func lr61Same(t testing.TB, p *repIXPrefixIndex, d *lr61Lookup, b []byte) {
	t.Helper()
	a, ar, e := p.Get(b)
	v, r, err := d.get(b)
	if a != v || !reflect.DeepEqual(ar, r) || fmt.Sprint(e) != fmt.Sprint(err) {
		t.Fatalf("%s k%d differs: %d %x %v vs %d %x %v", d.mode, p.k0, a, ar, e, v, r, err)
	}
}

func TestLR61LookupNative(t *testing.T) {
	n := 0
	for _, f := range ma100Files(t) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		for _, param := range lr61Params(t) {
			for _, c := range lr61Native(t, f, param[0], param[1]) {
				base := c.tape
				ds := make([]*lr61Lookup, len(lr61Modes))
				for i, m := range lr61Modes {
					ds[i] = lr61New(c.p, m)
				}
				for len(base) > 0 {
					id, rest, err := c.p.Get(base)
					if err != nil {
						t.Fatal(err)
					}
					for _, d := range ds {
						j, r, e := d.get(base)
						if e != nil || j != id || len(r) != len(rest) {
							t.Fatalf("%s %s: got %d len%d %v want %d len%d", c, d.mode, j, len(r), e, id, len(rest))
						}
					}
					n++
					base = rest
				}
				for i := 0; i < min(len(c.p.ids), 2048); i++ {
					w := int(c.p.widths[i])
					if w > 32 {
						w = 32
					}
					for _, d := range ds {
						lr61Same(t, c.p, d, c.p.ids[i][:w])
						lr61Same(t, c.p, d, c.p.ids[i][:w-1])
					}
				}
			}
		}
	}
	t.Logf("exact_native_tokens=%d lanes_per_token=%d", n, len(lr61Modes))
}

var lr61Sink uint32
var lr61Keep *lr61Lookup

func BenchmarkLR61Directory(b *testing.B) {
	for _, f := range ma100Files(b) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		for _, pa := range lr61Params(b) {
			for _, c := range lr61Native(b, f, pa[0], pa[1]) {
				for _, mode := range lr61Modes {
					b.Run("decode/"+c.String()+"/"+mode, func(b *testing.B) {
						d := lr61New(c.p, mode)
						b.ReportAllocs()
						n := lr61MeasureCorpus(b, c).count
						b.ReportMetric(float64(n), "tokens/run")
						b.ReportMetric(float64(4*len(d.lane)+8*len(d.cells)+4*len(d.cache)+4*len(d.bands)), "arrayB")
						b.ReportMetric(float64(d.placed), "placed")
						for b.Loop() {
							in := c.tape
							var out uint32
							for len(in) > 0 {
								id, r, e := d.get(in)
								if e != nil {
									b.Fatal(e)
								}
								out += id
								in = r
							}
							lr61Sink = out
						}
						b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*max(n, 1)), "ns/token")
					})
					b.Run("prepare/"+c.String()+"/"+mode, func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							d := lr61New(c.p, mode)
							lr61Keep = d
						}
					})
				}
			}
		}
	}
}
