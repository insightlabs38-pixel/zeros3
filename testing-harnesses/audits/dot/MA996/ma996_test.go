package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma996Mode atomic.Int64

func ma996CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA996NativeExecutableBuild(t *testing.T) {
	for _, f := range []string{"link-linux", "asm-windows.exe"} {
		t.Run(f, func(t *testing.T) {
			data, e := os.ReadFile("../../ma992/data/" + f)
			mustOK(t, e)
			want := sha256.Sum256(data)
			var baseRoot, baseBody [32]byte
			var baseSize int64
			modes := []int{0, 1, 2, 4, 7, 8}
			for round := range 5 {
				for j := range modes {
					arm := modes[(round+j)%len(modes)]
					ma996Mode.Store(int64(arm))
					l := newAuthLab(t)
					l.put(f, data)
					m := l.man(f)
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := ma996CPU(), time.Now()
					root, can, e := l.s.repConstructCanon(m, nil, 0, nil, true)
					wall, cpu := time.Since(w).Microseconds(), ma996CPU()-c
					runtime.ReadMemStats(&z)
					mustOK(t, e)
					if baseRoot == ([32]byte{}) {
						baseRoot, baseBody, baseSize = root.Rep, can.SHA, can.Size
					}
					if root.Rep != baseRoot || can.SHA != baseBody || can.Size != baseSize {
						t.Fatal("canonical identity differs", f, arm)
					}
					src := l.s.newRepSource(root.Descs, nil)
					env := &repEnv{Src: src, Limits: repProdLimits, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
						if h != can.SHA || n != can.Size {
							return nil, errRepMissing
						}
						return can.File, nil
					}}
					call, e := env.open(root.Rep)
					mustOK(t, e)
					if call.Rep.Kind != repKindExe {
						t.Fatal("native executable representation not used")
					}
					var out bytes.Buffer
					n, h, e := env.reconstruct(root.Rep, &out)
					mustOK(t, e)
					if h != want || n != int64(len(data)) || !bytes.Equal(out.Bytes(), data) {
						t.Fatal("exact native executable bytes differed")
					}
					src.close()
					can.close()
					l.close()
					mustOK(t, os.RemoveAll(l.dir)) // this arm owns its test-only TempDir
					t.Logf("MA996 fixture=%s arm=%d round=%d bytes=%d body=%d input=%x canonical=%x rep=%x cpu=%d wall=%d B=%d N=%d gc=%d", f, arm, round, len(data), baseSize, want, baseBody, baseRoot, cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, z.NumGC-a.NumGC)
				}
			}
		})
	}
	ma996Mode.Store(0)
}

// Feed ordered, disjoint rewritten ranges; active interval endpoints are open.
type ma996Rest struct {
	rs   []uint16
	a, b int64
}

func (t *ma996Rest) add(a, end int64) {
	b := end + exeLookBack
	if t.b > 0 && a < t.b {
		t.b = max(t.b, b)
		return
	}
	t.flush()
	t.a, t.b = a, b
}
func (t *ma996Rest) flush() {
	if t.b == 0 {
		return
	}
	// Stock carries its span cursor across block boundaries: after advancing
	// the first boundary through a merged interval, later boundaries in
	// that same interval do not revisit consumed spans.
	i := t.a/exeBlock + 1
	if i < int64(len(t.rs)) && i*exeBlock < t.b {
		t.rs[i] = uint16(min(t.b-i*exeBlock, 0xffff))
	}
	t.a, t.b = 0, 0
}
func ma996PointerClash(m map[uint32]uint64, w uint64) bool {
	if ma996Mode.Load()&4 != 0 && w&^0xffffffff != exeTag {
		return false
	}
	_, clash := m[uint32(w)]
	return clash && w&^0xffffffff == exeTag
}
func TestMA996RestartParity(t *testing.T) {
	check := func(spans [][2]int64, n int64) {
		t.Helper()
		x := ma996Rest{rs: make([]uint16, (n+exeBlock-1)/exeBlock)}
		for _, r := range spans {
			x.add(r[0], r[1])
		}
		x.flush()
		if !slices.Equal(x.rs, exeRestarts(spans, n)) {
			t.Fatal("restart geometry differs")
		}
	}
	const n = 3*exeBlock + 7
	check(nil, n)
	check([][2]int64{{exeBlock - 13, exeBlock - 5}, {exeBlock, exeBlock + 6}, {2*exeBlock - 5, 2 * exeBlock}}, n)
	var dense [][2]int64
	for i := int64(exeBlock - 100); i+5 < n; i += 5 {
		dense = append(dense, [2]int64{i, i + 5})
	}
	check(dense, n)
	r := rand.New(rand.NewPCG(173, 13))
	for round := range 600 {
		var spans [][2]int64
		p := int64(0)
		for _, block := range []int64{exeBlock, 2 * exeBlock, 3 * exeBlock} {
			p = max(p, block-240)
			for i := 0; i < r.IntN(80) && p+5 < n; i++ {
				p += int64(r.IntN(9))
				k := int64(r.IntN(4) + 5)
				if p+k > n {
					break
				}
				spans = append(spans, [2]int64{p, p + k})
				p += k
			}
		}
		check(spans, n)
		_ = round
	}
}
