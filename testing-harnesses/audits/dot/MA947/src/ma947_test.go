package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func ma947Archive(t *testing.T, name string) []byte {
	t.Helper()
	raw, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
	mustOK(t, e)
	gz, e := gzip.NewReader(bytes.NewReader(raw))
	mustOK(t, e)
	plain := make([]byte, 4<<20)
	_, e = io.ReadFull(gz, plain)
	mustOK(t, e)
	mustOK(t, gz.Close())
	var output bytes.Buffer
	z := zip.NewWriter(&output)
	add := func(name string, mode uint16, data []byte) {
		w, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: mode})
		mustOK(t, e)
		_, e = w.Write(data)
		mustOK(t, e)
	}
	switch name {
	case "stored-fanout":
		for i := 0; i < 64; i++ {
			add(fmt.Sprintf("stored/%03d", i), zip.Store, plain[i*32768:(i+1)*32768])
		}
	case "tiny-mixed":
		for i := 0; i < 40; i++ {
			m := uint16(zip.Store)
			if i%4 == 0 {
				m = zip.Deflate
			}
			add(fmt.Sprintf("tiny/%03d", i), m, plain[i*2048:(i+1)*2048])
		}
	case "small-mixed":
		add("stored", zip.Store, raw[:24<<10])
		add("deflated", zip.Deflate, plain[:64<<10])
	case "entry-fanout":
		for i := 0; i < 128; i++ {
			data := plain[i*32768 : (i+1)*32768]
			mode := uint16(zip.Deflate)
			if i%9 == 0 {
				mode = zip.Store
			}
			add(fmt.Sprintf("entry/%03d", i), mode, data)
		}
	case "wide-deflate":
		add("large", zip.Deflate, plain)
		add("tail", zip.Store, raw[:33<<10])
	}
	mustOK(t, z.Close())
	return output.Bytes()
}

var ma947Mode atomic.Int64

func ma947CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA947ZipParallel(t *testing.T) {
	for _, name := range []string{"stored-fanout", "tiny-mixed", "entry-fanout", "wide-deflate"} {
		t.Run(name, func(t *testing.T) {
			data := ma947Archive(t, name)
			l := newAuthLab(t)
			l.put("sample.zip", data)
			root, canon, e := l.s.repConstructCanon(l.man("sample.zip"), nil, 0, nil, false)
			mustOK(t, e)
			defer canon.close()
			s := l.s.newRepSource(root.Descs, nil)
			defer s.close()
			env := &repEnv{Src: s, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes), Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
				if h != canon.SHA || n != canon.Size {
					return nil, errRepMissing
				}
				return canon.File, nil
			}}
			c, e := env.open(root.Rep)
			mustOK(t, e)
			table, e := zipParse(c)
			mustOK(t, e)
			var def int
			var plain int64
			for _, s := range table {
				if s.kind == zipSegDeflate {
					def++
					plain += s.plainLen
				}
			}
			digest := sha256.Sum256(data)
			for arm := range 3 {
				ma947Mode.Store(int64(arm))
				var out bytes.Buffer
				n, d, e := env.reconstruct(root.Rep, &out)
				mustOK(t, e)
				if n != int64(len(data)) || d != digest || !bytes.Equal(out.Bytes(), data) {
					t.Fatal("different native archive")
				}
			}
			for round := range 5 {
				for j := range 3 {
					arm := (round + j) % 3
					ma947Mode.Store(int64(arm))
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					w, t0 := time.Now(), ma947CPU()
					repeat := 3
					for range repeat {
						n, d, e := env.reconstruct(root.Rep, io.Discard)
						mustOK(t, e)
						if n != int64(len(data)) || d != digest {
							t.Fatal("native replay proof changed")
						}
					}
					elapsed, cpu := time.Since(w).Microseconds(), ma947CPU()-t0
					runtime.ReadMemStats(&b)
					t.Logf("MA947 name=%s round=%d arm=%d segments=%d deflate=%d plainDeflate=%d digest=%x cpu=%d wall=%d B=%d N=%d", name, round, arm, len(table), def, plain, digest, cpu, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
	ma947Mode.Store(0)
}
