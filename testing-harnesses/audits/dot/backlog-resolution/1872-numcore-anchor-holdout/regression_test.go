package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeNumcoreAnchorHoldout1872(t *testing.T) {
	ctx := context.Background()
	dir := os.Getenv("ZS_DOT_NUMCORE1858")
	if dir == "" {
		dir = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data"
	}
	hold := os.Getenv("ZS_DOT_MODEL1872")
	if hold == "" {
		hold = "/tmp/zs-resume/studies/1872/data"
	}
	type f struct {
		name   string
		raw    []byte
		layout *ncNumcoreLayout
	}
	var fs []f
	paths := []string{filepath.Join(dir, "bert.safetensors"), filepath.Join(dir, "llama.safetensors"), filepath.Join(dir, "t5.safetensors")}
	paths = append(paths, filepath.Join(hold, "deepseek-v3.1-tiny.safetensors"), filepath.Join(hold, "deepseek-v3-797.safetensors"))
	for _, p := range paths {
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if filepath.Base(p) == "deepseek-v3.1-tiny.safetensors" && fmt.Sprintf("%x", sha256.Sum256(raw)) != "5d0260eb708d0e3cd43e4b374eb0df160a0032948f72bbec48782bd7aae59e1e" {
			t.Fatal("external pinned fixture SHA")
		}
		if filepath.Base(p) == "deepseek-v3-797.safetensors" && fmt.Sprintf("%x", sha256.Sum256(raw)) != "13cc050b5806e2718d01551302a49cabed2e156c822700679f44f6b5fad50fef" {
			t.Fatal("external pinned fixture SHA")
		}
		l, e := authZN7Layout(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		fs = append(fs, f{filepath.Base(p), raw, l})
	}
	for _, nt := range []int{1262, 8192} {
		rng := rand.New(rand.NewSource(int64(1872 + nt)))
		l := &ncNumcoreLayout{}
		pos := int64(64)
		for i := 0; i < nt; i++ {
			if i%11 == 0 {
				pos += int64(rng.Intn(13))
			}
			n := int64(16 + rng.Intn(64))
			if i%131 == 0 {
				n = 256
			}
			l.T = append(l.T, ncNumcoreTensor{DT: ncNumcoreDRaw, Off: pos, Len: n})
			pos += n
		}
		l.Size = pos + 41
		raw := make([]byte, l.Size)
		_, _ = rng.Read(raw)
		fs = append(fs, f{fmt.Sprintf("synthetic-%d", nt), raw, l})
	}
	usage := func() int64 {
		var r syscall.Rusage
		if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
			t.Fatal(e)
		}
		return r.Utime.Nano() + r.Stime.Nano()
	}
	opt := ncNumcoreDecOpts{Workers: 1, CacheBytes: 65536}
	for _, f := range fs {
		t.Run(f.name, func(t *testing.T) {
			var b bytes.Buffer
			_, e := ncNumcoreEncode(ctx, &b, bytes.NewReader(f.raw), f.layout, nil, nil, nil, ncNumcoreEncOpts{Window: 16384, Workers: 2})
			if e != nil {
				t.Fatal(e)
			}
			o, e := ncNumcoreOpenObject(bytes.NewReader(b.Bytes()), int64(b.Len()))
			if e != nil {
				t.Fatal(e)
			}
			var decoded bytes.Buffer
			if _, e = o.DecodeTo(ctx, &decoded, nil, opt); e != nil || !bytes.Equal(decoded.Bytes(), f.raw) {
				t.Fatal("whole", e)
			}
			t.Logf("fixture=%s tensors=%d anchors=%d original_sha=%x packed_sha=%x bytes=%d", f.name, len(o.T), len(o.fileAnchors), sha256.Sum256(f.raw), sha256.Sum256(b.Bytes()), len(f.raw))
			for _, panel := range []struct {
				name      string
				n, lo, hi int64
			}{{"early1", 1, 0, o.FileLen / 4}, {"late1", 1, o.FileLen * 3 / 4, o.FileLen}, {"late4K", 4096, o.FileLen * 3 / 4, o.FileLen}} {
				if panel.hi-panel.lo <= panel.n {
					continue
				}
				rng := rand.New(rand.NewSource(1872))
				qs := make([]int64, 32)
				for i := range qs {
					qs[i] = panel.lo + rng.Int63n(panel.hi-panel.lo-panel.n)
				}
				for pair := range 12 {
					for arm := range 2 {
						candidate := (pair+arm)%2 == 1
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						cpu := usage()
						start := time.Now()
						h := sha256.New()
						for _, off := range qs {
							var got []byte
							var e error
							if candidate {
								got, _, e = o.ReadRange(ctx, off, panel.n, nil, opt)
							} else {
								got, _, e = o.stockReadRange1858(ctx, off, panel.n, nil, opt)
							}
							if e != nil || !bytes.Equal(got, f.raw[off:off+panel.n]) {
								t.Fatal("range", e)
							}
							h.Write(got)
						}
						wall := time.Since(start).Nanoseconds()
						elapsedCPU := usage() - cpu
						runtime.ReadMemStats(&z)
						t.Logf("fixture=%s tensors=%d panel=%s candidate=%t pair=%d ns=%d cpu=%d alloc=%d digest=%x", f.name, len(o.T), panel.name, candidate, pair, wall, elapsedCPU, z.TotalAlloc-a.TotalAlloc, h.Sum(nil))
					}
				}
			}
		})
	}
}
