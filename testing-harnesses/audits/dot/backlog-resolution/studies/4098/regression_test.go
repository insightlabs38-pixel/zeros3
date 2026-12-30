package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
)

type tabBlock4098 struct {
	p, q, l, h int
	sha        [32]byte
}
type tabSpan4098 struct{ lo, hi int }

func tabMember4098(b []byte) []byte {
	g, e := gzip.NewReader(bytes.NewReader(b))
	if e != nil {
		panic(e)
	}
	g.Multistream(false)
	v, e := io.ReadAll(io.LimitReader(g, 65537))
	if e != nil || len(v) > 65536 {
		panic("BGZF member decode")
	}
	if e = g.Close(); e != nil {
		panic(e)
	}
	return v
}
func tabBGZF4098(b []byte) ([]byte, []tabBlock4098) {
	p := 0
	var out []byte
	var blocks []tabBlock4098
	for p < len(b) {
		if len(b)-p < 12 || !bytes.Equal(b[p:p+4], []byte{31, 139, 8, 4}) {
			panic("BGZF header")
		}
		xlen := int(binary.LittleEndian.Uint16(b[p+10:]))
		q := p + 12
		end := q + xlen
		n := 0
		if end > len(b) {
			panic("BGZF extra")
		}
		for q < end {
			if end-q < 4 {
				panic("subfield")
			}
			k := string(b[q : q+2])
			l := int(binary.LittleEndian.Uint16(b[q+2:]))
			q += 4
			if l > end-q {
				panic("subfield bounds")
			}
			if k == "BC" {
				if l != 2 || n != 0 {
					panic("BSIZE")
				}
				n = int(binary.LittleEndian.Uint16(b[q:])) + 1
			}
			q += l
		}
		if n <= 0 || n > len(b)-p || n < end-p+8 {
			panic("BGZF member")
		}
		wire := b[p : p+n]
		v := tabMember4098(wire)
		blocks = append(blocks, tabBlock4098{p, p + n, len(out), len(out) + len(v), sha256.Sum256(wire)})
		out = append(out, v...)
		p += n
	}
	return out, blocks
}

type tabCursor4098 struct {
	b []byte
	p int
}

func (r *tabCursor4098) take(n int) []byte {
	if n < 0 || n > len(r.b)-r.p {
		panic("TBI extent")
	}
	b := r.b[r.p : r.p+n]
	r.p += n
	return b
}
func (r *tabCursor4098) i() int      { return int(int32(binary.LittleEndian.Uint32(r.take(4)))) }
func (r *tabCursor4098) u64() uint64 { return binary.LittleEndian.Uint64(r.take(8)) }

type tabRef4098 struct {
	bins   map[int][]tabSpan4098
	linear []int
}

