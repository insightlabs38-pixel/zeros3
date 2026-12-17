package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma4916CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4916OrderedFileScan(t *testing.T) {
	root := t.TempDir()
	for layout, name := range []string{"sharded", "flat", "narrow"} {
		base := filepath.Join(root, name)
		mustOK(t, os.Mkdir(base, 0755))
		count := 8192
		if layout == 2 {
			count = 128
		}
		for i := range count {
			d := base
			if layout != 1 {
				d = filepath.Join(d, fmt.Sprintf("%02x", i%256))
				mustOK(t, os.MkdirAll(d, 0755))
			}
			k := sha256.Sum256([]byte(fmt.Sprint(layout, ":", i)))
			mustOK(t, os.WriteFile(filepath.Join(d, hex.EncodeToString(k[:])), make([]byte, 11+i%200), 0644))
		}
		has := func(k string) bool { return strings.HasPrefix(k, "0") }
		buf := make([]string, 0, count+1)
		// A regular symlink is counted by Info (not followed), just as in stock.
		mustOK(t, os.Symlink("missing-target", filepath.Join(base, "non-payload-symlink")))
		check := func(k string) bool { buf = append(buf, k); return has(k) }
		baseline, e := walkFileBytes(base, check)
		mustOK(t, e)
		if baseline.totalCount != count+1 || baseline.unreachableCount == 0 || baseline.totalBytes <= int64(count*10) {
			t.Fatalf("bad fixture layout %d: %+v", layout, baseline)
		}
		order := append([]string(nil), buf...)
		for round := -1; round < 5; round++ {
			for k := range 4 {
				arm := (round + k + 4) % 4
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, start := ma4916CPU(t), time.Now()
				var st fileScanTotals
				if arm == 0 || arm == 3 {
					st, e = walkFileBytes(base, has)
				} else {
					st, e = walkFileBytesMA4916(base, has, 2*arm)
				}
				ns := time.Since(start).Nanoseconds()
				cpu = ma4916CPU(t) - cpu
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if st != baseline {
					t.Fatalf("totals differ layout=%d arm=%d: %+v / %+v", layout, arm, st, baseline)
				}
				if round == -1 && (arm == 1 || arm == 2) {
					buf = buf[:0]
					_, e = walkFileBytesMA4916(base, check, 2*arm)
					mustOK(t, e)
					if !slices.Equal(buf, order) {
						t.Fatal("selected walker changed lexical classification order")
					}
				}
				if round >= 0 {
					t.Logf("MA4916 layout=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d files=%d", layout, round, arm, b.TotalAlloc-a.TotalAlloc, cpu, ns, count+1)
				}
			}
		}
	}
	for _, n := range []string{"missing", "sharded/non-payload-symlink"} {
		f := filepath.Join(root, n)
		a, x := walkFileBytes(f, func(string) bool { return true })
		b, y := walkFileBytesMA4916(f, func(string) bool { return true }, 4)
		mustOK(t, x)
		mustOK(t, y)
		if a != b {
			t.Fatal("root disappearance or link result differs")
		}
	}
}
