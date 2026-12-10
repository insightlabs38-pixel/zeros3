package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma837CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA837NativeGitBuild(t *testing.T) {
	name := os.Getenv("MA837_FIXTURE")
	if name == "" {
		t.Skip("native build benchmark invocation only")
	}
	mode := os.Getenv("MA837_MODE")
	if len(mode) != 1 || mode[0] < '0' || mode[0] > '3' {
		t.Fatal("invalid test arm")
	}
	ma837Mode = int(mode[0] - '0')
	b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
	mustOK(t, e)
	l := newAuthLab(t)
	l.put("scope.pack", b)
	man := l.man("scope.pack")
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	w, c := time.Now(), ma837CPU()
	root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
	wall, cpu := time.Since(w), ma837CPU()-c
	runtime.ReadMemStats(&z)
	mustOK(t, e)
	src := l.s.newRepSource(root.Descs, nil)
	call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
	mustOK(t, e)
	if call.Rep.Kind != repKindGit {
		t.Fatal("native Git recognition not exercised")
	}
	src.close()
	dig := sha256.Sum256(b)
	mustOK(t, l.s.authPublish(&authRecord{SHA: dig, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
	got := l.read("scope.pack", byteRange{0, int64(len(b)) - 1})
	if !bytes.Equal(got, b) {
		t.Fatal("native constructed representation changed bytes")
	}
	t.Logf("MA837 fixture=%s mode=%d rep=%x descs=%d cpu=%d wall=%d B=%d N=%d", name, ma837Mode, root.Rep, len(root.Descs), cpu, wall.Microseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
}
