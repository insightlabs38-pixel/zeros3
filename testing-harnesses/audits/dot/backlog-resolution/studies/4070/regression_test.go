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

type normalizedFile4070 struct {
	Path, SHA string
	Bytes     int64
}
type reader4070 struct {
	b   []byte
	off int
}

func (r *reader4070) take(n int) []byte {
	if n < 0 || n > len(r.b)-r.off {
		panic("fixture length bound")
	}
	v := r.b[r.off : r.off+n]
	r.off += n
	return v
}
func (r *reader4070) uv() int {
	v, n := binary.Uvarint(r.b[r.off:])
	if n <= 0 || v > uint64(len(r.b))*1<<17 || v > 1<<30 {
		panic("fixture varint bound")
	}
	r.off += n
	return int(v)
}
func ext4070(b []byte, n int) []byte {
	for n >= 255 {
		b = append(b, 255)
		n -= 255
	}
	return append(b, byte(n))
}
func replay4070(recipe, plain []byte) []byte {
	r := reader4070{b: recipe}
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
			out = ext4070(out, lit-15)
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
				out = ext4070(out, match-19)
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
func stream4070(desc []byte, columns map[int][]byte, codec byte) []byte {
	r := reader4070{b: desc}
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
		if original == 2 {
			if codec != 0 || rn != 0 {
				panic("raw stream")
			}
			b = append(b, plain...)
			continue
		}
		body := plain
		if original == 0 {
			if codec == 4 {
				body = replay4070(recipe, plain)
			} else if codec == 2 {
				body = snappy4070(recipe, plain)
			} else {
				panic("codec")
			}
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
func snappy4070(recipe, plain []byte) []byte {
	r := reader4070{b: recipe}
	prefix := r.take(r.uv())
	ln, n := binary.Uvarint(prefix)
	if n != len(prefix) || ln != uint64(len(plain)) {
		panic("snappy prefix")
	}
	out := append([]byte(nil), prefix...)
	q := 0
	for r.off < len(recipe) {
		h := r.take(r.uv())
		if len(h) == 0 {
			panic("empty header")
		}
		tag := h[0]
		out = append(out, h...)
		l, off := 0, 0
		switch tag & 3 {
		case 0:
			l = int(tag >> 2)
			if l >= 60 {
				if len(h) != 1+l-59 {
					panic("literal header")
				}
				l = 0
				for i := len(h) - 1; i > 0; i-- {
					l = (l << 8) | int(h[i])
				}
			} else if len(h) != 1 {
				panic("literal header")
			}
			l++
			if l > len(plain)-q {
				panic("literal span")
			}
			out = append(out, plain[q:q+l]...)
		case 1:
			if len(h) != 2 {
				panic("copy1")
			}
			l = 4 + int((tag>>2)&7)
			off = int(tag&0xe0)<<3 | int(h[1])
		case 2:
			if len(h) != 3 {
				panic("copy2")
			}
			l = int(tag>>2) + 1
			off = int(binary.LittleEndian.Uint16(h[1:]))
		case 3:
			if len(h) != 5 {
				panic("copy3")
			}
			l = int(tag>>2) + 1
			off = int(binary.LittleEndian.Uint32(h[1:]))
		}
		if l > len(plain)-q {
			panic("copy extent")
		}
		if tag&3 != 0 && (off <= 0 || off > q || !bytes.Equal(plain[q:q+l], plain[q-off:q-off+l])) {
			panic("copy identity")
		}
		q += l
	}
	if q != len(plain) {
		panic("snappy end")
	}
	return out
}

func restore4070(raw []byte, cols map[int][]byte) []byte {
	r := reader4070{b: raw}
	if string(r.take(7)) != "ORCNR2\x00" {
		panic("magic")
	}
	codec := r.take(1)[0]
	n := r.uv()
	var out []byte
	for i := 0; i < n; i++ {
		out = append(out, r.take(r.uv())...)
		out = append(out, stream4070(r.take(r.uv()), cols, codec)...)
	}
	out = append(out, r.take(r.uv())...)
	if r.off != len(raw) {
		panic("trailing")
	}
	return out
}
func TestBacklogNativeNormalizedORC4070(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		Sources                   []struct{ Raw, Map normalizedFile4070 }
		NormalizedFiles           []normalizedFile4070
		RawFiles                  []normalizedFile4070
		RawBytes, NormalizedBytes int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4070/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.Sources) != 13 || len(m.NormalizedFiles) != 21 {
		t.Fatal("real fixture inventory")
	}
	input := os.Getenv("ZS4070_INPUT")
	load := func(f normalizedFile4070) []byte {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(input, f.Path))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("source identity", f.Path)
		}
		return b
	}
	var originals []normalizedFile4070
	for _, v := range m.Sources {
		originals = append(originals, v.Raw)
	}
	type result struct {
		dir, tree string
		gen       uint64
		allocated int64
		root      [32]byte
	}
	build := func(files []normalizedFile4070, label string) result {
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
	for _, f := range originals {
		m.RawBytes += f.Bytes
	}
	for _, f := range m.NormalizedFiles {
		m.NormalizedBytes += f.Bytes
	}
	raw := build(originals, "raw")
	norm := build(m.NormalizedFiles, "normalized")
	read := func(rd *FileTreeReader, f normalizedFile4070) []byte {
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
		if !strings.HasPrefix(f.Path, "norm/col-") {
			continue
		}
		var i int
		if _, e := fmt.Sscanf(filepath.Base(f.Path), "col-%d.bin", &i); e != nil {
			t.Fatal(e)
		}
		cols[i] = read(rd, f)
	}
	if len(cols) != 8 {
		t.Fatal("shared column count")
	}
	for _, q := range m.Sources {
		got := restore4070(read(rd, q.Map), cols)
		if int64(len(got)) != q.Raw.Bytes || fmt.Sprintf("%x", sha256.Sum256(got)) != q.Raw.SHA || !bytes.Equal(got, load(q.Raw)) {
			t.Fatal("exact source reconstruction", q.Raw.Path)
		}
	}
	z, e = s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("native actual rawLogical=%d normalizedLogical=%d rawAllocated=%d normalizedAllocated=%d exact source files=%d", m.RawBytes, m.NormalizedBytes, raw.allocated, norm.allocated, len(m.Sources))
}
