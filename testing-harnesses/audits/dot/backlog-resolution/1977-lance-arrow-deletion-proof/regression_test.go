package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
)

type lanceFB1977 struct {
	b                      []byte
	obj, vt, objLen, vtLen int
}

func lanceFBAt1977(b []byte, o int) (lanceFB1977, error) {
	bad := fmt.Errorf("Arrow flatbuffer table bounds")
	if o < 0 || o > len(b)-4 {
		return lanceFB1977{}, bad
	}
	v64 := int64(o) - int64(int32(binary.LittleEndian.Uint32(b[o:])))
	if v64 < 0 || v64 > int64(len(b)-4) {
		return lanceFB1977{}, bad
	}
	v := int(v64)
	vl, ol := int(binary.LittleEndian.Uint16(b[v:])), int(binary.LittleEndian.Uint16(b[v+2:]))
	if vl < 4 || vl%2 != 0 || vl > len(b)-v || ol < 4 || ol > len(b)-o {
		return lanceFB1977{}, bad
	}
	return lanceFB1977{b, o, v, ol, vl}, nil
}
func lanceFBRoot1977(b []byte) (lanceFB1977, error) {
	if len(b) < 4 {
		return lanceFB1977{}, io.ErrUnexpectedEOF
	}
	return lanceFBAt1977(b, int(binary.LittleEndian.Uint32(b)))
}
func (t lanceFB1977) field(i, w int) (int, error) {
	a := 4 + 2*i
	if a >= t.vtLen {
		return -1, nil
	}
	d := int(binary.LittleEndian.Uint16(t.b[t.vt+a:]))
	if d == 0 {
		return -1, nil
	}
	if d < 4 || d > t.objLen-w {
		return -1, fmt.Errorf("Arrow field extent")
	}
	return t.obj + d, nil
}
func (t lanceFB1977) scalar(i, w int) (uint64, error) {
	a, e := t.field(i, w)
	if e != nil || a < 0 {
		return 0, e
	}
	switch w {
	case 1:
		return uint64(t.b[a]), nil
	case 2:
		return uint64(binary.LittleEndian.Uint16(t.b[a:])), nil
	case 4:
		return uint64(binary.LittleEndian.Uint32(t.b[a:])), nil
	case 8:
		return binary.LittleEndian.Uint64(t.b[a:]), nil
	}
	return 0, fmt.Errorf("Arrow scalar width")
}
func (t lanceFB1977) target(i int) (int, error) {
	a, e := t.field(i, 4)
	if e != nil || a < 0 {
		return -1, e
	}
	d := int64(binary.LittleEndian.Uint32(t.b[a:]))
	if d < 4 || d > int64(len(t.b)-a-4) {
		return -1, fmt.Errorf("Arrow indirect bounds")
	}
	return a + int(d), nil
}
func (t lanceFB1977) table(i int) (lanceFB1977, error) {
	a, e := t.target(i)
	if e != nil {
		return lanceFB1977{}, e
	}
	if a < 0 {
		return lanceFB1977{}, fmt.Errorf("Arrow missing table")
	}
	return lanceFBAt1977(t.b, a)
}
func (t lanceFB1977) vector(i, width int) ([]byte, int, error) {
	a, e := t.target(i)
	if e != nil || a < 0 {
		return nil, 0, e
	}
	n := int64(binary.LittleEndian.Uint32(t.b[a:]))
	if n > int64(len(t.b)-a-4)/int64(width) {
		return nil, 0, fmt.Errorf("Arrow vector extent")
	}
	return t.b[a+4 : a+4+int(n)*width], int(n), nil
}
func (t lanceFB1977) vectorTable(i, j int) (lanceFB1977, error) {
	a, e := t.target(i)
	if e != nil || a < 0 {
		return lanceFB1977{}, fmt.Errorf("Arrow missing field vector")
	}
	n := int64(binary.LittleEndian.Uint32(t.b[a:]))
	if j < 0 || int64(j) >= n || n > int64(len(t.b)-a-4)/4 {
		return lanceFB1977{}, fmt.Errorf("Arrow vector field index")
	}
	x := a + 4 + 4*j
	d := int64(binary.LittleEndian.Uint32(t.b[x:]))
	if d < 4 || d > int64(len(t.b)-x-4) {
		return lanceFB1977{}, fmt.Errorf("Arrow vector indirect")
	}
	return lanceFBAt1977(t.b, x+int(d))
}
func lanceArrowDeleted1977(b []byte, physical, expected uint64) (uint64, error) {
	bad := fmt.Errorf("unsupported or invalid Lance Arrow uint32 deletion file")
	if len(b) < 18 || string(b[:6]) != "ARROW1" || string(b[len(b)-6:]) != "ARROW1" {
		return 0, bad
	}
	n := int64(binary.LittleEndian.Uint32(b[len(b)-10:]))
	at := int64(len(b)-10) - n
	if at < 8 || n < 4 {
		return 0, bad
	}
	ft, e := lanceFBRoot1977(b[at : at+n])
	if e != nil {
		return 0, e
	}
	ver, e := ft.scalar(0, 2)
	if e != nil || ver != 4 {
		return 0, bad
	}
	schema, e := ft.table(1)
	if e != nil {
		return 0, e
	}
	endian, e := schema.scalar(0, 2)
	if e != nil || endian != 0 {
		return 0, bad
	}
	_, cnt, e := schema.vector(1, 4)
	if e != nil || cnt != 1 {
		return 0, bad
	}
	field, e := schema.vectorTable(1, 0)
	if e != nil {
		return 0, e
	}
	typ, e := field.scalar(2, 1)
	if e != nil || typ != 2 {
		return 0, bad
	}
	itype, e := field.table(3)
	if e != nil {
		return 0, e
	}
	width, e := itype.scalar(0, 4)
	if e != nil || width != 32 {
		return 0, bad
	}
	signed, e := itype.scalar(1, 1)
	if e != nil || signed != 0 {
		return 0, bad
	}
	if p, e := field.target(4); e != nil || p >= 0 {
		return 0, bad
	}
	if _, cnt, e := field.vector(5, 4); e != nil || cnt != 0 {
		return 0, bad
	}
	if _, cnt, e = ft.vector(2, 24); e != nil || cnt != 0 {
		return 0, bad
	}
	blocks, cnt, e := ft.vector(3, 24)
	if e != nil || cnt != 1 {
		return 0, bad
	}
	off, meta, body := binary.LittleEndian.Uint64(blocks), uint64(binary.LittleEndian.Uint32(blocks[8:])), binary.LittleEndian.Uint64(blocks[16:])
	if off < 8 || off > uint64(at) || meta < 8 || meta > uint64(at)-off || body > uint64(at)-off-meta {
		return 0, bad
	}
	head := b[off : off+meta]
	if binary.LittleEndian.Uint32(head) != math.MaxUint32 {
		return 0, bad
	}
	lenFB := int(binary.LittleEndian.Uint32(head[4:]))
	if lenFB < 4 || lenFB > len(head)-8 {
		return 0, bad
	}
	msg, e := lanceFBRoot1977(head[8 : 8+lenFB])
	if e != nil {
		return 0, e
	}
	kind, e := msg.scalar(1, 1)
	if e != nil || kind != 3 {
		return 0, bad
	}
	bodyLen, e := msg.scalar(3, 8)
	if e != nil || bodyLen != body {
		return 0, bad
	}
	rb, e := msg.table(2)
	if e != nil {
		return 0, e
	}
	count, e := rb.scalar(0, 8)
	if e != nil || count != expected || count > physical {
		return 0, bad
	}
	nodes, cnt, e := rb.vector(1, 16)
	if e != nil || cnt != 1 || binary.LittleEndian.Uint64(nodes) != count || binary.LittleEndian.Uint64(nodes[8:]) != 0 {
		return 0, bad
	}
	buffers, cnt, e := rb.vector(2, 16)
	if e != nil || cnt != 2 {
		return 0, bad
	}
	compressed := false
	codec := uint64(0)
	if p, e := rb.target(3); e != nil {
		return 0, e
	} else if p >= 0 {
		compressed = true
		z, e := rb.table(3)
		if e != nil {
			return 0, e
		}
		codec, e = z.scalar(0, 1)
		if e != nil || codec > 1 {
			return 0, bad
		}
		method, e := z.scalar(1, 1)
		if e != nil || method != 0 {
			return 0, bad
		}
	}
	if _, cnt, e := rb.vector(4, 8); e != nil || cnt != 0 {
		return 0, bad
	}
	data := b[off+meta : off+meta+body]
	buf := func(i int) ([]byte, error) {
		v := buffers[i*16:]
		x, l := binary.LittleEndian.Uint64(v), binary.LittleEndian.Uint64(v[8:])
		if x > uint64(len(data)) || l > uint64(len(data))-x {
			return nil, bad
		}
		raw := data[x : x+l]
		if !compressed || len(raw) == 0 {
			return raw, nil
		}
		if len(raw) < 8 {
			return nil, bad
		}
		declared := int64(binary.LittleEndian.Uint64(raw))
		raw = raw[8:]
		if declared == -1 {
			return raw, nil
		}
		if declared < 0 || declared > selPageMax {
			return nil, bad
		}
		if codec == 1 {
			return pqPlain(repPQCodecZstd, raw, int(declared), nil)
		}
		v, _, st, e := hcLz4z3AnalyzeFrames(raw, hcLz4z3Limits{MaxDecoded: max(1, int(declared))})
		if e != nil || st.Frames != 1 || st.Skippable != 0 || st.TailBytes != 0 || int64(len(v)) != declared {
			return nil, bad
		}
		return v, nil
	}
	validity, e := buf(0)
	if e != nil {
		return 0, e
	}
	if len(validity) > 0 {
		if uint64(len(validity)) < (count+7)/8 {
			return 0, bad
		}
		for i := uint64(0); i < count; i++ {
			if validity[i/8]&(1<<uint(i%8)) == 0 {
				return 0, bad
			}
		}
	}
	vals, e := buf(1)
	if e != nil || count > math.MaxUint64/4 || uint64(len(vals)) != count*4 {
		return 0, bad
	}
	seen := make(map[uint32]bool, min(int(count), 1<<20))
	for i := 0; i < len(vals); i += 4 {
		v := binary.LittleEndian.Uint32(vals[i:])
		if uint64(v) >= physical || seen[v] {
			return 0, bad
		}
		seen[v] = true
	}
	return count, nil
}

