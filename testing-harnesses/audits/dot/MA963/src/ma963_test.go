package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma963Mode atomic.Int64

func TestMA963CompactUnits(t *testing.T) {
	for _, f := range []struct{ name, path string }{{"git", "../../ma808/inputs/git.tar.gz"}, {"libarchive", "../../ma808/inputs/libarchive.tar.gz"}} {
		t.Run(f.name, func(t *testing.T) {
			data := ma957Archive(t, f.path, true)
			l := newAuthLab(t)
			l.put("source.zip", data)
			root, canon, e := l.s.repConstructCanon(l.man("source.zip"), nil, 0, nil, false)
			mustOK(t, e)
			defer canon.close()
			canonical, e := io.ReadAll(io.NewSectionReader(canon.File, 0, canon.Size))
			mustOK(t, e)
			id, e := g1Pin(l.s, canonical)
			mustOK(t, e)
			if id != canon.SHA {
				t.Fatal("canonical digest")
			}
			mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(data), Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: canon.SHA, Size: canon.Size}}, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
				if id != canon.SHA || n != canon.Size {
					return nil, errRepMissing
				}
				return canon.File, nil
			}}
			c, e := env.open(root.Rep)
			mustOK(t, e)
			ma963Mode.Store(0)
			seg, e := zipParse(c)
			mustOK(t, e)
			first, last := -1, -1
			for i, q := range seg {
				if q.kind == zipSegDeflate && q.outLen >= 1024 {
					if first < 0 {
						first = i
					}
					last = i
				}
			}
			if first < 0 || last == first {
				t.Fatal("expected at least two usable DEFLATE entries")
			}
			for mode := range 3 {
				ma963Mode.Store(int64(mode))
				var exact bytes.Buffer
				n, d, e := env.reconstruct(root.Rep, &exact)
				mustOK(t, e)
				if n != int64(len(data)) || d != sha256.Sum256(data) || !bytes.Equal(exact.Bytes(), data) {
					t.Fatal("wrong whole replay")
				}
			}
			cr := Credentials{AccessKeyID: "MA963_LOCAL", SecretAccessKey: "local-fixture-only"}
			signer := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			for round := range 5 {
				for j := range 3 {
					mode := (round + j) % 3
					ma963Mode.Store(int64(mode))
					for _, lane := range []struct {
						name   string
						off, n int64
					}{
						{"raw-directory", int64(len(data) - 42), 37}, {"deflate-first", seg[first].out + 153, 707}, {"deflate-last", seg[last].out + 211, 707},
					} {
						cache := newRepReadCache(8 << 20)
						l.s.rep.rc.Store(cache)
						h := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lane.off, lane.off+lane.n-1)}
						read := func() {
							r := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/source.zip", nil, h)
							got, e := io.ReadAll(r.Body)
							r.Body.Close()
							mustOK(t, e)
							if r.StatusCode != 206 || !bytes.Equal(got, data[lane.off:lane.off+lane.n]) {
								t.Fatal("wrong signed replay", lane.name, mode, r.StatusCode)
							}
						}
						routes := l.s.rep.rangeReads.Load()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						read()
						firstNS := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						start = time.Now()
						for range 3 {
							read()
						}
						warm := time.Since(start).Nanoseconds()
						cache.mu.Lock()
						entry := cache.derived[root.Rep]
						cache.mu.Unlock()
						if entry.cost <= 0 || l.s.rep.rangeReads.Load()-routes != 4 {
							t.Fatal("missing typed cache or native route")
						}
						t.Logf("MA963 family=%s lane=%s round=%d mode=%d charge=%d firstNS=%d warmNS=%d firstB=%d firstN=%d", f.name, lane.name, round, mode, entry.cost, firstNS, warm, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma963Mode.Store(0)
}
