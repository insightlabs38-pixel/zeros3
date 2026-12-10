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
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma915Mode atomic.Int64
var ma915Cold atomic.Bool
var ma915Walks, ma915Jumps atomic.Int64

func ma915CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA915NativeCAR(t *testing.T) {
	for _, f := range []struct {
		name                   string
		refs, block, pad, kind int
	}{
		{"derived-narrow", 383, 320, 0, 2},
		{"derived-wide-padded", 16384, 72, 513, 2},
		{"no-index", 407, 320, 0, 1},
		{"carv1", 419, 320, 0, 0},
		{"curl", 15401, 93, 0, 2},
		{"stored", 12121, 85, 257, 3},
		{"nginx", 7131, 97, 513, 2},
	} {
		t.Run(f.name, func(t *testing.T) {
			blocks := repTestBlocks(f.refs, f.block, int64(f.refs))
			if f.name == "curl" || f.name == "nginx" {
				path := "../../ma849/archives/curl-8_15_0.tar.gz"
				if f.name == "nginx" {
					path = "../../ma849/archives/release-1.28.0.tar.gz"
				}
				corpus, e := os.ReadFile(path)
				mustOK(t, e)
				t.Logf("input %s %x", f.name, sha256.Sum256(corpus))
				consumed := 0
				for i := range blocks {
					n := len(blocks[i])
					if consumed+n > len(corpus) {
						t.Fatal("not enough source bytes")
					}
					blocks[i] = corpus[consumed : consumed+n]
					consumed += n
				}
			}

			data1 := repTestCAR(blocks)
			data := data1
			bodyStart, bodyEnd, idxStart := 0, len(data1), 0
			if f.kind > 0 {
				indexBlocks := blocks
				if f.kind == 3 {
					indexBlocks = blocks[:len(blocks)/2]
				}
				original := repTestCARv2(data1, indexBlocks)
				var index []byte
				if f.kind >= 2 {
					j := int(binary.LittleEndian.Uint64(original[carV2PragmaLen+32:]))
					index = original[j:]
				}
				h := carDeriveHeader(make([]byte, 16), f.pad, int64(len(data1)), f.pad, f.kind >= 2)
				data = append(append([]byte(nil), carV2Pragma...), h[:]...)
				data = append(data, make([]byte, f.pad)...)
				bodyStart = len(data)
				data = append(data, data1...)
				bodyEnd = len(data)
				data = append(data, make([]byte, f.pad)...)
				idxStart = len(data)
				data = append(data, index...)
			}
			l := newAuthLab(t)
			l.put("sample.car", data)
			root, _, e := l.s.repConstructAt(l.man("sample.car"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindCAR {
				t.Fatal("not native CAR")
			}
			p, e := carOf(call)
			mustOK(t, e)
			if len(p.refs) != f.refs || p.v2 != (f.kind > 0) || p.indexMode != max(0, f.kind-1) || len(p.hdrExact) != 0 {
				t.Fatalf("unexpected recipe refs=%d v2=%v index=%d hdrExact=%d", len(p.refs), p.v2, p.indexMode, len(p.hdrExact))
			}
			src.close()
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			cr := Credentials{AccessKeyID: "MA915_LOCAL", SecretAccessKey: "local-test-key-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			done := make(chan struct{}, 1)
			api := NewServer(l.s, cr, "us-east-1")
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				api.ServeHTTP(w, r)
				done <- struct{}{}
			}))
			defer srv.Close()
			type lane struct {
				name      string
				lo, width int
				index     bool
			}
			lanes := []lane{{"head", 0, 30, false}, {"early", bodyStart + 115, 4096, false}, {"late", bodyEnd - 4096, 4096, false}}
			if f.pad > 0 {
				lanes = append(lanes, lane{"padding", bodyEnd + 9, 128, false})
			}
			if f.kind >= 2 {
				lanes = append(lanes, lane{"index", idxStart + 9, 1024, true}, lane{"cross", bodyEnd - 17, idxStart - bodyEnd + 256, true})
			}
			for _, ln := range lanes {
				for _, cold := range []bool{false, true} {
					if cold && (ln.name != "early" && ln.name != "index" || f.kind != 2) {
						continue
					}
					lo, n := ln.lo, ln.width
					end := lo + n - 1
					head := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, end)}
					content := fmt.Sprintf("bytes %d-%d/%d", lo, end, len(data))
					read := func() {
						res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.car", nil, head)
						b, e := io.ReadAll(res.Body)
						res.Body.Close()
						<-done
						mustOK(t, e)
						if res.StatusCode != 206 || res.ContentLength != int64(n) || res.Header.Get("Content-Range") != content || !bytes.Equal(b, data[lo:lo+n]) {
							t.Fatalf("wrong bytes lane=%s status=%d", ln.name, res.StatusCode)
						}
					}
					for rep := range 7 {
						for j := range 2 {
							arm := (rep + j) % 2
							ma915Mode.Store(int64(arm))
							ma915Cold.Store(cold)
							read()
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							old, nr, oldJumps := ma915Walks.Load(), l.s.rep.rangeReads.Load(), ma915Jumps.Load()
							const requests = 8
							w0, c0 := time.Now(), ma915CPU()
							for range requests {
								read()
							}
							wall, cpu := time.Since(w0).Microseconds(), ma915CPU()-c0
							runtime.ReadMemStats(&b)
							walks := ma915Walks.Load() - old
							jumps := ma915Jumps.Load() - oldJumps
							if got := l.s.rep.rangeReads.Load() - nr; got != requests {
								t.Fatalf("native range count %d", got)
							}
							expectation := int64(0)
							if arm == 1 && f.kind > 0 && (ln.name == "padding" || ln.name == "index") {
								expectation = requests
								if walks != 0 {
									t.Fatal("tail walk despite exact jump")
								}
							}
							if jumps != expectation {
								t.Fatalf("wrong jump count %d/%d", jumps, expectation)
							}
							t.Logf("MA915 fixture=%s lane=%s cold=%v round=%d arm=%d counts=%d walked=%d jumps=%d cpu=%d wall=%d B=%d N=%d", f.name, ln.name, cold, rep, arm, requests, walks, jumps, cpu, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)

						}
					}
				}
			}
		})
	}
	ma915Mode.Store(0)
	ma915Cold.Store(false)
}