type lanceDV1977Decoder struct {
	r    io.Reader
	at   uint64
	err  error
	word [8]byte
}

func (d *lanceDV1977Decoder) take(p []byte) {
	if d.err != nil {
		return
	}
	_, d.err = io.ReadFull(d.r, p)
	if d.err == nil {
		d.at += uint64(len(p))
	}
}
func (d *lanceDV1977Decoder) u16() uint16 {
	d.take(d.word[:2])
	return binary.LittleEndian.Uint16(d.word[:])
}
func (d *lanceDV1977Decoder) u32() uint32 {
	d.take(d.word[:4])
	return binary.LittleEndian.Uint32(d.word[:])
}
func (d *lanceDV1977Decoder) u64() uint64 {
	d.take(d.word[:])
	return binary.LittleEndian.Uint64(d.word[:])
}

type lanceDV1977Scratch struct {
	f            []byte
	desc, offset []uint32
	bitmap       []byte
}

func lanceDV1977Grow32(x []uint32, n int) []uint32 {
	if cap(x) < n {
		return make([]uint32, n)
	}
	return x[:n]
}
func lanceDV1977Grow8(x []byte, n int) []byte {
	if cap(x) < n {
		return make([]byte, n)
	}
	return x[:n]
}

// Validate a portable bitmap without producing a list of set positions.
func (s *lanceDV1977Scratch) map32(d *lanceDV1977Decoder) (count uint64, largest uint32, err error) {
	bad := fmt.Errorf("invalid portable bitmap geometry")
	start := d.at
	cookie := d.u32()
	n := 0
	run := false
	switch {
	case cookie == 12346:
		v := d.u32()
		if v == 0 || v > 65536 {
			return 0, 0, bad
		}
		n = int(v)
	case cookie&65535 == 12347:
		n = int(cookie>>16) + 1
		run = true
		s.f = lanceDV1977Grow8(s.f, (n+7)/8)
		d.take(s.f)
	default:
		return 0, 0, bad
	}
	s.desc = lanceDV1977Grow32(s.desc, n)
	lastKey := -1
	for i := range s.desc {
		v := d.u32()
		k := int(v & 65535)
		if d.err != nil || k <= lastKey {
			return 0, 0, bad
		}
		lastKey = k
		s.desc[i] = v
	}
	hasOffsets := !run || n >= 4
	if hasOffsets {
		s.offset = lanceDV1977Grow32(s.offset, n)
		for i := range s.offset {
			s.offset[i] = d.u32()
		}
	}
	if d.err != nil {
		return 0, 0, bad
	}
	for i, v := range s.desc {
		if hasOffsets && uint64(s.offset[i]) != d.at-start {
			return 0, 0, bad
		}
		k := v & 65535
		card := int(v>>16) + 1
		got, last := 0, -1
		switch {
		case run && s.f[i/8]&(1<<uint(i%8)) != 0:
			nr := int(d.u16())
			if nr == 0 {
				return 0, 0, bad
			}
			for j := 0; j < nr; j++ {
				lo := int(d.u16())
				hi := lo + int(d.u16())
				if d.err != nil || lo <= last || hi > 65535 {
					return 0, 0, bad
				}
				got += hi - lo + 1
				last = hi
			}
		case card <= 4096:
			for j := 0; j < card; j++ {
				lo := int(d.u16())
				if d.err != nil || lo <= last {
					return 0, 0, bad
				}
				last = lo
				got++
			}
		default:
			s.bitmap = lanceDV1977Grow8(s.bitmap, 8192)
			d.take(s.bitmap)
			if d.err != nil {
				return 0, 0, bad
			}
			for j := 0; j < 1024; j++ {
				w := binary.LittleEndian.Uint64(s.bitmap[j*8:])
				if w != 0 {
					got += bits.OnesCount64(w)
					last = j*64 + bits.Len64(w) - 1
				}
			}
		}
		if got != card || last < 0 {
			return 0, 0, bad
		}
		count += uint64(got)
		largest = k<<16 | uint32(last)
	}
	return count, largest, nil
}

