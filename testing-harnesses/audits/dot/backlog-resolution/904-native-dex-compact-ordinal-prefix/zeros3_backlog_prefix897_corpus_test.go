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

func cpu897() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogPrefixCorpus897(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_897_ROOT")
	for _, family := range []string{"dex", "clr"} {
		var names []string
		if family == "dex" {
			for _, n := range []string{"kiss-228.dex", "kiss-229.dex", "calendar-23.dex", "calendar-25.dex", "loop-20300.dex", "loop-20302.dex"} {
				names = append(names, filepath.Join(root, "dex111-corpus", n))
			}
		} else {
			var e error
			names, e = filepath.Glob(filepath.Join(root, "clr112-corpus", "*.dll"))
			if e != nil || len(names) != 5 {
				t.Fatal("actual CLR fixture", e)
			}
		}
		for j, name := range names {
			if os.Getenv("ZEROS3_897_RACE_SMALL") != "" && j != 0 && j != 2 {
				continue
			}
			t.Run(filepath.Base(name), func(t *testing.T) {
				raw, e := os.ReadFile(name)
				if e != nil {
					t.Fatal(e)
				}
				r := bytes.NewReader(raw)
				var meta []byte
				var comps [][]byte
				emit := func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }
				if family == "dex" {
					f, e := repDXParse(r, int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
					if e != nil {
						t.Fatal(e)
					}
					rep, e := repDXEncodeAt(f, r, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: emit})
					if e != nil {
						t.Fatal(e)
					}
					meta = rep.Meta
				} else {
					f, e := repCLParse(r, int64(len(raw)), repCLLimits{})
					if e != nil {
						t.Fatal(e)
					}
					rep, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: emit})
					if e != nil {
						t.Fatal(e)
					}
					meta = rep.Meta
				}
				h := sha256.New()
				for _, b := range comps {
					q := sha256.Sum256(b)
					h.Write(q[:])
				}
				t.Logf("receipt897 family=%s name=%s source=%x meta=%x groups=%d ordered=%x", family, filepath.Base(name), sha256.Sum256(raw), sha256.Sum256(meta), len(comps), h.Sum(nil))
				for k := 0; k < 3; k++ {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), cpu897()
					var got []byte
					if family == "dex" {
						got, e = repDXDecode(meta, comps)
					} else {
						got, e = repCLDecode(meta, comps)
					}
					wall, spent := time.Since(at), cpu897()-cpu
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(raw, got) {
						t.Fatal("exact original native replay", e)
					}
					t.Logf("native897 name=%s repeat=%d alloc=%d calls=%d cpu=%s wall=%s", filepath.Base(name), k, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, spent, wall)
				}
			})
		}
	}
}
