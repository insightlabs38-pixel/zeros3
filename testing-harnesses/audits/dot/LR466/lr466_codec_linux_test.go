package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestLR466CompressedRangePrice(t *testing.T) {
	g1CDCSpecific(t, "layout")
	src, e := os.ReadFile("zeros3.go")
	mustOK(t, e)
	for _, name := range []string{"source", "mixed"} {
		t.Run(name, func(t *testing.T) {
			const width = 320 << 10
			want := map[string][]byte{}
			keys := make([]string, 12)
			for i := range keys {
				keys[i] = fmt.Sprintf("k-%02d", i)
				if name == "mixed" && i%3 == 0 {
					want[keys[i]] = b4Body(i, width)
				} else {
					want[keys[i]] = src[i*width : (i+1)*width]
				}
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			b5PutAll(t, s, want)
			s.sealSegments()
			mustOK(t, s.Close())
			modes := []struct {
				name string
				log  uint8
			}{{"raw", 0}, {"deflate", 0}, {"block16", 14}, {"block32", 15}}
			stores := make([]*Store, len(modes))
			for i, m := range modes {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				if i > 0 {
					b5Repack(t, dir, repackOptions{TargetBytes: 2 << 20, BlockLog: m.log})
				}
				rows, e := OpenStore(dir)
				mustOK(t, e)
				stores[i] = rows
				defer rows.Close()
				v, e := rows.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("deep verify", m.name)
				}
				p := rows.packSnap()
				var physical int64
				var blocked, coded int
				for _, pack := range p.packs {
					physical += pack.size
					coded += pack.deflated
				}
				for _, loc := range p.primaries() {
					if loc.codec == packCodecBlocked {
						blocked++
					}
				}
				if i > 0 && coded == 0 {
					t.Fatal("no real encoding", m.name)
				}
				if i > 1 && blocked == 0 {
					t.Fatal("no actual blocked records", m.name)
				}
				t.Logf("LR466-store lane=%s mode=%s bytes=%d packs=%d coded=%d blocked=%d", name, m.name, physical, len(p.packs), coded, blocked)
			}
			type request struct {
				key    string
				off, n int
			}
			rng := rand.New(rand.NewPCG(466, 7172))
			for _, span := range []int{4096, 65536, width} {
				probes := make([]request, 96)
				if span == width {
					probes = make([]request, 24)
				}
				for i := range probes {
					probes[i] = request{keys[rng.IntN(len(keys))], rng.IntN(width - span + 1), span}
				}
				for round := range 6 {
					for arm := range modes {
						mode := (round + arm) % len(modes)
						s := stores[mode]
						s.purgeReadCaches()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						for _, p := range probes {
							_, _, got, e := s.GetObjectRange("b", p.key, byteRange{int64(p.off), int64(p.off + p.n - 1)})
							if e != nil || !bytes.Equal(got, want[p.key][p.off:p.off+p.n]) {
								t.Fatal("inexact range", modes[mode].name, p, e)
							}
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						t.Logf("LR466-read lane=%s mode=%s span=%d round=%d n=%d ns=%d alloc=%d", name, modes[mode].name, span, round, len(probes), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
