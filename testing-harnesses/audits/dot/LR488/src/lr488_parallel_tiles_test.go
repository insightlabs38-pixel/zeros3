package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestLR488ParallelTiles(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, rich := range []bool{false, true} {
		t.Run(fmt.Sprint("rich=", rich), func(t *testing.T) {
			const n = 2400
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make([][]byte, n)
			keys := make([]string, n)
			for i := range n {
				keys[i] = fmt.Sprintf("tenant-%d/item-%06d", i%4, i/4)
				width := 1024
				if i%3 == 0 {
					width = 4096
				}
				var meta map[string]string
				if rich {
					meta = map[string]string{"note": string(bytes.Repeat([]byte("history-tile note "), 35))}
					if i%7 == 0 {
						_, e = s.PutObject("b", keys[i], df72Text(9000+i, width), "text/plain", meta)
						mustOK(t, e)
					}
				}
				want[i] = df72Text(6000+i, width)
				_, e = s.PutObject("b", keys[i], want[i], "text/plain", meta)
				mustOK(t, e)
				if (i+1)%800 == 0 {
					s.sealSegments()
				}
			}
			mustOK(t, s.Close())
			lr473ClusterMetadata.Store(true)
			defer lr473ClusterMetadata.Store(false)
			lr484Tile.Store(4)
			defer lr484Tile.Store(0)
			lr485ByteTiles.Store(true)
			defer lr485ByteTiles.Store(false)
			lr487ArenaMode.Store(2)
			defer lr487ArenaMode.Store(0)
			defer lr488Parallel.Store(false)
			for pair := range 4 {
				var base []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					lr488Parallel.Store(mode == 1)
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					res, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, Compress: true})
					dt := time.Since(start)
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if res.PacksWritten == 0 {
						t.Fatal("writer did not run")
					}
					st, e := OpenStore(dir)
					mustOK(t, e)
					v, e := st.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("pack verification")
					}
					pids := []string{}
					for _, p := range st.packSnap().packs {
						pids = append(pids, filepath.Base(p.path))
					}
					slices.Sort(pids)
					if slot == 0 {
						base = pids
					} else if !slices.Equal(base, pids) {
						t.Fatal("arena changed file bytes", base, pids)
					}
					for i := 0; i < n; i += 19 {
						_, d, e := st.GetObject("b", keys[i])
						mustOK(t, e)
						if !bytes.Equal(d, want[i]) {
							t.Fatal("visible bytes changed", i)
						}
					}
					mustOK(t, st.Close())
					t.Logf("LR488 rich=%t mode=%d pair=%d ns=%d alloc=%d record_copies=%d packs=%d", rich, mode, pair, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, res.RecordsCopied, res.PacksWritten)
				}
			}
		})
	}
}
