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

func TestBacklogSST252NativeCache(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_248_ROOT")
	for _, path := range []string{filepath.Join(root, "sst117/fixtures/snappy-logs.sst"), filepath.Join(os.Getenv("ZEROS3_BACKLOG_249_EXTRA"), "snappy-source4k.sst")} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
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
			ent, e := seal199Put(s, "b", "s", raw, "application/octet-stream", nil)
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
			rep, e := b.encodeStructured(r, int64(len(raw)), repKindSST)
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
			b.env.Cache = newRepReadCache(64 << 20)
			c := b.env.call(id, rep, 1, nil, io.Discard)
			x, e := repSCsstParsed(c)
			if e != nil || x.compact == nil {
				t.Fatal("actual native compact cache", e)
			}
			x2, e := repSCsstParsed(c)
			if e != nil || x != x2 {
				t.Fatal("derived cache identity", e)
			}
			totalRaw, e := repSCsstRaw(c)
			if e != nil {
				t.Fatal(e)
			}
			b.env.Cache.mu.Lock()
			cost := b.env.Cache.derived[id].cost
			b.env.Cache.mu.Unlock()
			if cost != x.retained(len(totalRaw)) {
				t.Fatal("actual cache charge", cost, x.retained(len(totalRaw)))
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
						if _, e := repSCsstRangeTo(c, &out, off, n); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
							t.Errorf("exact range %v", e)
							return
						}
					}
				}()
			}
			wg.Wait()
			t.Logf("native table=%s blocks=%d cache_cost=%d", filepath.Base(path), len(x.rec.Blocks), cost)
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
