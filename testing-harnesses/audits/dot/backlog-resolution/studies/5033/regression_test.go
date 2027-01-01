package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type syncFile5033 struct {
	Size    int64
	SHA256  string
	MtimeNS int64 `json:"mtime_ns"`
	Mode    uint32
}

func syncCheck5033(t *testing.T, s *Store, id string, gen uint64, manifest string) {
	t.Helper()
	b, e := os.ReadFile(manifest)
	if e != nil {
		t.Fatal(e)
	}
	var rows map[string]syncFile5033
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	rd, e := s.FileTreeOpenReader(id, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	n := 0
	e = rd.Walk("", func(i FileTreeInfo) error {
		if i.Type != 0 {
			return nil
		}
		x, ok := rows[i.Path]
		if !ok {
			t.Fatalf("unexpected %q", i.Path)
		}
		if i.Size != x.Size || i.Mtime.UnixNano() != x.MtimeNS || i.Mode&0o777 != x.Mode {
			t.Fatalf("metadata %q got=%+v expected=%+v", i.Path, i, x)
		}
		f, e := rd.Open(i.Path)
		if e != nil {
			return e
		}
		h := sha256.New()
		_, e = io.Copy(h, io.NewSectionReader(f, 0, i.Size))
		if e != nil {
			return e
		}
		if hex.EncodeToString(h.Sum(nil)) != x.SHA256 {
			t.Fatalf("source bytes differ for %s", i.Path)
		}
		n++
		return nil
	})
	if e != nil || n != len(rows) {
		t.Fatal(e, n, len(rows))
	}
}
func TestFileTreeEpochSync5033(t *testing.T) {
	root := os.Getenv("ZS_SYNC5032")
	if root == "" {
		t.Fatal("missing actual inputs")
	}
	for _, remote := range []bool{false, true} {
		name := "local"
		if remote {
			name = "remote"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			var srv *httptest.Server
			var cfg syncClientConfig
			if remote {
				creds := Credentials{AccessKeyID: "local-reference", SecretAccessKey: "local-reference-key"}
				srv = httptest.NewServer(NewServer(s, creds, "us-east-1"))
				defer srv.Close()
				cfg = syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1", HTTPClient: srv.Client()}
			}
			for _, p := range []struct {
				project string
				vs      []string
			}{{"pip", []string{"26.2.1", "26.2.2"}}, {"setuptools", []string{"80.9.0", "80.10.1"}}} {
				var id string
				var gen uint64
				sync := func(host string, checksum bool) FileTreeSyncResult {
					t.Helper()
					if remote {
						r, e := syncTreeTo(treeSyncConfig{Peer: cfg, Dir: host, Tree: id, Expect: gen, Opt: FileTreeSyncOptions{Checksum: checksum}, Workers: 2})
						if e != nil {
							t.Fatal(e)
						}
						var h struct {
							Tree       string
							Generation uint64
						}
						if e = json.Unmarshal(r.Root, &h); e != nil {
							t.Fatal(e)
						}
						id, gen = h.Tree, h.Generation
						return r.Sync
					}
					var w *FileTree
					if id == "" {
						w, e = s.fileTreeNew()
					} else {
						w, e = s.FileTreeOpen(id, gen)
					}
					if e != nil {
						t.Fatal(e)
					}
					defer w.Close()
					r, e := w.SyncDir(host, "", FileTreeSyncOptions{Checksum: checksum})
					if e != nil {
						t.Fatal(e)
					}
					h, e := w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					id, gen = h.Tree, h.Gen
					return r
				}
				for _, v := range p.vs {
					host := filepath.Join(root, "trees", p.project, v)
					manifest := filepath.Join(root, "trees", p.project, v+".json")
					r := sync(host, false)
					syncCheck5033(t, s, id, gen, manifest)
					t.Logf("mode=%s project=%s version=%s files_seen=%d bytes_read=%d exact=true", name, p.project, v, r.Seen, r.BytesRead)
					if p.project == "pip" && v == "26.2.2" {
						r = sync(host, false)
						if r.BytesRead != 4617 {
							t.Fatalf("epoch-only unchanged repeat reads %d", r.BytesRead)
						}
						syncCheck5033(t, s, id, gen, manifest)
					}
				}
			}
			// Ordinary non-epoch unchanged metadata still takes the no-read path; explicit checksum remains available.
			host := t.TempDir()
			path := filepath.Join(host, "ordinary")
			if e = os.WriteFile(path, []byte("source"), 0600); e != nil {
				t.Fatal(e)
			}
			mtime := time.Unix(1700000000, 123)
			if e = os.Chtimes(path, mtime, mtime); e != nil {
				t.Fatal(e)
			}
			if remote {
				a, e := syncTreeTo(treeSyncConfig{Peer: cfg, Dir: host, Workers: 2})
				if e != nil {
					t.Fatal(e)
				}
				var h struct{ Tree string }
				if e = json.Unmarshal(a.Root, &h); e != nil {
					t.Fatal(e)
				}
				b, e := syncTreeTo(treeSyncConfig{Peer: cfg, Dir: host, Tree: h.Tree, Workers: 2})
				if e != nil || b.Sync.BytesRead != 0 {
					t.Fatal(e, b.Sync)
				}
			}
			if !remote {
				w, e := s.fileTreeNew()
				if e != nil {
					t.Fatal(e)
				}
				if _, e = w.SyncDir(host, "", FileTreeSyncOptions{}); e != nil {
					t.Fatal(e)
				}
				h, e := w.Commit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				w, e = s.FileTreeOpen(h.Tree, h.Gen)
				if e != nil {
					t.Fatal(e)
				}
				defer w.Close()
				b, e := w.SyncDir(host, "", FileTreeSyncOptions{})
				if e != nil || b.BytesRead != 0 {
					t.Fatal(e, b)
				}
			}
		})
	}
}
