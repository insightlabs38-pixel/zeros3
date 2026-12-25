package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogZstd299EpochReuse(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_235_ROOT")
	for _, name := range []string{"source-default.zst", "source-race-1024.zst"} {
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
				t.Fatal("full native proof", e)
			}
			b.env.Cache = newRepReadCache(8 << 20)
			c := b.env.call(id, rep, 1, nil, io.Discard)
			sk, e := repSeekerOf(c)
			if e != nil || sk == nil {
				t.Fatal("native seek", e)
			}
			z, ok := sk.(*zsSeek)
			if !ok {
				t.Fatal("zstd seek")
			}
			var queries []zsSeg
			var models int
			for _, q := range z.segs {
				if q.block >= 0 && z.s.Frames[q.frame].Blocks[q.block].Model {
					models++
					if q.off >= int64(len(raw))/4 {
						queries = append(queries, q)
					}
				}
			}
			if len(queries) < 4 {
				t.Fatal("no representative native model-coded blocks", models)
			}
			r := rand.New(rand.NewPCG(279, 5))
			qs := make([]zsSeg, 12)
			for i := range qs {
				qs[i] = queries[r.IntN(len(queries))]
			}
			t.Logf("family=%s model_blocks=%d queries=%d", name, models, len(qs))
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 4; j++ {
					mode := (rep + j) % 4
					p := zs279Pool{mode: mode}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i, q := range qs {
						off := q.off
						if i%2 == 1 {
							off += q.n / 2
						}
						n := min(int64(4096), int64(len(raw))-off)
						var out bytes.Buffer
						if mode == 0 {
							e = z.readRange(c, off, n, &out)
						} else {
							e = z.readRange279(c, off, n, &out, &p)
						}
						if e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
							t.Fatal("exact native compressed range", mode, off, n, e)
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					runtime.KeepAlive(p.model)
					t.Logf("family=%s mode=%d rep=%d wall=%s allocated=%d objects=%d model_hits=%d misses=%d retained_max=%d", name, mode, rep, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, p.hits, p.misses, p.peak)
				}
			}
		})
	}
}
