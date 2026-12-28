package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

type batchSourceFile2594 struct {
	SHA   string
	Bytes int64
}
type batchOracle2594 struct {
	Name, MetadataSHA, Serializer string
	ItemsPerBlock                 uint64
	ItemQueries                   []struct {
		Chunk, Block, Item int
		Count              uint64
		Bytes              int
		SHA                string
	}
}
type batchSource2594 struct {
	Name, Path string
	Sparse     bool
	Offsets    []uint64
	Files      map[string]batchSourceFile2594
	Queries    []struct {
		Chunk, Block, Plain, Encoded int
		SHA, HeaderSHA               string
	}
}

func batchPut2594(t *testing.T, w *FileTree, r batchSource2594) {
	t.Helper()
	for k, f := range r.Files {
		var src, dst string
		if r.Sparse {
			src = filepath.Join(r.Path, k)
			dst = "/frame/" + k
		} else {
			src = r.Path
			dst = "/frame"
		}
		b, e := os.ReadFile(src)
		if e != nil || int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("actual source pin", src, e)
		}
		if e = w.MkdirAll(filepath.Dir(dst), 0700); e != nil {
			t.Fatal(e)
		}
		x, e := w.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		n, e := x.WriteAt(b, 0)
		if e != nil || n != len(b) {
			t.Fatal("source write", n, e)
		}
		if e = x.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
func TestBacklogNativeBatchFrame2594(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if raw := os.Getenv("ZS_BATCH_CLI_2594"); raw != "" {
		var args []string
		must(json.Unmarshal([]byte(raw), &args))
		runArray(args)
		return
	}
	var sources []batchSource2594
	b, e := os.ReadFile("/tmp/zs-resume/studies/2590/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &sources))
	var oracles []batchOracle2594
	b, e = os.ReadFile("/tmp/zs-resume/studies/2592/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &oracles))
	by := map[string]batchOracle2594{}
	for _, r := range oracles {
		by[r.Name] = r
	}
	var blocksTotal, itemsTotal int
	for _, r := range sources {
		t.Run(r.Name, func(t *testing.T) {
			o := by[r.Name]
			home := t.TempDir()
			s, e := OpenStore(home)
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			batchPut2594(t, w, r)
			root, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			info, e := s.BatchFrameInspect(root.Tree, root.Gen, "/frame")
			must(e)
			if info.Commitment != fmt.Sprintf("%x", root.Commitment()) || info.MetadataSHA != o.MetadataSHA || info.Serializer != o.Serializer || info.ItemsPerBlock != o.ItemsPerBlock || info.Chunks != len(r.Offsets) {
				t.Fatal("native inspection", info, o)
			}
			rd, v, _, stats, e := s.batchFrameOpen(root.Tree, root.Gen, "/frame")
			must(e)
			if !slices.Equal(v.offsets, r.Offsets) {
				t.Fatal("actual frame offsets")
			}
			metadataBytes := stats.bytes
			cache := map[int]*bloscVLChunk{}
			blocks := map[[2]int][]byte{}
			for _, q := range r.Queries {
				c := cache[q.Chunk]
				if c == nil {
					c, e = v.chunk(q.Chunk)
					must(e)
					cache[q.Chunk] = c
				}
				if fmt.Sprintf("%x", sha256.Sum256(c.h)) != q.HeaderSHA {
					t.Fatal("actual chunk header")
				}
				b, e := c.block(q.Block)
				must(e)
				if len(b) != q.Plain || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal("actual native raw block", q)
				}
				blocks[[2]int{q.Chunk, q.Block}] = b
				blocksTotal++
			}
			for _, q := range o.ItemQueries {
				b, ok := blocks[[2]int{q.Chunk, q.Block}]
				if !ok {
					t.Fatal("actual block qualification missing")
				}
				item, n, e := batchRawItem(b, q.Item, info.ItemsPerBlock)
				must(e)
				if n != q.Count || len(item) != q.Bytes || fmt.Sprintf("%x", sha256.Sum256(item)) != q.SHA {
					t.Fatal("actual native raw item", q)
				}
				itemsTotal++
			}
			must(rd.Check())
			must(rd.Close())
			for _, i := range []int{0, len(r.Queries) / 2, len(r.Queries) - 1} {
				q := r.Queries[i]
				c, e := s.BatchFrameChunk(root.Tree, root.Gen, "/frame", q.Chunk)
				must(e)
				if c.Blocks <= q.Block {
					t.Fatal("chunk block count")
				}
				b, st, e := s.BatchBlockRead(context.Background(), root.Tree, root.Gen, "/frame", q.Chunk, q.Block)
				must(e)
				if len(b) != q.Plain || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA || st.Frame.Commitment != info.Commitment {
					t.Fatal("public block", st)
				}
			}
			if len(o.ItemQueries) > 0 {
				for _, i := range []int{0, len(o.ItemQueries) / 2, len(o.ItemQueries) - 1} {
					q := o.ItemQueries[i]
					b, st, e := s.BatchItemRead(context.Background(), root.Tree, root.Gen, "/frame", q.Chunk, q.Block, q.Item)
					must(e)
					if len(b) != q.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA || st.Items != q.Count {
						t.Fatal("public item", st)
					}
				}
			} else if _, _, e = s.BatchItemRead(context.Background(), root.Tree, root.Gen, "/frame", 0, 0, 0); e == nil {
				t.Fatal("Arrow item falsely interpreted")
			}
			if _, _, e = s.BatchBlockRead(context.Background(), root.Tree, root.Gen, "/frame", info.Chunks, 0); e == nil {
				t.Fatal("invalid chunk")
			}
			if _, _, e = s.BatchBlockRead(context.Background(), root.Tree, root.Gen, "/frame", 0, 999999); e == nil {
				t.Fatal("invalid block")
			}
			vfy, e := s.Verify(true)
			must(e)
			if !vfy.OK() {
				t.Fatal(vfy.Issues)
			}
			if r.Name == "zlib-contiguous" {
				q := o.ItemQueries[0]
				must(s.Close())
				dest := filepath.Join(t.TempDir(), "item.msgpack")
				must(os.WriteFile(dest, []byte("prior"), 0600))
				args := []string{"batch-item", "-store", home, "-gen", fmt.Sprint(root.Gen), "-out", dest, root.Tree, "/frame", fmt.Sprint(q.Chunk), fmt.Sprint(q.Block), fmt.Sprint(q.Item)}
				run := func(args []string) ([]byte, error) {
					b, e := json.Marshal(args)
					must(e)
					c := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeBatchFrame2594$")
					c.Env = append(os.Environ(), "ZS_BATCH_CLI_2594="+string(b))
					return c.CombinedOutput()
				}
				reply, e := run(args)
				if e != nil {
					t.Fatal("actual CLI", e, string(reply))
				}
				var st BatchFrameReadStats
				must(json.NewDecoder(bytes.NewReader(reply)).Decode(&st))
				b, e := os.ReadFile(dest)
				must(e)
				fi, e := os.Stat(dest)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA || st.Bytes != int64(q.Bytes) || fi.Mode().Perm() != 0600 {
					t.Fatal("CLI raw item/mode")
				}
				args[len(args)-1] = "999999"
				if _, e = run(args); e == nil {
					t.Fatal("invalid CLI item accepted")
				}
				after, e := os.ReadFile(dest)
				must(e)
				if !bytes.Equal(after, b) {
					t.Fatal("prior atomic output changed")
				}
			}
			t.Logf("actual %s serializer=%s metadata=%d native blocks=%d raw items=%d", r.Name, info.Serializer, metadataBytes, len(r.Queries), len(o.ItemQueries))
		})
	}
	t.Logf("actual native raw block hashes=%d raw item hashes=%d", blocksTotal, itemsTotal)
}
func TestBacklogBatchEmpty2594(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []batchSource2594
	b, e := os.ReadFile("/tmp/zs-resume/studies/2595/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			batchPut2594(t, w, r)
			root, e = w.Commit()
			must(e)
			must(w.Close())
			info, e := s.BatchFrameInspect(root.Tree, root.Gen, "/frame")
			must(e)
			if info.Chunks != 0 || info.DeclaredLogicalBytes != 0 || info.Serializer != "msgpack" || info.ItemsPerBlock != 17 {
				t.Fatal("actual empty BatchArray", info)
			}
			if _, _, e = s.BatchBlockRead(context.Background(), root.Tree, root.Gen, "/frame", 0, 0); e == nil {
				t.Fatal("empty block admitted")
			}
		})
	}
}
func TestBacklogBatchB2NDControl2594(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name, Path, Mode string
		Files            map[string]batchSourceFile2594
		Queries          []struct{ Region, CanonicalSHA string }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2553/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	r := rows[0]
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	batchPut2594(t, w, batchSource2594{Path: r.Path, Files: r.Files})
	root, e = w.Commit()
	must(e)
	must(w.Close())
	if _, e = s.BatchFrameInspect(root.Tree, root.Gen, "/frame"); e == nil {
		t.Fatal("ordinary B2ND misclassified")
	}
	for _, q := range r.Queries {
		b, _, e = s.B2NDRead(context.Background(), root.Tree, root.Gen, "/frame", q.Region, false)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != q.CanonicalSHA {
			t.Fatal("ordinary B2ND metalayer regression")
		}
	}
}