func tabIndex4098(b []byte, blocks []tabBlock4098, total, physical int) map[string]tabRef4098 {
	lookup := map[int]tabBlock4098{}
	for _, q := range blocks {
		lookup[q.p] = q
	}
	lookup[physical] = tabBlock4098{p: physical, q: physical, l: total, h: total}
	vo := func(v uint64) int {
		if v>>16 > uint64(physical) {
			panic("virtual position")
		}
		q, ok := lookup[int(v>>16)]
		u := int(v & 65535)
		if !ok || u > q.h-q.l {
			panic("virtual offset")
		}
		return q.l + u
	}
	r := tabCursor4098{b: b}
	if string(r.take(4)) != "TBI\x01" {
		panic("TBI format")
	}
	n := r.i()
	if n < 1 || n > 1<<16 || r.i() != 65536 || r.i() != 1 || r.i() != 2 || r.i() != 3 || r.i() != 35 || r.i() != 0 {
		panic("TBI BED schema")
	}
	names := bytes.Split(r.take(r.i()), []byte{0})
	if len(names) != n+1 || len(names[n]) != 0 {
		panic("TBI names")
	}
	out := map[string]tabRef4098{}
	for _, v := range names[:n] {
		name := string(v)
		if name == "" {
			panic("TBI name")
		}
		if _, ok := out[name]; ok {
			panic("TBI duplicate name")
		}
		x := tabRef4098{bins: map[int][]tabSpan4098{}}
		n := r.i()
		if n < 0 || n > 37451 {
			panic("TBI bin count")
		}
		for j := 0; j < n; j++ {
			k, n := r.i(), r.i()
			if n < 0 || n > len(b)/16 {
				panic("TBI chunk count")
			}
			if k == 37450 {
				if n != 2 {
					panic("TBI pseudo-bin")
				}
				r.take(32)
				continue
			}
			if k < 0 || k >= 37449 {
				panic("TBI bin")
			}
			if _, ok := x.bins[k]; ok {
				panic("TBI duplicate bin")
			}
			ss := make([]tabSpan4098, n)
			for i := range ss {
				lo, hi := vo(r.u64()), vo(r.u64())
				if lo > hi {
					panic("TBI interval")
				}
				ss[i] = tabSpan4098{lo, hi}
			}
			sort.Slice(ss, func(i, j int) bool { return ss[i].lo < ss[j].lo })
			x.bins[k] = mergeTab4098(ss)
		}
		n = r.i()
		if n < 0 || n > 32768 {
			panic("TBI linear length")
		}
		x.linear = make([]int, n)
		for i := range x.linear {
			x.linear[i] = vo(r.u64())
		}
		out[name] = x
	}
	if r.p < len(b) {
		if r.u64() != 0 {
			panic("TBI unplaced")
		}
	}
	if r.p != len(b) {
		panic("TBI tail")
	}
	return out
}
func mergeTab4098(s []tabSpan4098) []tabSpan4098 {
	var out []tabSpan4098
	for _, v := range s {
		if len(out) > 0 && v.lo <= out[len(out)-1].hi {
			out[len(out)-1].hi = max(out[len(out)-1].hi, v.hi)
		} else {
			out = append(out, v)
		}
	}
	return out
}
func regBin4098(a, z int) int {
	z--
	for _, k := range [][2]int{{14, 4681}, {17, 585}, {20, 73}, {23, 9}, {26, 1}} {
		if a>>k[0] == z>>k[0] {
			return k[1] + (a >> k[0])
		}
	}
	return 0
}
func parseBed4098(l []byte) (string, int, int) {
	f := bytes.Split(l, []byte{'\t'})
	if len(f) != 4 {
		panic("BED columns")
	}
	a, e := strconv.Atoi(string(f[1]))
	if e != nil {
		panic(e)
	}
	z, e := strconv.Atoi(string(f[2]))
	if e != nil || a < 0 || a >= z || z > 1<<29 {
		panic("BED coordinates")
	}
	return string(f[0]), a, z
}
func TestBacklogNativeTabixProof4098(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		BGZFSHA, IndexSHA, PlainSHA       string
		BGZFBytes, IndexBytes, PlainBytes int64
		Records, References               int
		Cases                             []struct {
			Reference, SHA                         string
			Start, End, Rows, CompressedBlockBytes int
			Linear                                 bool
		}
	}
	// actual manifest fields are pinned, not an externally supplied descriptor.
	b, e := os.ReadFile("/tmp/zs-resume/studies/4098/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	rootPath := os.Getenv("ZS4098_INPUT")
	raw, e := os.ReadFile(filepath.Join(rootPath, "intervals.bed.gz"))
	must(e)
	idx, e := os.ReadFile(filepath.Join(rootPath, "intervals.bed.gz.tbi"))
	must(e)
	if int64(len(raw)) != m.BGZFBytes || int64(len(idx)) != m.IndexBytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != m.BGZFSHA || fmt.Sprintf("%x", sha256.Sum256(idx)) != m.IndexSHA {
		t.Fatal("source identity")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, q := range []struct {
		path string
		data []byte
	}{{"/data", raw}, {"/index", idx}} {
		op := FileTreeOp{Op: "put", Path: q.path, Data: q.data}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	file, e := rd.Open("/data")
	must(e)
	ix, e := rd.Open("/index")
	must(e)
	// Independently prove full physical source and index using native reads.
	whole, e := io.ReadAll(io.NewSectionReader(file, 0, file.Info.Size))
	must(e)
	ib, e := io.ReadAll(io.NewSectionReader(ix, 0, ix.Info.Size))
	must(e)
	if !bytes.Equal(whole, raw) || !bytes.Equal(ib, idx) {
		t.Fatal("native source")
	}
	plain, blocks := tabBGZF4098(whole)
	idxPlain, _ := tabBGZF4098(ib)
	index := tabIndex4098(idxPlain, blocks, len(plain), len(raw))
	if len(index) != m.References || int64(len(plain)) != m.PlainBytes || fmt.Sprintf("%x", sha256.Sum256(plain)) != m.PlainSHA {
		t.Fatal("full decode")
	}
	n, promoted := 0, 0
	lastLabel := ""
	previous := 0
	for p := 0; p < len(plain); {
		z := bytes.IndexByte(plain[p:], '\n')
		if z < 0 {
			t.Fatal("line end")
		}
		end := p + z + 1
		c, a, b := parseBed4098(plain[p : end-1])
		if lastLabel != "" && (c < lastLabel || c == lastLabel && a < previous) {
			t.Fatal("sort order")
		}
		lastLabel = c
		previous = a
		x, ok := index[c]
		if !ok {
			t.Fatal("missing reference")
		}
		smallest := regBin4098(a, b)
		covered := -1
		for _, g := range [][2]int{{14, 4681}, {17, 585}, {20, 73}, {23, 9}, {26, 1}, {29, 0}} {
			if a>>g[0] != (b-1)>>g[0] {
				continue
			}
			bin := g[1] + (a >> g[0])
			if g[0] == 29 {
				bin = 0
			}
			sp := x.bins[bin]
			k := sort.Search(len(sp), func(i int) bool { return sp[i].hi > p })
			if k < len(sp) && sp[k].lo <= p && sp[k].hi >= end {
				covered = bin
				break
			}
		}
		if covered < 0 {
			t.Fatal("uncovered source row", n, c, a, b)
		}
		if covered != smallest {
			promoted++
		}
		// Prove linear lower bound for every coordinate cell overlapped by row.
		for k := a >> 14; k <= (b-1)>>14; k++ {
			if k >= len(x.linear) || x.linear[k] > p {
				t.Fatal("linear index excludes a source row", n, k)
			}
		}
		p = end
		n++
	}
	if n != m.Records {
		t.Fatal("source row count")
	}
	var total [2]int64
	for _, q := range m.Cases {
		x := index[q.Reference]
		var spans []tabSpan4098
		lower := 0
		if q.Linear && q.Start>>14 < len(x.linear) {
			lower = x.linear[q.Start>>14]
		}
		bins := []int{0}
		for _, k := range [][2]int{{26, 1}, {23, 9}, {20, 73}, {17, 585}, {14, 4681}} {
			for j := k[1] + (q.Start >> k[0]); j <= k[1]+((q.End-1)>>k[0]); j++ {
				bins = append(bins, j)
			}
		}
		for _, k := range bins {
			for _, r := range x.bins[k] {
				if r.hi > lower {
					spans = append(spans, tabSpan4098{max(r.lo, lower), r.hi})
				}
			}
		}
		sort.Slice(spans, func(i, j int) bool { return spans[i].lo < spans[j].lo })
		spans = mergeTab4098(spans)
		var out []byte
		rows, ioBytes := 0, 0
		cache := map[int][]byte{}
		for _, r := range spans {
			var body []byte
			for i := sort.Search(len(blocks), func(i int) bool { return blocks[i].h > r.lo }); i < len(blocks) && blocks[i].l < r.hi; i++ {
				v := blocks[i]
				if v.h <= r.lo {
					continue
				}
				p, ok := cache[i]
				if !ok {
					wire := make([]byte, v.q-v.p)
					n, e := file.ReadAt(wire, int64(v.p))
					must(e)
					if n != len(wire) || sha256.Sum256(wire) != v.sha {
						t.Fatal("selected source block")
					}
					p = tabMember4098(wire)
					cache[i] = p
					ioBytes += n
				}
				body = append(body, p[max(r.lo, v.l)-v.l:min(r.hi, v.h)-v.l]...)
			}
			if len(body) != r.hi-r.lo {
				t.Fatal("selected extent")
			}
			for len(body) > 0 {
				j := bytes.IndexByte(body, '\n')
				if j < 0 {
					t.Fatal("partial row")
				}
				line := body[:j]
				body = body[j+1:]
				c, a, z := parseBed4098(line)
				if c == q.Reference && a < q.End && z > q.Start {
					out = append(out, line...)
					out = append(out, '\n')
					rows++
				}
			}
		}
		if rows != q.Rows || fmt.Sprintf("%x", sha256.Sum256(out)) != q.SHA || ioBytes != q.CompressedBlockBytes {
			t.Fatal("exact selected rows or native bytes", q, rows, ioBytes)
		}
		i := 0
		if q.Linear {
			i = 1
		}
		total[i] += int64(ioBytes)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual rows=%d refs=%d fullBGZF=%d index=%d selections=%d nativeSourceBytes binsOnly=%d binsLinear=%d strict complete source coverage ancestorRows=%d", n, len(index), len(raw), len(idx), len(m.Cases), total[0], total[1], promoted)
}
