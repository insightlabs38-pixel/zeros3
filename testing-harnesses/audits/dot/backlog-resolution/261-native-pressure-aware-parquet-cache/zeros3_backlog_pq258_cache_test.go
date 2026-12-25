package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogPQ258NativeCache(t *testing.T) {
	for _, name := range []string{"wide-1024-stats.parquet", "wide-1024-nostats.parquet"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_245_WIDE"), name))
			if e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := seal199Put(s, "b", "p", raw, "application/octet-stream", nil)
			if e != nil {
				t.Fatal(e)
			}
			man, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			r := s.newManifestReaderAt(man)
			defer r.close()
			b := s.newRepBuilder(int64(len(raw)), nil, nil)
			defer b.close()
			b.sink.Abort()
			b.src.mem = make(map[[32]byte][]byte)
			b.sink = b.newSink()
			rep, e := b.encodeStructured(r, int64(len(raw)), repKindParquet)
			if e != nil {
				t.Fatal(e)
			}
			id, e := b.finishRep(rep)
			if e != nil {
				t.Fatal(e)
			}
			if e = b.flush(); e != nil {
				t.Fatal(e)
			}
			if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
				t.Fatal(e)
			}
			b.env.Cache = newRepReadCache(8 << 20)
			c := b.env.call(id, rep, 1, nil, io.Discard)
			var first bytes.Buffer
			if _, e := repSCParquetRangeTo(c, &first, 0, 4096); e != nil || !bytes.Equal(first.Bytes(), raw[:4096]) {
				t.Fatal("first native partial", e)
			}
			stock, e := repSCparquetParse(c, false, 0, 0)
			if e != nil || stock.retained(len(c.Rep.Recipe)) <= b.env.Cache.max/4 {
				t.Fatal("actual wide entry should exceed existing per-entry cap", e)
			}
			x, e := repSCparquetParsed(c)
			if e != nil || x.compact == nil {
				t.Fatal("actual compact derived native reader", e)
			}
			y, e := repSCparquetParsed(c)
			if e != nil || x != y {
				t.Fatal("native cache identity", e)
			}
			b.env.Cache.mu.Lock()
			cost := b.env.Cache.derived[id].cost
			b.env.Cache.mu.Unlock()
			if cost != x.retained(len(c.Rep.Recipe)) {
				t.Fatal("actual cache cost", cost, x.retained(len(c.Rep.Recipe)))
			}
			var wg sync.WaitGroup
			for worker := 0; worker < 2; worker++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					src := s.newRepSource(b.descs, nil)
					src.mem = b.src.mem
					defer src.close()
					env := *b.env
					env.Src = src
					c := env.call(id, rep, 1, nil, io.Discard)
					for _, off := range []int64{0, int64(len(raw)) / 2, int64(len(raw)) - 4096} {
						n := min(4096, int64(len(raw))-off)
						var out bytes.Buffer
						if _, e := repSCParquetRangeTo(c, &out, off, n); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
							t.Errorf("exact native range %v", e)
							return
						}
					}
				}()
			}
			wg.Wait()
			var full bytes.Buffer
			if _, e := repSCParquetRangeTo(c, &full, 0, int64(len(raw))); e != nil || !bytes.Equal(full.Bytes(), raw) {
				t.Fatal("whole after partial", e)
			}
			if y, e := repSCparquetParsed(c); e != nil || y != x || y.compact == nil {
				t.Fatal("compact cache after whole", e)
			}
			b.env.Cache = newRepReadCache(64 << 20)
			c = b.env.call(id, rep, 1, nil, io.Discard)
			full.Reset()
			if _, e := repSCParquetRangeTo(c, &full, 0, int64(len(raw))); e != nil || !bytes.Equal(full.Bytes(), raw) {
				t.Fatal("whole first", e)
			}
			if y, e := repSCparquetParsed(c); e != nil || y.compact != nil {
				t.Fatal("whole-first native cache policy", e)
			}
			b.env.Cache = newRepReadCache(repReadCacheBytes)
			c = b.env.call(id, rep, 1, nil, io.Discard)
			first.Reset()
			if _, e := repSCParquetRangeTo(c, &first, 0, 4096); e != nil || !bytes.Equal(first.Bytes(), raw[:4096]) {
				t.Fatal("ample cache partial", e)
			}
			if y, e := repSCparquetParsed(c); e != nil || y.compact != nil {
				t.Fatal("ample headroom must keep wide", e)
			}

			t.Logf("family=%s compact_rows=%d native_cache_cost=%d", name, x.segCount(), cost)
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
