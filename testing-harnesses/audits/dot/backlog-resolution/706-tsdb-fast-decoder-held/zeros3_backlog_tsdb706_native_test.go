package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type tsdb683Cache struct {
	pages                             []tsdb675Page
	entries                           map[int][]byte
	order                             []int
	bytes, high, hits, misses, evicts int64
	app                               int64
	limit                             int
	decode                            func(*testing.T, io.ReaderAt, tsdb675Page) []byte
}

func (c *tsdb683Cache) reset() { c.pages = nil; c.entries = nil; c.order = nil; c.bytes = 0 }
func (c *tsdb683Cache) page(t *testing.T, r io.ReaderAt, i int) []byte {
	if b, ok := c.entries[i]; ok {
		c.hits++
		for j, x := range c.order {
			if x == i {
				copy(c.order[j:], c.order[j+1:])
				c.order[len(c.order)-1] = i
				break
			}
		}
		return b
	}
	c.misses++
	p := c.pages[i]
	b := c.decode(t, r, p)
	c.app += p.stored
	const maxBytes = 2 << 20
	if len(b) > maxBytes {
		return b
	}
	for len(c.order) > 0 && (len(c.order) >= c.limit || c.bytes+int64(len(b)) > maxBytes) {
		j := c.order[0]
		c.order = c.order[1:]
		c.bytes -= int64(len(c.entries[j]))
		delete(c.entries, j)
		c.evicts++
	}
	if c.entries == nil {
		c.entries = map[int][]byte{}
	}
	c.entries[i] = b
	c.order = append(c.order, i)
	c.bytes += int64(len(b))
	c.high = max(c.high, c.bytes)
	return b
}
func TestBacklogNativeTSDBDecode706(t *testing.T) {
	src := os.Getenv("ZEROS3_BACKLOG_706_INDEX")
	raw, e := os.ReadFile(src)
	if e != nil {
		t.Fatal(e)
	}
	candidate, e := os.ReadFile(src + ".dotpages-128-post")
	if e != nil {
		t.Fatal(e)
	}
	wantSHA := sha256.Sum256(raw)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for arm, label := range []string{"stock", "carrier"} {
		body := raw
		if arm > 0 {
			body = candidate
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", label+"/index", ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		entries, e := s.captureSnapshotEntries("b", label)
		if e != nil || len(entries) != 1 {
			t.Fatal(e, len(entries))
		}
		id := newUUIDv7()
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: label, Entries: entries}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		f, e := os.Create(filepath.Join(t.TempDir(), label+".tar"))
		if e != nil {
			t.Fatal(e)
		}
		path := f.Name()
		st, e := writeArchive(s, nil, []archiveRoot{{Kind: "snapshot", ID: id}}, f, archiveOptions{codec: archGzip, workers: 1})
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		if v, e := verifyArchives([]string{path}); e != nil || len(v) != 1 || v[0].ID != st.ID {
			t.Fatal("complete native proof", e)
		}
		view, e := openBundles([]string{path}, false)
		if e != nil {
			t.Fatal(e)
		}
		defer view.Close()
		root, e := view.readSnapshot(id)
		if e != nil {
			t.Fatal(e)
		}
		entry := root.Entries[0]
		sum, e := decodeHexSHA256(entry.ManifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		_, m, e := view.readBundleManifest(bundleManifestRef{entry.ManifestUUID, sum})
		if e != nil {
			t.Fatal(e)
		}
		reader := view.newAuthObjAt(m)
		if arm == 0 {
			if !bytes.Equal(tsdb675Read(t, reader, 0, int64(len(raw))), raw) {
				t.Fatal("stock exact")
			}
		} else {
			sha, total, pages := tsdb675Directory(t, reader, int64(len(body)))
			if sha != wantSHA || total != int64(len(raw)) {
				t.Fatal("exact carrier identity")
			}
			h := sha256.New()
			for _, p := range pages {
				h.Write(tsdb675PageBytes(t, reader, p))
			}
			if !bytes.Equal(h.Sum(nil), wantSHA[:]) {
				t.Fatal("carrier whole proof")
			}
			fastProof := &tsdb706Decoder{}
			h.Reset()
			for _, page := range pages {
				h.Write(fastProof.page(t, reader, page))
			}
			if !bytes.Equal(h.Sum(nil), wantSHA[:]) {
				t.Fatal("optimized carrier whole proof")
			}

		}
		reader.close()
		sn := view.bundles.snaps[id]
		counter := &tsdb675Count{r: sn.a.f}
		sn.a.f = counter
		clearNative := func() {
			view.bundles.loadMu.Lock()
			view.bundles.loaded = nil
			view.bundles.loadMu.Unlock()
			sn.a.mu.Lock()
			sn.a.cache = nil
			sn.a.text = nil
			sn.a.mu.Unlock()
		}
		toc := raw[len(raw)-52:]
		ser, li, po, lo := int64(binary.BigEndian.Uint64(toc[8:])), int64(binary.BigEndian.Uint64(toc[16:])), int64(binary.BigEndian.Uint64(toc[32:])), int64(binary.BigEndian.Uint64(toc[24:]))
		modes := []string{"stock"}
		if arm > 0 {
			modes = []string{"old-uncached", "fast-uncached", "fast-cached16"}
		}
		for _, mode := range modes {
			for _, profile := range []string{"cold-spread", "warm-local", "shift-three-pages", "warm-postings", "mixed-hot-cold"} {
				clearNative()
				decoder := &tsdb706Decoder{}
				decode := tsdb675PageBytes
				if strings.HasPrefix(mode, "fast") {
					decode = decoder.page
				}
				cache := &tsdb683Cache{limit: 16, decode: decode}
				counter.bytes.Store(0)
				counter.calls.Store(0)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start, at := time.Now(), tsdb675CPU()
				for q := 0; q < 64; q++ {
					off := ser + int64(q*251313)%(li-ser-4096)
					switch profile {
					case "cold-spread":
						clearNative()
						cache.reset()
					case "warm-local":
						off = ser + 1024 + int64(q*173)%4096
					case "shift-three-pages":
						off = ser + int64(q%3)*(li-ser)/8 + int64(q/32)*(li-ser)/2 + int64(q%4)*128
					case "mixed-hot-cold":
						if q%4 != 0 {
							off = ser + 1024 + int64(q*173)%4096
						}
					case "warm-postings":
						off = po + int64(q%3)*128
						if off+4096 > lo {
							t.Fatal("postings fixture range")
						}
					}
					_, mm, e := view.readBundleManifest(bundleManifestRef{entry.ManifestUUID, sum})
					if e != nil {
						t.Fatal(e)
					}
					r := view.newAuthObjAt(mm)
					var got []byte
					if arm == 0 {
						got = tsdb675Read(t, r, off, 4096)
						cache.app += 4096
					} else {
						if strings.HasSuffix(mode, "uncached") {
							cache.reset()
						}
						if cache.pages == nil {
							sha, total, pages := tsdb675Directory(t, r, int64(len(body)))
							if sha != wantSHA || total != int64(len(raw)) {
								t.Fatal("reference cache identity")
							}
							cache.pages = pages
							cache.app += 52 + int64(len(pages)*65)
						}
						for i, p := range cache.pages {
							if p.off >= off+4096 || p.off+p.raw <= off {
								continue
							}
							var plain []byte
							if strings.Contains(mode, "cached") && !strings.HasSuffix(mode, "uncached") {
								plain = cache.page(t, r, i)
							} else {
								plain = decode(t, r, p)
								cache.app += p.stored
								cache.misses++
							}
							got = append(got, plain[max(int64(0), off-p.off):min(p.raw, off+4096-p.off)]...)
						}
					}
					r.close()
					if !bytes.Equal(got, raw[off:off+4096]) {
						t.Fatal("selected original", mode, profile, q)
					}
					if cache.bytes > 2<<20 || len(cache.entries) > cache.limit {
						t.Fatal("bounded cache", cache.bytes, len(cache.entries))
					}
				}
				runtime.ReadMemStats(&b)
				t.Logf("tsdb_page_cache mode=%s profile=%s archive=%d app_bytes=%d physical_bytes=%d calls=%d hits=%d misses=%d evictions=%d retained_high=%d cpu=%s wall=%s alloc=%d decoder_scratch=%d", mode, profile, st.ArchiveBytes, cache.app, counter.bytes.Load(), counter.calls.Load(), cache.hits, cache.misses, cache.evicts, cache.high, tsdb675CPU()-at, time.Since(start), b.TotalAlloc-a.TotalAlloc, decoder.retained())
			}
		}
		sn.a.f = counter.r
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
