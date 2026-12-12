//go:build linux

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1953CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1956ExactZeroRegionScanning(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("MA1956_CORPUS"))
	if e != nil {
		t.Fatal(e)
	}
	for _, shape := range []string{"sparse-file", "false-zero-probes", "last-page", "authentic", "zero-samples-control"} {
		t.Run(shape, func(t *testing.T) {
			p := rsDefaultParams()
			const large = (33 << 20) + 253
			size := large
			if shape == "zero-samples-control" {
				size = 256 << 10
				p.MinLevel = 0
				p.MaxFeat = 1 << 20
			}
			mem := make([]byte, size)
			f, e := os.Create(filepath.Join(t.TempDir(), "object"))
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			if e = f.Truncate(int64(size)); e != nil {
				t.Fatal(e)
			}
			write := func(at int, b []byte) {
				copy(mem[at:], b)
				if _, e = f.WriteAt(b, int64(at)); e != nil {
					t.Fatal(e)
				}
			}
			switch shape {
			case "sparse-file":
				for _, at := range []int{0, 2<<20 + 301, 14<<20 + 33, 25<<20 + 71, 31<<20 + 19, 32<<20 + 41} {
					write(at, source[10799:15171])
				}
			case "false-zero-probes":
				// Value at the end, middle and start is zero, but this
				// sampled-looking prefix is not a proven zero span.
				for i := range size / (1 << 20) {
					write(i*(1<<20)+(3<<18), source[10799:15171])
				}
			case "last-page":
				for i := range size / (1 << 20) {
					write(i*(1<<20)+(1<<20)-257, source[10799:10871])
				}
			case "authentic":
				for at := 0; at < size; at += len(source) {
					write(at, source[:min(size-at, len(source))])
				}
			}
			if e = f.Sync(); e != nil {
				t.Fatal(e)
			}
			for _, lane := range []string{"mem", "stream"} {
				t.Run(lane, func(t *testing.T) {
					if lane == "mem" {
						mem = mem[:min(32<<20, len(mem))]
					}
					run := func(mode int) ([]uint64, []rsFeat, uint8) {
						if lane == "mem" {
							if mode == 0 {
								out, lvl := p.features(mem)
								return nil, out, lvl
							}
							if mode == 2 {
								out, lvl := p.ma1956Features(mem)
								return nil, out, lvl
							}
							out, lvl := p.ma1955Features(mem)
							return nil, out, lvl
						}
						var sk []uint64
						var rows []rsFeat
						var lvl uint8
						var err error
						if mode == 0 {
							sk, rows, lvl, err = p.sketchFeaturesAt(f, int64(size), 16)
						} else if mode == 2 {
							sk, rows, lvl, err = p.ma1956SketchFeaturesAt(f, int64(size), 16)
						} else {
							sk, rows, lvl, err = p.ma1955SketchFeaturesAt(f, int64(size), 16)
						}
						if err != nil {
							t.Fatal(err)
						}
						return sk, rows, lvl
					}
					sk0, rs0, lvl0 := run(0)
					for rep := range 4 {
						for step := range 3 {
							mode := (rep + step) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							c := ma1953CPU(t)
							now := time.Now()
							sk, rows, lvl := run(mode)
							cpu := ma1953CPU(t) - c
							wall := time.Since(now)
							runtime.ReadMemStats(&b)
							if !slices.Equal(sk, sk0) || !slices.Equal(rows, rs0) || lvl != lvl0 {
								t.Fatal("sampling result changed", shape, lane, mode)
							}
							t.Logf("MA1956 row shape=%s path=%s mode=%d rep=%d features=%d level=%d reads_all=true cpu_ns=%d wall_ns=%d alloc=%d", shape, lane, mode, rep, len(rows), lvl, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
						}
					}
				})
			}
		})
	}
}
