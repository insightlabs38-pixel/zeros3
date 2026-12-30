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

type fastaFile4095 struct {
	Path, SHA string
	Bytes     int64
}

func fastaUnpack4095(b []byte) []byte {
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
func fastaRestore4095(b []byte, record func(string) []byte) []byte {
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
func TestBacklogNativeFASTACase4095(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		RawFiles, NormalizedFiles, OldFiles []fastaFile4095
		Sources, OldSources                 []struct{ Raw, Map fastaFile4095 }
		Shared                              [][]fastaFile4095
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4095/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	if len(m.RawFiles) != 6 || len(m.Sources) != 6 || len(m.OldSources) != 6 {
		t.Fatal("source inventory")
	}
	generated := map[string][]byte{}
	load := func(f fastaFile4095) []byte {
		t.Helper()
		b, ok := generated[f.Path]
		if !ok {
			var e error
			b, e = os.ReadFile(filepath.Join(os.Getenv("ZS4095_INPUT"), f.Path))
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
	build := func(files []fastaFile4095, label string) stored {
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
	oldIndex := map[string]fastaFile4095{}
	coreIndex := map[string]fastaFile4095{}
	caseIndex := map[string]fastaFile4095{}
	for _, f := range m.OldFiles {
		if strings.HasPrefix(f.Path, "oldcores/") {
			v := fastaUnpack4095(load(f))
			id := fmt.Sprintf("%x", sha256.Sum256(v))
			if filepath.Base(f.Path) != id+".fas" {
				t.Fatal("old record ID")
			}
			oldIndex[id] = f
		}
	}
	for _, f := range m.NormalizedFiles {
		if strings.HasPrefix(f.Path, "core/") {
			v := fastaUnpack4095(load(f))
			id := fmt.Sprintf("%x", sha256.Sum256(v))
			if filepath.Base(f.Path) != id+".fas" {
				t.Fatal("core ID")
			}
			coreIndex[id] = f
		} else if strings.HasPrefix(f.Path, "side/") {
			if filepath.Base(f.Path) != f.SHA+".case" {
				t.Fatal("case ID")
			}
			caseIndex[f.SHA] = f
		}
	}
	raw := build(m.RawFiles, "raw")
	plain := build(m.OldFiles, "per-original-packed-record")
	packed := build(m.NormalizedFiles, "shared-core-case-plane")
	read := func(rd *FileTreeReader, f fastaFile4095) []byte {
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
		} else if i == 1 {
			cache := map[string][]byte{}
			for _, q := range m.OldSources {
				got := fastaRestore4095(read(rd, q.Map), func(id string) []byte {
					if v, ok := cache[id]; ok {
						return v
					}
					v := fastaUnpack4095(read(rd, oldIndex[id]))
					cache[id] = v
					return v
				})
				if int64(len(got)) != q.Raw.Bytes || fmt.Sprintf("%x", sha256.Sum256(got)) != q.Raw.SHA || !bytes.Equal(got, load(q.Raw)) {
					t.Fatal("old exact source", q.Raw.Path)
				}
			}
		} else {
			cache := map[string][]byte{}
			for _, q := range m.Sources {
				got := restoreCase4095(read(rd, q.Map), func(id string) []byte {
					if v, ok := cache[id]; ok {
						return v
					}
					v := fastaUnpack4095(read(rd, coreIndex[id]))
					cache[id] = v
					return v
				}, func(id string) []byte { return read(rd, caseIndex[id]) })
				if int64(len(got)) != q.Raw.Bytes || fmt.Sprintf("%x", sha256.Sum256(got)) != q.Raw.SHA || !bytes.Equal(got, load(q.Raw)) {
					t.Fatal("shared exact source", q.Raw.Path)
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
	t.Logf("native actual raw=%d perOriginalPacked=%d sharedCoreCase=%d exact source files=%d", raw.alloc, plain.alloc, packed.alloc, len(m.Sources))
}

func restoreCase4095(b []byte, core, casePlane func(string) []byte) []byte {
	var m struct {
		Header, Core, Case string
		Layout             [][]json.RawMessage
	}
	if e := json.Unmarshal(b, &m); e != nil {
		panic(e)
	}
	v := append([]byte(nil), core(m.Core)...)
	if fmt.Sprintf("%x", sha256.Sum256(v)) != m.Core {
		panic("core identity")
	}
	if m.Case != "" {
		p := casePlane(m.Case)
		if fmt.Sprintf("%x", sha256.Sum256(p)) != m.Case || len(p) != (len(v)+7)/8 {
			panic("case plane")
		}
		for i := range v {
			if p[i/8]&(1<<uint(7-i%8)) != 0 {
				if v[i] < 'A' || v[i] > 'Z' {
					panic("case alphabet")
				}
				v[i] |= 32
			}
		}
	}
	h, e := hex.DecodeString(m.Header)
	if e != nil {
		panic(e)
	}
	out := append([]byte(nil), h...)
	o := 0
	for _, r := range m.Layout {
		if len(r) != 3 {
			panic("layout")
		}
		var n, c int
		var end string
		if json.Unmarshal(r[0], &n) != nil || json.Unmarshal(r[1], &end) != nil || json.Unmarshal(r[2], &c) != nil || n < 0 || c <= 0 {
			panic("layout")
		}
		eol, e := hex.DecodeString(end)
		if e != nil {
			panic(e)
		}
		for i := 0; i < c; i++ {
			if n > len(v)-o {
				panic("layout extent")
			}
			out = append(out, v[o:o+n]...)
			out = append(out, eol...)
			o += n
		}
	}
	if o != len(v) {
		panic("layout terminal")
	}
	return out
}
