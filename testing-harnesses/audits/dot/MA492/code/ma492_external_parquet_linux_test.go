package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestMA492ExternalParquet(t *testing.T) {
	rootDir := os.Getenv("MA492_DATA")
	if rootDir == "" {
		t.Skip("use pinned real input via MA492_DATA")
	}
	const n = 96
	for _, width := range []int{16, 128, 561} {
		for _, codec := range []string{"uncompressed", "zstd"} {
			name := fmt.Sprintf("har-%d-%s.parquet", width, codec)
			t.Run(name, func(t *testing.T) {
				data, e := os.ReadFile(filepath.Join(rootDir, name))
				mustOK(t, e)
				l := newAuthLab(t)
				l.put(name, data)
				root, _, e := l.s.repConstructAt(l.man(name), nil, nil, 0, true)
				if width == 561 && codec == "zstd" && errors.Is(e, errRepLimit) && strings.Contains(e.Error(), "synchronous Parquet Zstd frame budget") {
					t.Skipf("not admitted to ordinary native path: %v", e)
				}
				mustOK(t, e)
				src := l.s.newRepSource(root.Descs, nil)
				call, e := (&repEnv{Limits: repProdLimits, Src: src}).open(root.Rep)
				src.close()
				mustOK(t, e)
				if call.Rep.Kind != repKindParquet {
					t.Skipf("native producer chose kind %d, not Parquet; not a measured path", call.Rep.Kind)
				}
				t.Logf("MA492 input=%x rep=%x recipe=%x bytes=%d file=%s", sha256.Sum256(data),
					root.Rep, sha256.Sum256(call.Rep.Recipe), len(data), name)
				check := func(off int64) {
					got, e := seekRead(nil, l.s, root, off, 4096)
					if e != nil || !bytes.Equal(got, data[off:off+4096]) {
						t.Fatalf("physical bytes at %d: %v", off, e)
					}
				}
				end := int64(len(data) - 4096)
				for _, a := range []int64{0, end / 2, end} {
					check(a)
				}
				for _, mode := range []string{"ordinary", "noGC"} {
					for k := 0; k < 4; k++ {
						runtime.GC()
						func() {
							prev := debug.SetGCPercent(72)
							if mode == "noGC" {
								debug.SetGCPercent(-1)
							}
							defer debug.SetGCPercent(prev)
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							c0, t0 := ma483CPU(t), time.Now()
							for i := 0; i < n; i++ {
								off := int64((i * 104729) % int(end+1))
								switch i % 4 {
								case 1:
									off = 0
								case 2:
									off = end
								case 3:
									off = end / 2
								}
								check(off)
							}
							cpu, wall := ma483CPU(t)-c0, time.Since(t0)
							runtime.ReadMemStats(&b)
							gc := b.NumGC - a.NumGC
							if mode == "noGC" && gc != 0 {
								t.Fatal("unexpected collection in no-GC window")
							}
							t.Logf("MA492 cols=%d codec=%s mode=%s repeat=%d reads=%d cpu_ns_op=%d wall_ns_op=%d allocated_B_op=%d allocs_op=%d gc=%d",
								width, codec, mode, k, n, cpu.Nanoseconds()/n, wall.Nanoseconds()/n, (b.TotalAlloc-a.TotalAlloc)/n, (b.Mallocs-a.Mallocs)/n, gc)
						}()
					}
				}
			})
		}
	}
}
