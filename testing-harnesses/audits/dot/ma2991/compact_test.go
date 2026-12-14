package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA2991PackOrderedQueries(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df93-pack-order.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("native ext4 required")
	}
	defer ma2990Order.Store(0)
	defer ma2990CountOpens.Store(false)
	const n = 8192
	var signed int
	for _, lane := range []string{"clustered", "interleaved", "partial"} {
		t.Run(lane, func(t *testing.T) {
			root := filepath.Join(dir, lane)
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			key := func(i int) string { return fmt.Sprintf("k/%07d", i) }
			dst := genRandomBytes(991000, 480)
			rng := rand.New(rand.NewPCG(991001, 991028))
			perm := rng.Perm(n)
			partial := make([]int, n)
			idx := make([]int, 0, n/4)
			for j := range n {
				partial[j] = j
				if j%4 == 0 {
					idx = append(idx, j)
				}
			}
			rot := rng.Perm(len(idx))
			for j, k := range idx {
				partial[k] = idx[rot[j]]
			}
			for seq := range n {
				i := seq
				if lane == "interleaved" {
					i = perm[seq]
				} else if lane == "partial" {
					i = partial[seq]
				}
				body := genRandomBytes(int64(991002+i), 480)
				if i%31 == 0 {
					body = dst
				}
				_, e = s.PutObject("b", key(i), body, "application/octet-stream", nil)
				mustOK(t, e)
				if seq%128 == 127 {
					s.sealSegments()
				}
			}
			df89Snap(t, s, "b", "")
			df89Snap(t, s, "b", "")
			s.sealSegments()
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			f := df93Server(t, s)
			read := func() reachabilityQueryResponse {
				x, e := fetchReachability(f("b", key(0)))
				mustOK(t, e)
				return x
			}
			ma2990Order.Store(0)
			want := read()
			if len(want.Chunks) == 0 || want.Chunks[0].RootCount < 100 {
				t.Fatal("bad query fixture", want)
			}
			for m := int32(0); m < 4; m++ {
				which := m
				if m == 3 {
					which = 0
				}
				ma2990Order.Store(which)
				ma2990Opens.Store(0)
				ma2991Choices.Store(0)
				ma2990CountOpens.Store(true)
				x := read()
				ma2990CountOpens.Store(false)
				if !reflect.DeepEqual(x, want) {
					t.Fatal("counted query result changed")
				}
				opens := ma2990Opens.Load()
				if opens == 0 {
					t.Fatal("fixture did not read packed manifests")
				}
				pick := ma2991Choices.Load()
				if m == 2 && (lane == "clustered" && pick != 0 || lane == "interleaved" && pick != 1) {
					t.Fatal("locality guard classification changed", lane, pick, opens)
				}
				t.Logf("MA2991 opens lane=%s arm=%d count=%d choices=%d", lane, m, opens, pick)
			}
			for p := range 8 {
				for o := range 4 {
					m := (p + o) % 4
					which := m
					if m == 3 {
						which = 0
					}
					ma2990Order.Store(int32(which))
					runtime.GC()
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					w, c := time.Now(), df72CPU()
					x := read()
					wall, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&a)
					if !reflect.DeepEqual(x, want) {
						t.Fatal("timed query result changed", lane, m)
					}
					t.Logf("MA2991 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d", lane, p, m, cpu.Nanoseconds(), wall.Nanoseconds(), a.TotalAlloc-b.TotalAlloc, a.Mallocs-b.Mallocs)
					signed++
				}
			}
		})
	}
	t.Logf("MA2991 complete signed=%d", signed)
}
func TestMA2991CandidateOracle(t *testing.T) {
	defer ma2990Order.Store(0)
	ma2990Order.Store(1)
	t.Run("offset_order", TestDF93ReachabilityMatchesOracle)
	ma2990Order.Store(2)
	t.Run("guarded_order", TestDF93ReachabilityMatchesOracle)
	t.Run("concurrent", TestDF93ReachabilityConcurrent)
}
