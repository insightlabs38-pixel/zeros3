package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestLR489WriterCost(t *testing.T) {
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
			for pair := range 6 {
				type format struct {
					stored, logical uint32
					codec           byte
				}
				base := map[[32]byte]format{}
				var baseBytes int64
				for slot := range 3 {
					mode := (pair + slot) % 3
					lr473ClusterMetadata.Store(mode > 0)
					lr488Parallel.Store(mode == 2)
					lr485ByteTiles.Store(mode == 2)
					lr484Tile.Store(0)
					if mode == 2 {
						lr484Tile.Store(4)
					}
					stage0 := lr489StageNS.Load()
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
					var bytesN int64
					for _, p := range st.packSnap().packs {
						bytesN += p.size
						_, entries, e := loadPackFile(p.path)
						mustOK(t, e)
						for _, en := range entries {
							f := format{en.stored, en.logical, en.codec}
							if slot == 0 {
								base[en.sha] = f
							} else if old, ok := base[en.sha]; !ok || f != old {
								t.Fatal("stored record encoding changed", en.sha, f, old)
							}
						}
					}
					if slot == 0 {
						baseBytes = bytesN
					} else if baseBytes != bytesN {
						t.Fatal("physical pack size changed", bytesN, baseBytes)
					}
					for i := 0; i < n; i += 19 {
						_, d, e := st.GetObject("b", keys[i])
						mustOK(t, e)
						if !bytes.Equal(d, want[i]) {
							t.Fatal("visible bytes changed", i)
						}
					}
					mustOK(t, st.Close())
					t.Logf("LR489 rich=%t mode=%d pair=%d ns=%d stage_ns=%d alloc=%d record_copies=%d packs=%d", rich, mode, pair, dt.Nanoseconds(), lr489StageNS.Load()-stage0, b.TotalAlloc-a.TotalAlloc, res.RecordsCopied, res.PacksWritten)
				}
			}
		})
	}
}
