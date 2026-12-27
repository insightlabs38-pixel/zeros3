package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"math/rand"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogFineHDF5AliasEconomics2151(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	body, e := os.ReadFile("/tmp/zs-resume/studies/2129/fine.h5")
	must(e)
	h := sha256.Sum256(body)
	if hex.EncodeToString(h[:]) != "4e566b414a5a77b257e5c0257691fd5d94d95463fe9827f98105142930b7e1e6" {
		t.Fatal("actual HDF5 identity")
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2131/fine-4096.json")
	must(e)
	refs, e := datasetCatalog(raw)
	must(e)
	if len(refs) != 20079 {
		t.Fatal("actual catalog count", len(refs))
	}
	physical := func(root string) (logical, allocated, files int64) {
		must(filepath.WalkDir(root, func(p string, x fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if x.IsDir() {
				return nil
			}
			i, e := x.Info()
			if e != nil {
				return e
			}
			if i.Mode().IsRegular() {
				logical += i.Size()
				files++
				if st, ok := i.Sys().(*syscall.Stat_t); ok {
					allocated += st.Blocks * 512
				}
			}
			return nil
		}))
		return
	}
	for _, arm := range []string{"ordinary", "aligned", "partial-alias"} {
		t.Run(arm, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			must(s.CreateBucket("scientific"))
			en, e := s.PutObject("scientific", "source.h5", body, "application/x-hdf5", nil)
			must(e)
			src := ComposeSource{Bucket: "scientific", Key: "source.h5", Version: en.manifestUUID, ETag: en.etag}
			must(s.Close())
			beforeL, beforeA, beforeF := physical(root)
			s, e = OpenStore(root)
			must(e)
			publicationStart := time.Now()
			if arm == "aligned" {
				ranges, e := datasetCuts(refs, "s3://scientific/source.h5", int64(len(body)))
				must(e)
				n := int64(len(body))
				res, e := s.Compose(ctx, ComposeRequest{Version: 2, Bucket: "scientific", Key: "aligned.h5", Sources: []ComposeSource{src}, Ranges: ranges, CutAtRanges: true, Size: &n, SHA256: hex.EncodeToString(h[:])})
				must(e)
				src = ComposeSource{Bucket: "scientific", Key: "aligned.h5", Version: res.VersionID, ETag: res.ETag}
			}
			var commit *FileTreeRoot
			var named, copied int64
			func() {
				defer s.beginOp()()
				w, e := s.fileTreeNew()
				must(e)
				defer w.Close()
				x := w.composer()
				in, e := x.open(src)
				must(e)
				for _, r := range refs {
					if parent := path.Dir(r.key); parent != "." {
						must(w.MkdirAll(parent, 0755))
					}
					if r.url == "" {
						op := FileTreeOp{Op: "put", Path: r.key, Data: r.data}
						if len(r.data) == 0 {
							empty := ""
							op.Text = &empty
							op.Data = nil
						}
						must(w.Apply(&op))
						continue
					}
					if arm != "partial-alias" {
						n := r.n
						must(w.Apply(&FileTreeOp{Op: "compose", Path: r.key, Ranges: []RootRange{{From: &src, Offset: r.off, Length: &n}}, least: tableChunk}))
						continue
					}
					// Test-only deliberate geometry variant: name every immutable verified
					// clipped real source piece, irrespective of conventional size preference.
					// Any inline/unavailable piece is copied using the ordinary verified path.
					f, e := w.OpenFile(r.key, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
					must(e)
					ext, e := in.refs(r.off, r.n)
					must(e)
					var keep []ftExt
					var read [][2]int64
					for _, v := range ext {
						if v.flags != ftInline {
							keep = append(keep, v)
						} else if k := len(read) - 1; k >= 0 && read[k][1] == v.start() {
							read[k][1] = v.end
						} else {
							read = append(read, [2]int64{v.start(), v.end})
						}
					}
					must(x.mapped(f, 0, r.n, keep, r.off))
					must(x.read(in, read, func(p []byte, from int64) error { _, e := f.WriteAt(p, from-r.off); return e }))
					must(f.Close())
				}
				named, copied = x.named, x.copied
				commit, e = w.Commit()
				must(e)
			}()
			must(s.Close())
			afterL, afterA, afterF := physical(root)
			t.Logf("actual %s publication-and-close-wall=%v", arm, time.Since(publicationStart))
			s, e = OpenStore(root)
			must(e)
			defer s.Close()
			rd, e := s.FileTreeOpenReader(commit.Tree, commit.Gen)
			must(e)
			defer rd.Close()
			var perRequest, inline int64
			unique := map[[32]byte]int64{}
			var ranged []datasetRef
			for _, q := range refs {
				f, e := rd.Open(q.key)
				must(e)
				want := q.data
				if q.url != "" {
					want = body[q.off : q.off+q.n]
					ranged = append(ranged, q)
				}
				got := make([]byte, len(want))
				n, e := f.ReadAt(got, 0)
				must(e)
				if n != len(want) || !bytes.Equal(got, want) {
					t.Fatal("actual exact byte file", q.key)
				}
				if q.url == "" {
					continue
				}
				done := s.beginRead()
				ext, e := rd.st.view.extents(f.Info.Ino, 0, f.Info.Size)
				done()
				must(e)
				seen := map[[32]byte]bool{}
				for _, v := range ext {
					if v.flags == ftInline {
						inline += v.n
						continue
					}
					if v.flags == ftWoven {
						t.Fatal("unexpected woven ordinary source")
					}
					if !seen[v.sum] {
						seen[v.sum] = true
						perRequest += v.clen
					}
					unique[v.sum] = v.clen
				}
			}
			var distinct int64
			for _, n := range unique {
				distinct += n
			}
			t.Logf("actual %s named=%d copied=%d persisted-store-logical-delta=%d allocated-delta=%d files-delta=%d ranged-inline=%d per-file-piece-geometry=%d distinct-piece-geometry=%d", arm, named, copied, afterL-beforeL, afterA-beforeA, afterF-beforeF, inline, perRequest, distinct)
			// Same deterministic independent per-file read requests with ordinary
			// native local CAS cache purged at the start of each panel.
			for pair := 0; pair < 2; pair++ {
				s.ccache.purge()
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				for _, i := range rand.New(rand.NewSource(int64(2151 + pair))).Perm(len(ranged))[:min(len(ranged), 2048)] {
					q := ranged[i]
					f, e := rd.Open(q.key)
					must(e)
					b := make([]byte, q.n)
					_, e = f.ReadAt(b, 0)
					must(e)
					if !bytes.Equal(b, body[q.off:q.off+q.n]) {
						t.Fatal("random exact native file")
					}
				}
				runtime.ReadMemStats(&m1)
				t.Logf("actual %s read pair=%d wall=%d alloc=%d", arm, pair, time.Since(start).Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
