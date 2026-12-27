package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"
)

const semPage2148 = 65536

type semKey2148 struct {
	level int
	idx   int64
}
type semTree2148 struct {
	n, count    int64
	level       int
	head, fill  []byte
	changed     map[int64][32]byte
	keys        []int64
	full, empty [][32]byte
	memo        map[semKey2148][32]byte
	visits      int
}

func semHash2148(domain string, b ...[]byte) [32]byte {
	h := sha256.New()
	h.Write([]byte(domain))
	for _, v := range b {
		h.Write(v)
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}
func (m *semTree2148) defaultPage(i int64) []byte {
	n := max(0, min(int64(semPage2148), m.n-i*semPage2148))
	b := make([]byte, semPage2148)
	copy(b, m.fill[:n])
	return b
}
func semBuild2148(shape []int64, dtype string, fill []byte, changes map[int64][]byte) *semTree2148 {
	n := arrayProd(shape) * int64(len(fill))
	count := (n + semPage2148 - 1) / semPage2148
	m := &semTree2148{n: n, count: count, fill: bytes.Repeat(fill, semPage2148/len(fill)), changed: map[int64][32]byte{}, memo: map[semKey2148][32]byte{}}
	for p := int64(1); p < count; p *= 2 {
		m.level++
	}
	var header bytes.Buffer
	enc := json.NewEncoder(&header)
	enc.SetEscapeHTML(false)
	if e := enc.Encode([]any{shape, dtype, n, semPage2148}); e != nil {
		panic(e)
	}
	head := bytes.TrimSuffix(header.Bytes(), []byte("\n"))
	m.head = append(binary.LittleEndian.AppendUint32(nil, uint32(len(head))), head...)
	for i, b := range changes {
		if !bytes.Equal(b, m.defaultPage(i)) {
			m.changed[i] = semHash2148("Z3SM1L", b)
			m.keys = append(m.keys, i)
		}
	}
	slices.Sort(m.keys)
	m.full = append(m.full, semHash2148("Z3SM1L", m.fill))
	m.empty = append(m.empty, semHash2148("Z3SM1E"))
	for l := 0; l < m.level; l++ {
		a, b := m.full[l], m.empty[l]
		m.full = append(m.full, semHash2148("Z3SM1B", a[:], a[:]))
		m.empty = append(m.empty, semHash2148("Z3SM1B", b[:], b[:]))
	}
	return m
}
func (m *semTree2148) node(l int, i int64) [32]byte {
	k := semKey2148{l, i}
	if v, ok := m.memo[k]; ok {
		return v
	}
	m.visits++
	lo, hi := i<<l, (i+1)<<l
	if lo >= m.count {
		return m.empty[l]
	}
	j, _ := slices.BinarySearch(m.keys, lo)
	if hi <= m.n/semPage2148 && (j == len(m.keys) || m.keys[j] >= hi) {
		return m.full[l]
	}
	var v [32]byte
	if l == 0 {
		var ok bool
		v, ok = m.changed[i]
		if !ok {
			v = semHash2148("Z3SM1L", m.defaultPage(i))
		}
	} else {
		a, b := m.node(l-1, i*2), m.node(l-1, i*2+1)
		v = semHash2148("Z3SM1B", a[:], b[:])
	}
	m.memo[k] = v
	return v
}
func (m *semTree2148) root() [32]byte {
	r := m.node(m.level, 0)
	return semHash2148("Z3SM1R", m.head, r[:])
}
func (m *semTree2148) verify(i int64, page []byte, proof [][32]byte) bool {
	if i < 0 || i >= m.count || len(proof) != m.level || len(page) != semPage2148 {
		return false
	}
	r := semHash2148("Z3SM1L", page)
	for l, b := range proof {
		if (i>>l)&1 == 0 {
			r = semHash2148("Z3SM1B", r[:], b[:])
		} else {
			r = semHash2148("Z3SM1B", b[:], r[:])
		}
	}
	return semHash2148("Z3SM1R", m.head, r[:]) == m.root()
}
func nativeSem2148(f *arrayFiles, a *arrayNode) (*semTree2148, map[int64][]byte, int, int64, error) {
	if a.dtype.size != 2 {
		return nil, nil, 0, 0, fmt.Errorf("reference fixture dtype")
	}
	n := arrayProd(a.shape) * 2
	fill := bytes.Repeat(a.fill, semPage2148/2)
	stride := arrayStrides(a.shape)
	pages := map[int64][]byte{}
	cells, e := f.cells(a)
	if e != nil {
		return nil, nil, 0, 0, e
	}
	var decoded int64
	write := func(off int64, b []byte) {
		for len(b) > 0 {
			i, pos := off/semPage2148, off%semPage2148
			take := min(int64(len(b)), semPage2148-pos)
			p := pages[i]
			if p == nil {
				p = make([]byte, semPage2148)
				copy(p, fill[:min(int64(semPage2148), n-i*semPage2148)])
				pages[i] = p
			}
			copy(p[pos:pos+take], b[:take])
			off += take
			b = b[take:]
		}
	}
	for _, c := range cells {
		lo := arrayOrigin(c, a.chunk)
		hi := make([]int64, len(lo))
		for i, v := range lo {
			hi[i] = min(v+a.chunk[i], a.shape[i])
		}
		box := arrayBox{lo, hi}
		sel := box.sel()
		b, _, e := f.readSel(a, sel)
		if e != nil {
			return nil, nil, 0, 0, e
		}
		decoded += int64(len(b))
		last := len(lo) - 1
		row := sel.count[last] * 2
		e = arrayEach(sel.count[:last], func(j int64, idx []int64) error {
			off := lo[last]
			for i, v := range idx {
				off += (lo[i] + v) * stride[i]
			}
			write(off*2, b[j*row:(j+1)*row])
			return nil
		})
		if e != nil {
			return nil, nil, 0, 0, e
		}
	}
	return semBuild2148(a.shape, "<i2", a.fill, pages), pages, len(cells), decoded, nil
}
func TestBacklogNativeSparseSemanticCommit2148(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, x := range []struct {
		dir, name, want  string
		logical, decoded int64
		cells            int
	}{{"/tmp/zs-resume/studies/2146/plain", "", "3ec0d9042a259cc04c8b2846f31d35b4eb0907bd760ef890e4429e5f22512ff0", 1359450, 1359450, 465}, {"/tmp/zs-resume/studies/2146/sharded", "", "3ec0d9042a259cc04c8b2846f31d35b4eb0907bd760ef890e4429e5f22512ff0", 1359450, 1359450, 28}, {"/tmp/zs-resume/studies/2143/actual", "huge", "a261850318b7db79f5a775d1f30bf6a64c58cc6f078bdd2fbe81e01b69ad3ba3", 68719476736, 6144, 3}} {
		gen, e := s.ArrayImportDir(ctx, x.dir, "", "")
		must(e)
		v, e := s.ArrayCheck(gen.Tree, gen.Generation, x.name, false)
		must(e)
		if v.Damaged != 0 {
			t.Fatal("physical array unit proof", v)
		}
		f, e := s.arrayOpen(gen.Tree, gen.Generation)
		must(e)
		a, e := f.array(x.name)
		must(e)
		start := time.Now()
		m, pages, cells, decoded, e := nativeSem2148(f, a)
		must(e)
		r := m.root()
		elapsed := time.Since(start)
		if hex.EncodeToString(r[:]) != x.want || m.n != x.logical || decoded != x.decoded || cells != x.cells {
			t.Fatalf("native external proof mismatch %x vs%s logical=%d decoded=%d cells=%d", r, x.want, m.n, decoded, cells)
		}
		for i := range pages {
			var proof [][32]byte
			for l := 0; l < m.level; l++ {
				proof = append(proof, m.node(l, (i>>l)^1))
			}
			pg := pages[i]
			if !m.verify(i, pg, proof) {
				t.Fatal("actual page proof")
			}
			bad := bytes.Clone(pg)
			bad[0] ^= 1
			if m.verify(i, bad, proof) {
				t.Fatal("changed page accepted")
			}
		}
		t.Logf("actual native sparse semantic root %s name=%s logical=%d physical-cells=%d decoded=%d changed=%d page-count=%d node-visits=%d wall=%v root=%x", x.dir, x.name, m.n, cells, decoded, len(m.changed), m.count, m.visits, elapsed, r)
		if x.logical < 2<<20 {
			b, _, e := s.ArrayRead(gen.Tree, gen.Generation, x.name, "", false)
			must(e)
			h := sha256.Sum256(b)
			if hex.EncodeToString(h[:]) != "cc5279d7102d74ed22a07918b0711a3e92fa13f93ac9ebcabeec5d3f2341e013" {
				t.Fatal("unchanged native whole logical SHA")
			}
		}
		f.close()
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
