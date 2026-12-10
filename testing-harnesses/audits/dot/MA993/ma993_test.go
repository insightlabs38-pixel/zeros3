package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"sync/atomic"
	"testing"
	"time"
)

var ma993Mode atomic.Int64

func TestMA993ExecutableReplay(t *testing.T) {
	for _, name := range []string{"go-linux", "gofmt-windows.exe"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("../../ma990/data/" + name)
			mustOK(t, e)
			native, e := exeParse(b)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("exe", b)
			root, can, e := l.s.repConstructCanon(l.man("exe"), nil, 0, nil, true)
			mustOK(t, e)
			defer can.close()
			body, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
			mustOK(t, e)
			id, e := g1Pin(l.s, body)
			mustOK(t, e)
			if id != can.SHA {
				t.Fatal("canonical executable digest changed")
			}
			hash := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: hash, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: can.SHA, Size: can.Size}}, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
				if h != can.SHA || n != can.Size {
					return nil, errRepMissing
				}
				return can.File, nil
			}}
			cr := Credentials{AccessKeyID: "MA993_LOCAL", SecretAccessKey: "local-fixture-only"}
			signer := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			var code, pointer exeRegion
			for _, r := range native.regions {
				if r.code && r.size > code.size {
					code = r
				} else if !r.code && r.size > pointer.size {
					pointer = r
				}
			}
			if code.size < 8192 || pointer.size < 8192 {
				t.Fatal("insufficient native region fixtures")
			}
			modes := []int64{0, 1, 2, 4, 7}
			var sizeUnits int
			for _, arm := range modes {
				ma993Mode.Store(arm)
				call, e := env.open(root.Rep)
				mustOK(t, e)
				table, _, e := exeLoad(call)
				mustOK(t, e)
				if arm == 0 {
					sizeUnits = len(table.units)
				}
				if len(table.units) != sizeUnits || ((arm&1 != 0) != (len(table.hashes) == 0)) {
					t.Fatal("discarded required unit parse")
				}
				var exact bytes.Buffer
				n, h, e := env.reconstruct(root.Rep, &exact)
				mustOK(t, e)
				if h != hash || n != int64(len(b)) || !bytes.Equal(exact.Bytes(), b) {
					t.Fatal("native whole image changed")
				}
			}
			t.Logf("MA993 units fixture=%s n=%d canonical=%x", name, sizeUnits, can.SHA)
			for round := range 4 {
				for j := range modes {
					arm := modes[(round+j)%len(modes)]
					ma993Mode.Store(arm)
					for _, fresh := range []bool{false, true} {
						for _, q := range []struct {
							lane   string
							off, n int64
						}{
							{"raw-header", 0, 100}, {"code-4k", code.off + 261, 4096}, {"pointer-4k", pointer.off + 109, 4096},
							{"wide-code", code.off + 32, min(2<<20, code.size-32)}, {"full-prefix", 0, min(2<<20, int64(len(b)))},
						} {
							headers := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", q.off, q.off+q.n-1)}
							exact := fmt.Sprintf("bytes %d-%d/%d", q.off, q.off+q.n-1, len(b))
							read := func() {
								r := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/exe", nil, headers)
								got, e := io.ReadAll(r.Body)
								r.Body.Close()
								mustOK(t, e)
								if r.StatusCode != 206 || r.Header.Get("Content-Range") != exact || !bytes.Equal(got, b[q.off:q.off+q.n]) {
									t.Fatal("signed image bytes differ")
								}
							}
							l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
							if !fresh {
								read()
							}
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							var observations []int64
							r0 := l.s.rep.rangeReads.Load()
							base := time.Now()
							for range 4 {
								if fresh {
									l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
								}
								w := time.Now()
								read()
								observations = append(observations, time.Since(w).Nanoseconds())
							}
							wall := time.Since(base).Nanoseconds()
							runtime.ReadMemStats(&z)
							sort.Slice(observations, func(i, j int) bool { return observations[i] < observations[j] })
							if l.s.rep.rangeReads.Load()-r0 != 4 {
								t.Fatal("missed native executable read")
							}
							t.Logf("MA993 fixture=%s lane=%s fresh=%v round=%d arm=%d B=%d N=%d wall=%d max=%d", name, q.lane, fresh, round, arm, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, wall, observations[len(observations)-1])
						}
					}
				}
			}
		})
	}
	ma993Mode.Store(0)
}
