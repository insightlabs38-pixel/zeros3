package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma941CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}

type ma941Count struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (c *ma941Count) ReadAt(p []byte, o int64) (int, error) {
	c.calls++
	n, e := c.r.ReadAt(p, o)
	c.bytes += int64(n)
	return n, e
}

func TestMA941GitConstruct(t *testing.T) {
	for _, f := range []struct{ name, path string }{
		{"curl-level1", "../../lr-git-semantic/data/curl-lvl1.pack"},
		{"nginx-level9", "../../lr-git-semantic/data/nginx-lvl9.pack"},
		{"sha256-ofs", "../../ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ofs.pack"},
	} {
		for _, kind := range []string{"manifest", "explicit-file"} {
			t.Run(f.name+"/"+kind, func(t *testing.T) {
				b, e := os.ReadFile(f.path)
				mustOK(t, e)
				want := sha256.Sum256(b)
				l := newAuthLab(t)
				l.put("sample.pack", b)
				m := l.man("sample.pack")
				var provider io.ReaderAt
				count := &ma941Count{}
				if kind == "explicit-file" {
					q, e := os.Open(f.path)
					mustOK(t, e)
					defer q.Close()
					count.r = q
					provider = count
				}

				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				w0, c0 := time.Now(), ma941CPU()
				root, _, e := l.s.repConstructAt(m, provider, nil, 0, true)
				wall, cpu := time.Since(w0).Microseconds(), ma941CPU()-c0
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
				t.Logf("MA941 name=%s source=%s input=%d digest=%x rep=%x cpu=%d wall=%d B=%d N=%d gc=%d backingCalls=%d backingBytes=%d", f.name, kind, len(b), want, root.Rep, cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, z.NumGC-a.NumGC, count.calls, count.bytes)
			})
		}
	}
}
