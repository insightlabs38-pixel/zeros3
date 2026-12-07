package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA477RealFeatureChurn(t *testing.T) {
	const files = 32
	for _, c := range []int{16, 128, 617} {
		t.Run(fmt.Sprintf("width-%d", c), func(t *testing.T) {
			l := newAuthLab(t)
			var roots [files]*repRoot
			eligible := 0
			var data [files][]byte
			for i := range roots {
				name := fmt.Sprintf("isolet-%d-%02d.parquet", c, i)
				p, e := os.ReadFile(filepath.Join(os.Getenv("MA477_INPUT"), name))
				mustOK(t, e)
				l.put(name, p)
				root, _, e := l.s.repConstructAt(l.man(name), nil, nil, 0, true)
				mustOK(t, e)
				roots[i], data[i] = root, p
				src := l.s.newRepSource(root.Descs, nil)
				call, e := (&repEnv{Limits: repProdLimits, Src: src}).open(root.Rep)
				src.close()
				mustOK(t, e)
				if call.Rep.Kind != repKindParquet {
					t.Fatalf("fixture %d does not use native Parquet", i)
				}
				if c > 32 && len(call.Rep.Recipe) >= 8<<10 && len(call.Rep.Recipe) <= 128<<10 && len(call.Rep.Members) <= 4096 {
					eligible++
				}

			}
			ids := map[[32]byte]bool{}
			for _, r := range roots {
				ids[r.Rep] = true
			}
			if len(ids) != files {
				t.Fatal("must actually exercise distinct recipes")
			}
			for _, size := range []int64{4 << 20, 12 << 20} {
				for _, pattern := range []string{"scan", "adjacent-twice", "hot-plus-scan"} {
					for rep := 0; rep < 3; rep++ {
						cache := newRepReadCache(size)
						cpuBeg := time.Now()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						hits, reads := 0, 0
						check := func(i int) {
							root, p := roots[i], data[i]
							if cache.getDerived(root.Rep) != nil {
								hits++
							}
							lower := int64(len(p)) / 2
							n := min(int64(4096), int64(len(p))-lower)
							src := l.s.newRepSource(root.Descs, nil)
							env := &repEnv{Limits: repProdLimits, Src: src, Cache: cache}
							rd, e := l.s.repOpenEnvReader(env, src, root, byteRange{lower, lower + n - 1}, nil)
							mustOK(t, e)
							if rd == nil {
								t.Fatal("native reader unavailable")
							}
							defer rd.close()
							var got []byte
							for {
								q, e := rd.next()
								got = append(got, q...)
								if e == io.EOF {
									break
								}
								mustOK(t, e)
							}
							if !bytes.Equal(got, p[lower:lower+n]) {
								t.Fatalf("native mismatch i=%d", i)
							}
							reads++
						}
						for i := range roots {
							switch pattern {
							case "scan":
								check(i)
							case "adjacent-twice":
								check(i)
								check(i)
							case "hot-plus-scan":
								if i > 3 {
									check(i % 4)
								}
								check(i)
							}
						}
						runtime.ReadMemStats(&b)
						elapsed := time.Since(cpuBeg)
						if (c == 16 || os.Getenv("MA471_CANDIDATE") != "1") && hits != 0 {
							t.Fatal("control hit derived cache")
						}
						if c != 16 && os.Getenv("MA471_CANDIDATE") == "1" && pattern == "adjacent-twice" && hits != eligible {
							t.Fatalf("wide repeated reads had %d of %d expected derived hits", hits, eligible)
						}
						t.Logf("MA477 cols=%d eligible=%d cache_B=%d pattern=%s repeat=%d reads=%d hits=%d ns=%d allocated_B=%d allocs=%d resident_B=%d",
							c, eligible, size, pattern, rep, reads, hits, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cache.cost)
					}
				}
			}
		})
	}
}
