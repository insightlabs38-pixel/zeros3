package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type fixture4450 struct {
	Shape, Layout string
	Old, Current  []file4450
}
type file4450 struct {
	Path, Sha string
	Size      int
}
type stat4450 struct{ logical, allocated int64 }

func ok4450(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func storeSize4450(t *testing.T, dir string) stat4450 {
	var r stat4450
	ok4450(t, filepath.WalkDir(dir, func(_ string, ent os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if ent.IsDir() {
			return nil
		}
		f, e := ent.Info()
		if e != nil {
			return e
		}
		if !f.Mode().IsRegular() {
			return fmt.Errorf("not regular: %s", ent.Name())
		}
		r.logical += f.Size()
		if st, ok := f.Sys().(*syscall.Stat_t); ok {
			r.allocated += st.Blocks * 512
		}
		return nil
	}))
	return r
}
func TestMA4450ParquetActualRetention(t *testing.T) {
	var q []fixture4450
	b, e := os.ReadFile(os.Getenv("MA4450_MANIFEST"))
	ok4450(t, e)
	ok4450(t, json.Unmarshal(b, &q))
	if len(q) != 6 {
		t.Fatal("expected paired cohorts", len(q))
	}
	for _, f := range q {
		t.Run(f.Shape+"/"+f.Layout, func(t *testing.T) {
			dir, e := os.MkdirTemp(os.Getenv("MA4450_PHYS_ROOT"), "real-store-")
			ok4450(t, e)
			defer os.RemoveAll(dir)
			var fs syscall.Statfs_t
			ok4450(t, syscall.Statfs(dir, &fs))
			creds := Credentials{AccessKeyID: "MA4450", SecretAccessKey: "fixture-loopback-only"}
			var s *Store
			var web *httptest.Server
			var c syncClientConfig
			start := func() {
				s, e = OpenStore(dir)
				ok4450(t, e)
				web = httptest.NewServer(NewServer(s, creds, "us-east-1"))
				c = syncClientConfig{Endpoint: web.URL, Bucket: "b", Creds: creds, Region: "us-east-1", HTTPClient: web.Client()}
			}
			end := func() { web.Close(); ok4450(t, s.Close()) }
			start()
			defer func() { web.Close(); s.Close() }()
			ok4450(t, s.CreateBucket("b"))
			data := func(x file4450) []byte {
				d, e := os.ReadFile(x.Path)
				ok4450(t, e)
				if len(d) != x.Size || fmt.Sprintf("%x", sha256.Sum256(d)) != x.Sha {
					t.Fatal("fixture identity differs")
				}
				return d
			}
			put := func(idx int, x file4450) {
				r, b, e := c.signAndDo(t.Context(), http.MethodPut, fmt.Sprintf("/b/part-%02d", idx), data(x), nil)
				ok4450(t, e)
				if r.StatusCode != 200 {
					t.Fatal("put fixture", r.StatusCode, string(b))
				}
			}
			read := func(l []file4450) {
				for j, x := range l {
					r, b, e := c.signAndDo(t.Context(), http.MethodGet, fmt.Sprintf("/b/part-%02d", j), nil, nil)
					ok4450(t, e)
					if r.StatusCode != 200 || !bytes.Equal(b, data(x)) {
						t.Fatal("signed current read changed", j)
					}
				}
			}
			for j, x := range f.Old {
				put(j, x)
			}
			read(f.Old)
			s.sealSegments()
			base := storeSize4450(t, dir)
			changed := 0
			bytesIn := 0
			for j, x := range f.Current {
				if j >= len(f.Old) || x.Sha != f.Old[j].Sha {
					put(j, x)
					changed++
					bytesIn += x.Size
				}
			}
			s.sealSegments()
			read(f.Current)
			retained := storeSize4450(t, dir)
			end()
			zero := 0
			_, e = pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
			ok4450(t, e)
			_, e = gcCollect(dir, true)
			ok4450(t, e)
			pruned := storeSize4450(t, dir)
			start()
			read(f.Current)
			v, e := s.Verify(true)
			ok4450(t, e)
			if !v.OK() {
				t.Fatal("deep verify", v.Issues)
			}
			t.Logf("MA4450 fs=0x%x changed=%d supplied=%d base=%d/%d retained=%d/%d after_prune_gc=%d/%d", fs.Type, changed, bytesIn, base.logical, base.allocated, retained.logical, retained.allocated, pruned.logical, pruned.allocated)
		})
	}
}
