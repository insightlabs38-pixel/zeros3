package main

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"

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
	byteLimit                         int64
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
	maxBytes := c.byteLimit
	if maxBytes == 0 {
		maxBytes = 2 << 20
	}
	charge := int64(cap(b)) + 96
	if charge > maxBytes {
		return b
	}
	for len(c.order) > 0 && (len(c.order) >= c.limit || c.bytes+charge > maxBytes) {
		j := c.order[0]
		c.order = c.order[1:]
		c.bytes -= int64(cap(c.entries[j])) + 96
		delete(c.entries, j)
		c.evicts++
	}
	if c.entries == nil {
		c.entries = map[int][]byte{}
	}
	c.entries[i] = b
	c.order = append(c.order, i)
	c.bytes += charge
	c.high = max(c.high, c.bytes)
	return b
}

type tsdb711Range [2]int64
type tsdb711Query struct {
	Profile          string
	Labels           [][]string
	ResultCount      int `json:"result_count"`
	Postings, Series []tsdb711Range
}
type tsdb711Trace struct {
	SourceSHA256 string `json:"source_sha256"`
	SourceBytes  int64  `json:"source_bytes"`
	Bootstrap    []tsdb711Range
	Queries      []tsdb711Query
}

func tsdb711Merge(in []tsdb711Range, merge bool) []tsdb711Range {
	if !merge {
		return in
	}
	in = append([]tsdb711Range(nil), in...)
	sort.Slice(in, func(i, j int) bool { return in[i][0] < in[j][0] })
	out := make([]tsdb711Range, 0, len(in))
	for _, x := range in {
		if len(out) > 0 {
			p := &out[len(out)-1]
			if x[0] <= p[0]+p[1]+256 && x[0]+x[1]-p[0] <= 64<<10 {
				p[1] = max(p[1], x[0]+x[1]-p[0])
				continue
			}
		}
		out = append(out, x)
	}
	return out
}

type tsdb714Result struct {
	key  tsdb711Range
	body []byte
}
type tsdb714LRU struct {
	max                              int64
	used, high, hits, misses, evicts int64
	m                                map[tsdb711Range]*list.Element
	l                                list.List
}

