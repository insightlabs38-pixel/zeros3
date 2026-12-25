package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Test-only reference switch, existing raw tag; no change to native decoder.
var backlogZS280Reach int64

func TestBacklogZstd280BoundedRank(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_235_ROOT")
	for _, name := range []string{"source-default.zst", "source-race-1024.zst"} {
		raw, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		rng := rand.New(rand.NewPCG(280, 7))
		ranges := make([]int64, 12)
		for i := range ranges {
			ranges[i] = int64(len(raw))/2 + rng.Int64N(int64(len(raw))/2-4096)
		}
		for _, reach := range []int64{0, 1 << 20, 256 << 10} {
			t.Run(fmt.Sprintf("%s/%d", name, reach), func(t *testing.T) {
				backlogZS280Reach = reach
				defer func() { backlogZS280Reach = 0 }()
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
				started := time.Now()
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
				encode := time.Since(started)
				if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
					t.Fatal("whole proof", e)
				}
				var rawComponents, estimated int64
				for _, data := range b.src.mem {
					rawComponents += int64(len(data))
					estimated += packPriceLen(data) + packRecordBytes
				}
				b.env.Cache = newRepReadCache(8 << 20)
				c := b.env.call(id, rep, 1, nil, io.Discard)
				sk, e := repSeekerOf(c)
				if e != nil || sk == nil {
					t.Fatal(e)
				}
				z, ok := sk.(*zsSeek)
				if !ok {
					t.Fatal("native seeker")
				}
				var reachValues []int64
				for _, n := range z.reach {
					if n >= 0 {
						reachValues = append(reachValues, n)
					}
				}
				if len(reachValues) == 0 {
					t.Fatal("native reach table missing")
				}
				slices.Sort(reachValues)
				t.Logf("family=%s bound=%d components=%d component_raw=%d estimated_packed=%d stored_recipe=%d encode=%s reach_p95=%d reach_max=%d", name, reach, len(b.src.mem), rawComponents, estimated, len(rep.Recipe), encode, reachValues[len(reachValues)*95/100], reachValues[len(reachValues)-1])
				for trial := 0; trial < 2; trial++ {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					tr := c.codecTrace()
					before := *tr
					for _, off := range ranges {
						var out bytes.Buffer
						if e = z.readRange(c, off, 4096, &out); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
							t.Fatal("native range proof", off, e)
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("family=%s bound=%d trial=%d wall=%s alloc=%d plain_fetched=%d unit_bytes=%d restarts=%d", name, reach, trial, wall, b.TotalAlloc-a.TotalAlloc, tr.PlainBytes-before.PlainBytes, tr.UnitBytes-before.UnitBytes, tr.Restarts-before.Restarts)
				}
			})
		}
	}
}
