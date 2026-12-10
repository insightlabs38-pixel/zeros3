package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma986Window, ma986PackCalls, ma986PackBytes atomic.Int64

type ma986Count struct {
	r           io.ReaderAt
	calls, read int64
}

func (c *ma986Count) ReadAt(b []byte, p int64) (int, error) {
	n, e := c.r.ReadAt(b, p)
	c.calls++
	c.read += int64(n)
	return n, e
}
func ma986CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA986Manifest(t *testing.T) {
	f, layout, arm := os.Getenv("MA986_FIXTURE"), os.Getenv("MA986_LAYOUT"), os.Getenv("MA986_ARM")
	if f == "" || layout == "" || arm == "" {
		t.Fatal("set fixture, layout and arm")
	}
	dir := fmt.Sprintf("../../ma984/stores/%s-%s", f, layout)
	mark, e := os.ReadFile(dir + "/.prepared")
	mustOK(t, e)
	data, e := os.ReadFile("../../ma982/data/current-" + f + ".db")
	mustOK(t, e)
	if string(mark) != fmt.Sprintf("%x\n", sha256.Sum256(data)) {
		t.Fatal("source fixture pin differs")
	}
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	_, man := repManifestOf(t, s, "b", "data.db")
	if man.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) || man.TotalLength != int64(len(data)) {
		t.Fatal("manifest pins differ")
	}
	mode := int64(0)
	switch arm {
	case "batch":
		mode = 1
	case "prefix":
		mode = 2
	case "prefix-batch":
		mode = 3
	case "baseline-a", "baseline-b":
	default:
		t.Fatal("unknown arm", arm)
	}
	ma986Window.Store(mode)
	one := func(clear bool) (proof [32]byte, calls, read int64, e error) {
		if clear {
			s.ccache.purge()
		}
		a := s.newManifestReaderAt(man)
		defer a.close()
		cc := &ma986Count{r: a}
		h := sha256.New()
		head, nodes, e := sqliteEncode(cc, int64(len(data)), func(id [32]byte, b []byte, node bool) error {
			h.Write(id[:])
			var lens [9]byte
			binary.LittleEndian.PutUint64(lens[:], uint64(len(b)))
			if node {
				lens[8] = 1
			}
			h.Write(lens[:])
			return nil
		})
		h.Write(head)
		for _, n := range nodes {
			h.Write(n[:])
		}
		copy(proof[:], h.Sum(nil))
		return proof, cc.calls, cc.read, e
	}
	want, _, _, err := one(false)
	mustOK(t, err)
	for _, fresh := range []bool{false, true} {
		runtime.GC()
		var a, z runtime.MemStats
		runtime.ReadMemStats(&a)
		p0, c0 := ma986PackBytes.Load(), ma986PackCalls.Load()
		cs, ws := ma986CPU(), time.Now()
		var calls, read int64
		const repeat = 5
		for range repeat {
			p, k, n, e := one(fresh)
			mustOK(t, e)
			if p != want {
				t.Fatal("native manifest emitted a different recipe")
			}
			calls += k
			read += n
		}
		wall, cpu := time.Since(ws).Microseconds(), ma986CPU()-cs
		runtime.ReadMemStats(&z)
		t.Logf("MA986 fixture=%s layout=%s fresh=%v arm=%s proof=%x repeat=%d calls=%d read=%d packB=%d packCalls=%d B=%d N=%d wall=%d cpu=%d", f, layout, fresh, arm, want, repeat, calls, read, ma986PackBytes.Load()-p0, ma986PackCalls.Load()-c0, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, wall, cpu)
	}
}
