package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func hybrid101Lower(h *xdHeader, f xdFrame, b []byte) *xdProg {
	bad := false
	uv := func(lim int64) int {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(lim) {
			bad = true
			return 0
		}
		b = b[w:]
		return int(v)
	}
	nops := uv(min(f.span, xdMaxOps))
	n0 := uv(int64(nops))
	n2 := uv(int64(nops - n0))
	if bad || nops == 0 {
		return nil
	}
	d := scDecoders.Get().(*scDecoder)
	defer scDecoders.Put(d)
	var part [2]struct {
		n int
		z []byte
	}
	for i := range part {
		p := &part[i]
		if p.n = uv(f.span); p.n > 0 { // neither is longer than the target
			z := uv(int64(len(b)))
			if bad || z > len(b) {
				return nil
			}
			p.z, b = b[:z], b[z:]
		}
	}
	nl, nr := part[0].n, part[1].n
	if bad || int64(nl)+int64(nr) > f.span {
		return nil
	}
	p := &xdProg{tpos: f.tpos, span: f.span, rel: make([]uint32, nops), ref: make([]uint32, nops), tag: make([]uint16, nops), data: make([]byte, nl+nr)}
	decode := func(dst, src []byte) bool {
		if len(dst) == 0 {
			return len(src) == 0
		}
		if len(src) < 1 {
			return false
		}
		switch src[0] {
		case 0:
			return d.lz(dst, src[1:])
		case 1:
			z, err := xdLZRCDecode(src[1:], nil, int64(len(dst)))
			if err != nil || len(z) != len(dst) {
				return false
			}
			copy(dst, z)
			return true
		default:
			return false
		}
	}
	if !decode(p.data[:nl], part[0].z) || !decode(p.data[nl:], part[1].z) {
		return nil
	}
	if nr > 0 {
		p.res = make([]uint32, nops)
	}
	d.lits = scGrow(d.lits, nops)
	syms, ok := d.lits[:nops], false
	var col [3][]byte
	col[0], col[1], col[2] = syms[:n0], syms[n0:nops-n2], syms[nops-n2:]
	nv, nc := 0, 0
	for i := range col {
		if b, ok = d.arr(col[i], b); !ok {
			return nil
		}
		for _, c := range col[i] {
			k := scOpKind[c]
			nv += int(k&1 ^ 1)
			nc++
			if k == scOpLit {
				nv--
				nc--
			}
		}
	}
	d.cls[0], d.cls[1] = scGrow(d.cls[0], nv), scGrow(d.cls[1], nc)
	vs, bs := d.cls[0][:nv], d.cls[1][:nc]
	if b, ok = d.arr(vs, b); !ok {
		return nil
	}
	if len(h.bases) == 1 {
		clear(bs)
	} else if b, ok = d.arr(bs, b); !ok {
		return nil
	}
	var shift [xdMaxBases]int64
	cur := 1
	var at [3]int
	tpos, end, lit, res := int64(0), f.span, 0, nl
	vi, bi, bp := 0, 0, uint(0)
	for i := range p.rel {
		if at[cur] >= len(col[cur]) {
			return nil
		}
		c := col[cur][at[cur]]
		at[cur]++
		k := scOpKind[c]
		cur = int(scOpAfter[k])
		if k != scOpLit {
			if k&1 == 0 {
				e := scLenTab[vs[vi]]
				vi++
				z := e&scBase + scLoad(b, bp)&(1<<(e>>58)-1)
				bp += uint(e >> 58)
				if z>>1 > uint64(2*xdMaxObject) {
					return nil
				}
				shift[bs[bi]&(xdMaxBases-1)] += int64(z>>1) ^ -int64(z&1)
			}
			base := int(bs[bi])
			bi++
			if base >= len(h.bases) || base >= xdMaxBases {
				return nil
			}
			e := scOpLen[c]
			ln := int64(e&scBase + scLoad(b, bp)&(1<<(e>>58)-1))
			bp += uint(e >> 58)
			off := f.tpos + tpos + shift[base]
			if size := h.bases[base].Size; off < 0 || off > size || ln > size-off || off >= 1<<xdProgOffBits || ln > end-tpos {
				return nil
			}
			p.rel[i], p.ref[i], p.tag[i] = uint32(tpos), uint32(off), uint16(base+1)|uint16(off>>32)<<xdProgTagBits
			if k >= scOpResid {
				if ln > int64(nl+nr-res) {
					return nil
				}
				p.res[i] = uint32(res)
				res += int(ln)
			} else if p.res != nil {
				p.res[i] = xdNoData
			}
			tpos += ln
			continue
		}
		e := scOpLen[c]
		ln := int64(e&scBase + scLoad(b, bp)&(1<<(e>>58)-1))
		bp += uint(e >> 58)
		if ln > int64(nl-lit) || ln > end-tpos {
			return nil
		}
		p.rel[i], p.ref[i], p.tag[i] = uint32(tpos), uint32(lit), 0
		if p.res != nil {
			p.res[i] = xdNoData
		}
		lit += int(ln)
		tpos += ln
	}
	if tpos != end || lit != nl || res != nl+nr || (bp+7)>>3 != uint(len(b)) {
		return nil
	}
	return p
}

