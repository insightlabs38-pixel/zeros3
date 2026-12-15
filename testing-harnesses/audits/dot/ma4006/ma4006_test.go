package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

var ma4006Direct bool

func TestMA4006SpoolFirstRun(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old; ma4006Direct = false }()
	for id, conf := range []struct{ rows, width, cap int }{{96, 512, 1 << 20}, {28, 120 << 10, 2 << 20}, {50000, 0, 1 << 20}, {50000, 6, 1 << 20}, {5000, 900, 2 << 20}} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			repIXspoolMem = conf.cap
			type row struct {
				pos, off    int64
				stream, cls byte
				data        []byte
			}
			xs := make([]row, conf.rows)
			for i := range xs {
				b := bytes.Repeat([]byte{byte(i), byte(i >> 8), byte(i >> 16)}, (conf.width+2)/3)[:conf.width]
				xs[i] = row{int64((i * 997) % 31), int64(i % 13), byte(i % 7), byte(i % 3), b}
			}
			sorted := slices.Clone(xs)
			slices.SortStableFunc(sorted, func(a, b row) int {
				if a.pos < b.pos {
					return -1
				}
				if a.pos > b.pos {
					return 1
				}
				if a.off < b.off {
					return -1
				}
				if a.off > b.off {
					return 1
				}
				return 0
			})
			expected := sha256.New()
			add := func(w io.Writer, pos int64, stream, cls byte, b []byte) {
				var h [14]byte
				binary.LittleEndian.PutUint64(h[:8], uint64(pos))
				h[8], h[9] = stream, cls
				binary.LittleEndian.PutUint32(h[10:], uint32(len(b)))
				w.Write(h[:])
				w.Write(b)
			}
			for _, x := range sorted {
				add(expected, x.pos, x.stream, x.cls, x.data)
			}
			var expectedRun [32]byte
			expectPrefix := -1
			n := 5
			if testRace {
				n = 1
			}
			for round := range n {
				for arm := range 2 {
					m := (round + arm) % 2
					ma4006Direct = m == 1
					dir := t.TempDir()
					sp, e := repIXNewSortedRefSpool(dir, len(xs), int64(conf.rows)*int64(conf.width+16))
					mustOK(t, e)
					dst, e := repIXNewRefSpool(dir, int64(conf.rows)*int64(conf.width+40))
					mustOK(t, e)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					spillAt, prefix := -1, 0
					var readN, writeN, readCalls, writeCalls uint64
					for i, x := range xs {
						// Capture just the append that crosses the original logical threshold.
						crosses := sp.f == nil && sp.memBytes()+len(x.data)+48 > repIXspoolMem
						var bef [4]uint64
						if crosses {
							prefix = len(sp.mem)
							bef = ma4006IO(t)
						}
						mustOK(t, sp.Append(x.pos, x.off, x.stream, x.cls, x.data))
						if crosses {
							aft := ma4006IO(t)
							readN, writeN, readCalls, writeCalls = aft[0]-bef[0], aft[1]-bef[1], aft[2]-bef[2], aft[3]-bef[3]
							spillAt = i
						}
					}
					mustOK(t, sp.CopySorted(dst))
					elapsed := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					var disk int64
					runHash := sha256.New()
					if sp.f != nil {
						fi, e := sp.f.Stat()
						mustOK(t, e)
						disk += fi.Size()
						for _, p := range sp.runs {
							raw, e := os.ReadFile(p)
							mustOK(t, e)
							disk += int64(len(raw))
							runHash.Write(raw)
						}
					}
					runs := [32]byte(runHash.Sum(nil))
					if round == 0 && arm == 0 {
						expectedRun = runs
						expectPrefix = prefix
					} else if runs != expectedRun || expectPrefix != prefix {
						t.Fatal("run contents or first spill boundary changed")
					}
					mustOK(t, dst.Rewind())
					got := sha256.New()
					for range sorted {
						r, e := dst.Next()
						mustOK(t, e)
						add(got, r.Pos, r.Stream, r.Class, r.Bytes)
					}
					if !bytes.Equal(expected.Sum(nil), got.Sum(nil)) {
						t.Fatal("record stream bytes or ordering changed")
					}
					if _, e := dst.Next(); e != io.EOF {
						t.Fatalf("trailing: %v", e)
					}
					mustOK(t, sp.Close())
					mustOK(t, dst.Close())
					clean, e := os.ReadDir(dir)
					mustOK(t, e)
					if len(clean) != 0 {
						t.Fatal("temporary files left")
					}
					t.Logf("MA4006 spill shape=%d rows=%d arm=%d round=%d prefix=%d spillAt=%d staged=%d rchar=%d wchar=%d syscr=%d syscw=%d ns=%d alloc=%d", id, len(xs), m, round, prefix, spillAt, disk, readN, writeN, readCalls, writeCalls, elapsed, b.TotalAlloc-a.TotalAlloc)
				}
			}
			t.Logf("MA4006 exact: %d stable sorted records matched", len(xs))
		})
	}
}

func ma4006IO(t testing.TB) (v [4]uint64) {
	raw, e := os.ReadFile("/proc/self/io")
	mustOK(t, e)
	for _, line := range strings.Split(string(raw), "\n") {
		k, n, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		var i int
		switch k {
		case "rchar":
			i = 0
		case "wchar":
			i = 1
		case "syscr":
			i = 2
		case "syscw":
			i = 3
		default:
			continue
		}
		v[i], e = strconv.ParseUint(strings.TrimSpace(n), 10, 64)
		mustOK(t, e)
	}
	return
}

func TestMA4006ManagedBoth(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old; ma4006Direct = false }()
	repIXspoolMem = 4096
	t.Run("stock", TestDF111ManagedLifecycle)
	ma4006Direct = true
	t.Run("candidate", TestDF111ManagedLifecycle)
}
