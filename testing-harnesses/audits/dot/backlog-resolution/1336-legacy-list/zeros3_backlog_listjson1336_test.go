package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

type listJSONScratch1336 struct {
	chunks []chunkRef
	meta   []metadataKV
}

func (sc *listJSONScratch1336) decode(data []byte) (manifestV1, error) {
	m := manifestV1{Chunks: sc.chunks[:0], Metadata: sc.meta[:0]}
	err := json.Unmarshal(data, &m)
	// Release all per-row string references even when the parser failed or
	// replaced the supplied slice. No retained row data escapes this function.
	clear(sc.chunks[:cap(sc.chunks)])
	clear(sc.meta[:cap(sc.meta)])
	if cap(m.Chunks) <= 1024 {
		clear(m.Chunks[:cap(m.Chunks)])
		sc.chunks = m.Chunks[:0]
	} else {
		sc.chunks = nil
	}
	if cap(m.Metadata) <= 128 {
		clear(m.Metadata[:cap(m.Metadata)])
		sc.meta = m.Metadata[:0]
	} else {
		sc.meta = nil
	}
	m.Chunks, m.Metadata = nil, nil
	return m, err
}
func listJSONCreated1336(s *Store, obj *objectEntry, h *packHandles, sc *listJSONScratch1336) (time.Time, error) {
	if sm := s.mcache.peek(obj.manifestSHA256, obj.manifestUUID); sm != nil {
		return sm.man.CreatedAt, nil
	}
	id, wantSHA := obj.manifestUUID, obj.manifestSHA256
	data, proven, err := s.loadManifestBytesV(id, wantSHA, h)
	if err != nil {
		return time.Time{}, manifestUnavailable(err)
	}
	var m manifestV1
	if isPagedManifest(data) {
		if m, _, err = decodePagedManifest(data, false, false, nil); err == nil {
			m.pages = nil
		}
	} else if isBinaryManifest(data) {
		m, _, err = expandManifest(data, false, false, nil, s.listNodeStored(h), nil)
	} else {
		m, err = sc.decode(data)
	}
	if err != nil {
		return time.Time{}, manifestUnavailable(fmt.Errorf("manifest %s is corrupt: %w", id, err))
	}
	if !proven && sha256.Sum256(data) != wantSHA {
		return time.Time{}, fmt.Errorf("%w: manifest %s hash mismatch", errManifestUnavailable, id)
	}
	return m.CreatedAt, nil
}
func TestBacklogListJSON1336(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF187_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"off", "zmf2", "default"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ZEROS3_MANIFEST_BINARY", mode)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			md := map[string]string{}
			for i := 0; i < 12; i++ {
				md[fmt.Sprintf("k%d", i)] = fmt.Sprintf("value-%d-%s", i, raw[i*20:i*20+20])
			}
			for j, n := range []int{4096, 512 << 10, len(raw)} {
				key := fmt.Sprintf("src%d", j)
				end := s.beginOp()
				ing, err := s.ingestStream(bytes.NewReader(raw[:n]), true, ingestOptions{size: int64(n)})
				if err == nil {
					_, err = s.commitIngested("b", key, ing, "application/octet-stream", md, putCondition{})
				}
				end()
				if err != nil {
					t.Fatal(err)
				}
				for i := 0; i < 128; i++ {
					end := s.beginOp()
					_, _, err = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: key, DstBucket: "b", DstKey: fmt.Sprintf("p/%03d/%d", i, j), Directive: metadataDirectiveCopy})
					end()
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			page, e := s.ListObjectsV2("b", "p/", "", "", 1000)
			if e != nil || len(page.contents) != 384 {
				t.Fatal(e, len(page.contents))
			}
			for _, i := range []int{0, 1, 2} {
				ob := page.contents[i].entry
				raw, _, e := s.loadManifestBytesV(ob.manifestUUID, ob.manifestSHA256, nil)
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(ob.manifestUUID, ob.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("list1336 mode=%s row=%d refs=%d format_binary=%v format_paged=%v bytes=%d", mode, i, len(m.Chunks), isBinaryManifest(raw), isPagedManifest(raw), len(raw))
				if mode == "off" && (isBinaryManifest(raw) || isPagedManifest(raw)) {
					t.Fatal("expected real JSON manifest")
				}
			}
			var baseline []byte
			// Cold and warm actual complete original LIST XML, exact equality.
			for _, warm := range []bool{false, true} {
				for rep := 0; rep < 3; rep++ {
					for _, stock := range []bool{rep%2 == 0, rep%2 != 0} {
						s.mcache.purge()
						if warm {
							for _, r := range page.contents {
								if _, e = s.servedManifest(r.entry.manifestUUID, r.entry.manifestSHA256); e != nil {
									t.Fatal(e)
								}
							}
						}
						h := &packHandles{fds: &s.fds, scratch: true}
						sc := &listJSONScratch1336{}
						w := httptest.NewRecorder()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						writeListPage(w, "b", "p/", "", "", "", 1000, &page, func(i int) (time.Time, error) {
							var at time.Time
							var err error
							if stock {
								at, err = s.manifestCreatedAt(page.contents[i].entry, h)
							} else {
								at, err = listJSONCreated1336(s, page.contents[i].entry, h, sc)
							}
							if cap(h.buf)+cap(h.out) > 256<<10 {
								h.buf, h.out = nil, nil
							}
							return at, err
						})
						h.close()
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						if w.Code != 200 {
							t.Fatal(w.Code, w.Body.String())
						}
						if baseline == nil {
							baseline = bytes.Clone(w.Body.Bytes())
						} else if !bytes.Equal(baseline, w.Body.Bytes()) {
							t.Fatal("complete LIST XML differs")
						}
						t.Logf("list1336 mode=%s warm=%v stock=%v ms=%.3f alloc=%d mallocs=%d xml=%d", mode, warm, stock, float64(elapsed)/float64(time.Millisecond), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(baseline))
					}
				}
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
		})
	}
}
