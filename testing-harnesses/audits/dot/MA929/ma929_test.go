package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma929CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA929Stack(t *testing.T) {
	for _, f := range []struct {
		name        string
		count, kind int
	}{{"legacy", 719, 0}, {"no-index", 823, 1}, {"wide-release", 12793, 2}, {"wide-mixed", 8371, 2}} {
		t.Run(f.name, func(t *testing.T) {
			blocks := repTestBlocks(f.count, 111, int64(f.count))
			if f.name == "wide-release" {
				raw, e := os.ReadFile("../../ma849/archives/curl-8_10_1.tar.gz")
				mustOK(t, e)
				off := 0
				for i, b := range blocks {
					n := len(b)
					if off+n > len(raw) {
						t.Fatal("short corpus")
					}
					blocks[i] = raw[off : off+n]
					off += n
				}
			}
			v1 := repTestCAR(blocks)
			data := v1
			idxAt := len(v1)
			bodyAt := 0
			bodyEnd := len(v1)
			if f.kind == 2 {
				data = repTestCARv2(v1, blocks)
				idxAt = int(binary.LittleEndian.Uint64(data[carV2PragmaLen+32:]))
				bodyAt = carV2Fixed
				bodyEnd = idxAt
			} else if f.kind == 1 {
				h := carDeriveHeader(make([]byte, 16), 0, int64(len(v1)), 0, false)
				data = append(append(append([]byte(nil), carV2Pragma...), h[:]...), v1...)
				bodyAt = carV2Fixed
				bodyEnd = len(data)
			}
			l := newAuthLab(t)
			l.put("sample.car", data)
			root, _, e := l.s.repConstructAt(l.man("sample.car"), nil, nil, 0, true)
			mustOK(t, e)
			source := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: source, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindCAR {
				t.Fatal("expected native CAR")
			}
			p, e := carOf(c)
			mustOK(t, e)
			source.close()
			if len(p.refs) != f.count || (p.indexMode == carIndexDerived) != (f.kind == 2) {
				t.Fatal("wrong recipe shape")
			}
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			cr := Credentials{AccessKeyID: "MA929_LOCAL", SecretAccessKey: "local-fixture-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			for _, lane := range []string{"warm-mixed", "cache-fresh-body"} {
				if f.kind != 2 && lane == "cache-fresh-body" {
					continue
				}
				read := func(i int) {
					const n = 1024
					lo := bodyAt + 180
					if lane == "cache-fresh-body" {
						l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
						lo += (i * 503) % 10000
					} else if f.kind == 2 && i%4 == 0 {
						lo = idxAt + 5 + (i*97)%(len(data)-idxAt-n-16)
					} else if i%3 == 1 {
						lo = bodyEnd - n - 213
					} else {
						lo += (i * 503) % 14000
					}
					end := lo + n - 1
					res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.car", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, end)})
					b, e := io.ReadAll(res.Body)
					res.Body.Close()
					mustOK(t, e)
					if res.StatusCode != 206 || res.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", lo, end, len(data)) || !bytes.Equal(b, data[lo:lo+n]) {
						t.Fatal("signed bytes differ")
					}
				}
				for i := 0; i < 6; i++ {
					read(i)
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				nr := l.s.rep.rangeReads.Load()
				reps := 64
				if lane == "cache-fresh-body" {
					reps = 8
				}
				w0, c0 := time.Now(), ma929CPU()
				for i := 0; i < reps; i++ {
					read(i)
				}
				wall, cpu := time.Since(w0).Microseconds(), ma929CPU()-c0
				runtime.ReadMemStats(&b)
				if l.s.rep.rangeReads.Load()-nr != int64(reps) {
					t.Fatal("wrong signed reader route")
				}
				t.Logf("MA929 name=%s lane=%s refs=%d wire=%d digest=%x requests=%d cpu=%d wall=%d B=%d N=%d", f.name, lane, len(p.refs), len(data), d, reps, cpu, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		})
	}
}
