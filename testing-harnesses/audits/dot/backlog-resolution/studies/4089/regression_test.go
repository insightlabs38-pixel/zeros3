package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fastaFile4089 struct {
	Path, SHA string
	Bytes     int64
}

func fastaUnpack4089(b []byte) []byte {
	if len(b) < 5 || string(b[:4]) != "FAS1" {
		panic("record frame")
	}
	mode := b[4]
	p := 5
	uv := func() int {
		v, n := binary.Uvarint(b[p:])
		if n <= 0 || v > 1<<30 {
			panic("record varint")
		}
		p += n
		return int(v)
	}
	n := uv()
	if mode == 0 {
		if n != len(b)-p {
			panic("raw record")
		}
		return append([]byte(nil), b[p:]...)
	}
	if mode != 1 || len(b)-p < (n+3)/4 {
		panic("packed record")
	}
	out := make([]byte, n)
	for i := range out {
		out[i] = "ACGT"[(b[p+i/4]>>uint(6-2*(i%4)))&3]
	}
	p += (n + 3) / 4
	count := uv()
	at := 0
	for i := 0; i < count; i++ {
		at += uv()
		if at >= n || p >= len(b) {
			panic("record exception")
		}
		out[at] = b[p]
		p++
	}
	if p != len(b) {
		panic("record tail")
	}
	return out
}
func fastaRestore4089(b []byte, record func(string) []byte) []byte {
	var m []struct {
		Header, Record string
		Layout         [][]json.RawMessage
	}
	if e := json.Unmarshal(b, &m); e != nil {
		panic(e)
	}
	var out []byte
	for _, q := range m {
		h, e := hex.DecodeString(q.Header)
		if e != nil {
			panic(e)
		}
		out = append(out, h...)
		v := record(q.Record)
		if fmt.Sprintf("%x", sha256.Sum256(v)) != q.Record {
			panic("record identity")
		}
		o := 0
		for _, r := range q.Layout {
			if len(r) != 3 {
				panic("line layout")
			}
			var n, c int
			var end string
			if json.Unmarshal(r[0], &n) != nil || json.Unmarshal(r[1], &end) != nil || json.Unmarshal(r[2], &c) != nil || n < 0 || c <= 0 {
				panic("line layout shape")
			}
			eol, e := hex.DecodeString(end)
			if e != nil {
				panic(e)
			}
			for i := 0; i < c; i++ {
				if n > len(v)-o {
					panic("line extent")
				}
				out = append(out, v[o:o+n]...)
				out = append(out, eol...)
				o += n
			}
		}
		if o != len(v) {
			panic("line layout total")
		}
	}
	return out
}
func TestBacklogNativeFASTALayout4089(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		RawFiles, NormalizedFiles []fastaFile4089
		Sources                   []struct{ Raw, Map fastaFile4089 }
		Shared                    [][]fastaFile4089
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4089/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.RawFiles) != 19 || len(m.Sources) != 19 || len(m.Shared) != 1 || len(m.Shared[0]) != 17 {
		t.Fatal("source inventory")
	}
	generated := map[string][]byte{}
	load := func(f fastaFile4089) []byte {
		t.Helper()
		b, ok := generated[f.Path]
		if !ok {
			var e error
			b, e = os.ReadFile(filepath.Join(os.Getenv("ZS4089_INPUT"), f.Path))
			must(e)
		}
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("exact source", f.Path)
		}
		return b
	}
	type stored struct {
		dir, tree string
		gen       uint64
		root      [32]byte
		alloc     int64
	}
	build := func(files []fastaFile4089, label string) stored {
		t.Helper()
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		w, e := s.fileTreeNew()
		must(e)
		var logical int64
		for _, f := range files {
			b := load(f)
			logical += f.Bytes
			op := FileTreeOp{Op: "put", Path: "/" + strings.ReplaceAll(f.Path, "/", "-"), Data: b}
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
		u, e := s.Usage(UsageOptions{})
		must(e)
		if !u.Complete || u.Changed != 0 {
			t.Fatal("usage incomplete")
		}
		must(s.Close())
		t.Logf("native %s files=%d logical=%d allocated=%d", label, len(files), logical, u.Allocated)
		return stored{dir, root.Tree, root.Gen, root.Commitment(), int64(u.Allocated)}
	}
	var rawNorm []fastaFile4089
	rawIndex := map[string]fastaFile4089{}
	packedIndex := map[string]fastaFile4089{}
	for _, f := range m.NormalizedFiles {
		if !strings.HasPrefix(f.Path, "records/") {
			rawNorm = append(rawNorm, f)
			continue
		}
		v := fastaUnpack4089(load(f))
		id := fmt.Sprintf("%x", sha256.Sum256(v))
		if filepath.Base(f.Path) != id+".fas" {
			t.Fatal("record ID")
		}
		q := fastaFile4089{Path: "records/" + id + ".raw", SHA: id, Bytes: int64(len(v))}
		generated[q.Path] = v
		rawNorm = append(rawNorm, q)
		rawIndex[id] = q
		packedIndex[id] = f
	}
	raw := build(m.RawFiles, "raw")
	plain := build(rawNorm, "canonical-byte-record")
	packed := build(m.NormalizedFiles, "canonical-packed-record")
	read := func(rd *FileTreeReader, f fastaFile4089) []byte {
		t.Helper()
		h, e := rd.Open("/" + strings.ReplaceAll(f.Path, "/", "-"))
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(h, 0, h.Info.Size))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("reopened exact file")
		}
		return b
	}
	for i, store := range []stored{raw, plain, packed} {
		s, e := OpenStore(store.dir)
		must(e)
		rd, e := s.FileTreeOpenReader(store.tree, store.gen)
		must(e)
		if rd.root.Commitment() != store.root {
			t.Fatal("root")
		}
		if i == 0 {
			for _, f := range m.RawFiles {
				read(rd, f)
			}
		} else {
			cache := map[string][]byte{}
			for _, q := range m.Sources {
				got := fastaRestore4089(read(rd, q.Map), func(id string) []byte {
					if v, ok := cache[id]; ok {
						return v
					}
					f := rawIndex[id]
					if i == 2 {
						f = packedIndex[id]
					}
					v := read(rd, f)
					if i == 2 {
						v = fastaUnpack4089(v)
					}
					cache[id] = v
					return v
				})
				if int64(len(got)) != q.Raw.Bytes || fmt.Sprintf("%x", sha256.Sum256(got)) != q.Raw.SHA || !bytes.Equal(got, load(q.Raw)) {
					t.Fatal("exact FASTA restoration", q.Raw.Path)
				}
			}
		}
		z, e := s.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		must(rd.Close())
		must(s.Close())
	}
	t.Logf("native actual raw=%d canonicalBytes=%d packedRecords=%d exact source files=%d", raw.alloc, plain.alloc, packed.alloc, len(m.Sources))
}
