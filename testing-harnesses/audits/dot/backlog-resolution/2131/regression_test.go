package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogParquetDerivedNativeTree2131(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	base := "/tmp/zs-resume/studies/"
	for _, a := range []struct {
		name, source, sha, catalogsha string
		refs                          int
		rangeBytes                    int64
	}{
		{"fine-4096", "2129/fine.h5", "4e566b414a5a77b257e5c0257691fd5d94d95463fe9827f98105142930b7e1e6", "9994bb32b8dde5d1064c7facedda2ca2f5517665495b3f94b81510d3f1cd8563", 20079, 6147315},
		{"mixed", "2117/actual.h5", "6473f086c61050950dfcc50c3e3133c24d16f571faa285dfdbd1b70db04728e3", "2bee60a1be1c17fe43928acc3665af1da2cb431fd0e9665fc502eed7a419e15f", 290, 0},
	} {
		t.Run(a.name, func(t *testing.T) {
			src, e := os.ReadFile(base + a.source)
			must(e)
			sh := sha256.Sum256(src)
			if hex.EncodeToString(sh[:]) != a.sha {
				t.Fatal("actual source SHA")
			}
			cat, e := os.ReadFile(base + "2131/" + a.name + ".json")
			must(e)
			sh = sha256.Sum256(cat)
			if hex.EncodeToString(sh[:]) != a.catalogsha {
				t.Fatal("actual catalog SHA")
			}
			refs, e := datasetCatalog(cat)
			must(e)
			if len(refs) != a.refs {
				t.Fatal("catalog count")
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("scientific"))
			en, e := s.PutObject("scientific", "source.h5", src, "application/x-hdf5", nil)
			must(e)
			binding := ComposeSource{Bucket: "scientific", Key: "source.h5", Version: en.manifestUUID, ETag: en.etag}
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			start := time.Now()
			r, e := s.DatasetTree(ctx, "", cat, map[string]ComposeSource{"s3://scientific/source.h5": binding})
			must(e)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&m1)
			if r.Generation != 1 || r.References != a.refs || len(r.Sources) != 1 || a.rangeBytes > 0 && r.Named+r.Copied != a.rangeBytes {
				t.Fatal("one atomic publication", r)
			}
			rd, e := s.FileTreeOpenReader(r.Tree, 1)
			must(e)
			defer rd.Close()
			var readBytes int64
			for _, q := range refs {
				f, e := rd.Open(q.key)
				must(e)
				want := q.data
				if q.url != "" {
					want = src[q.off : q.off+q.n]
				}
				got := make([]byte, len(want))
				n, e := f.ReadAt(got, 0)
				must(e)
				if n != len(want) || !bytes.Equal(got, want) {
					t.Fatal("exact data", q.key)
				}
				readBytes += int64(n)
			}
			if readBytes != r.Bytes {
				t.Fatal("exact tree byte count")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			export := filepath.Join(os.Getenv("ZS2131_EXPORT"), a.name)
			if os.Getenv("ZS2131_EXPORT") != "" {
				if _, e = os.Stat(export); !os.IsNotExist(e) {
					t.Fatal("export must not exist", e)
				}
				_, e = rd.Export("", export, false)
				must(e)
			}
			t.Logf("actual parquet-derived local tree %s refs=%d bytes=%d named=%d copied=%d publication=%v alloc=%d generation=%d", a.name, r.References, r.Bytes, r.Named, r.Copied, elapsed, m1.TotalAlloc-m0.TotalAlloc, r.Generation)
		})
	}
}
