package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type normalizedFile4059 struct {
	Path, SHA string
	Bytes     int64
}
type reader4059 struct {
	b   []byte
	off int
}

func (r *reader4059) take(n int) []byte {
	if n < 0 || n > len(r.b)-r.off {
		panic("fixture length bound")
	}
	v := r.b[r.off : r.off+n]
	r.off += n
	return v
}
func (r *reader4059) uv() int {
	v, n := binary.Uvarint(r.b[r.off:])
	if n <= 0 || v > uint64(len(r.b))*1<<17 || v > 1<<30 {
		panic("fixture varint bound")
	}
	r.off += n
	return int(v)
}
func ext4059(b []byte, n int) []byte {
	for n >= 255 {
		b = append(b, 255)
		n -= 255
	}
	return append(b, byte(n))
}
func replay4059(recipe, plain []byte) []byte {
	r := reader4059{b: recipe}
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
			out = ext4059(out, lit-15)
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
				out = ext4059(out, match-19)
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
func stream4059(desc []byte, columns map[int][]byte) []byte {
	r := reader4059{b: desc}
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
			body = replay4059(recipe, plain)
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
func restore4059(raw []byte, cols map[int][]byte) []byte {
	r := reader4059{b: raw}
	if string(r.take(7)) != "ORCNR1\x00" {
		panic("magic")
	}
	n := r.uv()
	var out []byte
	for i := 0; i < n; i++ {
		out = append(out, r.take(r.uv())...)
		out = append(out, stream4059(r.take(r.uv()), cols)...)
	}
	out = append(out, r.take(r.uv())...)
	if r.off != len(raw) {
		panic("trailing")
	}
	return out
}
func TestBacklogNativeNormalizedORC4059(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		Sources                   []struct{ Original, Map normalizedFile4059 }
		NormalizedFiles           []normalizedFile4059
		RawBytes, NormalizedBytes int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4059/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.Sources) != 9 || len(m.NormalizedFiles) != 17 {
		t.Fatal("real fixture inventory")
	}
	input := os.Getenv("ZS4059_INPUT")
	load := func(f normalizedFile4059) []byte {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(input, f.Path))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("source identity", f.Path)
		}
		return b
	}
	var originals []normalizedFile4059
	for _, v := range m.Sources {
		originals = append(originals, v.Original)
	}
	type result struct {
		dir, tree string
		gen       uint64
		allocated int64
		root      [32]byte
	}
	build := func(files []normalizedFile4059, label string) result {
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
	read := func(rd *FileTreeReader, f normalizedFile4059) []byte {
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
	cols := make(map[int][]byte)
	for _, f := range m.NormalizedFiles {
		if !strings.HasPrefix(f.Path, "norm/cols/") {
			continue
		}
		var i int
		if _, e := fmt.Sscanf(filepath.Base(f.Path), "%d.bin", &i); e != nil {
			t.Fatal(e)
		}
		cols[i] = read(rd, f)
	}
	if len(cols) != 8 {
		t.Fatal("shared column count")
	}
	for _, q := range m.Sources {
		got := restore4059(read(rd, q.Map), cols)
		if int64(len(got)) != q.Original.Bytes || fmt.Sprintf("%x", sha256.Sum256(got)) != q.Original.SHA || !bytes.Equal(got, load(q.Original)) {
			t.Fatal("exact source reconstruction", q.Original.Path)
		}
	}
	z, e = s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("native actual rawLogical=%d normalizedLogical=%d rawAllocated=%d normalizedAllocated=%d exact source files=%d", m.RawBytes, m.NormalizedBytes, raw.allocated, norm.allocated, len(m.Sources))
}
