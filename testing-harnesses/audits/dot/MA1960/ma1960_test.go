//go:build linux

package main

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma1948CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1960FusedRegionStreaming(t *testing.T) {
	p := rsDefaultParams()
	for _, path := range strings.Split(os.Getenv("MA1960_CORPORA"), ":") {
		t.Run(filepath.Base(path), func(t *testing.T) {
			source, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			type expected struct {
				sk     []uint64
				region []rsFeat
				level  uint8
			}
			for _, lane := range []string{"stream-production", "short-read-boundary"} {
				t.Run(lane, func(t *testing.T) {
					type input struct {
						b []byte
						r io.ReaderAt
					}
					var all []input
					switch lane {
					case "small-native":
						for i := range 480 {
							size := 1024 + i%7*4096
							off := (i * 65171) % (len(source) - size)
							all = append(all, input{b: source[off : off+size]})
						}
					case "stream-production":
						// Files above the real 32 MiB routing boundary, with distinct
						// caller-owned ReaderAt instances and different block tails.
						for i := range 3 {
							limit := (33 << 20) + 149*i
							var b []byte
							for len(b) < limit {
								part := source[(17+i*23517)%len(source):]
								b = append(b, part[:min(len(part), limit-len(b))]...)
							}
							name := filepath.Join(t.TempDir(), "source")
							if e := os.WriteFile(name, b, 0600); e != nil {
								t.Fatal(e)
							}
							f, e := os.Open(name)
							if e != nil {
								t.Fatal(e)
							}
							defer f.Close()
							all = append(all, input{b: b, r: f})
						}
					case "short-read-boundary":
						for _, size := range []int{0, 1, 31, 32, 257, 1 << 20, (1 << 20) + 1} {
							b := source[:size]
							for _, stride := range []int{1, 15, 29, 31, 32, 1733} {
								if size > 32 && stride < 15 {
									continue
								}
								all = append(all, input{b: b, r: ma1948Reader{b, stride}})
							}
						}
					}
					ref := make([]expected, len(all))
					measure := func(r input, mode int) expected {
						var out expected
						var e error
						if mode == 0 {
							out.sk, out.region, out.level, e = p.sketchFeaturesAt(r.r, int64(len(r.b)), 16)
						} else {
							out.sk, out.region, out.level, e = p.ma1960Sketch(r.r, int64(len(r.b)), 16, mode == 2)
						}
						if e != nil {
							t.Fatal(e)
						}
						return out
					}
					for i, x := range all {
						ref[i] = measure(x, 0)
					}
					for rep := range 4 {
						for step := range 3 {
							mode := (rep + step) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							c := ma1948CPU(t)
							now := time.Now()
							for i, x := range all {
								actual := measure(x, mode)
								want := ref[i]
								if actual.level != want.level || !slices.Equal(actual.region, want.region) || !slices.Equal(actual.sk, want.sk) {
									t.Fatal("feature result changed", mode, i)
								}
							}
							cpu := ma1948CPU(t) - c
							wall := time.Since(now)
							runtime.ReadMemStats(&b)
							t.Logf("MA1960 row corpus=%s lane=%s mode=%d rep=%d objects=%d alloc=%d cpu_ns=%d wall_ns=%d", filepath.Base(path), lane, mode, rep, len(all), b.TotalAlloc-a.TotalAlloc, cpu, wall.Nanoseconds())
						}
					}
				})
			}
		})
	}
}

type ma1948Reader struct {
	b    []byte
	step int
}

func (r ma1948Reader) ReadAt(b []byte, off int64) (int, error) {
	if off >= int64(len(r.b)) {
		return 0, io.EOF
	}
	n := copy(b[:min(len(b), r.step)], r.b[off:])
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}
