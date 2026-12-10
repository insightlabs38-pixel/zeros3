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

var ma984Window atomic.Int64

type ma984Count struct {
	r           io.ReaderAt
	calls, read int64
}

func (c *ma984Count) ReadAt(b []byte, p int64) (int, error) {
	n, e := c.r.ReadAt(b, p)
	c.calls++
	c.read += int64(n)
	return n, e
}
func ma984CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA984Prepare(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	useLooseLayout(t, "named preparation reproduces distinct actual source layouts")
	for _, f := range []string{"512", "1024"} {
		data, e := os.ReadFile("../../ma982/data/current-" + f + ".db")
		mustOK(t, e)
		for _, layout := range []string{"loose", "packed"} {
			dir := fmt.Sprintf("../stores/%s-%s", f, layout)
			if _, e := os.Stat(dir + "/.prepared"); e == nil {
				continue
			}
			mustOK(t, os.MkdirAll(dir, 0755))
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			_, e = s.PutObject("b", "data.db", data, "application/x-sqlite3", nil)
			mustOK(t, e)
			s.Close()
			if layout == "packed" {
				opt := repSmallCompact()
				opt.PackSmall = true
				report, e := compactStore(dir, opt)
				mustOK(t, e)
				if report.ChunksPacked == 0 {
					t.Fatal("expected actual packed store")
				}
				t.Logf("MA984 prepared fixture=%s layout=%s chunks=%d bytes=%d", f, layout, report.ChunksPacked, report.PackBytes)
			}
			mustOK(t, os.WriteFile(dir+"/.prepared", []byte(fmt.Sprintf("%x\n", sha256.Sum256(data))), 0600))
		}
	}
}
func TestMA984Manifest(t *testing.T) {
	f, layout, arm := os.Getenv("MA984_FIXTURE"), os.Getenv("MA984_LAYOUT"), os.Getenv("MA984_ARM")
	if f == "" || layout == "" || arm == "" {
		t.Fatal("set fixture, layout and arm")
	}
	dir := fmt.Sprintf("../stores/%s-%s", f, layout)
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
	if arm == "window" {
		ma984Window.Store(64 << 10)
	} else {
		ma984Window.Store(0)
	}
	one := func(clear bool) (proof [32]byte, calls, read int64, e error) {
		if clear {
			s.ccache.purge()
		}
		a := s.newManifestReaderAt(man)
		defer a.close()
		cc := &ma984Count{r: a}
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
		cs, ws := ma984CPU(), time.Now()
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
		wall, cpu := time.Since(ws).Microseconds(), ma984CPU()-cs
		runtime.ReadMemStats(&z)
		t.Logf("MA984 fixture=%s layout=%s fresh=%v arm=%s proof=%x repeat=%d calls=%d read=%d B=%d N=%d wall=%d cpu=%d", f, layout, fresh, arm, want, repeat, calls, read, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, wall, cpu)
	}
}
