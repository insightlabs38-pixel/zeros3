//go:build backloglab && linux && amd64

package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func backlogProcIO() map[string]int64 {
	b, e := os.ReadFile("/proc/self/io")
	if e != nil {
		return nil
	}
	d := map[string]int64{}
	for _, line := range strings.Split(string(b), "\n") {
		var k string
		var n int64
		if _, e = fmt.Sscanf(line, "%s %d", &k, &n); e == nil {
			d[strings.TrimSuffix(k, ":")] = n
		}
	}
	return d
}
func TestBacklogHeaderReadAccounting(t *testing.T) {
	for _, c := range []struct{ n, size int }{{65536, 64}, {4096, 4096}, {1024, 16384}, {256, 65536}} {
		t.Run(fmt.Sprintf("%d-%d", c.n, c.size), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			p := backlogPreparePack(t, s, c.n, c.size)
			staged, entries, e := p.Finish()
			if e != nil {
				t.Fatal(e)
			}
			_, e = verifyPackExact(staged, entries, p.sum)
			if e != nil {
				t.Fatal(e)
			}
			path := filepath.Join(filepath.Dir(staged), hex.EncodeToString(p.sum[:])+packFileSuffix)
			if e = os.Rename(staged, path); e != nil {
				t.Fatal(e)
			}
			// Warm control: the fixture was written and verified in this
			// process. Linux rchar counts syscall-returned logical bytes,
			// not storage-device reads; include index/footer and overhead.
			reps := 10
			cold := os.Getenv("ZEROS3_BACKLOG_HEADER_COLD") == "1"
			var file *os.File
			if cold {
				reps = 3
				file, e = os.OpenFile(path, os.O_RDWR, 0)
				if e != nil {
					t.Fatal(e)
				}
				defer file.Close()
				if e = file.Sync(); e != nil {
					t.Fatal(e)
				}
			}
			a := backlogProcIO()
			if a == nil {
				t.Fatal("proc self IO unavailable")
			}
			var elapsed time.Duration
			for i := 0; i < reps; i++ {
				if cold {
					// Advise only against the owned disposable pack file cache.
					// This is not a global page-cache drop; actual read_bytes
					// reports whether the advisory produced cold reads.
					_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, file.Fd(), 0, 0, 4, 0, 0)
					if errno != 0 {
						t.Fatal(errno)
					}
				}
				start := time.Now()
				if e = checkPackRecords(path); e != nil {
					t.Fatal(e)
				}
				elapsed += time.Since(start)
			}
			b := backlogProcIO()
			t.Logf("pack=%x checks=%d elapsed=%s rchar=%d syscr=%d read_bytes=%d", p.sum, reps, elapsed, b["rchar"]-a["rchar"], b["syscr"]-a["syscr"], b["read_bytes"]-a["read_bytes"])
		})
	}
}
