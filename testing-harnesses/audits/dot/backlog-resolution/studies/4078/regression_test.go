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
	"time"
)

type normalizedFile4078 struct {
	Path, SHA string
	Bytes     int64
}
type reader4078 struct {
	b   []byte
	off int
}

func (r *reader4078) take(n int) []byte {
	if n < 0 || n > len(r.b)-r.off {
		panic("fixture length bound")
	}
	v := r.b[r.off : r.off+n]
	r.off += n
	return v
}
func (r *reader4078) uv() int {
	v, n := binary.Uvarint(r.b[r.off:])
	if n <= 0 || v > uint64(len(r.b))*1<<17 || v > 1<<30 {
		panic("fixture varint bound")
	}
	r.off += n
	return int(v)
}
func ext4078(b []byte, n int) []byte {
	for n >= 255 {
		b = append(b, 255)
		n -= 255
	}
	return append(b, byte(n))
}
func replay4078(recipe, plain []byte) []byte {
	r := reader4078{b: recipe}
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
			out = ext4078(out, lit-15)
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
				out = ext4078(out, match-19)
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
func stream4078(desc []byte, columns map[int][]byte, codec byte, predicted bool) []byte {
	r := reader4078{b: desc}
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
				if predicted {
					lim := hcLz4z3Limits{MaxDecoded: 65536, MaxSeqs: 65536/4 + 1}
					rc, n, e := hcLz4z3Unmarshal(recipe, lim)
					if e != nil || n != len(recipe) {
						panic("predictor")
					}
					body, e = rc.Replay(nil, plain, lim)
					if e != nil {
						panic(e)
					}
				} else {
					body = replay4078(recipe, plain)
				}
			} else if codec == 2 {
				body = snappy4078(recipe, plain)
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
func snappy4078(recipe, plain []byte) []byte {
	r := reader4078{b: recipe}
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

func restore4078(raw []byte, cols map[int][]byte) []byte {
	r := reader4078{b: raw}
	magic := string(r.take(7))
	predicted := magic == "ORCNRP\x00"
	codec := byte(4)
	if !predicted {
		if magic != "ORCNR2\x00" {
			panic("magic")
		}
		codec = r.take(1)[0]
	}
	n := r.uv()
	var out []byte
	for i := 0; i < n; i++ {
		out = append(out, r.take(r.uv())...)
		out = append(out, stream4078(r.take(r.uv()), cols, codec, predicted)...)
	}
	out = append(out, r.take(r.uv())...)
	if r.off != len(raw) {
		panic("trailing")
	}
	return out
}
func convert4078(raw []byte, cols map[int][]byte) ([]byte, int, map[int]int, int64, int64, time.Duration) {
	r := reader4078{b: raw}
	if string(r.take(7)) != "ORCNR2\x00" {
		panic("map")
	}
	if r.take(1)[0] != 4 {
		panic("not LZ4")
	}
	n := r.uv()
	out := append([]byte("ORCNRP\x00"), binary.AppendUvarint(nil, uint64(n))...)
	count := 0
	kinds := map[int]int{}
	var old, new int64
	var elapsed time.Duration
	put := func(b []byte, v int) []byte { return binary.AppendUvarint(b, uint64(v)) }
	for i := 0; i < n; i++ {
		gap := r.take(r.uv())
		out = put(out, len(gap))
		out = append(out, gap...)
		desc := r.take(r.uv())
		d := reader4078{b: desc}
		col, off, nb := d.uv(), d.uv(), d.uv()
		buf := put(nil, col)
		buf = put(buf, off)
		buf = put(buf, nb)
		v := cols[col]
		for j := 0; j < nb; j++ {
			original := d.take(1)[0]
			ln, rn := d.uv(), d.uv()
			recipe := d.take(rn)
			plain := v[off : off+ln]
			off += ln
			if original == 0 {
				body := replay4078(recipe, plain)
				lim := hcLz4z3Limits{MaxDecoded: 65536, MaxSeqs: 65536/4 + 1}
				decoded, seq, e := hcLz4z3Decode(body, ln, lim)
				if e != nil || !bytes.Equal(decoded, plain) {
					panic("decoded")
				}
				start := time.Now()
				rc := hcLz4z3Analyze(plain, seq, true)
				wire := rc.Marshal()
				elapsed += time.Since(start)
				x, n, e := hcLz4z3Unmarshal(wire, lim)
				if e != nil || n != len(wire) {
					panic("wire")
				}
				replay, e := x.Replay(nil, plain, lim)
				if e != nil || !bytes.Equal(replay, body) {
					panic("compressed replay")
				}
				count++
				kinds[rc.Kind]++
				old += int64(len(recipe))
				new += int64(len(wire))
				recipe = wire
			} else if original != 1 || rn != 0 {
				panic("original")
			}
			buf = append(buf, original)
			buf = put(buf, ln)
			buf = put(buf, len(recipe))
			buf = append(buf, recipe...)
		}
		if d.off != len(desc) {
			panic("descriptor")
		}
		out = put(out, len(buf))
		out = append(out, buf...)
	}
	gap := r.take(r.uv())
	out = put(out, len(gap))
	out = append(out, gap...)
	if r.off != len(raw) {
		panic("map tail")
	}
	return out, count, kinds, old, new, elapsed
}

func TestBacklogNativeNormalizedORC4078(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		Sources []struct {
			Raw, Map normalizedFile4078
			Group    int
		}
		NormalizedFiles           []normalizedFile4078
		RawFiles                  []normalizedFile4078
		Shared                    [][]normalizedFile4078
		RawBytes, NormalizedBytes int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4078/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.Sources) != 9 || len(m.NormalizedFiles) != 33 || len(m.Shared) != 3 {
		t.Fatal("real fixture inventory")
	}
	input := os.Getenv("ZS4078_INPUT")
	generated := map[string][]byte{}
	load := func(f normalizedFile4078) []byte {
		t.Helper()
		b, ok := generated[f.Path]
		if !ok {
			var e error
			b, e = os.ReadFile(filepath.Join(input, f.Path))
			must(e)
		}
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("source identity", f.Path)
		}
		return b
	}
	var originals []normalizedFile4078
	for _, v := range m.Sources {
		originals = append(originals, v.Raw)
	}
	type result struct {
		dir, tree string
		gen       uint64
		allocated int64
		root      [32]byte
	}
	build := func(files []normalizedFile4078, label string) result {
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
	explicit := build(m.NormalizedFiles, "explicit")
	groupCols := make([]map[int][]byte, 3)
	var predFiles []normalizedFile4078
	for g, fs := range m.Shared {
		groupCols[g] = map[int][]byte{}
		for _, f := range fs {
			var gi, c int
			_, e := fmt.Sscanf(filepath.Base(f.Path), "window-%d-col-%d.bin", &gi, &c)
			must(e)
			if gi != g {
				t.Fatal("group")
			}
			groupCols[g][c] = load(f)
			predFiles = append(predFiles, f)
		}
	}
	for i, q := range m.Sources {
		b := load(q.Map)
		f := q.Map
		if strings.Contains(q.Map.Path, "-lz4.nr") {
			p, n, kinds, old, new, elapsed := convert4078(b, groupCols[q.Group])
			if !bytes.Equal(restore4078(p, groupCols[q.Group]), load(q.Raw)) {
				t.Fatal("prediction source")
			}
			f = normalizedFile4078{Path: q.Map.Path + ".pred", SHA: fmt.Sprintf("%x", sha256.Sum256(p)), Bytes: int64(len(p))}
			generated[f.Path] = p
			t.Logf("source=%s blocks=%d kinds=%v oldRecipe=%d predictedRecipe=%d analyzeNS=%d", q.Raw.Path, n, kinds, old, new, elapsed.Nanoseconds())
		}
		m.Sources[i].Map = f
		predFiles = append(predFiles, f)
	}
	m.NormalizedFiles = predFiles
	m.NormalizedBytes = 0
	for _, f := range predFiles {
		m.NormalizedBytes += f.Bytes
	}
	norm := build(predFiles, "predicted")
	read := func(rd *FileTreeReader, f normalizedFile4078) []byte {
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
	reopened := make([]map[int][]byte, 3)
	for g, fs := range m.Shared {
		reopened[g] = map[int][]byte{}
		for _, f := range fs {
			var gi, c int
			_, e := fmt.Sscanf(filepath.Base(f.Path), "window-%d-col-%d.bin", &gi, &c)
			must(e)
			if gi != g {
				t.Fatal("column group")
			}
			reopened[g][c] = read(rd, f)
		}
	}
	for _, q := range m.Sources {
		got := restore4078(read(rd, q.Map), reopened[q.Group])
		if int64(len(got)) != q.Raw.Bytes || fmt.Sprintf("%x", sha256.Sum256(got)) != q.Raw.SHA || !bytes.Equal(got, load(q.Raw)) {
			t.Fatal("exact source", q.Raw.Path)
		}
	}
	z, e = s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("native actual rawLogical=%d normalizedLogical=%d rawAllocated=%d normalizedAllocated=%d explicitAllocated=%d exact source files=%d", m.RawBytes, m.NormalizedBytes, raw.allocated, norm.allocated, explicit.allocated, len(m.Sources))
}