func (c *tsdb714LRU) reset() { c.m = nil; c.l.Init(); c.used = 0 }
func (c *tsdb714LRU) get(k tsdb711Range) ([]byte, bool) {
	if e := c.m[k]; e != nil {
		c.hits++
		c.l.MoveToFront(e)
		return e.Value.(tsdb714Result).body, true
	}
	c.misses++
	return nil, false
}
func (c *tsdb714LRU) put(k tsdb711Range, b []byte) {
	charge := int64(cap(b)) + 96
	if c.max == 0 || charge > min(c.max, 256<<10) {
		return
	}
	for c.l.Len() > 0 && (c.used+charge > c.max || c.l.Len() >= 2048) {
		e := c.l.Back()
		v := e.Value.(tsdb714Result)
		c.used -= int64(cap(v.body)) + 96
		delete(c.m, v.key)
		c.l.Remove(e)
		c.evicts++
	}
	if c.m == nil {
		c.m = make(map[tsdb711Range]*list.Element)
	}
	c.m[k] = c.l.PushFront(tsdb714Result{k, b})
	c.used += charge
	c.high = max(c.high, c.used)
}
func TestBacklogNativeTSDBSlice714(t *testing.T) {
	src := os.Getenv("ZEROS3_BACKLOG_714_INDEX")
	raw, e := os.ReadFile(src)
	if e != nil {
		t.Fatal(e)
	}
	candidate, e := os.ReadFile(src + ".dotpages-128-post")
	if e != nil {
		t.Fatal(e)
	}
	traceRaw, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_714_TRACE"))
	if e != nil {
		t.Fatal(e)
	}
	var trace tsdb711Trace
	if e = json.Unmarshal(traceRaw, &trace); e != nil {
		t.Fatal(e)
	}
	if trace.SourceBytes != int64(len(raw)) || trace.SourceSHA256 != fmt.Sprintf("%x", sha256.Sum256(raw)) || len(trace.Queries) == 0 {
		t.Fatal("query trace source identity")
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

		if arm == 0 {
			sn.a.f = counter.r
			continue
		}
		for rep := 0; rep < 2; rep++ {
			for qmode := 0; qmode < 3; qmode++ {
				policy := []string{"page", "slice", "split"}[(qmode+rep)%3]
				coalesce := false
				for _, profile := range []string{"cold-queries", "warm-sequence", "repeat-sequence"} {
					clearNative()
					decoder := &tsdb706Decoder{}
					cache := &tsdb683Cache{limit: 16, decode: decoder.page}
					rangeCache := &tsdb714LRU{}
					switch policy {
					case "slice":
						rangeCache.max = 2 << 20
					case "split":
						rangeCache.max = 1 << 20
						cache.byteLimit = 1 << 20
					}

					counter.bytes.Store(0)
					counter.calls.Store(0)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, at := time.Now(), tsdb675CPU()
					var logical, scheduled, numRanges, numResults int64
					nquery := len(trace.Queries)
					if profile == "header-bootstrap" {
						nquery = 1
					}
					if profile == "repeat-sequence" {
						nquery *= 2
					}
					for q := 0; q < nquery; q++ {
						if profile == "cold-queries" {
							clearNative()
							cache.reset()
							rangeCache.reset()
						}
						mm0 := trace.Queries[q%len(trace.Queries)]
						if profile == "repeat-sequence" {
							mm0 = trace.Queries[(q/4)%min(6, len(trace.Queries))]
						}
						groups := [][]tsdb711Range{mm0.Postings, mm0.Series}
						numResults += int64(mm0.ResultCount)
						if profile == "header-bootstrap" {
							groups = [][]tsdb711Range{trace.Bootstrap}
							numResults = 0
						}
						_, mm, e := view.readBundleManifest(bundleManifestRef{entry.ManifestUUID, sum})
						if e != nil {
							t.Fatal(e)
						}
						r := view.newAuthObjAt(mm)
						for _, g := range groups {
							for _, x := range g {
								logical += x[1]
							}
							for _, x := range tsdb711Merge(g, coalesce) {
								off, n := x[0], x[1]
								if off < 0 || n <= 0 || off+n > int64(len(raw)) {
									t.Fatal("trace range")
								}
								scheduled += n
								numRanges++
								var got []byte
								var hit bool
								if policy != "page" {
									got, hit = rangeCache.get(x)
								}
								if !hit {
									if cache.pages == nil {
										sha, total, pages := tsdb675Directory(t, r, int64(len(body)))
										if sha != wantSHA || total != int64(len(raw)) {
											t.Fatal("directory identity")
										}
										cache.pages = pages
										cache.app += 52 + int64(len(pages)*65)
									}
									for pi, p := range cache.pages {
										if p.off >= off+n || p.off+p.raw <= off {
											continue
										}
										var plain []byte
										if policy == "slice" {
											plain = decoder.page(t, r, p)
											cache.app += p.stored
											cache.misses++
										} else {
											plain = cache.page(t, r, pi)
										}
										got = append(got, plain[max(int64(0), off-p.off):min(p.raw, off+n-p.off)]...)
									}
								}
								if !bytes.Equal(got, raw[off:off+n]) {
									t.Fatal("exact original selected query bytes", q, profile, label)
								}
								if !hit && policy != "page" {
									rangeCache.put(x, got)
								}
								if rangeCache.used > rangeCache.max || rangeCache.l.Len() > 2048 || cache.bytes+rangeCache.used > 2<<20 || len(cache.entries) > cache.limit {
									t.Fatal("bounded cache")
								}
							}
						}
						r.close()
					}
					runtime.ReadMemStats(&b)
					t.Logf("tsdb714 mode=%s policy=%s rep=%d coalesce=%v profile=%s queries=%d results=%d logical=%d scheduled=%d ranges=%d archive=%d app=%d physical=%d calls=%d hits=%d misses=%d evictions=%d page_charged=%d slice_charged=%d slice_hits=%d slice_miss=%d slice_evict=%d scratch=%d cpu=%s wall=%s alloc=%d", label, policy, rep, coalesce, profile, nquery, numResults, logical, scheduled, numRanges, st.ArchiveBytes, cache.app, counter.bytes.Load(), counter.calls.Load(), cache.hits, cache.misses, cache.evicts, cache.high, rangeCache.high, rangeCache.hits, rangeCache.misses, rangeCache.evicts, decoder.retained(), tsdb675CPU()-at, time.Since(start), b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
		sn.a.f = counter.r
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
