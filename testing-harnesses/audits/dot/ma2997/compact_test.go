package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA2997DupeIdentity(t *testing.T) {
	groups := [][]int32{{0, 2, 4, 5, 6, 7, 8, 9}, {1, 2, 4}, {1, 3}, {0, 3}, {0, 1, 4}}
	source := func(i int) []int32 {
		if i < 0 {
			return groups[4]
		}
		return groups[i]
	}
	refs := []rootRef{{"historical", "b/k@v"}, {"historical", "b/k@v"}, {"historical", "b/k@v"}, {"current", "b/k"}, {"multipart", "u/part1"}, {"multipart", "u/part1"}, {"historical", "b/k@v"}}
	indices := []int{0, 1, 2, 3, -1, -1, 0}
	for _, own := range refs {
		wantC := make([]int, 10)
		wantE := make([]bool, 10)
		truth := map[rootRef]map[int32]bool{}
		c := ma2996Counter{own: own, counts: make([]int, 10), elsewhere: make([]bool, 10), first: make(map[rootRef]int), manifests: len(groups)}
		for a, r := range refs {
			h := source(indices[a])
			if truth[r] == nil {
				truth[r] = map[int32]bool{}
			}
			for _, j := range h {
				truth[r][j] = true
			}
			c.add(r, indices[a], h, source)
		}
		for i, w := range c.weights {
			for _, j := range groups[i] {
				c.counts[j] += w.n
				c.elsewhere[j] = c.elsewhere[j] || w.other
			}
		}
		for ref, group := range truth {
			for q := range group {
				wantC[q]++
				wantE[q] = wantE[q] || own != ref
			}
		}
		if !slices.Equal(wantC, c.counts) || !slices.Equal(wantE, c.elsewhere) {
			t.Fatal(own, c.counts, c.elsewhere, wantC, wantE)
		}
	}
	t.Log("MA2997 repeated identities exact")
}

func TestMA2997CandidateOracle(t *testing.T) {
	ma2996Stream.Store(true)
	defer ma2996Stream.Store(false)
	t.Run("damage_and_upload", TestDF93ReachabilityMatchesOracle)
	t.Run("direct", TestDF93ReachabilityQueryDirect)
	t.Run("concurrent", TestDF93ReachabilityConcurrent)
}

func TestMA2997Signed(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df93-root-union.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("native ext4 required")
	}
	defer ma2996Stream.Store(false)
	const n = 1536
	key := func(i int) string { return fmt.Sprintf("k/%07d", i) }
	wide := genRandomBytes(2996004, 3<<20)
	rare := genRandomBytes(2996005, 3<<20)
	tiny := genRandomBytes(2996006, 480)
	var signed int
	for lane := range 2 {
		t.Run(fmt.Sprintf("layout-%d", lane), func(t *testing.T) {
			root := filepath.Join(dir, fmt.Sprint(lane))
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			order := rand.New(rand.NewPCG(2996007, 2996008)).Perm(n)
			for z := range n {
				i := z
				if lane == 1 {
					i = order[z]
				}
				var body []byte
				switch {
				case i == n-1:
					body = rare
				case i%9 == 0:
					body = wide
				case i%9 == 1:
					body = tiny
				default:
					body = genRandomBytes(int64(2997002+i), 480)
				}
				_, e := s.PutObject("b", key(i), body, "application/octet-stream", nil)
				mustOK(t, e)
				if z%96 == 95 {
					s.sealSegments()
				}
			}
			for i := range 6 {
				for j := range 16 {
					k := 2 + 9*(i*16+j)
					_, e := s.PutObject("b", key(k), genRandomBytes(int64(2999001+k), 520), "application/octet-stream", nil)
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
			ks := []int{0, n - 1, 1}
			ref := make([]reachabilityQueryResponse, len(ks))
			for j, k := range ks {
				ref[j], e = fetchReachability(f("b", key(k)))
				mustOK(t, e)
				if (j < 2 && len(ref[j].Chunks) < 8) || (j == 2 && len(ref[j].Chunks) != 1) {
					t.Fatal("fixture width", j, len(ref[j].Chunks))
				}
				want := 1
				if j != 1 {
					want = 1000
				} else {
					want = 7
				}
				if ref[j].Chunks[0].RootCount < want {
					t.Fatal("fixture sharing", j, ref[j].Chunks[0].RootCount)
				}
			}
			for p := range 6 {
				for o := range 3 {
					arm := (p + o) % 3
					ma2996Stream.Store(arm == 1)
					for j, k := range ks {
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						w, c := time.Now(), df72CPU()
						x, e := fetchReachability(f("b", key(k)))
						wall, cpu := time.Since(w), df72CPU()-c
						runtime.ReadMemStats(&after)
						mustOK(t, e)
						if !reflect.DeepEqual(x, ref[j]) {
							t.Fatal("signed response changed", lane, p, arm, j)
						}
						signed++
						t.Logf("MA2997 layout=%d q=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d roots=%d qchunks=%d", lane, j, p, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, x.Chunks[0].RootCount, len(x.Chunks))
					}
				}
			}
			ma2996Stream.Store(false)
		})
	}
	t.Logf("MA2997 complete signed=%d", signed)
}
