package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogPlane355(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct {
		name, path, dt string
		w              int
	}{{"ersst", "ersst-sst-dev-4-180.bin", "F32", 4}, {"ncep", "ncep-air-dev-2-53.bin", "I16", 2}, {"rasm", "rasm-tair-dev-8-275.bin", "F64", 8}, {"byte-width", "ncep-air-dev-2-53.bin", "U8", 1}} {
		t.Run(f.name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "arrays108/fixtures", f.path))
			if e != nil || len(raw) < 2<<20 {
				t.Fatal(e)
			}
			base := bytes.Clone(raw[:1<<20])
			baseSHA := sha256.Sum256(base)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.setRepMode(repModePrefer)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := r342Put(s, "b", "base", r342Safe(base, raw[1<<20:2<<20], f.dt, f.w))
			if e != nil {
				t.Fatal(e)
			}
			rr, e := s.loadRepRoot(ent.manifestUUID)
			if e != nil {
				t.Fatal(e)
			}
			src := s.newRepSource(rr.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits}
			call, e := env.open(rr.Rep)
			if e != nil {
				t.Fatal(e)
			}
			var child *repCall
			for j, m := range call.Rep.Members {
				if m.Role == repDerived && m.SHA == baseSHA {
					child, e = call.child(j)
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if child == nil {
				t.Fatal("actual native tensor child absent")
			}
			for _, mode := range []string{"identical", "mixed", "early", "late", "different", "short-tail"} {
				target := bytes.Clone(base)
				sourceBase := base
				switch mode {
				case "different":
					copy(target, raw[1<<20:2<<20])
				case "short-tail":
					target = target[:len(target)-f.w*47]
					sourceBase = base[:len(target)]
					target[len(target)-1] ^= 3
				case "mixed":
					target[repModelWindow/2] ^= 1
				case "early":
					for i := 0; i < len(target); i += repModelWindow {
						target[i] ^= 1
					}
				case "late":
					for i := repModelWindow - 1; i < len(target); i += repModelWindow {
						target[i] ^= 1
					}
				}
				delta := make([]byte, len(target))
				for j := range delta {
					delta[j] = sourceBase[j] ^ target[j]
				}
				expected := sha256.Sum256(repMDPlaneChunks(delta, f.w, repModelWindow/f.w))
				targetSHA := sha256.Sum256(target)
				for rot := 0; rot < 1; rot++ {
					for a := 0; a < 1; a++ {
						fast := "production-fused"

						runtime.GC()
						var b, c runtime.MemStats
						runtime.ReadMemStats(&b)
						at := time.Now()
						cpu0 := r342CPU()
						for i := 0; i < 2; i++ {
							// Each stream is a separate logical decoder invocation. Keep the native
							// aggregate work limit intact, but do not accumulate across trials.
							trial := *child
							trial.work = nil
							rd := &repModelPlaneReader{src: bytes.NewReader(target), base: &trial, size: int64(len(target)), width: f.w, elems: repModelWindow / f.w, h: sha256.New()}
							out := sha256.New()
							n, e := io.Copy(out, rd)
							if e != nil || n != int64(len(target)) {
								t.Fatal(e, n)
							}
							if !bytes.Equal(out.Sum(nil), expected[:]) || !bytes.Equal(rd.h.Sum(nil), targetSHA[:]) {
								t.Fatal("exact native residual/reconstruction stream", mode, fast)
							}
						}
						cpu := r342CPU() - cpu0
						wall := time.Since(at)
						runtime.ReadMemStats(&c)
						t.Logf("family=%s mode=%s rot=%d variant=%s blocks=2 bytes=%d cpu=%s wall=%s alloc=%d residual=%x", f.name, mode, rot, fast, 2*len(target), cpu, wall, c.TotalAlloc-b.TotalAlloc, expected)
					}
				}
			}

			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native full proof", e, v.Issues)
			}
		})
	}
}
