package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma957Mode, ma957BodyCalls, ma957BodyBytes, ma957PackCalls, ma957PackBytes atomic.Int64

type ma957Reads struct {
	r          io.ReaderAt
	calls, ask *atomic.Int64
}

func (r *ma957Reads) ReadAt(p []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.ask.Add(int64(len(p)))
	return r.r.ReadAt(p, off)
}
func ma957CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Stime.Usec
}
func ma957Archive(t *testing.T, filename string, mixed bool) []byte {
	t.Helper()
	f, e := os.Open(filename)
	mustOK(t, e)
	defer f.Close()
	r, e := gzip.NewReader(f)
	mustOK(t, e)
	defer r.Close()
	plain := make([]byte, 2<<20)
	_, e = io.ReadFull(r, plain)
	mustOK(t, e)
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	start := 0
	for j := range 72 {
		size := 16<<10 + (j%11)*2048
		end := min(len(plain), start+size)
		mode := uint16(zip.Store)
		if mixed && j%7 == 1 {
			mode = zip.Deflate
		}
		w, e := zw.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("entry/%03d", j), Method: mode})
		mustOK(t, e)
		_, e = w.Write(plain[start:end])
		mustOK(t, e)
		start = end
	}
	mustOK(t, zw.Close())
	return out.Bytes()
}
func TestMA957ZipParallel(t *testing.T) {
	for _, input := range []struct{ name, path string }{{"git", "../../ma808/inputs/git.tar.gz"}, {"libarchive", "../../ma808/inputs/libarchive.tar.gz"}} {
		t.Run(input.name, func(t *testing.T) {
			l := newAuthLab(t)
			archives := map[string][]byte{}
			for _, name := range []string{"stored", "mixed"} {
				b := ma957Archive(t, input.path, name == "mixed")
				archives[name] = b
				l.put(name+".zip", b)
				root, canon, e := l.s.repConstructCanon(l.man(name+".zip"), nil, 0, nil, false)
				mustOK(t, e)
				c, e := io.ReadAll(io.NewSectionReader(canon.File, 0, canon.Size))
				mustOK(t, e)
				id, e := g1Pin(l.s, c)
				mustOK(t, e)
				if id != canon.SHA {
					t.Fatal("canonical digest changed")
				}
				mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: canon.SHA, Size: canon.Size}}, Sketch: make([]uint64, 16)}))
				canon.close()
			}
			l.offline(func() { _, e := compactStore(l.dir, repSmallCompact()); mustOK(t, e) })

			cr := Credentials{AccessKeyID: "MA957_LOCAL", SecretAccessKey: "local-fixture-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			read := func(name string, off, n int) {
				b := archives[name]
				h := map[string]string{}
				code := http.StatusOK
				wantRange := ""
				expect := b
				if n != 0 {
					code = http.StatusPartialContent
					h["Range"] = fmt.Sprintf("bytes=%d-%d", off, off+n-1)
					expect = b[off : off+n]
					wantRange = fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, len(b))
				}
				res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/"+name+".zip", nil, h)
				defer res.Body.Close()
				got, e := io.ReadAll(res.Body)
				mustOK(t, e)
				if res.StatusCode != code || res.Header.Get("Content-Range") != wantRange || !bytes.Equal(got, expect) {
					t.Fatal("signed ZIP differs", name, off, n, res.StatusCode, len(got))
				}
			}
			original := runtime.GOMAXPROCS(0)
			defer runtime.GOMAXPROCS(original)
			for _, procs := range []int{1, 2, 4} {
				runtime.GOMAXPROCS(procs)
				for round := range 5 {
					for j := range 2 {
						arm := (round + j) % 2
						ma957Mode.Store(int64(arm))
						runtime.GC()
						read("stored", 0, 0)
						read("mixed", 0, 0)
						for _, lane := range []struct {
							name, key string
							off, n    int
						}{
							{"whole-fanout", "stored", 0, 0}, {"whole-deflate-peer", "mixed", 0, 0}, {"multi-entry", "stored", 512, 370 << 10}, {"single-entry", "stored", 300, 4096},
						} {
							var x, y runtime.MemStats
							runtime.ReadMemStats(&x)
							r0, b0, c0 := l.s.rep.rangeReads.Load(), ma957PackBytes.Load(), ma957PackCalls.Load()
							w, cc := time.Now(), ma957CPU()
							const calls = 3
							for range calls {
								read(lane.key, lane.off, lane.n)
							}
							wall, cpu := time.Since(w).Microseconds(), ma957CPU()-cc
							runtime.ReadMemStats(&y)
							routes := l.s.rep.rangeReads.Load() - r0
							if lane.n != 0 && routes != calls {
								t.Fatal("missing native range", lane.name, routes)
							}
							t.Logf("MA957 family=%s procs=%d round=%d arm=%d lane=%s cpu=%d wall=%d B=%d N=%d physical=%d packCalls=%d routes=%d", input.name, procs, round, arm, lane.name, cpu, wall, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, ma957PackBytes.Load()-b0, ma957PackCalls.Load()-c0, routes)
						}
					}
				}
			}
		})
	}
	ma957Mode.Store(0)
}
