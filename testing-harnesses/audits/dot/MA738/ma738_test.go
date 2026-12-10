package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA738CheckpointSingleSource(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("MA738_NAMES"))
	mustOK(t, e)
	groups := map[string][]string{}
	for _, k := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		g, _, _ := strings.Cut(k, "/")
		groups[g] = append(groups[g], k)
	}
	for i := range 1440 {
		groups["s"] = append(groups["s"], fmt.Sprintf("s/%04d", i))
	}
	root := t.TempDir()
	cohorts := []string{"go", "z", "s"}
	w, e := openStore(root, true, true)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	for _, g := range cohorts {
		if len(groups[g]) != 1440 {
			t.Fatal("bad cohort")
		}
		for _, k := range groups[g] {
			_, e = w.PutObject("b", k, []byte("zero"), "", nil)
			mustOK(t, e)
		}
	}
	w.sealSegments()
	mustOK(t, w.nsConsolidate(true))
	mustOK(t, w.Close())
	defer func() { ma738OneBase = false }()
	for _, tail := range []bool{false, true} {
		if tail {
			w, e := openStore(root, true, true)
			mustOK(t, e)
			for _, g := range cohorts {
				for i, k := range groups[g] {
					if i%10 == 0 {
						_, e = w.PutObject("b", k, []byte("changed"), "", nil)
						mustOK(t, e)
					}
				}
			}
			w.sealSegments()
			mustOK(t, w.Close())
		}
		for _, cp := range []bool{true, false} {
			if !cp && !tail {
				continue
			} // after-tail replay sufficient as ineligible control
			r, e := openStore(root, false, cp)
			mustOK(t, e)
			mustOK(t, r.Degraded())
			if (r.ns.gen != nil) != cp {
				t.Fatal("wrong open mode")
			}
			if cp && (r.ns.objMut.n > 0) != tail {
				t.Fatalf("required journal tail %t, overlay n=%d", tail, r.ns.objMut.n)
			}
			for _, g := range cohorts {
				for _, page := range []int{1, 20} {
					keys := groups[g]
					check := func(k int, exact bool) {
						p, e := r.ListObjectsV2("b", g+"/", "", keys[k], page)
						mustOK(t, e)
						if len(p.contents) != page || !p.truncated {
							t.Fatal("wrong page")
						}
						if exact {
							for i, row := range p.contents {
								index := k + i + 1
								if row.key != keys[index] {
									t.Fatal("wrong successor")
								}
								want := int64(4)
								if tail && index%10 == 0 {
									want = 7
								}
								if row.entry.size != want {
									t.Fatalf("key %q size %d want %d", row.key, row.entry.size, want)
								}
							}
						}
					}
					for _, a := range []bool{false, true} {
						ma738OneBase = a
						for i := range 200 {
							check((i*317+3)%1400, true)
						}
					}
					for round := range 7 {
						for slot := range 3 {
							ma738OneBase = (round+slot)%2 != 0
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							t0, c0 := time.Now(), df61CPU()
							for i := range 960 {
								check((i*317+round*37)%1400, false)
							}
							wall, cpu := time.Since(t0), df61CPU()-c0
							runtime.ReadMemStats(&b)
							t.Logf("MA738 tail=%t checkpoint=%t cohort=%s page=%d round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=%d", tail, cp, g, page, round, slot, ma738OneBase, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
			}
			mustOK(t, r.Close())
		}
	}
}
