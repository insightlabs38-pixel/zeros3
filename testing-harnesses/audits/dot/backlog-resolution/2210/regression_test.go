package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestBacklogNativeSignedArrayPieceExchange2210(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	fixture := "/tmp/zs-resume/studies/2196"
	type file struct {
		Bytes  int64
		SHA256 string
	}
	type plan struct {
		Files            map[string]file
		Deleted          []string
		Whole            int64
		LogicalSHA256    string `json:"logical_sha256"`
		OldLogicalSHA256 string `json:"old_logical_sha256"`
	}
	for _, label := range []string{"t5", "weather"} {
		t.Run(label, func(t *testing.T) {
			raw, e := os.ReadFile(fixture + "/" + label + "-shift-aware.json")
			must(e)
			var panel plan
			must(json.Unmarshal(raw, &panel))
			source, target := fixture+"/data/"+label+"-old", fixture+"/data/"+label+"-new"
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer s.Close()
			base, e := s.ArrayImportDir(ctx, source, "", "")
			must(e)
			rd, e := s.FileTreeOpenReader(base.Tree, base.Generation)
			must(e)
			defer rd.Close()
			cred := Credentials{AccessKeyID: "LOCAL2210", SecretAccessKey: "ArrayExactDescriptorExchange"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			defer srv.Close()
			cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
			client, e := newTreeSend(cfg, 2, 0)
			must(e)
			meta, e := os.ReadFile(target + "/zarr.json")
			must(e)
			a, e := parseArrayNode("", meta)
			must(e)
			if a.opaque != "" || a.chain.ab.shard == nil {
				t.Fatal("actual target geometry")
			}
			size := func() int64 {
				var n int64
				must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.Type().IsRegular() {
						st, e := d.Info()
						if e != nil {
							return e
						}
						n += st.Size()
					}
					return nil
				}))
				return n
			}
			before := size()
			start := time.Now()
			var targetBytes, inlineBytes int64
			var piecesCount int
			dirs := map[string]bool{}
			add := func(o FileTreeOp) { client.ops = append(client.ops, &treeWork{op: o}) }
			for _, n := range panel.Deleted {
				add(FileTreeOp{Op: "remove", Path: n})
			}
			names := slices.Sorted(maps2Keys(panel.Files))
			for _, n := range names {
				p := filepath.Join(target, filepath.FromSlash(n))
				b, e := os.ReadFile(p)
				must(e)
				w := panel.Files[n]
				if int64(len(b)) != w.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != w.SHA256 {
					t.Fatal("actual target")
				}
				if old, e := rd.Open(n); e == nil && old.Info.Size == w.Bytes {
					v, e := io.ReadAll(io.NewSectionReader(old, 0, old.Info.Size))
					must(e)
					if bytes.Equal(v, b) {
						continue
					}
				}
				targetBytes += w.Bytes
				if d := path.Dir(n); d != "." && !dirs[d] {
					dirs[d] = true
					add(FileTreeOp{Op: "mkdir", Path: d, All: true})
				}
				var cuts []int64
				if c, ok := a.cellOf(n); ok {
					cuts = arrayShardCuts(a, c, b)
				}
				if len(b) <= arrayInlineData && cuts == nil {
					add(FileTreeOp{Op: "put", Path: n, Data: b})
					inlineBytes += w.Bytes
					continue
				}
				pieces, e := arrayPieces(b, cuts, func(_ [32]byte, _ []byte) error { return nil })
				must(e)
				var off int64
				for _, q := range pieces {
					if q.SHA256 != "" {
						sum, e := decodeHexSHA256(q.SHA256)
						must(e)
						if _, ok := client.places[sum]; !ok {
							client.places[sum] = treePlace{path: p, off: off, n: int(q.Length)}
						}
					}
					off += q.Length
					piecesCount++
				}
				if off != w.Bytes {
					t.Fatal("complete target pieces")
				}
				nbytes := w.Bytes
				add(FileTreeOp{Op: "put", Path: n, Chunks: pieces, Size: &nbytes})
			}
			// No pre-upload of full target bytes. Existing signed native tree apply
			// returns its actual missing digest set; treeSend.again transmits only those.
			q := url.Values{"tree": {base.Tree}, "expect": {strconv.FormatUint(base.Generation, 10)}, "commitment": {base.Commitment}}
			applied, planWire, e := client.apply(q)
			must(e)
			if applied.Status != "committed" {
				t.Fatal("native signed apply", applied)
			}
			elapsed := time.Since(start)
			growth := size() - before
			nr, e := s.FileTreeOpenReader(base.Tree, 0)
			must(e)
			gen := nr.root.Gen
			if gen != base.Generation+1 {
				t.Fatal("exact generation")
			}
			count := 0
			must(nr.Walk("", func(f FileTreeInfo) error {
				if f.Type != 0 {
					return nil
				}
				v, ok := panel.Files[f.Path]
				if !ok {
					return fmt.Errorf("unexpected target %s", f.Path)
				}
				r, e := nr.Open(f.Path)
				if e != nil {
					return e
				}
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(r, 0, r.Info.Size))
				if e != nil || n != v.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != v.SHA256 {
					return fmt.Errorf("exact target %s", f.Path)
				}
				count++
				return nil
			}))
			nr.Close()
			if count != len(panel.Files) {
				t.Fatal("file count")
			}
			for _, g := range []struct {
				gen  uint64
				want string
			}{{base.Generation, panel.OldLogicalSHA256}, {gen, panel.LogicalSHA256}} {
				v, e := s.ArrayCheck(base.Tree, g.gen, "", true)
				must(e)
				if v.Damaged != 0 || len(v.Arrays) != 1 || v.Arrays[0].Digest != g.want {
					t.Fatal("logical generation identity", v)
				}
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			t.Logf("actual signed array exact label=%s target=%d changed=%d pieces=%d unique_source_places=%d inline=%d missing_chunks=%d uploaded_logical=%d chunk_wire=%d compressed_apply_wire=%d total_measured_wire=%d native_growth=%d wall=%v", label, panel.Whole, targetBytes, piecesCount, len(client.places), inlineBytes, client.chunks.Load(), client.sent.Load(), client.wire.Load(), planWire, client.wire.Load()+planWire, growth, elapsed)
		})
	}
}
