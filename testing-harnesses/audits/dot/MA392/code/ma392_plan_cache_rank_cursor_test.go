package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type ma392Snapshot struct {
	allow            []bool
	remaining        []string
	evicted, skipped int
	total            int64
}

func ma392Run(t *testing.T, mode int, shape string, size int) ma392Snapshot {
	t.Helper()
	dir := filepath.Join(t.TempDir(), rgPlanCacheDir)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	start := time.Now().Add(-time.Hour)
	c := &rgPlanCache{dir: dir, start: start, used: map[string]bool{}}
	paths := make([]string, size)
	for i := range paths {
		kind := byte('E')
		if shape == "mixed" {
			kind = []byte("DFLRP")[i%5]
		} else if shape == "blocked" && i >= size/100 {
			kind = 'S'
		}
		h := sha256.Sum256([]byte(fmt.Sprint(i)))
		paths[i] = c.path(kind, h)
		if e := os.WriteFile(paths[i], []byte("synthetic plan-cache space receipt"), 0600); e != nil {
			t.Fatal(e)
		}
		stamp := start.Add(time.Duration(i-size*2) * time.Second)
		if e := os.Chtimes(paths[i], stamp, stamp); e != nil {
			t.Fatal(e)
		}
	}
	c.scan()
	c.budget = c.total
	for i := 13; i < size; i += 53 {
		c.use(paths[i])
	}
	for i := 17; i < size; i += 79 {
		if e := os.Remove(paths[i]); e != nil {
			t.Fatal(e)
		}
	}
	var out ma392Snapshot
	from := time.Now()
	for i := 0; i < size; i++ {
		want := int64(100)
		rank := byte('P')
		if shape == "mixed" {
			rank = []byte("FPS")[i%3]
		}
		if shape == "blocked" {
			want = 2 << 20
		}
		if mode == 0 {
			out.allow = append(out.allow, c.roomStock392(rank, want))
		} else {
			out.allow = append(out.allow, c.room(rank, want))
		}
		if i%67 == 0 {
			c.use(paths[(i*17)%len(paths)])
		}
	}
	elapsed := time.Since(from)
	left, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range left {
		out.remaining = append(out.remaining, f.Name())
	}
	out.evicted, out.skipped, out.total = c.st.Evicted, c.st.Skipped, c.total
	t.Logf("MA392 %s mode %d names %d evicted %d rejected %d elapsed_us %d",
		shape, mode, size, out.evicted, out.skipped, elapsed.Microseconds())
	return out
}

func TestMA392ExactRankCursor(t *testing.T) {
	old := rgPlanCacheRefuse
	rgPlanCacheRefuse = false
	defer func() { rgPlanCacheRefuse = old }()
	for _, shape := range []string{"full", "mixed", "blocked"} {
		t.Run(shape, func(t *testing.T) {
			sizes := []int{2048, 8192}
			if testing.Short() {
				sizes = []int{2048}
			}
			for _, size := range sizes {
				a := ma392Run(t, 0, shape, size)
				for _, mode := range []int{2} {
					b := ma392Run(t, mode, shape, size)
					if !slices.Equal(a.allow, b.allow) || !slices.Equal(a.remaining, b.remaining) || a.evicted != b.evicted || a.skipped != b.skipped || a.total != b.total {
						t.Fatal("eviction and reservation behavior changed", shape, size, mode, a.total, b.total, a.evicted, b.evicted)
					}
				}
			}
		})
	}
}

func (c *rgPlanCache) roomStock392(kind byte, n int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.scan()
	n = (n + 4095) &^ 4095 // allocation, not length: small entries hold whole blocks
	if c.total+n > c.budget && !rgPlanCacheRefuse {
		var free int64
		var victims []int
		for i, e := range c.old {
			if c.total+n-free <= c.budget {
				break
			}
			ek := byte(0) // a name without a kind letter (before DF45) ranks lowest
			if len(e.name) == 65 {
				ek = e.name[0]
			}
			if e.gone || c.used[e.name] || !e.t.Before(c.start) || rgPlanCacheRank(ek) >= rgPlanCacheRank(kind) {
				continue
			}
			victims, free = append(victims, i), free+e.size
		}
		if c.total+n-free <= c.budget {
			for _, i := range victims {
				if os.Remove(filepath.Join(c.dir, c.old[i].name)) == nil || !fileExists(filepath.Join(c.dir, c.old[i].name)) {
					c.old[i].gone = true
					c.total -= c.old[i].size
					c.st.Evicted++
				}
			}
		}
	}
	if c.total+n > c.budget || !cacheSpare(filepath.Dir(c.dir), n) {
		c.st.Skipped++
		c.skipped += n
		return false
	}
	c.total += n
	return true
}
