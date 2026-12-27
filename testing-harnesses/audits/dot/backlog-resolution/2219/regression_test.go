package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeOnlineArrayForcedCuts2219(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	fixture := "/tmp/zs-resume/studies/2196"
	type file struct {
		Bytes  int64
		SHA256 string
	}
	type plan struct {
		Files            map[string]file
		LogicalSHA256    string `json:"logical_sha256"`
		OldLogicalSHA256 string `json:"old_logical_sha256"`
	}
	type root struct {
		Tree       string
		Generation uint64
		Commitment string
	}
	for _, label := range []string{"t5", "weather"} {
		t.Run(label, func(t *testing.T) {
			raw, e := os.ReadFile(fixture + "/" + label + "-shift-aware.json")
			must(e)
			var panel plan
			must(json.Unmarshal(raw, &panel))
			source, target := fixture+"/data/"+label+"-old", fixture+"/data/"+label+"-new"
			for _, typed := range []bool{false, true} {
				t.Run(fmt.Sprint(typed), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					must(e)
					defer s.Close()
					cred := Credentials{AccessKeyID: "LOCAL2219", SecretAccessKey: "NativeTypedArrayImport"}
					srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
					defer srv.Close()
					cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
					first, e := syncTreeTo(treeSyncConfig{Peer: cfg, Dir: source, Workers: 2, Array: typed, Opt: FileTreeSyncOptions{Checksum: true}})
					must(e)
					var old root
					must(json.Unmarshal(first.Root, &old))
					if old.Generation == 0 {
						t.Fatal("first native generation")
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
					second, e := syncTreeTo(treeSyncConfig{Peer: cfg, Dir: target, Tree: old.Tree, Expect: old.Generation, Workers: 2, Array: typed, Opt: FileTreeSyncOptions{Checksum: true}})
					must(e)
					elapsed := time.Since(start)
					growth := size() - before
					var next root
					must(json.Unmarshal(second.Root, &next))
					if next.Tree != old.Tree || next.Generation != old.Generation+1 {
						t.Fatal("one atomic target generation", old, next)
					}
					for _, q := range []struct {
						gen    uint64
						digest string
					}{{old.Generation, panel.OldLogicalSHA256}, {next.Generation, panel.LogicalSHA256}} {
						v, e := s.ArrayCheck(old.Tree, q.gen, "", true)
						must(e)
						if v.Damaged != 0 || len(v.Arrays) != 1 || v.Arrays[0].Digest != q.digest {
							t.Fatal("actual logical identity", v)
						}
					}
					aRaw, e := os.ReadFile(target + "/zarr.json")
					must(e)
					a, e := parseArrayNode("", aRaw)
					must(e)
					rd, e := s.FileTreeOpenReader(old.Tree, next.Generation)
					must(e)
					count, exactPieces := 0, 0
					must(rd.Walk("", func(f FileTreeInfo) error {
						if f.Type != 0 {
							return nil
						}
						w, ok := panel.Files[f.Path]
						if !ok {
							return fmt.Errorf("unexpected target %s", f.Path)
						}
						r, e := rd.Open(f.Path)
						if e != nil {
							return e
						}
						h := sha256.New()
						n, e := io.Copy(h, io.NewSectionReader(r, 0, r.Info.Size))
						if e != nil || n != w.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != w.SHA256 {
							return fmt.Errorf("physical exact %s", f.Path)
						}
						if typed {
							if c, ok := a.cellOf(f.Path); ok {
								b, e := os.ReadFile(filepath.Join(target, filepath.FromSlash(f.Path)))
								if e != nil {
									return e
								}
								cuts := arrayShardCuts(a, c, b)
								pieces, e := arrayPieces(b, cuts, func(_ [32]byte, _ []byte) error { return nil })
								if e != nil {
									return e
								}
								ext, e := rd.st.view.extents(f.Ino, 0, ftMaxFile)
								if e != nil {
									return e
								}
								at := int64(0)
								i := 0
								for _, q := range pieces {
									if q.SHA256 != "" {
										if i >= len(ext) {
											return fmt.Errorf("named extent missing %s", f.Path)
										}
										v := ext[i]
										if v.start() != at || v.n != q.Length || v.clen != q.Length || v.off != 0 || v.flags != ftChunk || hex.EncodeToString(v.sum[:]) != q.SHA256 {
											return fmt.Errorf("forced physical chunk geometry %s offset=%d", f.Path, at)
										}
										i++
										exactPieces++
									}
									at += q.Length
								}
								if i != len(ext) || at != w.Bytes {
									return fmt.Errorf("extent coverage %s", f.Path)
								}
							}
						}
						count++
						return nil
					}))
					rd.Close()
					if count != len(panel.Files) {
						t.Fatal("file count")
					}
					if _, e = syncTreeTo(treeSyncConfig{Peer: cfg, Dir: target, Tree: old.Tree, Expect: old.Generation, Workers: 2, Array: typed}); e == nil {
						t.Fatal("stale expect must refuse")
					}
					rd, e = s.FileTreeOpenReader(old.Tree, 0)
					must(e)
					if rd.root.Gen != next.Generation {
						t.Fatal("stale sync changed generation")
					}
					rd.Close()
					deep, e := s.Verify(true)
					must(e)
					if !deep.OK() {
						t.Fatal(deep.Issues)
					}
					t.Logf("actual online array=%s typed=%t first_payload=%d update_payload=%d update_chunk_wire=%d update_batch_wire=%d native_growth=%d exact_forced_pieces=%d wall=%v", label, typed, first.Transfer.Bytes, second.Transfer.Bytes, second.Transfer.Wire, second.Transfer.Batch, growth, exactPieces, elapsed)
				})
			}
		})
	}
}
