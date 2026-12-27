package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeDatasetDirectoryMemo2159(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	type panel struct {
		name      string
		body, cat []byte
		count     int
	}
	var cases []panel
	for _, q := range []struct {
		name, file, sha, cat string
		count                int
	}{{"fine", "/tmp/zs-resume/studies/2129/fine.h5", "4e566b414a5a77b257e5c0257691fd5d94d95463fe9827f98105142930b7e1e6", "/tmp/zs-resume/studies/2131/fine-4096.json", 20079}, {"mixed", "/tmp/zs-resume/studies/2117/actual.h5", "6473f086c61050950dfcc50c3e3133c24d16f571faa285dfdbd1b70db04728e3", "/tmp/zs-resume/studies/2131/mixed.json", 290}} {
		b, e := os.ReadFile(q.file)
		must(e)
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != q.sha {
			t.Fatal("pinned actual source")
		}
		cat, e := os.ReadFile(q.cat)
		must(e)
		cases = append(cases, panel{q.name, b, cat, q.count})
	}
	// Genuine broad/nested Go source-directory geometry. Use exact <=256-byte
	// original file prefixes, not a simulated directory arrangement or full checkout.
	tool := filepath.Join(os.Getenv("ZS2159_WORKSPACE"), "zs-dot.xdz0Ui/toolchain/go/src")
	if os.Getenv("ZS2159_WORKSPACE") == "" {
		tool = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	}
	inline := map[string]any{}
	walkErr := filepath.WalkDir(tool, func(p string, x fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(inline) >= 4096 {
			return filepath.SkipAll
		}
		if x.Type().IsRegular() {
			r, e := filepath.Rel(tool, p)
			if e != nil {
				return e
			}
			f, e := os.Open(p)
			if e != nil {
				return e
			}
			b := make([]byte, 256)
			n, re := f.Read(b)
			f.Close()
			if re != nil && re != io.EOF {
				return re
			}
			inline[filepath.ToSlash(r)] = "base64:" + base64.StdEncoding.EncodeToString(b[:n])
		}
		return nil
	})
	must(walkErr)
	if len(inline) < 1024 {
		t.Fatal("actual broad source paths", len(inline))
	}
	raw, e := json.Marshal(map[string]any{"version": 1, "refs": inline})
	must(e)
	cases = append(cases, panel{"wide-paths", nil, raw, len(inline)})
	for _, q := range cases {
		t.Run(q.name, func(t *testing.T) {
			refs, e := datasetCatalog(q.cat)
			must(e)
			if len(refs) != q.count {
				t.Fatal("actual catalog count")
			}
			var expected [4]int64
			for pair := 0; pair < 2; pair++ {
				for j := 0; j < 2; j++ {
					candidate := (pair+j)%2 != 0
					func() {
						root, e := os.MkdirTemp(os.TempDir(), "zs-dataset-dir-")
						must(e)
						defer os.RemoveAll(root)
						s, e := OpenStore(root)
						must(e)
						defer s.Close()
						bindings := map[string]ComposeSource{}
						if q.body != nil {
							must(s.CreateBucket("scientific"))
							en, e := s.PutObject("scientific", "source.h5", q.body, "application/x-hdf5", nil)
							must(e)
							bindings["s3://scientific/source.h5"] = ComposeSource{Bucket: "scientific", Key: "source.h5", Version: en.manifestUUID, ETag: en.etag}
						}
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						start := time.Now()
						var r *DatasetTreeResult
						if candidate {
							r, e = s.DatasetTree(ctx, "", q.cat, bindings)
						} else {
							r, e = s.stockDatasetTree2159(ctx, "", q.cat, bindings)
						}
						must(e)
						wall := time.Since(start)
						runtime.ReadMemStats(&m1)
						got := [4]int64{int64(r.References), r.Bytes, r.Named, r.Copied}
						if pair == 0 && j == 0 {
							expected = got
						} else if expected != got {
							t.Fatal("exact result accounting", expected, got)
						}
						if r.Generation != 1 || r.References != q.count {
							t.Fatal("atomic generation")
						}
						rd, e := s.FileTreeOpenReader(r.Tree, 1)
						must(e)
						for _, x := range refs {
							f, e := rd.Open(x.key)
							must(e)
							want := x.data
							if x.url != "" {
								want = q.body[x.off : x.off+x.n]
							}
							b := make([]byte, len(want))
							n, e := f.ReadAt(b, 0)
							must(e)
							if n != len(want) || !bytes.Equal(b, want) {
								t.Fatal("exact actual tree file", x.key)
							}
						}
						rd.Close()
						v, e := s.Verify(true)
						must(e)
						if !v.OK() {
							t.Fatal(v.Issues)
						}
						t.Logf("actual %s pair=%d candidate=%t files=%d bytes=%d named=%d copied=%d wall=%d alloc=%d", q.name, pair, candidate, r.References, r.Bytes, r.Named, r.Copied, wall.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
						if candidate && q.name == "mixed" && pair == 0 {
							for _, b := range []string{`{"version":1,"refs":{"a":"x","a/b":"y","a/b/c":"z"}}`, `{"version":1,"refs":{"a/b":"x","a/b/c":"y","a/d":"z"}}`} {
								id := newUUIDv7()
								_, e = s.DatasetTree(ctx, id, []byte(b), nil)
								if e == nil {
									t.Fatal("file-directory collision")
								}
								gens, err := s.FileTreeGenerations(id)
								if err == nil && len(gens) > 0 {
									t.Fatal("failed validation published", gens)
								}
							}
							id := newUUIDv7()
							cancel, stop := context.WithCancel(ctx)
							stop()
							if _, e = s.DatasetTree(cancel, id, q.cat, bindings); e == nil {
								t.Fatal("canceled published")
							}
							// Existing-tree refusal, current root commitment remains unchanged.
							if _, e = s.DatasetTree(ctx, r.Tree, q.cat, bindings); e == nil {
								t.Fatal("existing root replaced")
							}
						}
					}()
				}
			}
		})
	}
}
