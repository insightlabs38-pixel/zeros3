package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma1029Mode, ma1029PackCalls, ma1029PackBytes atomic.Int64

func TestMA1029SpliceRanges(t *testing.T) {
	for _, kind := range []string{"nested", "many"} {
		t.Run(kind, func(t *testing.T) {
			var data []byte
			if kind == "nested" {
				archive, e := os.ReadFile("../../ma849/archives/jq-1.6.tar.gz")
				mustOK(t, e)
				jar := b10Zip(t, "app/resources", b5Text(27, 128<<10), "info", b5Text(82, 35<<10))
				data = b10Tar(t, "source.tar.gz", archive, "lib/resources.jar", jar, "README.txt", b5Text(3, 40<<10))
			} else {
				var args []any
				for i := range 48 {
					args = append(args, fmt.Sprintf("archive-%03d.gz", i), b10Gzip(t, b5Text(uint64(i+1), 48<<10), 6))
					args = append(args, fmt.Sprintf("stream-%03d.txt", i), b5Text(uint64(i+77), 4097))
				}
				data = b10Tar(t, args...)
			}
			l := newAuthLab(t)
			env, root, can, st := b10SpliceEnv(t, l, "outer", data, false)
			if st.Children < 2 {
				t.Fatal("fixture did not materialize native child spans")
			}
			m, ok := env.Src.(*storeRepSource)
			if !ok {
				t.Fatal("unexpected native source")
			}
			mustOK(t, l.s.repStageMem(root, m.mem))
			canonical, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
			mustOK(t, e)
			id, e := g1Pin(l.s, canonical)
			mustOK(t, e)
			if id != can.SHA {
				t.Fatal("canonical identity differs")
			}
			mustOK(t, l.s.ensureFeature(agFeature))
			rec := &authRecord{SHA: sha256.Sum256(data), Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: id, Size: can.Size}}, Sketch: make([]uint64, 16)}
			_, _, e = l.s.authProve(rec, 8)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(rec))
			_, e = l.s.finishAuthorityArchive(t.Context(), 0)
			mustOK(t, e)
			l.close()
			_, packs, _ := fb13Allocation(t, l.dir)
			if packs == 0 {
				t.Fatal("native pack required")
			}
			l.open()

			read := gf2SignedReader(t, l)
			modes := []int64{0, 1, 2, 4, 7, 8}
			for _, a := range modes {
				ma1029Mode.Store(a)
				l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
				if got := read("outer", 0, 0); !bytes.Equal(got, data) {
					t.Fatal("complete split representation differs")
				}
			}
			for round := range 3 {
				for j := range modes {
					arm := modes[(j+round)%len(modes)]
					ma1029Mode.Store(arm)
					for _, fresh := range []bool{false, true} {
						for _, n := range []int{100, 4096, min(64<<10, len(data)/2)} {
							g := rand.New(rand.NewPCG(13, uint64(n)))
							l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
							if !fresh {
								if got := read("outer", 0, n); !bytes.Equal(got, data[:n]) {
									t.Fatal("warm range differs")
								}
							}
							var a, b runtime.MemStats
							runtime.GC()
							runtime.ReadMemStats(&a)
							base := l.s.rep.rangeReads.Load()
							c0, p0 := ma1029PackCalls.Load(), ma1029PackBytes.Load()
							start := time.Now()
							for i := range 6 {
								off := g.IntN(len(data) - n + 1)
								if i%3 == 0 {
									off = (len(data) - n) * i / 6
								}
								if fresh {
									l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
								}
								if got := read("outer", off, n); !bytes.Equal(got, data[off:off+n]) {
									t.Fatal("signed splice bytes differ")
								}
							}
							wall := time.Since(start)
							runtime.ReadMemStats(&b)
							if l.s.rep.rangeReads.Load() != base+6 {
								t.Fatal("native route missing")
							}
							t.Logf("MA1029 fixture=%s fresh=%v n=%d arm=%d round=%d B=%d N=%d wall=%d children=%d pack_calls=%d pack_bytes=%d", kind, fresh, n, arm, round, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, wall.Nanoseconds(), st.Children, ma1029PackCalls.Load()-c0, ma1029PackBytes.Load()-p0)
						}
					}
				}
			}
		})
	}
	ma1029Mode.Store(0)
}
