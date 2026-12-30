package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestDuckDBMixedGeometry4960(t *testing.T) {
	var src struct {
		Rows []struct {
			Profile, File, SourceSHA string
			SourceBytes, BlockSize   int64
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4717/out/source.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &src); e != nil {
		t.Fatal(e)
	}
	type item struct {
		name string
		raw  []byte
		bs   int64
	}
	items := map[string]item{}
	for _, x := range src.Rows {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4717_ROOT"), x.File))
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != x.SourceSHA || int64(len(b)) != x.SourceBytes {
			t.Fatal("source")
		}
		items[x.Profile] = item{x.Profile, b, x.BlockSize}
	}
	a0 := "v2.0.0-65536-8192-base"
	a1 := "v2.0.0-65536-8192-updated"
	b0 := "v2.0.0-262144-16384-base"
	b1 := "v2.0.0-262144-16384-updated"
	for _, seq := range [][]string{{a0, b0, b1, a1, a0}, {b0, a0, a1, b1, b0}} {
		for _, policy := range []string{"cdc", "physical", "geometry-auto", "sticky-cdc"} {
			t.Run(seq[0]+"/"+policy, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				must(e)
				w, e := s.fileTreeNew()
				must(e)
				alloc := func() int64 {
					var n int64
					must(filepath.Walk(dir, func(_ string, i os.FileInfo, e error) error {
						if e != nil {
							return e
						}
						if v, ok := i.Sys().(*syscall.Stat_t); ok {
							n += v.Blocks * 512
						}
						return nil
					}))
					return n
				}
				put := func(w *FileTree, x item, mode string) {
					if mode == "cdc" {
						must(w.Apply(&FileTreeOp{Op: "put", Path: "/db", Data: x.raw}))
						return
					}
					sink := s.newArrivalSink(int64(len(x.raw)))
					defer sink.Abort()
					var chunks []FileTreePiece
					for at := int64(0); at < int64(len(x.raw)); {
						n := x.bs
						if at < 12288 {
							n = 4096
						}
						p := x.raw[at : at+n]
						h := sha256.Sum256(p)
						must(sink.Put(h, p))
						chunks = append(chunks, FileTreePiece{SHA256: hex.EncodeToString(h[:]), Length: n})
						at += n
					}
					must(sink.Flush())
					must(w.Apply(&FileTreeOp{Op: "put", Path: "/db", Chunks: chunks}))
				}
				var roots []*FileTreeRoot
				var previous int64
				var sticky bool
				before := alloc()
				for i, name := range seq {
					x := items[name]
					if x.raw == nil {
						t.Fatal("unknown producer profile")
					}
					mode := policy
					switch policy {
					case "geometry-auto":
						mode = "physical"
						if i > 0 && x.bs != previous {
							mode = "cdc"
						}
					case "sticky-cdc":
						if i > 0 && x.bs != previous {
							sticky = true
						}
						mode = "physical"
						if sticky {
							mode = "cdc"
						}
					}
					if i > 0 {
						w, e = s.FileTreeOpen(roots[i-1].Tree, roots[i-1].Gen)
						must(e)
					}
					begin := time.Now()
					put(w, x, mode)
					r, e := w.Commit()
					must(e)
					must(w.Close())
					s.sealSegments()
					n := alloc()
					roots = append(roots, r)
					previous = x.bs
					t.Logf("policy=%s step=%d source=%s mode=%s allocated=%d incremental=%d input=%d observed=%s", policy, i, name, mode, n, n-before, len(x.raw), time.Since(begin))
					before = n
				}
				must(s.Close())
				s, e = OpenStore(dir)
				must(e)
				defer s.Close()
				previousRefs := map[[32]byte]int64{}
				historyRefs := map[[32]byte]int64{}
				for i, r := range roots {
					f, e := s.FileTreeOpenReader(r.Tree, r.Gen)
					must(e)
					if f.root.Commitment() != r.Commitment() {
						t.Fatal("root identity")
					}
					q, e := f.Open("/db")
					must(e)
					v := items[seq[i]].raw
					b := make([]byte, len(v))
					n, e := q.ReadAt(b, 0)
					must(e)
					if n != len(v) || !bytes.Equal(b, v) {
						t.Fatal("exact history", i)
					}
					ext, e := q.extents(0, int64(len(v)), func(e ftExt) ftExt { return e })
					must(e)
					refs := map[[32]byte]int64{}
					for j := range ext {
						ext[j].chunks(func(id [32]byte, n int64) {
							if old, ok := refs[id]; ok && old != n {
								t.Fatal("chunk identity length")
							}
							refs[id] = n
						})
					}
					var unique, reusedAdjacent, reusedHistory int64
					for id, n := range refs {
						unique += n
						if old, ok := previousRefs[id]; ok {
							if old != n {
								t.Fatal("adjacent identity length")
							}
							reusedAdjacent += n
						}
						if old, ok := historyRefs[id]; ok {
							if old != n {
								t.Fatal("history identity length")
							}
							reusedHistory += n
						}
						historyRefs[id] = n
					}
					t.Logf("policy=%s step=%d source=%s nativeRefs=%d uniqueLogicalChunkBytes=%d adjacentReusable=%d historyReusable=%d", policy, i, seq[i], len(refs), unique, reusedAdjacent, reusedHistory)
					previousRefs = refs
					must(f.Close())
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal("deep", v.Issues)
				}
			})
		}
	}
}
