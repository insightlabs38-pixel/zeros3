package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Test-only bounded adaptive PPM-style context coder. Not PPMd or a
// production format; uses existing rcEnc's exact byte-range arithmetic.
type p323freq struct {
	b byte
	n uint16
}
type p323ctx struct {
	freq  []p323freq
	total uint32
}
type p323model struct {
	tab         map[uint64]*p323ctx
	counts      [7]int
	hist        uint64
	have, order int
}

var p323caps = [7]int{1, 256, 16384, 32768, 32768, 32768, 32768}

func p323new(order int, dict []byte) *p323model {
	m := &p323model{tab: map[uint64]*p323ctx{}, order: order}
	for _, b := range dict {
		m.update(b)
	}
	return m
}
func (m *p323model) key(k int) uint64 { return uint64(k)<<56 | m.hist&((uint64(1)<<uint(k*8))-1) }
func (m *p323model) update(b byte) {
	for k := 0; k <= min(m.have, m.order); k++ {
		key := m.key(k)
		c := m.tab[key]
		if c == nil {
			if m.counts[k] >= p323caps[k] {
				continue
			}
			c = &p323ctx{}
			m.tab[key] = c
			m.counts[k]++
		}
		if c.total >= 16384 {
			c.total = 0
			for i := range c.freq {
				c.freq[i].n = (c.freq[i].n + 1) / 2
				c.total += uint32(c.freq[i].n)
			}
		}
		hit := false
		for i := range c.freq {
			if c.freq[i].b == b {
				c.freq[i].n++
				hit = true
				break
			}
		}
		if !hit {
			c.freq = append(c.freq, p323freq{b, 1})
		}
		c.total++
	}
	m.hist = (m.hist << 8) | uint64(b)
	m.have = min(m.have+1, m.order)
}
func p323put(e *rcEnc, lo, n, tot uint32) {
	step := e.rng / tot
	e.low += uint64(lo) * uint64(step)
	e.rng = step * n
	for e.rng < rcTop {
		e.rng <<= 8
		e.shiftLow()
	}
}

type p323dec struct {
	rng, code uint32
	src       []byte
	ip        int
}

