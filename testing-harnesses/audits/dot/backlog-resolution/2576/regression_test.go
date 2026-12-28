package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type n5BridgeFile2576 struct {
	SHA   string
	Bytes int64
}
type n5BridgeQuery2576 struct{ Region, SHA string }
type n5BridgeRow2576 struct {
	Name, Source, Target, Path, Dtype string
	Stage                             int
	Shape                             []int64
	SourceFiles, Files                map[string]n5BridgeFile2576
	Metadata                          json.RawMessage
	Queries                           []n5BridgeQuery2576
}

func n5BridgeMeta2576(info N5Info, kind string) []byte {
	order := make([]int, len(info.Shape))
	for i := range order {
		order[i] = len(order) - 1 - i
	}
	codecs := []any{map[string]any{"name": "transpose", "configuration": map[string]any{"order": order}}, map[string]any{"name": "bytes", "configuration": map[string]any{"endian": "big"}}}
	switch kind {
	case "gzip":
		codecs = append(codecs, map[string]any{"name": "gzip", "configuration": map[string]any{"level": 3}})
	case "zstd":
		codecs = append(codecs, map[string]any{"name": "zstd", "configuration": map[string]any{"level": 3, "checksum": true}})
	}
	b, _ := json.Marshal(map[string]any{"zarr_format": 3, "node_type": "array", "shape": info.Shape, "data_type": info.DataType, "chunk_grid": map[string]any{"name": "regular", "configuration": map[string]any{"chunk_shape": info.Chunks}}, "chunk_key_encoding": map[string]any{"name": "default", "configuration": map[string]any{"separator": "/"}}, "fill_value": 0, "codecs": codecs, "attributes": map[string]any{}})
	return b
}
func n5BridgePad2576(b []byte, sh, full []int64, dt arrayDType) []byte {
	if slices.Equal(sh, full) {
		return b
	}
	out := make([]byte, arrayProd(full)*int64(dt.size))
	dst, src := slices.Clone(full), slices.Clone(sh)
	slices.Reverse(dst)
	slices.Reverse(src)
	zero := make([]int64, len(sh))
	ones := slices.Repeat([]int64{1}, len(sh))
	arrayCopy(out, dst, zero, ones, b, src, zero, ones, src, dt.size)
	return out
}
func TestBacklogN5ZarrFallback2576(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// 2575 deliberately has both a sourceFiles map and a files array; decode
	// only fields needed for this independent native test.
	var selected []struct {
		Name, Source string
		Stage        int
		SourceFiles  map[string]n5BridgeFile2576
		Queries      []n5BridgeQuery2576
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2575/fixtures.json")
	must(e)
	must(json.Unmarshal(raw, &selected))
	var rows []n5BridgeRow2576
	for _, r := range selected {
		rows = append(rows, n5BridgeRow2576{Name: r.Name, Source: r.Source, Stage: r.Stage, SourceFiles: r.SourceFiles, Queries: r.Queries})
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/2562/datasets.json")
	must(e)
	var java []n5BridgeRow2576
	must(json.Unmarshal(raw, &java))
	for _, r := range java {
		r.Source, r.SourceFiles = r.Path, r.Files
		rows = append(rows, r)
	}
	baseOut := "/workspace/scratch/59970b1bf780/zs-n5-zarr-native2576"
	must(os.MkdirAll(baseOut, 0700))
	lane, e := os.MkdirTemp(baseOut, "lane-")
	must(e)
	type receipt struct {
		Path, Dtype string
		Queries     []n5BridgeQuery2576
	}
	var receipts []receipt
	for _, r := range rows {
		t.Run(fmt.Sprintf("%s-%d", r.Name, r.Stage), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			source, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(source.Tree, source.Gen)
			must(e)
			put := func(w *FileTree, name string, b []byte) {
				t.Helper()
				must(w.MkdirAll(filepath.Dir(name), 0700))
				f, e := w.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("put")
				}
				must(f.Close())
			}
			for path, x := range r.SourceFiles {
				b, e := os.ReadFile(filepath.Join(r.Source, path))
				must(e)
				if int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
					t.Fatal("pin", path)
				}
				put(w, "/n5/"+path, b)
			}
			source, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			v, e := s.n5Open(source.Tree, source.Gen, "/n5")
			must(e)
			defer v.rd.Close()
			kind := "zstd"
			if strings.HasSuffix(r.Name, "trimmed") {
				kind = v.codec
			}
			target, e := s.FileTreeCreate()
			must(e)
			w, e = s.FileTreeOpen(target.Tree, target.Gen)
			must(e)
			put(w, "/zarr/zarr.json", n5BridgeMeta2576(v.info, kind))
			var direct, rewrite int
			var directBytes, rewriteBytes int64
			for key := range r.SourceFiles {
				if key == "attributes.json" {
					continue
				}
				parts := strings.Split(key, "/")
				coord := make([]int64, len(parts))
				for j, p := range parts {
					coord[j], e = strconv.ParseInt(p, 10, 64)
					must(e)
				}
				b, sh, e := v.block(coord)
				must(e)
				if b == nil {
					t.Fatal("source block missing")
				}
				name := "/zarr/c/" + key
				must(w.MkdirAll(filepath.Dir(name), 0700))
				if kind == v.codec && !v.zlib && slices.Equal(sh, v.info.Chunks) {
					raw, e := v.readFile("/n5/"+key, arrayMaxChunk+arrayMaxChunk/8+1<<20)
					must(e)
					h := int64(4 + 4*len(sh))
					n := int64(len(raw)) - h
					src := ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/n5/" + key}
					must(w.Apply(&FileTreeOp{Op: "compose", Path: name, Ranges: []RootRange{{From: &src, Offset: h, Length: &n}}, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw[h:]))}))
					direct++
					directBytes += n
				} else {
					b = n5BridgePad2576(b, sh, v.info.Chunks, v.dt)
					arraySwap(b, v.dt.unit())
					var encoded []byte
					switch kind {
					case "raw":
						encoded = b
					case "gzip":
						var buf bytes.Buffer
						z, e := gzip.NewWriterLevel(&buf, 3)
						must(e)
						_, e = z.Write(b)
						must(e)
						must(z.Close())
						encoded = buf.Bytes()
					case "zstd":
						encoded = arrayZstd(b, true)
					default:
						t.Fatal("target codec")
					}
					put(w, name, encoded)
					rewrite++
					rewriteBytes += int64(len(encoded))
				}
			}
			var named, copied int64
			if w.from != nil {
				named, copied = w.from.named, w.from.copied
			}
			target, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			if named+copied != directBytes {
				t.Fatal("native range accounting")
			}
			for _, q := range r.Queries {
				b, _, e := s.ArrayRead(target.Tree, target.Gen, "/zarr", q.Region, false)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal("target semantic hash", q)
				}
				n, _, e := s.N5Read(context.Background(), source.Tree, source.Gen, "/n5", q.Region, false)
				must(e)
				if !bytes.Equal(n, b) {
					t.Fatal("source/target selected equality")
				}
			}
			dest := filepath.Join(lane, fmt.Sprintf("%s-%d", r.Name, r.Stage))
			must(os.MkdirAll(dest, 0700))
			rd, e := s.FileTreeOpenReader(target.Tree, target.Gen)
			must(e)
			must(rd.Walk("/zarr", func(f FileTreeInfo) error {
				if f.Type != 0 {
					return nil
				}
				ff, e := rd.Open("/zarr/" + f.Path)
				if e != nil {
					return e
				}
				b := make([]byte, f.Size)
				n, e := ff.ReadAt(b, 0)
				if e != nil || n != len(b) {
					return fmt.Errorf("export: %d %v", n, e)
				}
				target := filepath.Join(dest, f.Path)
				if e = os.MkdirAll(filepath.Dir(target), 0700); e != nil {
					return e
				}
				return os.WriteFile(target, b, 0600)
			}))
			must(rd.Check())
			must(rd.Close())
			receipts = append(receipts, receipt{dest, v.info.DataType, r.Queries})
			verify, e := s.Verify(true)
			must(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
			t.Logf("actual %s stage=%d direct=%d bytes=%d named=%d copied=%d rewritten=%d bytes=%d selected=%d", r.Name, r.Stage, direct, directBytes, named, copied, rewrite, rewriteBytes, len(r.Queries))
		})
	}
	raw, e = json.MarshalIndent(receipts, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(lane, "external.json"), raw, 0600))
	t.Logf("actual native converted Zarr export %s count=%d", lane, len(receipts))
}
