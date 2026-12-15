package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var ma4008Packed bool
var ma4008Observe func()

func TestMA4008SpoolPackedRuns(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old; ma4008Packed = false; ma4008Observe = nil }()
	for id, conf := range []struct{ rows, width, cap int }{{96, 512, 1 << 20}, {28, 120 << 10, 2 << 20}, {50000, 0, 1 << 20}, {240000, 6, 1 << 20}, {25000, 900, 2 << 20}} {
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
			expectCount := -1
			var observedFD [2]int
			n := 5
			if testRace {
				n = 1
			}
			for round := range n {
				for arm := range 2 {
					m := (round + arm) % 2
					ma4008Packed = m == 1
					dir := t.TempDir()
					sp, e := repIXNewSortedRefSpool(dir, len(xs), int64(conf.rows)*int64(conf.width+16))
					mustOK(t, e)
					dst, e := repIXNewRefSpool(dir, int64(conf.rows)*int64(conf.width+40))
					mustOK(t, e)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for _, x := range xs {
						mustOK(t, sp.Append(x.pos, x.off, x.stream, x.cls, x.data))
					}
					if round == 0 {
						ma4008Observe = func() { observedFD[m] = ma4008FDs(t, dir) }
					}
					err := sp.CopySorted(dst)
					ma4008Observe = nil
					mustOK(t, err)
					peakFD := observedFD[m]
					elapsed := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					var disk int64
					runHash := sha256.New()
					nr := len(sp.runs) + len(sp.packedSpans)
					if sp.f != nil {
						fi, e := sp.f.Stat()
						mustOK(t, e)
						disk += fi.Size()
						if m == 0 {
							for _, p := range sp.runs {
								raw, e := os.ReadFile(p)
								mustOK(t, e)
								disk += int64(len(raw))
								runHash.Write(raw)
							}
							if peakFD != nr+1 {
								t.Fatalf("stock descriptors=%d runs=%d", peakFD, nr)
							}
						} else {
							var spanEnd int64
							for _, v := range sp.packedSpans {
								if v.offset != spanEnd || v.length <= 0 {
									t.Fatal("noncontiguous packed extents")
								}
								n, e := io.Copy(runHash, io.NewSectionReader(sp.packedRunFile, v.offset, v.length))
								mustOK(t, e)
								if n != v.length {
									t.Fatal("short packed section")
								}
								spanEnd += n
							}
							q, e := sp.packedRunFile.Stat()
							mustOK(t, e)
							if spanEnd != q.Size() || peakFD != 2 {
								t.Fatalf("packed descriptors=%d runs=%d; packed size %d of %d", peakFD, nr, spanEnd, q.Size())
							}
							disk += spanEnd
						}
					} else if peakFD != 0 || nr != 0 || sp.packedRunFile != nil {
						t.Fatal("no-spill control opened runs")
					}
					runs := [32]byte(runHash.Sum(nil))
					if round == 0 && arm == 0 {
						expectedRun = runs
						expectCount = nr
					} else if runs != expectedRun || expectCount != nr {
						t.Fatal("run stream changed")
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
					if round > 0 || testRace {
						t.Logf("MA4008 spool shape=%d rows=%d arm=%d round=%d runs=%d fds=%d staged=%d ns=%d alloc=%d", id, len(xs), m, round, nr, peakFD, disk, elapsed, b.TotalAlloc-a.TotalAlloc)
					} else {
						t.Logf("MA4008 descriptor probe shape=%d arm=%d runs=%d fds=%d", id, m, nr, peakFD)
					}
				}
			}
			t.Logf("MA4008 exact: %d stable sorted records matched", len(xs))
		})
	}
}

func ma4008FDs(t testing.TB, dir string) (count int) {
	fds, e := os.ReadDir("/proc/self/fd")
	mustOK(t, e)
	for _, f := range fds {
		p, e := os.Readlink(filepath.Join("/proc/self/fd", f.Name()))
		if e == nil && strings.HasPrefix(p, dir+string(os.PathSeparator)) {
			count++
		}
	}
	return
}

func TestMA4008SpoolSectionShort(t *testing.T) {
	old := repIXspoolMem
	repIXspoolMem = 4096
	ma4008Packed = true
	defer func() { repIXspoolMem = old; ma4008Packed = false }()
	dir := t.TempDir()
	sp, e := repIXNewSortedRefSpool(dir, 9000, 4<<20)
	mustOK(t, e)
	dst, e := repIXNewRefSpool(dir, 4<<20)
	mustOK(t, e)
	for j := range 9000 {
		raw := make([]byte, 40)
		binary.LittleEndian.PutUint64(raw, uint64(j))
		mustOK(t, sp.Append(int64(j%7), int64(j%17), 1, 0, raw))
	}
	if len(sp.packedSpans) < 2 {
		t.Fatal("did not make multiple sections")
	}
	sp.packedSpans[0].length--
	if e := sp.CopySorted(dst); e == nil {
		t.Fatal("missing tail of section accepted")
	}
	mustOK(t, sp.Close())
	mustOK(t, dst.Close())
	left, e := os.ReadDir(dir)
	mustOK(t, e)
	if len(left) != 0 {
		t.Fatal("short section left spool files")
	}
}

func TestMA4008ManagedBoth(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old; ma4008Packed = false }()
	repIXspoolMem = 4096
	t.Run("stock", TestDF111ManagedLifecycle)
	ma4008Packed = true
	t.Run("candidate", TestDF111ManagedLifecycle)
}
