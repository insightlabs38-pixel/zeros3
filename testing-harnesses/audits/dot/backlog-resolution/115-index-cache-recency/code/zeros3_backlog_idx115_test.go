package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"
)

type idx115Obj struct {
	sha [32]byte
	b   []byte
}

func idx115Source(t *testing.T, root string, n, size int) []idx115Obj {
	t.Helper()
	p, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	var out []idx115Obj
	seen := map[[32]byte]bool{}
	for i := 0; i+size <= len(p) && len(out) < n; i += max(1, size/3) {
		b := bytes.Clone(p[i : i+size])
		id := sha256.Sum256(b)
		if !seen[id] {
			seen[id] = true
			out = append(out, idx115Obj{id, b})
		}
	}
	if len(out) < n {
		t.Fatal("fixture", n, size, len(out))
	}
	return out
}
func TestBacklogIdx115(t *testing.T) {
	root := os.Getenv("ZEROS3_IDX115_ROOT")
	p := dwDcoreDefaultParams()
	for _, shape := range [][2]int{{8, 1 << 20}, {64, 64 << 10}, {512, 4096}, {2000, 4096}} {
		n, size := shape[0], shape[1]
		t.Run(fmt.Sprintf("%d-%d", n, size), func(t *testing.T) {
			objs := idx115Source(t, root, n, size)
			c := &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
			var order []int
			costs := map[int]int64{}
			used := int64(0)
			for i, o := range objs {
				x, e := c.get(o.sha, o.b, p)
				if e != nil || x == nil {
					t.Fatal(e)
				}
				cost := int64(len(x.table))*8 + int64(cap(o.b))
				if cost <= c.budget {
					for used+cost > c.budget {
						z := order[0]
						order = order[1:]
						used -= costs[z]
						delete(costs, z)
					}
					order = append(order, i)
					used += cost
					costs[i] = cost
				}
			}
			if c.used != used || len(c.m) != len(order) {
				t.Fatal("initial admission", c.used, used, len(c.m), len(order))
			}
			for _, i := range order {
				if c.m[objs[i].sha] == nil {
					t.Fatal("initial eviction identity")
				}
			}
			t.Logf("n=%d bytes=%d resident=%d charged=%d", n, size, len(order), used)
			if len(order) == 0 {
				t.Fatal("needed resident indexes")
			}
			for _, trace := range []string{"newest", "cycle", "uniform"} {
				ids := make([]int, 10000)
				rng := rand.New(rand.NewPCG(115, 2))
				for j := range ids {
					switch trace {
					case "newest":
						ids[j] = order[len(order)-1]
					case "cycle":
						ids[j] = order[j%len(order)]
					default:
						ids[j] = order[rng.IntN(len(order))]
					}
				}
				expected := make(map[int]*dwDcoreIndex, len(order))
				for _, i := range order {
					expected[i] = c.m[objs[i].sha].x
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at, cpu := time.Now(), heat93CPU()
				for _, i := range ids {
					o := objs[i]
					x, e := c.get(o.sha, o.b, p)
					if e != nil || x != expected[i] {
						t.Fatal("retained exact index", e)
					}
				}
				runtime.ReadMemStats(&b)
				t.Logf("trace=%s hits=%d resident=%d CPU=%s wall=%s alloc=%d allocs=%d", trace, len(ids), len(order), heat93CPU()-cpu, time.Since(at), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				// model exact ordering for subsequent eviction and compare actual identities.
				for _, i := range ids {
					for j, v := range order {
						if v == i {
							copy(order[j:], order[j+1:])
							order[len(order)-1] = i
							break
						}
					}
				}
			}
			// Force new actual index admissions and verify the expected LRU residents.
			fresh := idx115Source(t, root, 16, 8192)
			for j, o := range fresh {
				x, e := c.get(o.sha, o.b, p)
				if e != nil || x == nil {
					t.Fatal(e)
				}
				objs = append(objs, o)
				i := n + j
				cost := int64(len(x.table))*8 + int64(cap(o.b))
				if cost <= c.budget {
					for used+cost > c.budget {
						z := order[0]
						order = order[1:]
						used -= costs[z]
						delete(costs, z)
					}
					order = append(order, i)
					used += cost
					costs[i] = cost
				}
				if c.used != used || len(c.m) != len(order) {
					t.Fatal("ordered eviction counts")
				}
				for _, id := range order {
					if c.m[objs[id].sha] == nil {
						t.Fatalf("eviction witness j=%d id=%d", j, id)
					}
				}
			}
			// Exact same pending immutable content is shared, independently of order.
			o := idx115Source(t, root, 1, 32768)[0]
			start := make(chan struct{})
			var wg sync.WaitGroup
			out := make([]*dwDcoreIndex, 8)
			for i := range out {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					<-start
					x, e := c.get(o.sha, o.b, p)
					if e != nil {
						t.Error(e)
					}
					out[i] = x
				}(i)
			}
			close(start)
			wg.Wait()
			for _, v := range out {
				if v != out[0] {
					t.Fatal("concurrent index identity")
				}
			}
			// Index matches remain byte-equivalent to independent fresh build.
			freshIdx, e := dwDcoreBuildIndex([][]byte{o.b}, p)
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprint(out[0].Match(o.b)) != fmt.Sprint(freshIdx.Match(o.b)) {
				t.Fatal("exact index match")
			}
			t.Logf("final resident=%d charged=%d configured=%s", len(c.m), c.used, strconv.FormatInt(c.budget, 10))
		})
	}
}
