package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type normalizedFile4072 struct {
	Path, SHA string
	Bytes     int64
}
type reader4072 struct {
	b   []byte
	off int
}

func (r *reader4072) take(n int) []byte {
	if n < 0 || n > len(r.b)-r.off {
		panic("fixture length bound")
	}
	v := r.b[r.off : r.off+n]
	r.off += n
	return v
}
func (r *reader4072) uv() int {
	v, n := binary.Uvarint(r.b[r.off:])
	if n <= 0 || v > uint64(len(r.b))*1<<17 || v > 1<<30 {
		panic("fixture varint bound")
	}
	r.off += n
	return int(v)
}
func ext4072(b []byte, n int) []byte {
	for n >= 255 {
		b = append(b, 255)
		n -= 255
	}
	return append(b, byte(n))
}
func replay4072(recipe, plain []byte) []byte {
	r := reader4072{b: recipe}
	n := r.uv()
	p := 0
	var out []byte
	for i := 0; i < n; i++ {
		lit, match, off := r.uv(), r.uv(), r.uv()
		if lit+match > len(plain)-p {
			panic("recipe extent")
		}
		low := off
		if match != 0 {
			if match < 4 {
				panic("minimum match")
			}
			low = min(match-4, 15)
		}
		if low > 15 {
			panic("token")
		}
		out = append(out, byte(min(lit, 15)<<4|low))
		if lit >= 15 {
			out = ext4072(out, lit-15)
		}
		out = append(out, plain[p:p+lit]...)
		p += lit
		if match != 0 {
			if i == n-1 || off <= 0 || off > p || off > 65535 {
				panic("offset")
			}
			if !bytes.Equal(plain[p:p+match], plain[p-off:p-off+match]) {
				panic("match identity")
			}
			out = binary.LittleEndian.AppendUint16(out, uint16(off))
			if match >= 19 {
				out = ext4072(out, match-19)
			}
			p += match
		} else if i != n-1 {
			panic("final sequence")
		}
	}
	if p != len(plain) || r.off != len(recipe) {
		panic("recipe end")
	}
	return out
}
func stream4072(desc []byte, columns map[int][]byte) []byte {
	r := reader4072{b: desc}
	col, off, n := r.uv(), r.uv(), r.uv()
	v, ok := columns[col]
	if !ok {
		panic("column")
	}
	var b []byte
	for i := 0; i < n; i++ {
		original := r.take(1)[0]
		ln, rn := r.uv(), r.uv()
		recipe := r.take(rn)
		if off > len(v) || ln > len(v)-off {
			panic("column span")
		}
		plain := v[off : off+ln]
		off += ln
		body := plain
		if original == 0 {
			body = replay4072(recipe, plain)
		} else if original != 1 || rn != 0 {
			panic("original recipe")
		}
		if len(body) == 0 || len(body) > 0x7fffff {
			panic("block length")
		}
		h := uint32(len(body)*2 + int(original))
		b = append(b, byte(h), byte(h>>8), byte(h>>16))
		b = append(b, body...)
	}
	if r.off != len(desc) {
		panic("descriptor end")
	}
	return b
}
func restore4072(raw []byte, cols map[int][]byte) []byte {
	r := reader4072{b: raw}
	if string(r.take(7)) != "ORCNR1\x00" {
		panic("magic")
	}
	n := r.uv()
	var out []byte
	for i := 0; i < n; i++ {
		out = append(out, r.take(r.uv())...)
		out = append(out, stream4072(r.take(r.uv()), cols)...)
	}
	out = append(out, r.take(r.uv())...)
	if r.off != len(raw) {
		panic("trailing")
	}
	return out
}
func TestBacklogNativeNormalizedORC4072(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		Sources                   []struct{ Original, Map normalizedFile4072 }
		NormalizedFiles           []normalizedFile4072
		RawBytes, NormalizedBytes int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4072/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.Sources) != 9 || len(m.NormalizedFiles) != 17 {
		t.Fatal("real fixture inventory")
	}
	input := os.Getenv("ZS4072_INPUT")
	load := func(f normalizedFile4072) []byte {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(input, f.Path))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("source identity", f.Path)
		}
		return b
	}
	var originals []normalizedFile4072
	for _, v := range m.Sources {
		originals = append(originals, v.Original)
	}
	type result struct {
		dir, tree string
		gen       uint64
		allocated int64
		root      [32]byte
	}
	build := func(files []normalizedFile4072, label string) result {
		t.Helper()
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		w, e := s.fileTreeNew()
		must(e)
		for _, f := range files {
			v := load(f)
			op := FileTreeOp{Op: "put", Path: "/" + strings.ReplaceAll(f.Path, "/", "-"), Data: v}
			must(w.Apply(&op))
		}
		root, e := w.Commit()
		must(e)
		must(w.Close())
		s.sealSegments()
		z, e := s.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		usage, e := s.Usage(UsageOptions{})
		must(e)
		if !usage.Complete || usage.Changed != 0 {
			t.Fatal("usage receipt")
		}
		t.Logf("native stored %s files=%d allocated=%d", label, len(files), usage.Allocated)
		must(s.Close())
		return result{dir, root.Tree, root.Gen, int64(usage.Allocated), root.Commitment()}
	}
	raw := build(originals, "raw")
	norm := build(m.NormalizedFiles, "normalized")
	read := func(rd *FileTreeReader, f normalizedFile4072) []byte {
		t.Helper()
		file, e := rd.Open("/" + strings.ReplaceAll(f.Path, "/", "-"))
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(file, 0, file.Info.Size))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("reopened identity", f.Path)
		}
		return b
	}
	s, e := OpenStore(raw.dir)
	must(e)
	rd, e := s.FileTreeOpenReader(raw.tree, raw.gen)
	must(e)
	if rd.root.Commitment() != raw.root {
		t.Fatal("raw root")
	}
	for _, f := range originals {
		read(rd, f)
	}
	must(rd.Close())
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.Close())
	s, e = OpenStore(norm.dir)
	must(e)
	defer s.Close()
	rd, e = s.FileTreeOpenReader(norm.tree, norm.gen)
	must(e)
	defer rd.Close()
	if rd.root.Commitment() != norm.root {
		t.Fatal("normalized root")
	}
	columns := make(map[int]*FileTreeFileReader)
	for _, f := range m.NormalizedFiles {
		if !strings.HasPrefix(f.Path, "norm/cols/") {
			continue
		}
		var i int
		if _, e := fmt.Sscanf(filepath.Base(f.Path), "%d.bin", &i); e != nil {
			t.Fatal(e)
		}
		columns[i], e = rd.Open("/" + strings.ReplaceAll(f.Path, "/", "-"))
		must(e)
	}
	if len(columns) != 8 {
		t.Fatal("column count")
	}
	rawStore, e := OpenStore(raw.dir)
	must(e)
	defer rawStore.Close()
	rawRd, e := rawStore.FileTreeOpenReader(raw.tree, raw.gen)
	must(e)
	defer rawRd.Close()
	for _, q := range m.Sources {
		mapBytes := read(rd, q.Map)
		parts := index4072(mapBytes)
		if len(parts) == 0 || parts[len(parts)-1].end != int(q.Original.Bytes) {
			t.Fatal("index size")
		}
		original, e := rawRd.Open("/" + strings.ReplaceAll(q.Original.Path, "/", "-"))
		must(e)
		expected := load(q.Original)
		rng := rand.New(rand.NewSource(4072))
		for _, sz := range []int{4096, 65536} {
			sz = min(sz, len(expected))
			var rawTime, normTime time.Duration
			var logical, calls int64
			var worst int
			for i := 0; i < 32; i++ {
				lo := rng.Intn(len(expected) - sz + 1)
				if i == 0 {
					lo = 0
				}
				if i == 1 {
					lo = len(expected) - sz
				}
				rawBuf := make([]byte, sz)
				now := time.Now()
				n, e := original.ReadAt(rawBuf, int64(lo))
				rawTime += time.Since(now)
				must(e)
				if n != sz || !bytes.Equal(rawBuf, expected[lo:lo+sz]) {
					t.Fatal("raw range")
				}
				now = time.Now()
				got, lb, nc := range4072(parts, columns, lo, lo+sz)
				normTime += time.Since(now)
				if !bytes.Equal(got, rawBuf) {
					t.Fatal("normalized range", q.Original.Path, lo, sz)
				}
				logical += int64(lb)
				calls += int64(nc)
				worst = max(worst, lb)
			}
			t.Logf("source=%s size=%d samples=32 mapLoad=%d parts=%d rawRead=%d normalizedColumnRead=%d columnCalls=%d maxColumnRead=%d rawNS=%d normalizedNS=%d", q.Original.Path, sz, len(mapBytes), len(parts), sz*32, logical, calls, worst, rawTime.Nanoseconds(), normTime.Nanoseconds())
		}
	}
	z, e = s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}

