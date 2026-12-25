package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type key629 struct{ archive, block int }
type event629 struct {
	k      key629
	raw    int64
	stored int64
	sum    [32]byte
}
type cache629 struct {
	lru                         []event629
	held, peak, decoded, stored int64
	hits, misses                int
}

func (c *cache629) read(e event629, budget int64) {
	idx := slices.IndexFunc(c.lru, func(v event629) bool { return v.k == e.k })
	if idx >= 0 {
		c.hits++
		v := c.lru[idx]
		c.lru = append(slices.Delete(c.lru, idx, idx+1), v)
		return
	}
	c.misses++
	c.decoded += e.raw
	c.stored += e.stored
	if e.raw > budget {
		return
	}
	count := 0
	for _, x := range c.lru {
		if x.k.archive == e.k.archive {
			count++
		}
	}
	if count >= archiveCacheBlocks {
		idx = slices.IndexFunc(c.lru, func(v event629) bool { return v.k.archive == e.k.archive })
		c.held -= c.lru[idx].raw
		c.lru = slices.Delete(c.lru, idx, idx+1)
	}
	for c.held+e.raw > budget && len(c.lru) > 0 {
		c.held -= c.lru[0].raw
		c.lru = slices.Delete(c.lru, 0, 1)
	}
	c.lru = append(c.lru, e)
	c.held += e.raw
	c.peak = max(c.peak, c.held)
}
func TestBacklogArchiveAggregateCache629(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var paths, ids []string
	versions := []string{"2.0.9", "2.0.10", "2.1.1", "2.1.4", "3.9.10", "4.0.8", "4.3.2", "4.3.3"}
	dir := t.TempDir()
	var total int64
	for _, v := range versions {
		f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_629_TS"), v+".tgz"))
		if e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		r := tar.NewReader(gz)
		prefix := "release/" + v + "/"
		var logical int64
		var count int
		for {
			h, e := r.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA || h.Size < 1024 || h.Size > 8<<20 || logical+h.Size > 14<<20 {
				continue
			}
			body, e := io.ReadAll(r)
			if e != nil || int64(len(body)) != h.Size {
				t.Fatal("exact original corpus", e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: h.Size, overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", prefix+strings.TrimPrefix(h.Name, "package/"), ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			logical += h.Size
			count++
		}
		gz.Close()
		f.Close()
		if logical < 4<<20 {
			t.Fatal("archive source scale", logical)
		}
		entries, e := s.captureSnapshotEntries("b", strings.TrimSuffix(prefix, "/"))
		if e != nil || len(entries) != count {
			t.Fatal("native snapshot", e, len(entries), count)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: strings.TrimSuffix(prefix, "/"), Entries: entries}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(dir, v+".tar")
		f, e = os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		st, e := writeArchive(s, nil, []archiveRoot{{Kind: "snapshot", ID: d.SnapshotID}}, f, archiveOptions{codec: archGzip, workers: 1})
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		paths = append(paths, path)
		ids = append(ids, st.ID)
		total += logical
	}
	vr, e := verifyArchives(paths)
	if e != nil || len(vr) != len(ids) {
		t.Fatal("complete native archive verify", e)
	}
	for i, x := range vr {
		if x.ID != ids[i] {
			t.Fatal("archive ID changed")
		}
	}
	view, e := openBundles(paths, false)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(view)
	var events []event629
	var per [][]event629
	seen := map[key629]bool{}
	for i, a := range view.bundles.archives {
		a.cache = nil
		per = append(per, nil)
		for k := 0; k < a.content; k++ {
			var sum [32]byte
			copy(sum[:], a.rec(k)[:32])
			found := false
			for j, b := range view.bundles.archives {
				n, ok := b.find(&sum)
				if !ok {
					continue
				}
				if j != i {
					found = true
					break
				}
				at := b.blockOf(n)
				key := key629{i, at}
				if !seen[key] {
					seen[key] = true
					r := b.blocks[at]
					ev := event629{k: key, raw: r.raw, stored: r.stored, sum: sum}
					per[i] = append(per[i], ev)
					events = append(events, ev)
				}
				found = true
				break
			}
			if !found {
				t.Fatal("native content record resolution")
			}
		}
	}
	if len(events) < 8 {
		t.Fatal("insufficient actual unique selected blocks", len(events))
	}
	t.Logf("native archive inventory archives=%d actual_logical_bytes=%d accessible_content_blocks=%d", len(per), total, len(events))
	var hot []event629
	for i := max(0, len(per)-2); i < len(per); i++ {
		hot = append(hot, per[i]...)
	}
	if len(hot) == 0 {
		t.Fatal("no current hot blocks")
	}
	for _, case1 := range []string{"broad", "hot-shift", "scan-then-hot"} {
		t.Run(case1, func(t *testing.T) {
			for _, a := range view.bundles.archives {
				a.cache = nil
			}
			var workload []event629
			switch case1 {
			case "broad":
				for i := 0; i < 4; i++ {
					workload = append(workload, events...)
				}
			case "hot-shift":
				workload = append(workload, events...)
				for i := 0; i < 12; i++ {
					workload = append(workload, hot...)
					workload = append(workload, events[i%len(events)])
				}
			case "scan-then-hot":
				for i := 0; i < 4; i++ {
					workload = append(workload, hot...)
					workload = append(workload, events...)
					workload = append(workload, hot...)
				}
			}
			var actual cache629
			for _, ev := range workload {
				a := view.bundles.archives[ev.k.archive]
				hit := slices.ContainsFunc(a.cache, func(x *archiveDecoded) bool { return x.block == ev.k.block })
				out, ok, e := view.bundles.record(ev.sum)
				if e != nil || !ok || sha256.Sum256(out) != ev.sum {
					t.Fatal("exact native archive content read", e)
				}
				if hit {
					actual.hits++
				} else {
					actual.misses++
					actual.decoded += ev.raw
					actual.stored += ev.stored
				}
				actual.held = 0
				for _, b := range view.bundles.archives {
					for _, d := range b.cache {
						actual.held += int64(len(d.data))
					}
				}
				actual.peak = max(actual.peak, actual.held)
			}
			native := cache629{}
			for _, ev := range workload {
				native.read(ev, 1<<60)
			}
			if native.hits != actual.hits || native.misses != actual.misses || native.decoded != actual.decoded || native.peak != actual.peak {
				t.Fatal("exact native LRU trace disagreement", native.hits, actual.hits, native.misses, actual.misses, native.decoded, actual.decoded, native.peak, actual.peak)
			}
			t.Logf("native actual mode=%s requests=%d hits=%d misses=%d decoded=%d stored=%d peak_raw_cache=%d", case1, len(workload), actual.hits, actual.misses, actual.decoded, actual.stored, actual.peak)
			for _, budget := range []int64{16 << 20, 32 << 20, 64 << 20, 128 << 20} {
				m := cache629{}
				for _, ev := range workload {
					m.read(ev, budget)
				}
				t.Logf("modeled aggregate mode=%s budget=%d hits=%d misses=%d decoded=%d stored=%d peak_raw_cache=%d", case1, budget, m.hits, m.misses, m.decoded, m.stored, m.peak)
			}
		})
	}
	deep, e := s.Verify(true)
	if e != nil || !deep.OK() {
		t.Fatal("original source store deep", e, deep.Issues)
	}
}
