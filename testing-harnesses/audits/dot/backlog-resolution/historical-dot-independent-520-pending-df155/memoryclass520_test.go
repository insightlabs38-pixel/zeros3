package memoryclass

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

type mem520 struct{ rss, anon, file, shmem, heapObj, heapFree, heapUnused, heapReleased, stacks, meta uint64 }

func snapshot520(t *testing.T) mem520 {
	t.Helper()
	b, e := os.ReadFile("/proc/self/status")
	if e != nil {
		t.Fatal(e)
	}
	rss := map[string]uint64{}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		f := strings.Fields(v)
		if len(f) != 2 || f[1] != "kB" {
			continue
		}
		n, e := strconv.ParseUint(f[0], 10, 64)
		if e == nil {
			rss[k] = n * 1024
		}
	}
	var samples = []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}, {Name: "/memory/classes/heap/free:bytes"}, {Name: "/memory/classes/heap/unused:bytes"}, {Name: "/memory/classes/heap/released:bytes"}, {Name: "/memory/classes/heap/stacks:bytes"}, {Name: "/memory/classes/metadata/other:bytes"}}
	metrics.Read(samples)
	return mem520{rss["VmRSS"], rss["RssAnon"], rss["RssFile"], rss["RssShmem"], samples[0].Value.Uint64(), samples[1].Value.Uint64(), samples[2].Value.Uint64(), samples[3].Value.Uint64(), samples[4].Value.Uint64(), samples[5].Value.Uint64()}
}
func touch520(b []byte) byte {
	var z byte
	for i := 0; i < len(b); i += 4096 {
		z ^= b[i]
	}
	return z
}
func clean520() { runtime.GC(); debug.FreeOSMemory() }
func TestMemoryClass520(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	f, e := os.Open(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	const n = 16 << 20
	var want byte
	for rep := 0; rep < 4; rep++ {
		for _, mapMode := range []bool{rep%2 == 1, rep%2 == 0} {
			clean520()
			base := snapshot520(t)
			var b []byte
			if mapMode {
				b, e = syscall.Mmap(int(f.Fd()), 0, n, syscall.PROT_READ, syscall.MAP_SHARED)
				if e != nil {
					t.Skipf("read-only own-file mapping unavailable: %v", e)
				}
			} else {
				b = make([]byte, n)
				if _, e = io.ReadFull(io.NewSectionReader(f, 0, n), b); e != nil {
					t.Fatal(e)
				}
			}
			z := touch520(b)
			if rep == 0 && !mapMode {
				want = z
			} else if z != want {
				t.Fatal("same ordinary input touch result")
			}
			peak := snapshot520(t)
			runtime.KeepAlive(b)
			if mapMode {
				if e = syscall.Munmap(b); e != nil {
					t.Fatal(e)
				}
			}
			b = nil
			clean520()
			after := snapshot520(t)
			t.Logf("rep=%d mode_mmap=%t bytes=%d base=%+v occupied=%+v after=%+v", rep, mapMode, n, base, peak, after)
		}
	}
	// Do not infer pressure if cgroup files are inaccessible.
	if _, e = os.Stat("/sys/fs/cgroup/memory.stat"); e != nil {
		t.Logf("actual cgroup memory.stat unavailable: %v", e)
	}
}
