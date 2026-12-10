package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma983Window atomic.Int64

func ma983CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}

type ma983Counter struct {
	r        io.ReaderAt
	calls, n int64
}

func (r *ma983Counter) ReadAt(b []byte, p int64) (int, error) {
	n, e := r.r.ReadAt(b, p)
	r.calls++
	r.n += int64(n)
	return n, e
}
func TestMA983Holdout(t *testing.T) {
	name, route, arm := os.Getenv("MA983_FIXTURE"), os.Getenv("MA983_ROUTE"), os.Getenv("MA983_ARM")
	if name == "" || route == "" || arm == "" {
		t.Fatal("fixture, route and arm required")
	}
	path := "../../ma982/data/current-" + name + ".db"
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	known := sha256.Sum256(b)
	var source io.ReaderAt = bytes.NewReader(b)
	if route == "file" {
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		source = f
	}
	var rr = &ma983Counter{r: source}
	if arm == "window" {
		ma983Window.Store(64 << 10)
	} else {
		ma983Window.Store(0)
	}
	one := func() ([32]byte, error) {
		h := sha256.New()
		hdr, ns, e := sqliteEncode(rr, int64(len(b)), func(id [32]byte, v []byte, node bool) error {
			h.Write(id[:])
			var q [9]byte
			binary.LittleEndian.PutUint64(q[:], uint64(len(v)))
			if node {
				q[8] = 1
			}
			h.Write(q[:])
			return nil
		})
		h.Write(hdr)
		for _, k := range ns {
			h.Write(k[:])
		}
		var x [32]byte
		copy(x[:], h.Sum(nil))
		return x, e
	}
	want, e := one()
	if e != nil {
		t.Fatal(e)
	}
	rr.n, rr.calls = 0, 0
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	cs, ws := ma983CPU(), time.Now()
	const repeat = 8
	for range repeat {
		proof, e := one()
		if e != nil || proof != want {
			t.Fatal("unexpected SQLite emission proof", proof, e)
		}
	}
	wall, cpu := time.Since(ws).Microseconds(), ma983CPU()-cs
	runtime.ReadMemStats(&z)
	t.Logf("MA983 fixture=%s route=%s arm=%s repeat=%d input=%x proof=%x calls=%d read=%d wall=%d cpu=%d B=%d N=%d", name, route, arm, repeat, known, want, rr.calls, rr.n, wall, cpu, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
}
