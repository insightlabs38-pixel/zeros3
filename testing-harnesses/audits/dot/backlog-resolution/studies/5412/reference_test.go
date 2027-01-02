package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type pivotNode5412 struct {
	child  [2]int
	sym    int
	count  int
	bitmap []byte
	ones   int
}
type pivotTree5412 struct{ nodes []pivotNode5412 }

func (t *pivotTree5412) node() int {
	t.nodes = append(t.nodes, pivotNode5412{child: [2]int{-1, -1}, sym: -1})
	return len(t.nodes) - 1
}
func pivotTreeOf5412(l *[256]uint8) *pivotTree5412 {
	t := &pivotTree5412{}
	t.node()
	var cs [256]uint16
	scCodes(l[:], cs[:])
	for sym, n := range l {
		if n == 0 {
			continue
		}
		at := 0
		for j := uint8(0); j < n; j++ {
			bit := int(cs[sym] >> j & 1)
			next := t.nodes[at].child[bit]
			if next < 0 {
				next = t.node()
				t.nodes[at].child[bit] = next
			}
			at = next
		}
		if t.nodes[at].sym >= 0 {
			panic("duplicate code")
		}
		t.nodes[at].sym = sym
	}
	return t
}
func pivotEncode5412(a []byte, l *[256]uint8) []byte {
	t := pivotTreeOf5412(l)
	var cs [256]uint16
	scCodes(l[:], cs[:])
	for _, sym := range a {
		at := 0
		for j := uint8(0); j < l[sym]; j++ {
			bit := int(cs[sym] >> j & 1)
			n := &t.nodes[at]
			if n.count&7 == 0 {
				n.bitmap = append(n.bitmap, 0)
			}
			n.bitmap[n.count>>3] |= byte(bit) << uint(n.count&7)
			n.count++
			at = n.child[bit]
		}
	}
	var out []byte
	var walk func(int)
	walk = func(i int) {
		n := &t.nodes[i]
		if n.sym >= 0 {
			return
		}
		out = append(out, n.bitmap...)
		walk(n.child[0])
		walk(n.child[1])
	}
	walk(0)
	return out
}
func pivotDecode5412(out, scratch, wire []byte, t *pivotTree5412) bool {
	if len(out) != len(scratch) {
		return false
	}
	// Shape is trusted only after native scTable validation by caller. Every
	// stream's node bitmap length is derived from its parent's exact population.
	pos := 0
	var parse func(int, int) bool
	parse = func(i, n int) bool {
		if i < 0 || i >= len(t.nodes) {
			return false
		}
		v := &t.nodes[i]
		v.count = n
		if v.sym >= 0 {
			return true
		}
		size := (n + 7) / 8
		if size > len(wire)-pos {
			return false
		}
		v.bitmap = wire[pos : pos+size]
		pos += size
		v.ones = 0
		for _, b := range v.bitmap {
			v.ones += ones5412(b)
		}
		if n&7 != 0 && size > 0 && v.bitmap[size-1]>>uint(n&7) != 0 {
			return false
		}
		if v.ones > n {
			return false
		}
		return parse(v.child[0], n-v.ones) && parse(v.child[1], v.ones)
	}
	if !parse(0, len(out)) || pos != len(wire) {
		return false
	}
	var merge func(int, []byte, []byte) bool
	merge = func(i int, dst, tmp []byte) bool {
		v := &t.nodes[i]
		if len(dst) != v.count || len(tmp) != len(dst) {
			return false
		}
		if v.sym >= 0 {
			for j := range dst {
				dst[j] = byte(v.sym)
			}
			return true
		}
		n0 := v.count - v.ones
		if !merge(v.child[0], tmp[:n0], dst[:n0]) || !merge(v.child[1], tmp[n0:], dst[n0:]) {
			return false
		}
		left, right := tmp[:n0], tmp[n0:]
		a, b, j := 0, 0, 0
		for _, w := range v.bitmap {
			n := min(8, len(dst)-j)
			if n == 8 && w == 0 {
				copy(dst[j:j+8], left[a:a+8])
				a += 8
				j += 8
				continue
			}
			if n == 8 && w == 255 {
				copy(dst[j:j+8], right[b:b+8])
				b += 8
				j += 8
				continue
			}
			for q := 0; q < n; q++ {
				if w&(1<<uint(q)) == 0 {
					dst[j] = left[a]
					a++
				} else {
					dst[j] = right[b]
					b++
				}
				j++
			}
		}
		return a == len(left) && b == len(right) && j == len(dst)
	}
	return merge(0, out, scratch)
}
func ones5412(v byte) int {
	v = v - ((v >> 1) & 0x55)
	v = (v & 0x33) + ((v >> 2) & 0x33)
	return int((v + (v >> 4)) & 15)
}

type census5412 struct {
	columns, huff, raw, consts      int
	symbols, native, pivot, scratch int64
	nativeTime, pivotTime           time.Duration
}

