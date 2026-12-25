package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogManifest256Refs(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, v := range []struct {
		path string
		size int
	}{
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20},
	} {
		t.Run(filepath.Base(v.path), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, v.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, v.size)
			for off := 0; off < len(body); {
				off += copy(body[off:], raw)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			var roots [][]byte
			totalRows := 0
			for i := 0; i < 12; i++ {
				data, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
				if e != nil || !isPagedManifest(data) {
					t.Fatal("actual native paged", e)
				}
				roots = append(roots, data)
				extra := raw[i*2048 : (i+1)*2048]
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, text := range []bool{false, true} {
				for _, data := range roots {
					var getsA, getsB [][32]byte
					get := s.listNodeStored(nil)
					a, _, e := expandManifest256Stock(data, true, text, nil, func(r *listRef) ([]byte, error) { getsA = append(getsA, r.sum); return get(r) }, nil)
					if e != nil {
						t.Fatal(e)
					}
					b, e := expandManifestRefs(data, text, func(r *listRef) ([]byte, error) { getsB = append(getsB, r.sum); return get(r) })
					if e != nil || !reflect.DeepEqual(a, b) || !reflect.DeepEqual(getsA, getsB) {
						t.Fatal("exact refs and node order", e)
					}
					if text {
						totalRows += len(a.Chunks)
					}
				}
			}
			var wg sync.WaitGroup
			for worker := 0; worker < 4; worker++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					h := &packHandles{}
					defer h.close()
					for _, data := range roots[worker : worker+4] {
						a, _, e := expandManifest256Stock(data, true, true, nil, s.listNodeStored(h), nil)
						if e != nil {
							t.Error(e)
							return
						}
						b, e := expandManifestRefs(data, true, s.listNodeStored(h))
						if e != nil || !reflect.DeepEqual(a, b) {
							t.Errorf("concurrent manifest refs %v", e)
							return
						}
					}
				}()
			}
			wg.Wait()
			for _, data := range roots {
				a, _, e := expandManifest256Stock(data, true, true, nil, s.listNodeStored(nil), nil)
				if e != nil {
					t.Fatal(e)
				}
				decoded, tail, e := decodePagedManifest(data, false, true, nil)
				if e != nil {
					t.Fatal(e)
				}
				fallback, packed, e := expandManifestRows(decoded, tail, true, s.listNodeStored(nil), nil)
				old, oldPacked, e2 := expandManifest256Stock(data, true, true, nil, s.listNodeStored(nil), nil)
				if e != nil || e2 != nil || !reflect.DeepEqual(fallback, old) || !bytes.Equal(packed, oldPacked) {
					t.Fatal("original materializing path", e, e2)
				}
				b, e := s.wholeManifest(data)
				if e != nil || !reflect.DeepEqual(a, b) {
					t.Fatal("whole manifest path", e)
				}
				image, e := packListImage(data, s.listNodeStored(nil))
				if e != nil {
					t.Fatal(e)
				}
				c, e := parseBundleManifest(a.ManifestUUID, image, sha256.Sum256(data))
				if e != nil || !reflect.DeepEqual(a, c) {
					t.Fatal("bundle full reference path", e)
				}
			}
			if _, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "log", DstBucket: "b", DstKey: "copy", Directive: metadataDirectiveCopy}); e != nil {
				t.Fatal(e)
			}
			a, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			b, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
			if e != nil || !reflect.DeepEqual(a, b) {
				t.Fatal("native manifest readers", e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("deep verify", e, v.Issues)
			}
			t.Logf("family=%s actual_roots=%d rows=%d", filepath.Base(v.path), len(roots), totalRows)
			for _, shared := range []bool{false, true} {
				for rep := 0; rep < 4; rep++ {
					for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						for round := 0; round < 16; round++ {
							var h *packHandles
							if shared {
								h = &packHandles{}
							}
							get := s.listNodeStored(h)
							for _, data := range roots {
								var m manifestV1
								var e error
								if fast {
									m, e = expandManifestRefs(data, true, get)
								} else {
									m, _, e = expandManifest256Stock(data, true, true, nil, get, nil)
								}
								if e != nil {
									t.Fatal(e)
								}
								runtime.KeepAlive(m)
							}
							if h != nil {
								h.close()
							}
						}
						d := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("family=%s shared=%t candidate=%t rep=%d wall=%s alloc=%d", fmt.Sprint(filepath.Base(v.path)), shared, fast, rep, d, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
