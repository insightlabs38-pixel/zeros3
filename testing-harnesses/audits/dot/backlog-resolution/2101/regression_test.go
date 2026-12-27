package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func cpu2101() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogStratifiedArrayMatcher2101(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	dir := "/tmp/zs-resume/studies/2093"
	b, e := os.ReadFile(filepath.Join(dir, "numeric-manifest.json"))
	must(e)
	var m struct{ Files []struct{ File string } }
	must(json.Unmarshal(b, &m))
	group := map[string][][]byte{}
	for _, f := range m.Files {
		v, e := os.ReadFile(filepath.Join(dir, "numeric", f.File))
		must(e)
		key := strings.Split(f.File, "-")[0]
		if key == "actual" {
			key = strings.Join(strings.Split(f.File, "-")[:2], "-")
		}
		group[key] = append(group[key], v)
	}
	for _, name := range []string{"air", "zarr", "actual-vector", "actual-weight"} {
		t.Run(name, func(t *testing.T) {
			inputs := group[name]
			if len(inputs) == 0 {
				t.Fatal("actual group missing")
			}
			oracle := make([][]byte, len(inputs))
			for j, p := range inputs {
				oracle[j] = stockArrayZstd2093(p, true)
				if !bytes.Equal(oracle[j], arrayZstd(p, true)) {
					t.Fatal("exact frame")
				}
			}
			loops := 1
			if name == "zarr" {
				loops = 16
			}
			for pair := 0; pair < 8; pair++ {
				for step := 0; step < 2; step++ {
					cand := (pair+step)%2 != 0
					runtime.GC()
					var m, n runtime.MemStats
					runtime.ReadMemStats(&m)
					start, ct := time.Now(), cpu2101()
					var total int
					for i := 0; i < loops; i++ {
						for j, p := range inputs {
							var v []byte
							if cand {
								v = arrayZstd(p, true)
							} else {
								v = stockArrayZstd2093(p, true)
							}
							if !bytes.Equal(v, oracle[j]) {
								t.Fatal("repeat exact")
							}
							total += len(v)
						}
					}
					wall, cpu := time.Since(start), cpu2101()-ct
					runtime.ReadMemStats(&n)
					t.Logf("actual %s pair=%d candidate=%t frames=%d cpu=%d wall=%d alloc=%d encoded=%d", name, pair, cand, loops*len(inputs), cpu, wall.Nanoseconds(), n.TotalAlloc-m.TotalAlloc, total)
				}
			}
		})
	}
}