func TestActualPivotHuffman5412(t *testing.T) {
	root := os.Getenv("ZS_ROOT5412")
	stats := map[string]*census5412{}
	var enc scEncoder
	var decoder scDecoder
	run := func(fam string, p []byte) {
		if len(p) < 256 {
			return
		}
		block := enc.block(nil, p)
		whole := make([]byte, len(p))
		if !scDecode(whole, block) || !bytes.Equal(whole, p) {
			t.Fatal("source exact")
		}
		for i, a := range [][]byte{enc.lits, enc.tok, enc.off, enc.lls, enc.mls} {
			if len(a) == 0 {
				continue
			}
			name := fmt.Sprintf("%s-col%d", fam, i)
			s := stats[name]
			if s == nil {
				s = &census5412{}
				stats[name] = s
			}
			s.columns++
			s.symbols += int64(len(a))
			z := enc.arr(nil, a)
			s.native += int64(len(z))
			if z[0] == scRaw || z[0] == scConst {
				if z[0] == scRaw {
					s.raw++
				} else {
					s.consts++
				}
				s.pivot += int64(len(z))
				continue
			}
			var lens [256]uint8
			bp, ok := scGetLens(z, 16, lens[:int(z[1])+1])
			if !ok || !scTable(decoder.tab[:], lens[:int(z[1])+1], scBits) {
				t.Fatal("native lens")
			}
			header := (bp + 7) >> 3
			wire := pivotEncode5412(a, &lens)
			tree := pivotTreeOf5412(&lens)
			o1, o2, scratch := make([]byte, len(a)), make([]byte, len(a)), make([]byte, len(a))
			s.huff++
			s.pivot += int64(header) + int64(len(wire))
			s.scratch += int64(len(scratch))
			for j := 0; j < 3; j++ {
				nrun := func() {
					st := time.Now()
					rest, ok := decoder.arr(o1, z)
					s.nativeTime += time.Since(st)
					if !ok || len(rest) != 0 || !bytes.Equal(o1, a) {
						t.Fatal("native column")
					}
				}
				prun := func() {
					st := time.Now()
					ok := pivotDecode5412(o2, scratch, wire, tree)
					s.pivotTime += time.Since(st)
					if !ok || !bytes.Equal(o2, a) {
						t.Fatal("pivot column", fam, i, len(a))
					}
				}
				if j%2 == 0 {
					nrun()
					prun()
				} else {
					prun()
					nrun()
				}
			}
			if len(wire) > 0 && pivotDecode5412(o2, scratch, wire[:len(wire)-1], tree) {
				t.Fatal("truncation accepted")
			}
			if pivotDecode5412(o2, scratch, append(bytes.Clone(wire), 0), tree) {
				t.Fatal("trailing byte accepted")
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-frontier5383/pages.bin")
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.Sum256(b)
	if fmt.Sprintf("%x", h) != "870052fb6063e2e3c83f7b37394233f81c036aaecd0682991c9b0f81f65a4ba0" {
		t.Fatal("numeric payload")
	}
	m, e := os.ReadFile(filepath.Join(root, "studies/5383/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var man struct {
		Rows []struct {
			Family             string
			Page, Offset, Size int
			SHA256             string
		}
	}
	if e = json.Unmarshal(m, &man); e != nil {
		t.Fatal(e)
	}
	for _, p := range man.Rows {
		if p.Page%3 == 0 || p.Family == "weather-time" {
			r := b[p.Offset : p.Offset+p.Size]
			if fmt.Sprintf("%x", sha256.Sum256(r)) != p.SHA256 {
				t.Fatal("page SHA")
			}
			run(p.Family, r)
		}
	}
	for _, x := range []struct {
		name, path string
		z          bool
	}{{"owner-go", filepath.Join(root, "owner259/zeros3.go"), false}, {"go-elf", "/tmp/zs-go1275/go/bin/go", false}, {"pypi-json", filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"), true}, {"tlc-parquet", "/tmp/zs-tlc5398/yellow_tripdata_2025-01.parquet", false}} {
		f, e := os.Open(x.path)
		if e != nil {
			t.Fatal(e)
		}
		var a []byte
		if x.z {
			g, e := gzip.NewReader(f)
			if e != nil {
				t.Fatal(e)
			}
			a, e = io.ReadAll(g)
			g.Close()
			if e != nil {
				t.Fatal(e)
			}
		} else {
			a, e = io.ReadAll(f)
			if e != nil {
				t.Fatal(e)
			}
		}
		f.Close()
		const size = 65536
		n := (len(a) + size - 1) / size
		for i := 0; i < n; i += max(1, n/12) {
			run(x.name, a[i*size:min(len(a), (i+1)*size)])
		}
	}
	for k, s := range stats {
		t.Logf("%s columns%d huff%d raw%d const%d symbols%d nativeBytes%d pivotBytes%d extraScratch%d nativeDecode%s pivotDecode%s", k, s.columns, s.huff, s.raw, s.consts, s.symbols, s.native, s.pivot, s.scratch, s.nativeTime, s.pivotTime)
	}
}
