package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

type l44PageRef struct {
	lo, hi, n, size int
	id              [32]byte
}
type l44Paged struct {
	dir    []byte
	root   [32]byte
	blocks map[[32]byte][]byte
}

func l44Envelope(b []byte) []byte {
	compressed := xdDeflate(b, packPriceLevel)
	if len(compressed) < len(b) {
		return append([]byte{1}, compressed...)
	}
	return append([]byte{0}, b...)
}
func l44Unwrap(b []byte) ([]byte, error) {
	if len(b) < 2 || b[0] > 1 || len(b) > repDirectMax {
		return nil, errDeflateTranslate
	}
	if b[0] == 0 {
		return b[1:], nil
	}
	return xdInflate(b[1:], 4<<20)
}
func l44BuildPaged(p *deflateTranslatePlan, group int) l44Paged {
	d := l44Paged{blocks: map[[32]byte][]byte{}}
	only := *p
	only.index.Frames = nil
	m := binary.LittleEndian.AppendUint32(nil, uint32(p.baseOffset))
	m = append(m, p.mode)
	m = l44Blob(m, l44Packed(&only, false))
	frames := p.index.Frames
	m = l44U(m, (len(frames)+group-1)/group)
	for j := 0; j < len(frames); j += group {
		rows := frames[j:min(j+group, len(frames))]
		bytes := l44Envelope(l44PackedRows(nil, rows, false))
		id := sha256.Sum256(bytes)
		d.blocks[id] = bytes
		m = l44U(m, rows[len(rows)-1].End-rows[0].Start)
		m = l44U(m, len(rows))
		m = l44U(m, len(bytes))
		m = append(m, id[:]...)
	}
	d.dir = l44Envelope(m)
	d.root = sha256.Sum256(d.dir)
	return d
}
func l44OpenDir(m []byte, expected [32]byte) (*deflateTranslatePlan, []l44PageRef, error) {
	if sha256.Sum256(m) != expected {
		return nil, nil, errRepMismatch
	}
	plain, e := l44Unwrap(m)
	if e != nil {
		return nil, nil, e
	}
	if len(plain) < 6 || plain[4] > translateRelativeMode {
		return nil, nil, errDeflateTranslate
	}
	p := &deflateTranslatePlan{baseOffset: int(binary.LittleEndian.Uint32(plain)), mode: plain[4], corrected: plain[4] == 1}
	r := l44Reader{b: plain[5:]}
	meta := r.blob(4 << 20)
	if e := l44ParsePacked(p, meta, false); e != nil || len(p.index.Frames) != 0 {
		return nil, nil, errDeflateTranslate
	}
	n := r.u(4096)
	if n < 1 || n > len(r.b)/35 {
		return nil, nil, errDeflateTranslate
	}
	refs := make([]l44PageRef, n)
	at, frames := 0, 0
	for j := range refs {
		w := r.u(bitPatchMaxObject * 8)
		cnt, size, id := r.u(4096), r.u(repDirectMax), r.digest()
		if r.err || cnt < 1 || size < 2 || w < cnt || w > p.index.DeflateLen*8-at || frames+cnt > 4096 {
			return nil, nil, errDeflateTranslate
		}
		refs[j] = l44PageRef{at, at + w, cnt, size, id}
		for x := at; x < at+w; {
			end := x + min(translateMaxFrameBits, at+w-x)
			p.index.Frames = append(p.index.Frames, translateFrame{Start: x, End: end, Raw: true})
			x = end
		}
		at += w
		frames += cnt
	}
	if r.err || len(r.b) != 0 {
		return nil, nil, errDeflateTranslate
	}
	if _, e = l44ValidateTranslate(p); e != nil {
		return nil, nil, e
	}
	p.index.Frames = nil
	return p, refs, nil
}
func (d l44Paged) read(start, n int, fetch func([32]byte) ([]byte, error)) ([]byte, int, int, error) {
	p, refs, e := l44OpenDir(d.dir, d.root)
	if e != nil {
		return nil, 0, 0, e
	}
	if start < 0 || n < 0 || start > p.index.Size || n > p.index.Size-start {
		return nil, 0, 0, errDeflateTranslate
	}
	loaded, total := 0, len(d.dir)
	for _, r := range refs {
		from, to := p.index.HeaderLen+r.lo/8, p.index.HeaderLen+(r.hi+7)/8
		if from >= start+n || to <= start {
			// Only unread geometry is represented. r.read must never fetch
			// this placeholder: the same intersection bounds exclude it.
			p.index.Frames = append(p.index.Frames, translateFrame{Start: r.lo, End: r.hi, Raw: true})
			continue
		}
		block := d.blocks[r.id]
		if len(block) != r.size || sha256.Sum256(block) != r.id {
			return nil, 0, 0, errRepMismatch
		}
		plain, e := l44Unwrap(block)
		if e != nil {
			return nil, 0, 0, e
		}
		stream := l44Reader{b: plain}
		rows, end, e := l44ParseRows(&stream, r.n, r.lo, r.hi, false)
		if e != nil || end != r.hi {
			return nil, 0, 0, errDeflateTranslate
		}
		loaded++
		total += len(block)
		p.index.Frames = append(p.index.Frames, rows...)
	}
	out, _, e := p.read(start, n, total, fetch)
	return out, loaded, total, e
}
func TestLR44Pages(t *testing.T) {
	for _, name := range []string{"medium", "many", "gofmt", "go-source"} {
		t.Run(name, func(t *testing.T) {
			x := l44Case(t, name)
			for _, group := range []int{16, 64, 256} {
				d := l44BuildPaged(x.plan, group)
				total := len(d.dir)
				for _, b := range d.blocks {
					total += len(b)
				}
				for _, start := range []int{0, x.plan.index.HeaderLen - 1, len(x.target) / 3, len(x.target) * 2 / 3, len(x.target) - 128, len(x.target) - 14} {
					n := min(len(x.target)-start, 128)
					out, c, b, e := d.read(start, n, l44Fetch(x))
					m71OK(t, e)
					if !bytes.Equal(out, x.target[start:start+n]) {
						t.Fatal("page range differs")
					}
					l44Log(t, map[string]any{"type": "paged", "name": name, "group": group, "range_n": n, "start": start, "pages": len(d.blocks), "dir_B": len(d.dir), "page_loads": c, "metadata_read_B": b, "all_metadata_B": total})
				}
				all, _, _, e := d.read(0, len(x.target), l44Fetch(x))
				m71OK(t, e)
				if sha256.Sum256(all) != sha256.Sum256(x.target) {
					t.Fatal("page whole differs")
				}
			}
		})
	}
}
func BenchmarkLR44Pages(b *testing.B) {
	for _, name := range []string{"many", "gofmt", "go-source"} {
		b.Run(name, func(b *testing.B) {
			x := l44Case(b, name)
			fetch := l44Fetch(x)
			for _, group := range []int{-1, 0, 16, 64, 256} {
				b.Run(fmt.Sprint(group), func(b *testing.B) {
					wire, _, e := l44Encode(x.plan, "packed", group == -1)
					m71OK(b, e)
					var d l44Paged
					if group > 0 {
						d = l44BuildPaged(x.plan, group)
					}
					a := len(x.target)/2 + 307
					var pages, data int
					b.ReportAllocs()
					for b.Loop() {
						var out []byte
						if group <= 0 {
							p, e := l44Decode(wire)
							m71OK(b, e)
							out, _, e = p.read(a, 128, len(wire), fetch)
							m71OK(b, e)
							data = len(wire)
						} else {
							out, pages, data, e = d.read(a, 128, fetch)
							m71OK(b, e)
						}
						if !bytes.Equal(out, x.target[a:a+128]) {
							b.Fatal("page range differs")
						}
					}
					b.ReportMetric(float64(data), "metaB/op")
					b.ReportMetric(float64(pages), "pageLoads/op")
				})
			}
		})
	}
}

