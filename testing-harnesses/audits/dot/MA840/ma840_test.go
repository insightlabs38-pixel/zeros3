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

func ma840CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA840NativeGitRead(t *testing.T) {
	name := os.Getenv("MA840_FIXTURE")
	if name == "" {
		t.Skip("native build benchmark invocation only")
	}
	mode := os.Getenv("MA840_MODE")
	if len(mode) != 1 || mode[0] < '0' || mode[0] > '3' {
		t.Fatal("invalid test arm")
	}

	b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
	mustOK(t, e)
	l := newAuthLab(t)
	l.put("scope.pack", b)
	man := l.man("scope.pack")
	ma840Mode = 0
	root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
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
	ma840Mode = int(mode[0] - '0')
	var whole = byteRange{0, int64(len(b)) - 1}
	lo := int64(len(b) / 2)
	hi := min(lo+4095, int64(len(b))-1)
	middle := byteRange{lo, hi}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	w, cpu0 := time.Now(), ma840CPU()
	wholeCalls, rangeCalls := 0, 0
	for range 6 {
		start := ma840Hits
		if got := l.read("scope.pack", whole); !bytes.Equal(got, b) {
			t.Fatal("whole Git replay differs")
		}
		wholeCalls += ma840Hits - start
		start = ma840Hits
		if got := l.read("scope.pack", middle); !bytes.Equal(got, b[lo:hi+1]) {
			t.Fatal("middle Git range differs")
		}
		rangeCalls += ma840Hits - start
	}
	if wholeCalls != 6 {
		t.Fatalf("did not measure all whole Git decoder calls: %d", wholeCalls)
	}
	wall, cpu := time.Since(w), ma840CPU()-cpu0
	runtime.ReadMemStats(&z)
	t.Logf("MA840 fixture=%s mode=%d rep=%x descs=%d cpu=%d wall=%d B=%d N=%d whole_calls=%d range_calls=%d", name, ma840Mode, root.Rep, len(root.Descs), cpu, wall.Microseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, wholeCalls, rangeCalls)
}
