package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2987OrdinalRoster(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df93-ordinal-roster.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("native ext4 required")
	}
	defer ma2985UseOrdinals.Store(false)
	var signed int
	for _, cfg := range []struct{ n, ns int }{{12000, 0}, {20000, 8}} {
		t.Run(fmt.Sprintf("%d/%d", cfg.n, cfg.ns), func(t *testing.T) {
			root := filepath.Join(dir, fmt.Sprintf("set-%d", cfg.n))
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			key := func(i int) string { return fmt.Sprintf("k/%07d", i) }
			shared := genRandomBytes(981001, 480)
			for i := range cfg.n {
				b := genRandomBytes(int64(981002+i), 480)
				if i%31 == 0 {
					b = shared
				}
				if i == cfg.n-1 {
					b = genRandomBytes(int64(993002+i), 3<<20)
				}
				_, e := s.PutObject("b", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
			}
			for z := range cfg.ns {
				for j := 0; j < 16; j++ {
					i := 32 + j + z*67
					b := genRandomBytes(int64(9819000+i), 517)
					_, e := s.PutObject("b", key(i), b, "application/octet-stream", nil)
					mustOK(t, e)
				}
				df89Snap(t, s, "b", "")
			}
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			f := df93Server(t, s)
			ks := []string{key(0), key(cfg.n - 1)}
			ref := make([]reachabilityQueryResponse, len(ks))
			for j, k := range ks {
				ref[j], e = fetchReachability(f("b", k))
				mustOK(t, e)
				if len(ref[j].Chunks) == 0 {
					t.Fatal("empty query fixture")
				}
			}
			if len(ref[1].Chunks) < 8 {
				t.Fatal("wide query did not have distinct chunks", len(ref[1].Chunks))
			}
			if ref[0].Chunks[0].RootCount <= ref[1].Chunks[0].RootCount {
				t.Fatal("shared control did not share more roots")
			}
			for p := range 6 {
				for o := range 3 {
					m := (p + o) % 3
					ma2985UseOrdinals.Store(m == 1)
					for j, k := range ks {
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						w, c := time.Now(), df72CPU()
						x, e := fetchReachability(f("b", k))
						wall, cpu := time.Since(w), df72CPU()-c
						runtime.ReadMemStats(&after)
						mustOK(t, e)
						if !reflect.DeepEqual(x, ref[j]) {
							t.Fatalf("query changed n=%d arm=%d key=%s", cfg.n, m, k)
						}
						signed++
						t.Logf("MA2987 n=%d lane=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d roots=%d", cfg.n, j, p, m, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, x.Chunks[0].RootCount)
					}
				}
			}
			ma2985UseOrdinals.Store(false)
		})
	}
	t.Logf("MA2987 complete signed=%d", signed)
}
func TestMA2987CandidateOracle(t *testing.T) {
	ma2985UseOrdinals.Store(true)
	defer ma2985UseOrdinals.Store(false)
	t.Run("layout_and_damage", TestDF93ReachabilityMatchesOracle)
	t.Run("direct", TestDF93ReachabilityQueryDirect)
	t.Run("concurrent", TestDF93ReachabilityConcurrent)
}
