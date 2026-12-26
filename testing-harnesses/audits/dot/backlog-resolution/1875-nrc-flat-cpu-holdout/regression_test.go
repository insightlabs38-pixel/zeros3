package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeNRCFlatCPU1875(t *testing.T) {
	dir := os.Getenv("ZS_DOT_NUMCORE1858")
	if dir == "" {
		dir = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data"
	}
	moe := os.Getenv("ZS_DOT_MODEL1872")
	if moe == "" {
		moe = "/tmp/zs-resume/studies/1872/data"
	}
	files := []string{filepath.Join(dir, "llama.safetensors"), filepath.Join(dir, "t5.safetensors"), filepath.Join(moe, "deepseek-v3-797.safetensors")}
	usage := func() int64 {
		var r syscall.Rusage
		if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
			t.Fatal(e)
		}
		return r.Utime.Nano() + r.Stime.Nano()
	}
	type window struct {
		d                ncNumcoreDType
		pay, pred, resid []byte
	}
	for _, path := range files {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if filepath.Base(path) == "deepseek-v3-797.safetensors" && fmt.Sprintf("%x", sha256.Sum256(raw)) != "13cc050b5806e2718d01551302a49cabed2e156c822700679f44f6b5fad50fef" {
			t.Fatal("fixture SHA")
		}
		l, e := authZN7Layout(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		for _, nmax := range []int{4096, 32768} {
			var calls []window
			for _, x := range l.T {
				if !x.DT.IsFloat() {
					continue
				}
				w := x.DT.Width()
				for i := x.Off; i < x.Off+x.Len && len(calls) < 96; i += int64(nmax * w) {
					end := min(x.Off+x.Len, i+int64(nmax*w))
					want := raw[i:end]
					p := bytes.Clone(want)
					for k := 0; k < len(p); k += w {
						p[k] &= 0xf0
					}
					n := len(p) / w
					if n == 0 {
						continue
					}
					res := ncNumcoreMakeResidual(ncNumcoreRKey, w, want, p)
					er, eb := ncNumcoreExps(x.DT, p)
					pays := [][]byte{ncNumcoreNRCEncode(x.DT, res, p)}
					if len(calls) < 8 {
						for _, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
							pays = append(pays, ncNumcore_nrcEncodeCfg(c, w, res, er, eb, n))
						}
					}
					for _, pay := range pays {
						old, e := stockNRCDecode1859(x.DT, pay, p, n)
						got, ne := ncNumcoreNRCDecode(x.DT, pay, p, n)
						if e != nil || ne != nil || !bytes.Equal(got, old) || !bytes.Equal(got, res) {
							t.Fatal("exact residual")
						}
						calls = append(calls, window{x.DT, pay, p, res})
					}
				}
			}
			if len(calls) == 0 {
				t.Fatal("missing native windows")
			}
			t.Logf("fixture=%s original=%x maxWords=%d actualWindows=%d", filepath.Base(path), sha256.Sum256(raw), nmax, len(calls))
			for pair := range 12 {
				for arm := range 2 {
					cand := (pair+arm)%2 == 1
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := usage()
					start := time.Now()
					h := sha256.New()
					for _, w := range calls {
						n := len(w.pred) / w.d.Width()
						var got []byte
						var e error
						if cand {
							got, e = ncNumcoreNRCDecode(w.d, w.pay, w.pred, n)
						} else {
							got, e = stockNRCDecode1859(w.d, w.pay, w.pred, n)
						}
						if e != nil || !bytes.Equal(got, w.resid) {
							t.Fatal("panel")
						}
						h.Write(got)
					}
					wall := time.Since(start).Nanoseconds()
					elapsed := usage() - cpu
					runtime.ReadMemStats(&b)
					t.Logf("fixture=%s maxWords=%d candidate=%t pair=%d ns=%d cpu=%d alloc=%d sha=%x", filepath.Base(path), nmax, cand, pair, wall, elapsed, b.TotalAlloc-a.TotalAlloc, h.Sum(nil))
				}
			}
		}
	}
}