type part4072 struct {
	start, end, col, off, ln int
	opaque, recipe           []byte
	original                 byte
}

func encodedLen4072(recipe []byte) int {
	r := reader4072{b: recipe}
	n := r.uv()
	out := 0
	for i := 0; i < n; i++ {
		lit, match, _ := r.uv(), r.uv(), r.uv()
		out += 1 + lit
		if lit >= 15 {
			out += (lit-15)/255 + 1
		}
		if match != 0 {
			out += 2
			if match >= 19 {
				out += (match-19)/255 + 1
			}
		}
	}
	if r.off != len(recipe) {
		panic("recipe tail")
	}
	return out
}
func index4072(raw []byte) []part4072 {
	r := reader4072{b: raw}
	if string(r.take(7)) != "ORCNR1\x00" {
		panic("map")
	}
	n := r.uv()
	var parts []part4072
	pos := 0
	gap := func() {
		b := r.take(r.uv())
		if len(b) != 0 {
			parts = append(parts, part4072{start: pos, end: pos + len(b), opaque: b})
			pos += len(b)
		}
	}
	for i := 0; i < n; i++ {
		gap()
		d := reader4072{b: r.take(r.uv())}
		col, off, count := d.uv(), d.uv(), d.uv()
		for j := 0; j < count; j++ {
			original := d.take(1)[0]
			ln, rn := d.uv(), d.uv()
			recipe := d.take(rn)
			encoded := ln
			if original == 0 {
				encoded = encodedLen4072(recipe)
			} else if original != 1 || rn != 0 {
				panic("original block")
			}
			parts = append(parts, part4072{start: pos, end: pos + 3 + encoded, col: col, off: off, ln: ln, recipe: recipe, original: original})
			pos += 3 + encoded
			off += ln
		}
		if d.off != len(d.b) {
			panic("descriptor tail")
		}
	}
	gap()
	if r.off != len(raw) {
		panic("map tail")
	}
	return parts
}
func range4072(parts []part4072, cols map[int]*FileTreeFileReader, lo, hi int) ([]byte, int, int) {
	out := make([]byte, 0, hi-lo)
	logical, calls := 0, 0
	for i := sort.Search(len(parts), func(i int) bool { return parts[i].end > lo }); i < len(parts) && parts[i].start < hi; i++ {
		p := parts[i]
		a, b := max(lo, p.start)-p.start, min(hi, p.end)-p.start
		if p.opaque != nil {
			out = append(out, p.opaque[a:b]...)
			continue
		}
		n := p.end - p.start - 3
		h := uint32(n*2 + int(p.original))
		header := []byte{byte(h), byte(h >> 8), byte(h >> 16)}
		if a < 3 {
			out = append(out, header[a:min(b, 3)]...)
		}
		if b <= 3 {
			continue
		}
		a = max(a, 3) - 3
		b -= 3
		if p.original == 1 {
			plain := make([]byte, b-a)
			nr, e := cols[p.col].ReadAt(plain, int64(p.off+a))
			if e != nil || nr != len(plain) {
				panic("raw column read")
			}
			out = append(out, plain...)
			logical += len(plain)
			calls++
		} else {
			plain := make([]byte, p.ln)
			nr, e := cols[p.col].ReadAt(plain, int64(p.off))
			if e != nil || nr != len(plain) {
				panic("decoded column read")
			}
			logical += len(plain)
			calls++
			encoded := replay4072(p.recipe, plain)
			if len(encoded) != n {
				panic("encoded length")
			}
			out = append(out, encoded[a:b]...)
		}
	}
	if len(out) != hi-lo {
		panic("range length")
	}
	return out, logical, calls
}
