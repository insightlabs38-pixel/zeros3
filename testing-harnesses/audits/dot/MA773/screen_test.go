package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma773CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}

func TestMA773NativeOpenValidation(t *testing.T) {
	body, e := os.ReadFile(os.Getenv("MA773_NAMES"))
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(names) != 2880 {
		t.Fatal("native name fixture")
	}
	for _, shape := range []struct {
		name             string
		buckets, history int
	}{{"one", 1, 0}, {"many", 32, 0}, {"history", 4, 3}} {
		t.Run(shape.name, func(t *testing.T) {
			root := t.TempDir()
			w, e := openStore(root, true, true)
			mustOK(t, e)
			bs := make([]string, shape.buckets)
			for i := range bs {
				bs[i] = fmt.Sprintf("dataset-%03d", i)
				mustOK(t, w.CreateBucket(bs[i]))
			}
			for n := range shape.history + 1 {
				for i, key := range names {
					_, e := w.PutObject(bs[i%len(bs)], key, p1cBody(n*len(names)+i, 112), "application/x-test", nil)
					mustOK(t, e)
				}
			}
			w.sealSegments()
			mustOK(t, w.nsConsolidate(true))
			_, e = w.PutObject(bs[0], "tail", []byte("journal suffix"), "application/x-test", nil)
			mustOK(t, e)
			w.sealSegments()
			mustOK(t, w.Close())
			r, e := openStore(root, false, false)
			mustOK(t, e)
			want := sha256.Sum256([]byte(nsDump(t, r)))
			mustOK(t, r.Close())
			for mode := range 3 {
				ma773Tail, ma773CachedSep = mode&1 != 0, mode&2 != 0
				x, e := openStore(root, false, true)
				mustOK(t, e)
				mustOK(t, x.Degraded())
				if x.ns.gen == nil || sha256.Sum256([]byte(nsDump(t, x))) != want {
					t.Fatal("native checkpoint projection differs")
				}
				mustOK(t, x.Close())
			}
			for _, cp := range []bool{true, false} {
				if !cp && shape.name != "history" {
					continue
				}
				modes := 3
				if !cp {
					modes = 2
				}
				for round := range 9 {
					for slot := range modes {
						mode := (round + slot) % modes
						if !cp {
							mode *= 2
						}
						ma773Tail, ma773CachedSep = mode&1 != 0, mode&2 != 0
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start, c := time.Now(), ma773CPU()
						for range 3 {
							x, e := openStore(root, false, cp)
							mustOK(t, e)
							if (x.ns.gen != nil) != cp {
								t.Fatal("mode drift")
							}
							mustOK(t, x.Close())
						}
						wall, cpu := time.Since(start), ma773CPU()-c
						runtime.ReadMemStats(&b)
						t.Logf("MA773 shape=%s cp=%t r=%d mode=%d cpu=%d wall=%d B=%d N=%d", shape.name, cp, round, mode, cpu, wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
			ma773Tail, ma773CachedSep = false, false
		})
	}
}
