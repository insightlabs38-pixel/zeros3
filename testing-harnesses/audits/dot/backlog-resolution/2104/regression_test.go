package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogDirectKerchunkTree2104(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2104"
	data, e := os.ReadFile("/tmp/zs-resume/studies/2093/air_temperature.nc")
	must(e)
	h := sha256.Sum256(data)
	if hex.EncodeToString(h[:]) != "c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b" {
		t.Fatal("actual source identity")
	}
	cat, e := os.ReadFile(filepath.Join(dir, "native-catalog.json"))
	must(e)
	refs, e := datasetCatalog(cat)
	must(e)
	if len(refs) != 14 {
		t.Fatal("actual ref count")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("scientific"))
	entry, e := s.PutObject("scientific", "source.nc", data, "application/x-netcdf", nil)
	must(e)
	src := ComposeSource{Bucket: "scientific", Key: "source.nc", ETag: entry.etag}
	cuts, e := datasetCuts(refs, "s3://scientific/source.nc", int64(len(data)))
	must(e)
	n := int64(len(data))
	aligned, e := s.Compose(context.Background(), ComposeRequest{Version: 2, Bucket: "scientific", Key: "aligned.nc", Sources: []ComposeSource{src}, Ranges: cuts, Size: &n, SHA256: hex.EncodeToString(h[:]), CutAtRanges: true})
	must(e)
	if aligned.SHA256 != hex.EncodeToString(h[:]) {
		t.Fatal("exact aligned source")
	}
	// Both variants invoke only existing native tree compose and verified
	// local source readers. The direct tree publish is one generation.
	for _, alignedArm := range []bool{false, true} {
		t.Run(fmt.Sprint("aligned-", alignedArm), func(t *testing.T) {
			from := src
			if alignedArm {
				from.Key = "aligned.nc"
				from.ETag = aligned.ETag
			}
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			start := time.Now()
			var ranged, inline int64
			for _, r := range refs {
				if d := path.Dir(r.key); d != "." {
					must(w.MkdirAll(d, 0755))
				}
				if r.url == "" {
					inline += int64(len(r.data))
					must(w.Apply(&FileTreeOp{Op: "put", Path: r.key, Data: r.data}))
					continue
				}
				if r.url != "s3://scientific/source.nc" || r.off < 0 || r.n < 0 || r.off > int64(len(data))-r.n {
					t.Fatal("actual catalog scope", r.key)
				}
				ranged += r.n
				n := r.n
				must(w.Apply(&FileTreeOp{Op: "compose", Path: r.key, Ranges: []RootRange{{From: &from, Offset: r.off, Length: &n}}, least: tableChunk}))
			}
			if w.from == nil {
				t.Fatal("actual native composition absent")
			}
			named, copied := w.from.named, w.from.copied
			root, e = w.Commit()
			must(e)
			must(w.Close())
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			defer rd.Close()
			for _, r := range refs {
				f, e := rd.Open(r.key)
				must(e)
				expected := r.data
				if r.url != "" {
					expected = data[r.off : r.off+r.n]
				}
				got := make([]byte, len(expected))
				n, e := f.ReadAt(got, 0)
				if len(got) == 0 && e != nil {
					t.Fatal(e)
				}
				if n != len(expected) || !bytes.Equal(got, expected) {
					t.Fatal("actual native array file bytes", r.key, e)
				}
			}
			out := filepath.Join(dir, "restored-"+fmt.Sprint(alignedArm))
			if _, e := os.Stat(out); e == nil {
				t.Fatal("existing scratch export")
			}
			_, e = rd.Export("", out, false)
			must(e)
			t.Logf("actual direct tree aligned=%t refs=%d source-ranges=%d inline=%d named=%d copied=%d wall=%v commitment=%x", alignedArm, len(refs), ranged, inline, named, copied, time.Since(start), root.commit)
		})
	}
	_, orig, e := s.GetObject("scientific", "source.nc")
	must(e)
	_, a, e := s.GetObject("scientific", "aligned.nc")
	must(e)
	if !bytes.Equal(orig, data) || !bytes.Equal(a, data) {
		t.Fatal("source bytes changed")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
