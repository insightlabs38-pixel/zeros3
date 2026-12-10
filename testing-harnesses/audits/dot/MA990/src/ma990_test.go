package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma990Mode atomic.Int64

func ma990CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA990NativeExecutableBuild(t *testing.T) {
	for _, f := range []string{"go-linux", "gofmt-windows.exe"} {
		t.Run(f, func(t *testing.T) {
			data, e := os.ReadFile("../data/" + f)
			mustOK(t, e)
			want := sha256.Sum256(data)
			var baseRoot, baseBody [32]byte
			var baseSize int64
			for round := range 4 {
				for j := range 4 {
					arm := (round + j) % 4
					ma990Mode.Store(int64(arm))
					l := newAuthLab(t)
					l.put(f, data)
					m := l.man(f)
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := ma990CPU(), time.Now()
					root, can, e := l.s.repConstructCanon(m, nil, 0, nil, true)
					wall, cpu := time.Since(w).Microseconds(), ma990CPU()-c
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
					t.Logf("MA990 fixture=%s arm=%d round=%d bytes=%d body=%d input=%x canonical=%x rep=%x cpu=%d wall=%d B=%d N=%d gc=%d", f, arm, round, len(data), baseSize, want, baseBody, baseRoot, cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, z.NumGC-a.NumGC)
				}
			}
		})
	}
	ma990Mode.Store(0)
}
