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

func ma952CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}

type ma952Count struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (c *ma952Count) ReadAt(p []byte, o int64) (int, error) {
	c.calls++
	n, e := c.r.ReadAt(p, o)
	c.bytes += int64(n)
	return n, e
}

func TestMA952GitConstruct(t *testing.T) {
	for _, f := range []struct{ name, path string }{
		{"git", "../data/git-0-ordinary.pack"},
		{"libarchive", "../data/libarchive-0-ordinary.pack"},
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
				count := &ma952Count{}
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
				w0, c0 := time.Now(), ma952CPU()
				root, _, e := l.s.repConstructAt(m, provider, nil, 0, true)
				wall, cpu := time.Since(w0).Microseconds(), ma952CPU()-c0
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
				t.Logf("MA952 name=%s source=%s input=%d digest=%x rep=%x cpu=%d wall=%d B=%d N=%d gc=%d backingCalls=%d backingBytes=%d", f.name, kind, len(b), want, root.Rep, cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, z.NumGC-a.NumGC, count.calls, count.bytes)
			})
		}
	}
}
