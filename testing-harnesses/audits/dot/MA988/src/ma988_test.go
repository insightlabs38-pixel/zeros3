package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func ma988CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}

var ma988Mode atomic.Bool
var ma988Seen, ma988Eligible, ma988Applied, ma988PageCalls atomic.Int64

func TestMA988NestedSQLiteFileSource(t *testing.T) {
	b, e := os.ReadFile("../../ma982/data/current-1024.db")
	mustOK(t, e)
	var plain bytes.Buffer
	tw := tar.NewWriter(&plain)
	mustOK(t, tw.WriteHeader(&tar.Header{Name: "independent.db", Size: int64(len(b)), Mode: 0600}))
	_, e = tw.Write(b)
	mustOK(t, e)
	mustOK(t, tw.Close())
	var gz bytes.Buffer
	z := gzip.NewWriter(&gz)
	_, e = z.Write(plain.Bytes())
	mustOK(t, e)
	mustOK(t, z.Close())
	for _, route := range []struct {
		name     string
		bytes    []byte
		explicit bool
	}{
		{"explicit-tar-file", plain.Bytes(), true}, {"manifest-gzip-tar", gz.Bytes(), false},
	} {
		t.Run(route.name, func(t *testing.T) {
			arm := os.Getenv("MA988_ARM")
			if arm != "baseline-a" && arm != "baseline-b" && arm != "window" {
				t.Fatal("bad arm")
			}
			enabled := arm == "window"
			{
				ma988Mode.Store(enabled)
				start, eligible, applied, calls := ma988Seen.Load(), ma988Eligible.Load(), ma988Applied.Load(), ma988PageCalls.Load()
				l := newAuthLab(t)
				l.put("input", route.bytes)
				m := l.man("input")
				var root *repRoot
				var f *os.File
				if route.explicit {
					path := filepath.Join(t.TempDir(), "fixture.tar")
					mustOK(t, os.WriteFile(path, route.bytes, 0600))
					var e error
					f, e = os.Open(path)
					mustOK(t, e)
					defer f.Close()
				}
				runtime.GC()
				var memA, memB runtime.MemStats
				runtime.ReadMemStats(&memA)
				began, c0 := time.Now(), ma988CPU()
				if route.explicit {
					root, _, e = l.s.repConstructAt(m, f, nil, 0, false)
				} else {
					root, e = l.s.repConstruct(m)
				}
				elapsed, cpu := time.Since(began).Microseconds(), ma988CPU()-c0
				runtime.ReadMemStats(&memB)
				mustOK(t, e)
				src := l.s.newRepSource(root.Descs, nil)
				env := &repEnv{Src: src, Limits: repProdLimits}
				var out bytes.Buffer
				n, sum, e := env.reconstruct(root.Rep, &out)
				src.close()
				mustOK(t, e)
				if n != int64(len(route.bytes)) || sum != sha256.Sum256(route.bytes) || !bytes.Equal(out.Bytes(), route.bytes) {
					t.Fatal("nested whole replay changed")
				}
				active := ma988Applied.Load() - applied
				if route.explicit && enabled && active == 0 {
					t.Fatal("known nested file source did not use the guard")
				}
				if !enabled && active != 0 {
					t.Fatal("inactive guard ran")
				}
				t.Logf("MA988 route=%s arm=%s seen=%d file=%d windows=%d pages=%d rep=%x sha=%x cpu=%d wall=%d B=%d", route.name, arm, ma988Seen.Load()-start, ma988Eligible.Load()-eligible, active, ma988PageCalls.Load()-calls, root.Rep, sum, cpu, elapsed, memB.TotalAlloc-memA.TotalAlloc)
			}
		})
	}
	ma988Mode.Store(false)
}