// Preserve native static operation columns exactly; each nonempty literal
// or residual stream receives a byte identifying native static or LZRC.
func hybrid101Payload(h *xdHeader, f xdFrame, p *xdProg) ([]byte, int, int) {
	if len(p.data) > scMaxBlock {
		return nil, 0, 0
	}
	enc := scEncoders.Get().(*scEncoder)
	ops := p.ops(nil, p.tpos, p.tpos+p.span, len(p.rel))
	z := enc.program(nil, ops, len(h.bases))
	scEncoders.Put(enc)
	var literal, residual []byte
	for _, o := range ops {
		if o.base < 0 {
			literal = append(literal, o.lit...)
		} else {
			residual = append(residual, o.res...)
		}
	}
	read := func(b *[]byte) uint64 {
		n, k := binary.Uvarint(*b)
		if k <= 0 {
			panic("native static encoding")
		}
		*b = (*b)[k:]
		return n
	}
	b := z
	for range 3 {
		read(&b)
	}
	out := bytes.Clone(z[:len(z)-len(b)])
	var changed, old int
	for _, raw := range [][]byte{literal, residual} {
		n := read(&b)
		if n != uint64(len(raw)) {
			panic("literal geometry")
		}
		out = binary.AppendUvarint(out, n)
		if n == 0 {
			continue
		}
		l := read(&b)
		if l > uint64(len(b)) {
			panic("static stream length")
		}
		static := b[:l]
		b = b[l:]
		old += len(static)
		payload := xdLZRCPayload(raw, nil, len(static))
		tag := byte(0)
		if payload != nil {
			static = payload
			tag = 1
			changed++
		}
		out = binary.AppendUvarint(out, uint64(len(static)+1))
		out = append(out, tag)
		out = append(out, static...)
	}
	out = append(out, b...)
	q := hybrid101Lower(h, f, out)
	if q == nil || !xdProgSame(p, q) {
		panic("hybrid exact native operations differ")
	}
	return out, changed, old
}
func hybrid101Panel(t *testing.T, name string, a, b []byte) {
	t.Helper()
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(x.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	pol := AuthPolicy{Tier: "cold"}
	blob = pol.xdPublish(blob, []xdSrc{src}, 0, 0)
	h, more, e := xdParseHeader(blob)
	if e != nil || more {
		t.Fatal(e)
	}
	type frame struct {
		i int
		p []byte
	}
	var chosen []frame
	var total, staticBytes, hybridBytes int64
	var switched, streamChanged int
	for i, f := range h.frames {
		p, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
		if e != nil {
			t.Fatal(e)
		}
		var rebuilt []byte
		for _, o := range p.ops(nil, p.tpos, p.tpos+p.span, len(p.rel)) {
			if o.base < 0 {
				rebuilt = append(rebuilt, o.lit...)
				continue
			}
			if o.base != 0 || o.off < 0 || o.off+o.n > int64(len(a)) {
				t.Fatal("native base geometry")
			}
			q := a[o.off : o.off+o.n]
			if o.res != nil {
				for j, v := range q {
					rebuilt = append(rebuilt, v+o.res[j])
				}
			} else {
				rebuilt = append(rebuilt, q...)
			}
		}
		if !bytes.Equal(rebuilt, b[f.tpos:f.tpos+f.span]) {
			t.Fatal("native exact target")
		}
		enc := scEncoders.Get().(*scEncoder)
		stat := enc.program(nil, p.ops(nil, p.tpos, p.tpos+p.span, len(p.rel)), len(h.bases))
		scEncoders.Put(enc)
		v, n, _ := hybrid101Payload(&h, f, p)
		if v == nil {
			continue
		}
		staticBytes += int64(len(stat))
		hybridBytes += int64(len(v))
		total += f.plen
		streamChanged += n
		delta := len(v) - int(f.plen) + len(binary.AppendUvarint(nil, uint64(len(v)))) - len(binary.AppendUvarint(nil, uint64(f.plen)))
		if delta < 0 && n > 0 {
			chosen = append(chosen, frame{i, v})
			switched++
		}
	}
	var savings int64
	for _, c := range chosen {
		f := h.frames[c.i]
		savings += f.plen - int64(len(c.p)) + int64(len(binary.AppendUvarint(nil, uint64(f.plen)))-len(binary.AppendUvarint(nil, uint64(len(c.p)))))
	}
	var times [2]time.Duration
	for rep := 0; rep < 12; rep++ {
		for step := 0; step < 2; step++ {
			arm := (rep + step) % 2
			at := time.Now()
			for _, c := range chosen {
				f := h.frames[c.i]
				if arm == 0 {
					if q, e := xdLowerFrame(&h, c.i, blob[f.poff:f.poff+f.plen], nil); e != nil || q == nil {
						t.Fatal("stock lower", e)
					}
				} else {
					if q := hybrid101Lower(&h, f, c.p); q == nil {
						t.Fatal("hybrid lower")
					}
				}
			}
			times[arm] += time.Since(at)
		}
	}
	t.Logf("panel=%s native=%d eligible_native_payload=%d static_payload=%d hybrid_payload=%d stream_changes=%d chosen_frames=%d exact_envelope_bytes=%d saving=%d decode_stock=%s decode_hybrid=%s", name, len(blob), total, staticBytes, hybridBytes, streamChanged, switched, int64(len(blob))-savings, savings, times[0], times[1])
}
func TestBacklogHybrid101(t *testing.T) {
	root := os.Getenv("ZEROS3_PRED91_ROOT")
	revisions := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for i := 1; i < len(revisions); i++ {
		a, b := revisions[i-1], revisions[i]
		t.Run(fmt.Sprintf("source-%d", i), func(t *testing.T) {
			hybrid101Panel(t, "Go-source", pred91Read(t, filepath.Join(root, "wholetrace47/corpus", a+".go.txt")), pred91Read(t, filepath.Join(root, "wholetrace47/corpus", b+".go.txt")))
		})
		t.Run(fmt.Sprintf("type-%d", i), func(t *testing.T) {
			hybrid101Panel(t, "ELF-type", pred91ELF(t, filepath.Join(root, "exe71", a, "zeros3"), ".go.type"), pred91ELF(t, filepath.Join(root, "exe71", b, "zeros3"), ".go.type"))
		})
	}
	for _, family := range []struct{ name, base, target, ext string }{
		{"gateway", "ref72-structured/gateway-crd/01", "ref72-structured/gateway-crd/05", ".yaml"},
		{"cldr", "ref64-structured/cldr-dates/01", "ref64-structured/cldr-dates/02", ".json"},
	} {
		t.Run(family.name, func(t *testing.T) {
			a, b := pred91Directory(t, filepath.Join(root, family.base), filepath.Join(root, family.target), family.ext, 4<<20)
			hybrid101Panel(t, family.name, a, b)
		})
	}
}
