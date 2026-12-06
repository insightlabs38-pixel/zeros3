package main

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type lane69 struct {
	peak, live, builds, rebuilds, heavy int
	charged                             int64
	weighted                            int64
}

func simulate69(t *testing.T, x tape69, mode string, budget int) lane69 {
	t.Helper()
	if len(x.Calls) == 0 {
		t.Fatal("empty replay")
	}
	cache := map[uint32]int{} // last access, only for resident dirs
	last := make([]int, len(x.Dirs))
	lastPhase := make([]uint16, len(x.Dirs))
	used := make([]bool, len(x.Dirs))
	next := make([]int, len(x.Calls))
	for i, r := range x.Calls {
		if int(r.ID) >= len(last) || r.Phase == 0 {
			t.Fatal(x.Name, i, r)
		}
		k := r.ID
		if used[k] {
			next[last[k]] = i
		}
		last[k] = i
		lastPhase[k] = r.Phase
		used[k] = true
		next[i] = len(x.Calls)
		if i > 0 && r.Phase < x.Calls[i-1].Phase {
			t.Fatal(x.Name, "nonmonotone phases")
		}
	}
	clear(used)
	var z lane69
	remove := func(k uint32) {
		delete(cache, k)
		z.live -= x.Dirs[k].Bytes
	}
	var phase uint16
	for i, r := range x.Calls {
		if r.Phase != phase {
			if mode == "clear-phase" {
				clear(cache)
				z.live = 0
			}
			if mode == "last-phase" {
				for k := range cache {
					if lastPhase[k] < r.Phase {
						remove(k)
					}
				}
			}
			phase = r.Phase
		}
		k := r.ID
		d := x.Dirs[k]
		if _, ok := cache[k]; !ok {
			z.builds++
			z.charged += d.BuildNS
			if used[k] {
				z.rebuilds++
			}
			used[k] = true
			if budget > 0 {
				if d.Bytes > budget {
					// Keeping this object permanently would defeat the cap.
					// Price the one transient that must satisfy this request.
					z.heavy++
					z.peak = max(z.peak, z.live+d.Bytes)
					z.weighted += int64(z.live + d.Bytes)
					continue
				}
				for d.Bytes+z.live > budget {
					var oldest uint32
					found := false
					for k, when := range cache {
						switch mode {
						case "lru":
							if !found || when < cache[oldest] || when == cache[oldest] && k < oldest {
								oldest = k
								found = true
							}
						case "farthest":
							if !found || next[when] > next[cache[oldest]] || next[when] == next[cache[oldest]] && k < oldest {
								oldest = k
								found = true
							}
						case "size-cost":
							early := next[when] - i + 1
							dk := x.Dirs[k]
							if !found {
								oldest = k
								found = true
								continue
							}
							early0 := next[cache[oldest]] - i + 1
							od := x.Dirs[oldest]
							// A heuristic, not an offline optimum: prefer a
							// farther-away, large and cheaper rebuilt dir.
							s := float64(dk.BuildNS) / float64(max(1, dk.Bytes)*early)
							r := float64(od.BuildNS) / float64(max(1, od.Bytes)*early0)
							if s < r || s == r && k < oldest {
								oldest = k
							}
						}
					}
					if !found {
						t.Fatal(x.Name, mode, budget, z.live, d.Bytes)
					}
					remove(oldest)
				}
			}
			z.live += d.Bytes
		}
		cache[k] = i
		z.peak = max(z.peak, z.live)
		z.weighted += int64(z.live)
		if mode == "last-call" && last[k] == i {
			remove(k)
		}
	}
	if z.live < 0 || z.builds-z.rebuilds != len(x.Dirs) {
		t.Fatal(x.Name, mode, z)
	}
	return z
}

func TestLR69CacheModel(t *testing.T) {
	files, err := filepath.Glob(os.Getenv("LR69_TRACES"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Skip("set LR69_TRACES")
	}
	sort.Strings(files)
	for _, f := range files {
		fd, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		var x tape69
		err = gob.NewDecoder(fd).Decode(&x)
		fd.Close()
		if err != nil {
			t.Fatal(f, err)
		}
		var base lane69
		for _, m := range []string{"keep", "clear-phase", "last-phase", "last-call", "lru", "farthest", "size-cost"} {
			bs := []int{0}
			if m == "lru" || m == "farthest" || m == "size-cost" {
				bs = []int{1 << 20, 2 << 20, 4 << 20, 8 << 20, 16 << 20}
			}
			for _, b := range bs {
				z := simulate69(t, x, m, b)
				if m == "keep" {
					base = z
				}
				if (m == "last-phase" || m == "last-call") && (z.rebuilds != 0 || z.peak > base.peak) {
					t.Fatal(x.Name, m, z, base)
				}
				t.Logf("model69\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d",
					x.Name, m, b, z.peak, z.weighted/int64(len(x.Calls)), z.builds, z.rebuilds, z.heavy, z.charged, z.live)
			}
		}
	}
}
