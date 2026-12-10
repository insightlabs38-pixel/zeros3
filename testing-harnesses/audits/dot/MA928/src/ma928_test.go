package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma928Mode atomic.Int64
var ma928Taken atomic.Int64

func ma928CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func ma928NativePack(t *testing.T, corpus []byte, count, width int) []byte {
	pack := binary.BigEndian.AppendUint32([]byte("PACK"), 2)
	pack = binary.BigEndian.AppendUint32(pack, uint32(count))
	var stream bytes.Buffer
	z := zlib.NewWriter(&stream)
	for i := 0; i < count; i++ {
		a := i * width
		b := corpus[a : a+width]
		pack = repGTencodeEntryHeader(pack, 3, int64(len(b)))
		stream.Reset()
		z.Reset(&stream)
		_, e := z.Write(b)
		mustOK(t, e)
		mustOK(t, z.Close())
		pack = append(pack, stream.Bytes()...)
	}
	h := sha1.Sum(pack)
	return append(pack, h[:]...)
}
func TestMA928NativeGitTable(t *testing.T) {
	for _, name := range []string{"git-ofs", "libarchive-ref", "small-table", "wide-table"} {
		t.Run(name, func(t *testing.T) {
			var data []byte
			if name == "small-table" || name == "wide-table" {
				file, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
				mustOK(t, e)
				if name == "small-table" {
					data = ma928NativePack(t, file, 13, 4096)
				} else {
					data = ma928NativePack(t, file, 8221, 88)
				}
			} else {
				var e error
				data, e = os.ReadFile("../../ma820/source/testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
				mustOK(t, e)
			}
			l := newAuthLab(t)
			l.put("sample.pack", data)
			root, _, e := l.s.repConstructAt(l.man("sample.pack"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindGit {
				t.Fatal("expected native Git")
			}
			ma928Mode.Store(0)
			meta, tab, e := gitTable(c)
			mustOK(t, e)
			metaHash := sha256.Sum256(meta)
			var capacity int64
			for _, m := range c.Rep.Members {
				capacity += m.Size
			}
			if (name == "small-table" && len(c.Rep.Members) != 1) || (name == "wide-table" && len(c.Rep.Members) < 2) {
				t.Fatal("missing size control")
			}
			for arm := range 4 {
				ma928Mode.Store(int64(arm))
				var full bytes.Buffer
				n, d, e := env.reconstruct(root.Rep, &full)
				mustOK(t, e)
				if n != int64(len(data)) || d != sha256.Sum256(data) || !bytes.Equal(full.Bytes(), data) {
					t.Fatal("native whole replay differs")
				}
			}
			for round := range 7 {
				for j := range 4 {
					arm := (round + j) % 4
					ma928Mode.Store(int64(arm))
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					hits := ma928Taken.Load()
					const repeat = 16
					w, cpu := time.Now(), ma928CPU()
					for range repeat {
						x, y, e := gitTable(c)
						mustOK(t, e)
						if sha256.Sum256(x) != metaHash || len(y) != len(tab) {
							t.Fatal("native table header differs")
						}
						for i := range y {
							if y[i] != tab[i] {
								t.Fatal("exact table row differs")
							}
						}
					}
					et, ec := time.Since(w).Microseconds(), ma928CPU()-cpu
					runtime.ReadMemStats(&b)
					hits = ma928Taken.Load() - hits
					exp := int64(0)
					if (len(c.Rep.Members) == 1 && arm&1 != 0) || (len(c.Rep.Members) > 1 && arm&2 != 0 && capacity >= 32<<10 && capacity <= 8<<20) {
						exp = repeat
					}
					if hits != exp {
						t.Fatalf("table routing %d/%d", hits, exp)
					}
					t.Logf("MA928 shape=%s round=%d arm=%d parts=%d pieces=%d table=%d hints=%d cpu=%d wall=%d B=%d N=%d", name, round, arm, len(c.Rep.Members), len(tab), capacity, hits, ec, et, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
	ma928Mode.Store(0)
}