func p323decoder(src []byte) (*p323dec, error) {
	if len(src) < 4 {
		return nil, fmt.Errorf("range length")
	}
	return &p323dec{rng: ^uint32(0), code: binary.BigEndian.Uint32(src[:4]), src: src, ip: 4}, nil
}
func (d *p323dec) index(tot uint32) (uint32, error) {
	for d.rng < rcTop {
		if d.ip == len(d.src) {
			return 0, fmt.Errorf("range end")
		}
		d.rng <<= 8
		d.code = d.code<<8 | uint32(d.src[d.ip])
		d.ip++
	}
	step := d.rng / tot
	if step == 0 {
		return 0, fmt.Errorf("range precision")
	}
	x := d.code / step
	if x >= tot {
		return 0, fmt.Errorf("range index")
	}
	return x, nil
}
func (d *p323dec) take(lo, n, tot uint32) { step := d.rng / tot; d.code -= lo * step; d.rng = step * n }
func p323stats(c *p323ctx, excluded *[256]bool, b byte) (sum, unique, low, hit uint32) {
	for _, x := range c.freq {
		if excluded[x.b] {
			continue
		}
		if x.b == b {
			low, hit = sum, uint32(x.n)
		}
		sum += uint32(x.n)
		unique++
	}
	return
}
func (m *p323model) encode(e *rcEnc, b byte) {
	var ex [256]bool
	for k := min(m.have, m.order); k >= 0; k-- {
		c := m.tab[m.key(k)]
		if c == nil {
			continue
		}
		sum, u, lo, n := p323stats(c, &ex, b)
		if u == 0 {
			continue
		}
		if n != 0 {
			p323put(e, lo, n, sum+u)
			m.update(b)
			return
		}
		p323put(e, sum, u, sum+u)
		for _, x := range c.freq {
			ex[x.b] = true
		}
	}
	var low, total uint32
	for i := 0; i < 256; i++ {
		if !ex[i] {
			if byte(i) == b {
				low = total
			}
			total++
		}
	}
	p323put(e, low, 1, total)
	m.update(b)
}
func (m *p323model) decode(d *p323dec) (byte, error) {
	var ex [256]bool
	for k := min(m.have, m.order); k >= 0; k-- {
		c := m.tab[m.key(k)]
		if c == nil {
			continue
		}
		sum, u, _, _ := p323stats(c, &ex, 0)
		if u == 0 {
			continue
		}
		pos, e := d.index(sum + u)
		if e != nil {
			return 0, e
		}
		if pos >= sum {
			d.take(sum, u, sum+u)
			for _, x := range c.freq {
				ex[x.b] = true
			}
			continue
		}
		var at uint32
		for _, x := range c.freq {
			if ex[x.b] {
				continue
			}
			n := uint32(x.n)
			if pos < at+n {
				d.take(at, n, sum+u)
				m.update(x.b)
				return x.b, nil
			}
			at += n
		}
		return 0, fmt.Errorf("context interval")
	}
	var total uint32
	for _, x := range ex {
		if !x {
			total++
		}
	}
	if total == 0 {
		return 0, fmt.Errorf("empty escape")
	}
	pos, e := d.index(total)
	if e != nil {
		return 0, e
	}
	var at uint32
	for i := 0; i < 256; i++ {
		if !ex[i] {
			if at == pos {
				d.take(at, 1, total)
				m.update(byte(i))
				return byte(i), nil
			}
			at++
		}
	}
	return 0, fmt.Errorf("uniform interval")
}
func p323Block(data, dict []byte, order int) (wire []byte, ctx int, enc, dec time.Duration, alloc uint64, e error) {
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	at := time.Now()
	m := p323new(order, dict)
	var r rcEnc
	r.reset(nil)
	for _, b := range data {
		m.encode(&r, b)
	}
	wire = r.finish()
	ctx = len(m.tab)
	enc = time.Since(at)
	at = time.Now()
	d, e := p323decoder(wire)
	if e != nil {
		return nil, 0, 0, 0, 0, e
	}
	m = p323new(order, dict)
	out := make([]byte, len(data))
	for i := range out {
		out[i], e = m.decode(d)
		if e != nil {
			return nil, 0, 0, 0, 0, fmt.Errorf("at %d: %w", i, e)
		}
	}
	dec = time.Since(at)
	runtime.ReadMemStats(&z)
	alloc = z.TotalAlloc - a.TotalAlloc
	if !bytes.Equal(out, data) {
		e = fmt.Errorf("exact native input mismatch")
	}
	return
}
func TestBacklogPPM323(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	wheels, e := filepath.Glob(filepath.Join(root, "reference51/holdout/*/*.whl"))
	if e != nil || len(wheels) == 0 {
		t.Fatal(e)
	}
	for _, f := range []struct{ name, train, test string }{
		{"source", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
		{"formatjs", "ref64-structured/formatjs-locale/01/locale-data/en.js", "ref64-structured/formatjs-locale/02/locale-data/en.js"},
		{"cldr-json", "ingest84/corpus/real-cldr-crd-concat", "ingest84/corpus/real-cldr-crd-concat"},
		{"scientific", "arrays108/fixtures/ersst-sst-hold-4-180.bin", "arrays108/fixtures/ersst-sst-hold-4-180.bin"},
		{"compressed-wheel", wheels[0], wheels[len(wheels)-1]},
	} {
		t.Run(f.name, func(t *testing.T) {
			read := func(p string) []byte {
				if !filepath.IsAbs(p) {
					p = filepath.Join(root, p)
				}
				b, e := os.ReadFile(p)
				if e != nil || len(b) < 64<<10 {
					t.Fatal(p, e, len(b))
				}
				return b
			}
			training, hold := read(f.train), read(f.test)
			const size = 64 << 10
			var train [][]byte
			for i := 0; i < 4; i++ {
				o := i * size % (len(training) - size + 1)
				train = append(train, training[o:o+size])
			}
			dict := newNativeDict(coverPackDict(train, 32<<10), nil)
			if f.train == f.test && len(hold) > 5*size {
				hold = hold[4*size:]
			} // disjoint later blocks
			for _, primed := range []bool{false, true} {
				var d []byte
				var model *lzrcModel
				var charge int
				if primed && dict != nil {
					d, model = dict.data, dict.model
					charge = 2*len(dict.stream) + 2*packRecordBytes
				} else if primed {
					continue
				}
				enc := newLZRCEncoder()
				enc.setDict(d, model)
				var base int
				var encTime, decTime time.Duration
				var sizes [2]int
				var pe, pd [2]time.Duration
				var maxCtx [2]int
				var alloc [2]uint64
				for j := 0; j < 4; j++ {
					o := j * (len(hold) - size) / 3
					b := hold[o : o+size]
					at := time.Now()
					wire, ok := enc.encodeBlock(nil, b, len(b)-1)
					encTime += time.Since(at)
					if ok {
						base += len(wire)
						out := append(bytes.Clone(d), make([]byte, len(b))...)
						var m lzrcModel
						if model != nil {
							m = *model
						} else {
							m.reset()
						}
						at = time.Now()
						e := lzrcDecode(out, len(d), wire, &m)
						decTime += time.Since(at)
						if e != nil || !bytes.Equal(out[len(d):], b) {
							t.Fatal("native baseline", e)
						}
					} else {
						base += len(b)
					}
					for i, k := range []int{3, 5} {
						wire, ctx, et, dt, ab, e := p323Block(b, d, k)
						if e != nil {
							t.Fatal("exact PPM reference", k, e)
						}
						sizes[i] += min(len(wire), len(b))
						pe[i] += et
						pd[i] += dt
						maxCtx[i] = max(maxCtx[i], ctx)
						alloc[i] += ab
					}
				}
				t.Logf("family=%s primed=%t dict_bytes=%d dict_charge=%d native_lzrc=%d native_enc=%s native_dec=%s ppm3=%d ppm3_enc=%s ppm3_dec=%s ppm3_contexts=%d ppm3_alloc=%d ppm5=%d ppm5_enc=%s ppm5_dec=%s ppm5_contexts=%d ppm5_alloc=%d", f.name, primed, len(d), charge, base+charge, encTime, decTime, sizes[0]+charge, pe[0], pd[0], maxCtx[0], alloc[0], sizes[1]+charge, pe[1], pd[1], maxCtx[1], alloc[1])
			}
		})
	}
}
