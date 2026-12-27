package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math/bits"
	"os"
	"slices"
	"testing"
	"time"
)

type node2215 struct {
	at    int64
	level int
}
type collector2215 struct {
	red      *arrayMerkleReducer
	targets  []int64
	siblings map[node2215][32]byte
	pages    map[int64][]byte
}

func (c *collector2215) has(at int64, l int) bool {
	i, _ := slices.BinarySearch(c.targets, at)
	return i < len(c.targets) && c.targets[i] < at+(int64(1)<<l)
}
func (c *collector2215) append(l int, z [32]byte) {
	r := c.red
	start := r.next
	span := int64(1) << l
	for r.mask&(uint64(1)<<l) != 0 {
		left := start - (int64(1) << l)
		a := r.stack[l]
		h1, h2 := c.has(left, l), c.has(start, l)
		if h1 && !h2 {
			c.siblings[node2215{start, l}] = z
		} else if h2 && !h1 {
			c.siblings[node2215{left, l}] = a
		}
		z = arrayMerkleHash("Z3SM1B", a[:], z[:])
		r.mask &^= uint64(1) << l
		l++
		start = left
	}
	r.stack[l] = z
	r.mask |= uint64(1) << l
	r.next += span
}
func (c *collector2215) defaults(end int64) {
	r := c.red
	for r.next < end {
		i, _ := slices.BinarySearch(c.targets, r.next)
		nextTarget := end
		if i < len(c.targets) {
			nextTarget = min(end, c.targets[i])
		}
		fullEnd := min(nextTarget, r.n/arrayMerklePage)
		if nextTarget == r.next || r.next >= fullEnd {
			b := make([]byte, arrayMerklePage)
			r.page(r.next, b)
			if nextTarget == r.next {
				c.pages[r.next] = b
			}
			c.append(0, arrayMerkleHash("Z3SM1L", b))
			continue
		}
		l := arrayMerkleAlign(r.next, fullEnd)
		phase := int(r.next * arrayMerklePage % int64(len(r.fill)))
		c.append(l, r.fullNode(l, phase))
	}
}
func (c *collector2215) changed(i int64, b []byte) error {
	if i < c.red.next || i >= c.red.count {
		return arrayErr("proof page order")
	}
	c.defaults(i)
	if _, ok := slices.BinarySearch(c.targets, i); ok {
		c.pages[i] = bytes.Clone(b)
	}
	c.append(0, arrayMerkleHash("Z3SM1L", b))
	return nil
}
func (c *collector2215) finish() string {
	r := c.red
	c.defaults(r.count)
	l := bits.Len64(uint64(r.count - 1))
	power := int64(1) << l
	for r.next < power {
		k := arrayMerkleAlign(r.next, power)
		c.append(k, r.empty[k])
	}
	z := r.stack[l]
	h := arrayMerkleHash("Z3SM1R", r.header, z[:])
	return hex.EncodeToString(h[:])
}
func (c *collector2215) flush(x *arrayMerkleAssembly, end int64, all bool) error {
	b, def := make([]byte, arrayMerklePage), make([]byte, arrayMerklePage)
	for _, i := range slices.Sorted(maps.Keys(x.pages)) {
		if !all && (i+1)*arrayMerklePage > end {
			continue
		}
		v, e := x.body(x.pages[i], b)
		if e != nil {
			return e
		}
		c.red.page(i, def)
		if !bytes.Equal(v, def) {
			if e = c.changed(i, v); e != nil {
				return e
			}
		}
		delete(x.pages, i)
	}
	if len(x.pages) > 1 {
		return arrayErr("proof slab boundary")
	}
	if x.spool != nil {
		for _, e := range x.pages {
			v, err := x.body(e, b)
			if err != nil {
				return err
			}
			e.buf = bytes.Clone(v)
		}
		x.close()
		x.slots = 0
	}
	return nil
}
func prove2215(f *arrayFiles, a *arrayNode, cells [][]int64, targets []int64) (*collector2215, string, int64, error) {
	r, e := newArrayMerkleReducer(a)
	if e != nil {
		return nil, "", 0, e
	}
	if len(targets) == 0 || targets[0] < 0 || targets[len(targets)-1] >= r.count {
		return nil, "", 0, fmt.Errorf("proof request")
	}
	c := &collector2215{red: r, targets: targets, siblings: map[node2215][32]byte{}, pages: map[int64][]byte{}}
	x := &arrayMerkleAssembly{red: r, pages: map[int64]*arrayMerklePageEntry{}}
	defer x.close()
	if len(a.shape) == 0 {
		b, _, e := f.readSel(a, arraySel{})
		if e != nil {
			return nil, "", 0, e
		}
		if e = x.write(0, b); e != nil {
			return nil, "", 0, e
		}
		if e = c.flush(x, r.n, true); e != nil {
			return nil, "", 0, e
		}
		return c, c.finish(), x.spilled, nil
	}
	stride := arrayStrides(a.shape)
	width := int64(a.dtype.size)
	for i := 0; i < len(cells); {
		j := i + 1
		for j < len(cells) && cells[j][0] == cells[i][0] {
			j++
		}
		for _, co := range cells[i:j] {
			lo := arrayOrigin(co, a.chunk)
			hi := make([]int64, len(lo))
			valid := true
			for k, v := range lo {
				hi[k] = min(v+a.chunk[k], a.shape[k])
				valid = valid && hi[k] > v
			}
			if !valid {
				continue
			}
			sel := (arrayBox{lo, hi}).sel()
			b, _, e := f.readSel(a, sel)
			if e != nil {
				return nil, "", 0, e
			}
			last := len(lo) - 1
			row := sel.count[last] * width
			e = arrayEach(sel.count[:last], func(j int64, idx []int64) error {
				off := lo[last]
				for k, v := range idx {
					off += (lo[k] + v) * stride[k]
				}
				return x.write(off*width, b[j*row:(j+1)*row])
			})
			if e != nil {
				return nil, "", 0, e
			}
		}
		end := min((cells[i][0]+1)*a.chunk[0], a.shape[0]) * stride[0] * width
		if e := c.flush(x, end, false); e != nil {
			return nil, "", 0, e
		}
		i = j
	}
	if e := c.flush(x, r.n, true); e != nil {
		return nil, "", 0, e
	}
	return c, c.finish(), x.spilled, nil
}
func marshal2215(c *collector2215, fill bool) []byte {
	nodes := make([]node2215, 0, len(c.siblings))
	for k := range c.siblings {
		nodes = append(nodes, k)
	}
	slices.SortFunc(nodes, func(a, b node2215) int {
		if a.at < b.at {
			return -1
		}
		if a.at > b.at {
			return 1
		}
		return a.level - b.level
	})
	out := append([]byte("SM1P"), binary.AppendUvarint(nil, uint64(len(nodes)))...)
	for _, n := range nodes {
		out = binary.AppendUvarint(out, uint64(n.at))
		out = append(out, byte(n.level))
		h := c.siblings[n]
		out = append(out, h[:]...)
	}
	out = binary.AppendUvarint(out, uint64(len(c.targets)))
	for _, i := range c.targets {
		out = binary.AppendUvarint(out, uint64(i))
		b := c.pages[i]
		def := make([]byte, arrayMerklePage)
		c.red.page(i, def)
		if fill && bytes.Equal(b, def) {
			out = append(out, 1)
		} else {
			out = append(out, 0)
			out = append(out, b...)
		}
	}
	return out
}
func verify2215(r *arrayMerkleReducer, targets []int64, wire []byte, expected string) bool {
	if !bytes.HasPrefix(wire, []byte("SM1P")) {
		return false
	}
	p := wire[4:]
	uv := func() (uint64, bool) {
		n, k := binary.Uvarint(p)
		if k <= 0 {
			return 0, false
		}
		p = p[k:]
		return n, true
	}
	count, ok := uv()
	if !ok || count > uint64(len(p)/33) {
		return false
	}
	siblings := map[node2215][32]byte{}
	lmax := bits.Len64(uint64(r.count - 1))
	power := int64(1) << lmax
	for i := uint64(0); i < count; i++ {
		at, ok := uv()
		if !ok || len(p) < 33 {
			return false
		}
		l := int(p[0])
		if l > lmax || at >= uint64(power) || int64(at)%(int64(1)<<l) != 0 {
			return false
		}
		k := node2215{int64(at), l}
		if _, yes := siblings[k]; yes {
			return false
		}
		var h [32]byte
		copy(h[:], p[1:33])
		p = p[33:]
		siblings[k] = h
	}
	np, ok := uv()
	if !ok || np != uint64(len(targets)) {
		return false
	}
	pages := map[int64][]byte{}
	for _, want := range targets {
		i, ok := uv()
		if !ok || int64(i) != want || len(p) == 0 {
			return false
		}
		mode := p[0]
		p = p[1:]
		if mode == 1 {
			b := make([]byte, arrayMerklePage)
			r.page(want, b)
			pages[want] = b
		} else if mode == 0 && int64(len(p)) >= arrayMerklePage {
			pages[want] = p[:arrayMerklePage]
			p = p[arrayMerklePage:]
		} else {
			return false
		}
	}
	if len(p) != 0 {
		return false
	}
	used := 0
	var walk func(at int64, l int) ([32]byte, bool)
	walk = func(at int64, l int) ([32]byte, bool) {
		i, _ := slices.BinarySearch(targets, at)
		if i == len(targets) || targets[i] >= at+(int64(1)<<l) {
			z, ok := siblings[node2215{at, l}]
			if ok {
				used++
			}
			return z, ok
		}
		if l == 0 {
			b, ok := pages[at]
			if !ok {
				return [32]byte{}, false
			}
			return arrayMerkleHash("Z3SM1L", b), true
		}
		a, ok := walk(at, l-1)
		if !ok {
			return a, false
		}
		b, ok := walk(at+(int64(1)<<(l-1)), l-1)
		if !ok {
			return b, false
		}
		return arrayMerkleHash("Z3SM1B", a[:], b[:]), true
	}
	z, ok := walk(0, lmax)
	h := arrayMerkleHash("Z3SM1R", r.header, z[:])
	return ok && used == len(siblings) && hex.EncodeToString(h[:]) == expected
}
func TestBacklogNativeStreamingMerkleMultiproof2215(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := "/tmp/zs-resume/studies/2189"
	b, e := os.ReadFile(d + "/fixture.json")
	must(e)
	var fixture []struct {
		Name, Root string
		Pages      int64
	}
	must(json.Unmarshal(b, &fixture))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	g, e := s.ArrayImportDir(context.Background(), d+"/actual", "", "")
	must(e)
	for _, q := range fixture {
		if q.Pages < 1 || !slices.Contains([]string{"raw-3", "raw-5", "huge-raw3", "plain", "sharded", "dense-spill", "scalar"}, q.Name) {
			continue
		}
		t.Run(q.Name, func(t *testing.T) {
			f, e := s.arrayOpen(g.Tree, g.Generation)
			must(e)
			defer f.close()
			a, e := f.array(q.Name)
			must(e)
			cells, e := f.cells(a)
			must(e)
			selections := [][]int64{{0}, {0, min(1, q.Pages-1), min(2, q.Pages-1), q.Pages - 1}, {q.Pages / 4, q.Pages / 2, q.Pages - 1}}
			for _, sel := range selections {
				slices.Sort(sel)
				sel = slices.Compact(sel)
				start := time.Now()
				c, root, spool, e := prove2215(f, a, cells, sel)
				must(e)
				if root != q.Root || len(c.pages) != len(sel) {
					t.Fatal("root and selected page proof", q, sel)
				}
				raw, fill := marshal2215(c, false), marshal2215(c, true)
				r, e := newArrayMerkleReducer(a)
				must(e)
				if !verify2215(r, sel, raw, q.Root) || !verify2215(r, sel, fill, q.Root) {
					t.Fatal("offline exact multiproof")
				}
				t.Logf("actual %s total_pages=%d selected=%v siblings=%d naive_single_path_hashes=%d raw_proof_bytes=%d fill_eliding_wire=%d spool_write=%d wall=%v", q.Name, q.Pages, sel, len(c.siblings), len(sel)*bits.Len64(uint64(q.Pages-1)), len(raw), len(fill), spool, time.Since(start))
			}
		})
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
