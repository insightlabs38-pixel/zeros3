package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMA728AuthenticNames(t *testing.T) {
	corpus := os.Getenv("MA728_NAMES")
	if corpus == "" {
		t.Skip("set MA728_NAMES")
	}
	raw, e := os.ReadFile(corpus)
	mustOK(t, e)
	groups := map[string][]string{}
	for _, k := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		p, _, ok := strings.Cut(k, "/")
		if !ok || p != "go" && p != "z" {
			t.Fatal("namespace cohort")
		}
		groups[p] = append(groups[p], k)
	}
	for i := range 1440 {
		groups["s"] = append(groups["s"], fmt.Sprintf("s/%04d", i))
	}
	root := t.TempDir()
	w, e := openStore(root, true, true)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	for _, g := range []string{"go", "z", "s"} {
		row := groups[g]
		if len(row) != 1440 || !slices.IsSorted(row) {
			t.Fatal("invalid fixture")
		}
		for i, k := range row {
			if i > 0 && k == row[i-1] {
				t.Fatal("duplicate key")
			}
			_, e := w.PutObject("b", k, []byte("constant fixture payload"), "", nil)
			mustOK(t, e)
		}
	}
	w.sealSegments()
	mustOK(t, w.nsConsolidate(true))
	mustOK(t, w.Close())
	defer func() { ma728Singleton = false }()
	for _, ckpt := range []bool{true, false} {
		r, e := openStore(root, false, ckpt)
		mustOK(t, e)
		mustOK(t, r.Degraded())
		if (r.ns.gen != nil) != ckpt {
			t.Fatal("unexpected open lane")
		}
		for _, g := range []string{"go", "z", "s"} {
			keys := groups[g]
			for _, size := range []int{1, 20} {
				check := func(k int) {
					p, e := r.ListObjectsV2("b", g+"/", "", keys[k], size)
					mustOK(t, e)
					if len(p.contents) != size || !p.truncated {
						t.Fatal("list shape")
					}
					for i, v := range p.contents {
						if v.key != keys[k+i+1] {
							t.Fatalf("result %q want %q", v.key, keys[k+i+1])
						}
					}
				}
				for _, alt := range []bool{false, true} {
					ma728Singleton = alt
					for i := range 200 {
						check((i*317 + 9) % 1400)
					}
				}
				for round := range 7 {
					arms := []bool{false, true, false}
					if round%2 != 0 {
						arms = []bool{true, false, true}
					}
					for slot, alt := range arms {
						ma728Singleton = alt
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start, c0 := time.Now(), df61CPU()
						total := 0
						for i := range 480 {
							k := (i*317 + round*29) % 1400
							p, e := r.ListObjectsV2("b", g+"/", "", keys[k], size)
							if e != nil {
								t.Fatal(e)
							}
							total += len(p.contents)
						}
						wall, cpu := time.Since(start), df61CPU()-c0
						runtime.ReadMemStats(&b)
						if total != 480*size {
							t.Fatal("timed count")
						}
						t.Logf("MA728 cohort=%s checkpoint=%t page=%d round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=%d", g, ckpt, size, round, slot, alt, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		}
		var saved []namespaceObject
		for round := range 7 {
			arms := []bool{false, true, false}
			if round%2 != 0 {
				arms = []bool{true, false, true}
			}
			for slot, fast := range arms {
				ma728Singleton = fast
				runtime.GC()
				start, c0 := time.Now(), df61CPU()
				var rows []namespaceObject
				for range 16 {
					rows, e = r.snapshotNamespace()
					mustOK(t, e)
				}
				wall, cpu := time.Since(start), df61CPU()-c0
				if len(rows) != 4320 {
					t.Fatalf("snapshot length %d", len(rows))
				}
				if saved == nil {
					saved = rows
				} else if !slices.EqualFunc(rows, saved, func(a, b namespaceObject) bool {
					return a.bucket == b.bucket && a.key == b.key && a.entry.manifestUUID == b.entry.manifestUUID
				}) {
					t.Fatal("snapshot differs")
				}
				t.Logf("MA728 cohort=snapshot checkpoint=%t page=0 round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=0", ckpt, round, slot, fast, cpu.Microseconds(), wall.Microseconds())
			}
		}
		mustOK(t, r.Close())
	}
}