func TestBacklogReferenceLanceDeletion1977(t *testing.T) {
	base := "/tmp/zs-resume/studies/1975"
	type row struct {
		Case      string
		Version   int
		Fragments []struct {
			ID, PhysicalRows uint64 `json:"-"`
		}
		Deletions []struct {
			Fragment, Count uint64
			Where           string
			Kind            int
		}
	} // decode physical rows via separate explicit field structure
	type fixture struct {
		Case      string
		Version   int
		Fragments []struct {
			ID           uint64
			PhysicalRows uint64 `json:"physical_rows"`
		}
		Deletions []struct {
			Fragment, Count uint64
			Where           string
			Kind            int
		}
	}
	_ = row{}
	raw, e := os.ReadFile(filepath.Join(base, "results.json"))
	if e != nil {
		t.Fatal(e)
	}
	var r struct{ Snapshots []fixture }
	if e = json.Unmarshal(raw, &r); e != nil {
		t.Fatal(e)
	}
	raw, e = os.ReadFile(filepath.Join(base, "bitmap-results.json"))
	if e != nil {
		t.Fatal(e)
	}
	var extra []fixture
	if e = json.Unmarshal(raw, &extra); e != nil {
		t.Fatal(e)
	}
	r.Snapshots = append(r.Snapshots, extra...)
	seen := map[string]bool{}
	bitmap := 0
	arrow := 0
	for _, f := range r.Snapshots {
		for _, x := range f.Deletions {
			key := f.Case + "/" + x.Where
			if seen[key] {
				continue
			}
			seen[key] = true
			var physical uint64
			for _, g := range f.Fragments {
				if g.ID == x.Fragment {
					physical = g.PhysicalRows
				}
			}
			if physical == 0 {
				t.Fatal("missing fragment")
			}
			b, e := os.ReadFile(filepath.Join(base, "data", key))
			if e != nil {
				t.Fatal(e)
			}
			if x.Kind == 0 {
				v, e := lanceArrowDeleted1977(b, physical, x.Count)
				if e != nil || v != x.Count {
					t.Fatal(key, v, e)
				}
				arrow++
				if _, e = lanceArrowDeleted1977(b, physical, x.Count+1); e == nil {
					t.Fatal("wrong count")
				}
			} else {
				rd := &lanceDV1977Decoder{r: bytes.NewReader(b)}
				v, max, e := new(lanceDV1977Scratch).map32(rd)
				if e != nil || v != x.Count || uint64(max) >= physical || rd.at != uint64(len(b)) {
					t.Fatal(key, v, max, rd.at, e)
				}
				bitmap++
			}
			t.Logf("actual %s kind=%d physical=%d deleted=%d bytes=%d", key, x.Kind, physical, x.Count, len(b))
		}
	}
	for _, name := range []string{"None", "lz4", "zstd"} {
		for _, n := range []int{1, 512, 15000} {
			p := fmt.Sprintf("/tmp/zs-resume/studies/1977/data/%s-%d.arrow", name, n)
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			v, e := lanceArrowDeleted1977(b, uint64(2*n), uint64(n))
			if e != nil || v != uint64(n) {
				t.Fatal(p, v, e)
			}
			t.Logf("actual Arrow producer control codec=%s count=%d bytes=%d", name, n, len(b))
		}
	}
	for _, name := range []string{"duplicate", "wrongtype", "null", "multi"} {
		b, e := os.ReadFile(filepath.Join("/tmp/zs-resume/studies/1977/data", name+".arrow"))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = lanceArrowDeleted1977(b, 10, 2); e == nil {
			t.Fatal("invalid geometry accepted", name)
		}
	}
	if arrow == 0 || bitmap != 1 {
		t.Fatal("actual coverage", arrow, bitmap)
	}
	t.Logf("distinct actual native deletion proofs Arrow=%d bitmap=%d", arrow, bitmap)
}
