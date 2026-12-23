package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogEntropy238Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_235_ROOT")
	for _, name := range []string{"source-default.zst", "source-4096.zst", "source-1024.zst", "source-race-1024.zst"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, name))
			if e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.repEnsure()
			b := s.newRepBuilder(int64(len(raw)), nil, nil)
			defer b.close()
			b.sink.Abort()
			b.src.mem = make(map[[32]byte][]byte)
			b.sink = b.newSink()
			b.depth = 1
			b.seek = true
			b.canon = &repCanon{}
			defer b.canon.close()
			rep, e := b.encodeZstd(bytes.NewReader(raw), int64(len(raw)))
			if e != nil {
				t.Fatal("native encode", e)
			}
			id, e := b.finishRep(rep)
			if e != nil {
				t.Fatal(e)
			}
			if e = b.flush(); e != nil {
				t.Fatal(e)
			}
			if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
				t.Fatal("whole proof", e)
			}
			b.env.Cache = newRepReadCache(8 << 20)
			c := b.env.call(id, rep, 1, nil, io.Discard)
			sk, e := repSeekerOf(c)
			if e != nil || sk == nil {
				t.Fatal("native seeker", e)
			}
			z, ok := sk.(*zsSeek)
			if !ok {
				t.Fatal("native zstd seeker")
			}
			cached, e := repSeekerOf(c)
			if e != nil || cached != sk {
				t.Fatal("seeker cache identity", e)
			}
			b.env.Cache.mu.Lock()
			charge := b.env.Cache.derived[id].cost
			b.env.Cache.mu.Unlock()
			if charge != z.cost {
				t.Fatal("derived cache cost", charge, z.cost)
			}
			var blocks, keys, indexBytes int
			for fi := range z.s.Frames {
				f := &z.s.Frames[fi]
				blocks += len(f.Blocks)
				ix := z.origins[fi]
				if i := zsOriginIndex(f); !reflect.DeepEqual(ix, i) {
					t.Fatal("native index constructor")
				}
				if ix != nil {
					keys++
					indexBytes += 32 * len(ix)
					for q := 0; q <= len(f.Blocks); q++ {
						want := zs235Linear(f.Blocks, q)
						if got := zsOriginBefore(ix, q); got != [4]int(want) {
							t.Fatal("origin mismatch", q)
						}
					}
				}
			}
			if blocks >= 1024 && keys == 0 {
				t.Fatal("expected eligible frame")
			}
			if blocks < 1024 && keys != 0 {
				t.Fatal("small frame allocated index")
			}
			t.Logf("family=%s blocks=%d indexed_frames=%d index_bytes=%d cache_cost=%d id=%x", name, blocks, keys, indexBytes, z.cost, id)
			// Independent stock scan is still the native fallback; no modified decoding.
			old := *z
			old.origins = nil
			rng := rand.New(rand.NewPCG(238, 51))
			var queries []zsSeg
			for _, sg := range z.segs {
				if sg.block >= 0 && sg.off >= int64(len(raw))/2 {
					queries = append(queries, sg)
				}
			}
			if len(queries) == 0 {
				t.Fatal("no late blocks")
			}
			qs := make([]zsSeg, 128)
			for i := range qs {
				qs[i] = queries[rng.IntN(len(queries))]
			}
			for _, q := range qs {
				a, e := old.state(c, q)
				if e != nil {
					t.Fatal(e)
				}
				b, e := z.state(c, q)
				if e != nil || !reflect.DeepEqual(a, b) {
					t.Fatal("complete state differs", e)
				}
			}
			// Actual bounded compressed-byte ranges, both across and within blocks.
			for i := 0; i < 12; i++ {
				q := qs[i]
				off := q.off
				if i%2 == 1 {
					off += q.n / 2
				}
				n := min(4096, int64(len(raw))-off)
				for _, k := range []*zsSeek{&old, z} {
					var out bytes.Buffer
					if e = k.readRange(c, off, n, &out); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
						t.Fatal("exact native range", off, n, e)
					}
				}
			}
			// Time actual late-read replay, not just the isolated state lookup.
			for trial := 0; trial < 4; trial++ {
				for _, indexed := range []bool{trial%2 == 1, trial%2 == 0} {
					k := &old
					if indexed {
						k = z
					}
					at := time.Now()
					for i := 0; i < 12; i++ {
						q := qs[i]
						off := q.off
						if i%2 == 1 {
							off += q.n / 2
						}
						n := min(4096, int64(len(raw))-off)
						var out bytes.Buffer
						if e = k.readRange(c, off, n, &out); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
							t.Fatal("timed exact range", off, n, e)
						}
					}
					t.Logf("family=%s indexed=%t rep=%d range_count=12 wall=%s", name, indexed, trial, time.Since(at))
				}
			}
			// Immutable retained seeker remains usable for separate concurrent calls,
			// even after the derived cache drops its reference.
			b.env.Cache.purge()
			var wg sync.WaitGroup
			for worker := 0; worker < 2; worker++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					// Real read requests each own their source cursors and codec counters.
					// Only the immutable seeker, memory components, Body ReaderAt
					// and the cache are shared.
					src := s.newRepSource(b.descs, nil)
					src.mem = b.src.mem
					defer src.close()
					env := *b.env
					env.Src = src
					cc := env.call(id, rep, 1, nil, io.Discard)
					for i := 0; i < 4; i++ {
						q := qs[worker*4+i]
						off := q.off
						n := min(4096, int64(len(raw))-off)
						var out bytes.Buffer
						if e := z.readRange(cc, off, n, &out); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
							t.Errorf("concurrent range %d: %v", off, e)
							return
						}
					}
				}()
			}
			wg.Wait()
			for rep := 0; rep < 4; rep++ {
				for _, indexed := range []bool{rep%2 == 1, rep%2 == 0} {
					k := &old
					if indexed {
						k = z
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for _, q := range qs {
						v, e := k.state(c, q)
						if e != nil {
							t.Fatal(e)
						}
						runtime.KeepAlive(v)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("family=%s indexed=%t rep=%d states=%d wall=%s alloc=%d", name, indexed, rep, len(qs), wall, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
func TestBacklogEntropy238FallbackIndex(t *testing.T) {
	f := repZSFrameRec{Blocks: make([]repZSBlockRec, 2048)}
	f.Blocks[1023].Type = repZSBlockFallback
	if zsOriginIndex(&f) != nil {
		t.Fatal("fallback frame indexed")
	}
	f.Blocks[1023].Type = repZSBlockRaw
	if len(zsOriginIndex(&f)) != 32 {
		t.Fatal("valid frame index absent")
	}
}
