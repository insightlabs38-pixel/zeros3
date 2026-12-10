package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"sort"
	"testing"
)

type ma846Plan struct {
	id                  [32]byte
	packHeader          [12]byte
	width               int
	raw, meta, parts    []byte
	starts, metas, rows []uint32
}

func (g *ma846Plan) header(i int, scratch []byte) ([]byte, error) {
	m := repGTmreader{b: g.meta, pos: int(g.metas[i])}
	f := m.byte()
	kind := f & 7
	mode := (f >> 3) & 1
	zh := (f >> 4) & 7
	if mode != repGTModeZ || zh >= 4 && zh != 7 {
		return nil, fmt.Errorf("unsupported replay geometry")
	}
	if zh == 7 {
		m.take(2)
	}
	var distance uint64
	var ref []byte
	switch kind {
	case 1, 2, 3, 4:
	case repGTofsDelta:
		distance = m.uv(uint64(i))
		if distance == 0 || distance > uint64(i) {
			return nil, fmt.Errorf("unexpected OFS geometry")
		}
	case repGTrefDelta:
		ref = m.take(g.width)
	default:
		return nil, fmt.Errorf("unsupported Git kind")
	}
	size, parts := m.uv(1<<40), m.uv(1<<20)
	if m.err != nil || parts != 1 {
		return nil, fmt.Errorf("unsupported Git table shape")
	}
	h := repGTencodeEntryHeader(scratch, kind, int64(size))
	if distance > 0 {
		start, base := g.starts[i], g.starts[i-int(distance)]
		if start <= base {
			return nil, fmt.Errorf("decreasing Git offsets")
		}
		h = repGTencodeOfs(h, uint64(start-base))
	}
	return append(h, ref...), nil
}
func ma846Compile(c *repCall) (*ma846Plan, error) {
	if len(c.Rep.Recipe) != 0 || len(c.Rep.Members) == 0 || c.Rep.Size > repMaxInspect {
		return nil, fmt.Errorf("unsupported native shape")
	}
	raw, e := readTable(c, len(c.Rep.Members), maxGitTable)
	if e != nil {
		return nil, e
	}
	ml, k := binary.Uvarint(raw)
	if k <= 0 || ml > uint64(len(raw)-k) {
		return nil, fmt.Errorf("invalid table geometry")
	}
	meta, parts := raw[k:k+int(ml)], raw[k+int(ml):]
	pcount, pk := binary.Uvarint(parts)
	if pk <= 0 || pcount > uint64(len(parts)-pk)/33 {
		return nil, fmt.Errorf("invalid part table")
	}
	m := repGTmreader{b: meta}
	if m.byte() != repGTmetaMagic {
		return nil, fmt.Errorf("not native Git metadata")
	}
	alg := repGTAlgo(m.byte())
	if alg != repGTSHA1 && alg != repGTSHA256 {
		return nil, fmt.Errorf("unsupported hash width")
	}
	version, count := m.uv(3), m.uv(1<<32)
	if m.err != nil || version < 2 || count != pcount || count == 0 {
		return nil, fmt.Errorf("unsupported pack shape")
	}
	// Keep one raw authenticated table plus exact offsets. A separate scalar
	// stores the hash width; no object payload is retained by the plan.
	g := &ma846Plan{id: c.ID, width: alg.Size(), raw: raw, meta: meta, parts: parts, starts: make([]uint32, count+1), metas: make([]uint32, count), rows: make([]uint32, count)}
	copy(g.packHeader[:], "PACK")
	binary.BigEndian.PutUint32(g.packHeader[4:], uint32(version))
	binary.BigEndian.PutUint32(g.packHeader[8:], uint32(count))
	head, pos := uint64(12), pk
	var hs [64]byte
	for i := 0; i < int(count); i++ {
		if len(parts)-pos < 33 {
			return nil, fmt.Errorf("short Git part row")
		}
		g.starts[i], g.metas[i], g.rows[i] = uint32(head), uint32(m.pos), uint32(pos)
		psize, pn := binary.Uvarint(parts[pos+32:])
		if pn <= 0 || psize == 0 || psize > 64<<20 {
			return nil, fmt.Errorf("unsupported Git compressed span")
		}
		pos += 32 + pn
		hb, e := g.header(i, hs[:0])
		if e != nil {
			return nil, e
		}
		f := m.byte()
		kind := f & 7
		if ((f >> 4) & 7) == 7 {
			m.take(2)
		}
		if kind == repGTofsDelta {
			m.uv(uint64(i))
		}
		if kind == repGTrefDelta {
			m.take(alg.Size())
		}
		m.uv(1 << 40)
		m.uv(1 << 20)
		if m.err != nil {
			return nil, m.err
		}
		head += uint64(len(hb)) + psize
		if head > uint64(c.Rep.Size) {
			return nil, fmt.Errorf("Git spans exceed the proven body")
		}
	}
	if m.pos != len(meta) || pos != len(parts) || head+uint64(alg.Size()) != uint64(c.Rep.Size) {
		return nil, fmt.Errorf("Git span/table tail differs")
	}
	g.starts[count] = uint32(head)
	return g, nil
}
func (g *ma846Plan) sample(c *repCall, start, n int64) ([]byte, error) {
	tail := int64(g.starts[len(g.starts)-1])
	end := start + n
	if c.ID != g.id || start < 0 || n <= 0 || start > tail || n > tail-start {
		return nil, fmt.Errorf("outside proven Git span")
	}
	out := make([]byte, n)
	emit := func(pos int64, p []byte) {
		a, b := max(start, pos), min(end, pos+int64(len(p)))
		if a < b {
			copy(out[a-start:b-start], p[a-pos:b-pos])
		}
	}
	emit(0, g.packHeader[:])
	var header [64]byte
	count := len(g.rows)
	for i := sort.Search(count, func(i int) bool { return int64(g.starts[i+1]) > start }); i < count && int64(g.starts[i]) < end; i++ {
		h, e := g.header(i, header[:0])
		if e != nil {
			return nil, e
		}
		pos := int64(g.starts[i])
		emit(pos, h)
		z := pos + int64(len(h))
		stop := int64(g.starts[i+1])
		if z >= end || stop <= start {
			continue
		}
		p := int(g.rows[i])
		var id [32]byte
		copy(id[:], g.parts[p:p+32])
		data, e := c.getExact(id, stop-z)
		if e != nil {
			return nil, e
		}
		emit(z, data)
	}
	return out, nil
}
func TestMA846CompactVerifiedGitSpanPlan(t *testing.T) {
	for _, name := range []string{"git-ofs", "git-ref", "libarchive-ofs", "libarchive-ref", "git-h256-ofs", "git-h256-ref", "libarchive-h256-ofs", "libarchive-h256-ref"} {
		t.Run(name, func(t *testing.T) {
			payload, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("shape.pack", payload)
			m := l.man("shape.pack")
			root, _, e := l.s.repConstructAt(m, nil, nil, 0, true)
			mustOK(t, e)
			d := sha256.Sum256(payload)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(payload)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindGit {
				t.Fatal("not native Git")
			}
			eager, e := ma844Compile(c)
			mustOK(t, e)
			compact, e := ma846Compile(c)
			mustOK(t, e)
			if eager.end != int64(compact.starts[len(compact.starts)-1]) {
				t.Fatal("tail differs")
			}
			eagerRetained := cap(eager.pieces)*int(reflect.TypeOf(ma844Piece{}).Size()) + int(reflect.TypeOf(*eager).Size())
			var header [64]byte
			for i, p := range eager.pieces {
				got, e := compact.header(i, header[:0])
				mustOK(t, e)
				if !bytes.Equal(p.hdr, got) || int64(compact.starts[i]) != p.off {
					t.Fatalf("header or start differs at %d", i)
				}
				eagerRetained += cap(p.hdr)
			}
			compactRetained := cap(compact.raw) + 4*(cap(compact.starts)+cap(compact.metas)+cap(compact.rows)) + int(reflect.TypeOf(*compact).Size())
			rng := rand.New(rand.NewSource(31846))
			for _, width := range []int64{1, 4096, 65536} {
				for i := 0; i < 128; i++ {
					start := rng.Int63n(eager.end - width + 1)
					got, e := compact.sample(c, start, width)
					mustOK(t, e)
					want, _, _, e := eager.sample(c, start, width)
					mustOK(t, e)
					if !bytes.Equal(got, want) || !bytes.Equal(got, payload[start:start+width]) {
						t.Fatal("compiled Git span changed output")
					}
				}
			}
			t.Logf("MA846 %s parts=%d sample_ranges=384 eager_structural=%d compact_structural=%d full_object=%d", name, len(eager.pieces), eagerRetained, compactRetained, len(payload))
		})
	}
}
