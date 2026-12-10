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

func ma940CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA940GitConstruct(t *testing.T) {
	for _, f := range []struct{ name, path string }{
		{"curl-level1", "../../lr-git-semantic/data/curl-lvl1.pack"},
		{"nginx-level9", "../../lr-git-semantic/data/nginx-lvl9.pack"},
		{"jq-level1", "../../lr-git-semantic/data/jq-lvl1.pack"},
		{"sha256-ofs", "../../ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ofs.pack"},
	} {
		t.Run(f.name, func(t *testing.T) {
			b, e := os.ReadFile(f.path)
			mustOK(t, e)
			want := sha256.Sum256(b)
			l := newAuthLab(t)
			l.put("sample.pack", b)
			m := l.man("sample.pack")
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			w0, c0 := time.Now(), ma940CPU()
			root, _, e := l.s.repConstructAt(m, nil, nil, 0, true)
			wall, cpu := time.Since(w0).Microseconds(), ma940CPU()-c0
			runtime.ReadMemStats(&z)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindGit {
				t.Fatal("not a native Git representation")
			}
			var replay bytes.Buffer
			n, d, e := env.reconstruct(root.Rep, &replay)
			mustOK(t, e)
			if n != int64(len(b)) || d != want || !bytes.Equal(replay.Bytes(), b) {
				t.Fatal("constructed native object replay differs")
			}
			t.Logf("MA940 name=%s input=%d digest=%x rep=%x cpu=%d wall=%d B=%d N=%d gc=%d", f.name, len(b), want, root.Rep, cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, z.NumGC-a.NumGC)
		})
	}
}
