package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

var dexhash893Mode bool

func dexhash893CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogDEXHash893(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_893_ROOT")
	for _, name := range []string{"kiss-228.dex", "kiss-229.dex", "calendar-23.dex", "calendar-25.dex", "loop-20300.dex", "loop-20302.dex"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "dex111-corpus", name))
			if e != nil {
				t.Fatal(e)
			}
			var meta []byte
			var comps [][]byte
			for _, mode := range []bool{false, true} {
				dexhash893Mode = mode
				r := bytes.NewReader(raw)
				f, e := repDXParse(r, int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
				if e != nil {
					t.Fatal(e)
				}
				var c [][]byte
				rep, e := repDXEncodeAt(f, r, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { c = append(c, bytes.Clone(b)); return nil }})
				if e != nil {
					t.Fatal(e)
				}
				if !mode {
					meta, comps = rep.Meta, c
				} else {
					if !bytes.Equal(meta, rep.Meta) || len(c) != len(comps) {
						t.Fatal("native component geometry")
					}
					for i := range c {
						if !bytes.Equal(c[i], comps[i]) {
							t.Fatal("exact component stream", i)
						}
					}
				}
				out, e := repDXDecode(rep.Meta, c)
				if e != nil || !bytes.Equal(raw, out) {
					t.Fatal("exact native decode", e)
				}
			}
			for n := 0; n < 4; n++ {
				for j := 0; j < 2; j++ {
					mode := (n + j) % 2
					dexhash893Mode = mode == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), dexhash893CPU()
					got, e := repDXDecode(meta, comps)
					wall, spent := time.Since(at), dexhash893CPU()-cpu
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(raw, got) {
						t.Fatal("exact full native body", e)
					}
					t.Logf("dexhash893 name=%s pair=%d mode=%d bytes=%d alloc=%d calls=%d cpu=%s wall=%s sha=%x", name, n, mode, len(raw), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, spent, wall, sha256.Sum256(got))
				}
			}
			dexhash893Mode = false
		})
	}
}