func TestLR44PageProof(t *testing.T) {
	x := l44Case(t, "medium")
	d := l44BuildPaged(x.plan, 16)
	_, refs, e := l44OpenDir(d.dir, d.root)
	m71OK(t, e)
	if len(refs) < 4 {
		t.Fatal("fixture page count")
	}
	// Exercise both sides of page joins, including non-byte-aligned
	// neighboring contributions to the exact target byte.
	for _, r := range refs[:len(refs)-1] {
		start := x.plan.index.HeaderLen + r.hi/8 - 1
		out, _, _, e := d.read(start, 5, l44Fetch(x))
		m71OK(t, e)
		if !bytes.Equal(out, x.target[start:start+5]) {
			t.Fatal("boundary output differs")
		}
	}
	a := x.plan.index.HeaderLen + (refs[1].lo+7)/8
	orig := d.blocks[refs[1].id]
	d.blocks[refs[1].id] = bytes.Clone(orig)
	d.blocks[refs[1].id][len(orig)-1] ^= 1
	if out, _, _, e := d.read(a, 5, l44Fetch(x)); e == nil || out != nil {
		t.Fatal("invalid touched metadata page was accepted")
	}
	d.blocks[refs[1].id] = orig
	a = x.plan.index.HeaderLen + (refs[0].lo+7)/8
	delete(d.blocks, refs[len(refs)-1].id)
	out, _, _, e := d.read(a, 7, l44Fetch(x))
	m71OK(t, e)
	if !bytes.Equal(out, x.target[a:a+7]) {
		t.Fatal("independent earlier range differs")
	}
	if out, _, _, e := d.read(0, len(x.target), l44Fetch(x)); e == nil || out != nil {
		t.Fatal("whole proof accepted missing late page")
	}
	d.dir = bytes.Clone(d.dir)
	d.dir[len(d.dir)-1] ^= 1
	if out, _, _, e := d.read(a, 7, l44Fetch(x)); e == nil || out != nil {
		t.Fatal("invalid directory accepted")
	}
}
