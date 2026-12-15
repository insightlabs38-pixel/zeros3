package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA3746Signed(t *testing.T) {
	l := newAuthLab(t)
	tree := b8Tree(7, 18)
	l.put("rel/a.zip", b8Zip(t, tree))
	l.put("rel/a.tar", b8Tar(t, tree, 1700000000))
	l.put("rel/b.zip", b8Zip(t, b8Edit(b8Tree(7, 18), 3)))
	p := OptimizePolicy{}
	p.noLZRCFrames = true
	if b8Optimize(t, l, p).Failed != 0 {
		t.Fatal("optimizer did not publish fixture")
	}
	roots := b8Forms(t, l)
	key := ""
	for _, k := range []string{"rel/a.zip", "rel/b.zip"} {
		z := roots[k]
		if z == nil || z.Root == nil || z.Form != authFormRep {
			continue
		}
		w, e := l.s.repRootReplay(z.Root)
		mustOK(t, e)
		if w.canon && w.codec && w.zipSeek {
			key = k
			break
		}
	}
	if key == "" {
		t.Fatal("no proven indexed ZIP")
	}
	data := l.want[key]
	if len(data) < 18000 {
		t.Fatal("fixture too small")
	}
	t.Logf("MA3746 fixture name=%s hash=%x size=%d", key, sha256.Sum256(data), len(data))
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	handler := NewServer(l.s, creds, "us-east-1")
	ts := httptest.NewServer(handler)
	defer ts.Close()
	sign := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	round, e := strconv.Atoi(os.Getenv("MA3746_ROUND"))
	mustOK(t, e)
	beforeWhole, beforeRange, beforeFall := l.s.auth.reads.Load(), l.s.auth.rangeReads.Load(), l.s.auth.fallbacks.Load()
	var allWhole, allRange int64
	ranges := [][2]int{{0, len(data)}, {0, 4096}, {53, 100}, {len(data) / 2, 4096}, {len(data) - 4096, 4096}}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	mustOK(t, e)
	for shape, q := range ranges {
		var stored, deflated, other int64
		lo, hi := int64(q[0]), int64(q[0]+q[1])
		for _, f := range z.File {
			start, e := f.DataOffset()
			mustOK(t, e)
			n := max(0, min(hi, start+int64(f.CompressedSize64))-max(lo, start))
			switch f.Method {
			case zip.Store:
				stored += n
			case zip.Deflate:
				deflated += n
			default:
				other += n
			}
		}
		meta := int64(q[1]) - stored - deflated - other
		if meta < 0 {
			t.Fatal("invalid overlap geometry in signed fixture")
		}
		t.Logf("MA3746 geometry shape=%d stored=%d deflated=%d other=%d metadata=%d", shape, stored, deflated, other, meta)
	}
	// Alternate dependency order deterministically across rounds; all arms
	// for the same round see the same ordering and exact source bytes.
	for tm := 0; tm < 2; tm++ {
		transport := (tm + round) % 2
		for cm := 0; cm < 2; cm++ {
			reset := (cm+round)%2 == 1
			for i := range 5 {
				shape := (i + round) % 5
				q := ranges[shape]
				beforeRepeat := false
				count := 7
				if shape == 0 {
					count = 3
				}
				for j := 0; j < count; j++ {
					if reset {
						l.s.repCache().purge()
					}
					h := mustSignedRequest(t, sign, http.MethodGet, ts.URL+"/b/"+key, nil)
					if transport != 0 {
						// net/http normally fills the raw request target on ingress.
						h.RequestURI = h.URL.RequestURI()
					}
					status := http.StatusOK
					if q[1] != len(data) {
						h.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", q[0], q[0]+q[1]-1))
						status = http.StatusPartialContent
						allRange++
					} else {
						allWhole++
					}
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					start := time.Now()
					var actual []byte
					var res int
					if transport == 0 {
						rp, e := ts.Client().Do(h)
						mustOK(t, e)
						actual, e = io.ReadAll(rp.Body)
						mustOK(t, e)
						mustOK(t, rp.Body.Close())
						res = rp.StatusCode
					} else {
						w := httptest.NewRecorder()
						handler.ServeHTTP(w, h)
						actual = w.Body.Bytes()
						res = w.Code
					}
					dt := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&m1)
					if res != status || !bytes.Equal(actual, data[q[0]:q[0]+q[1]]) {
						t.Fatalf("signed replay transport=%d reset=%t shape=%d status=%d want=%d gotBytes=%d wantBytes=%d", transport, reset, shape, res, status, len(actual), q[1])
					}
					if beforeRepeat {
						t.Logf("MA3746 price transport=%d reset=%t shape=%d size=%d ns=%d bytes=%d", transport, reset, shape, q[1], dt, m1.TotalAlloc-m0.TotalAlloc)
					}
					beforeRepeat = true
				}
			}
		}
	}
	if l.s.auth.reads.Load()-beforeWhole != allWhole || l.s.auth.rangeReads.Load()-beforeRange != allRange || l.s.auth.fallbacks.Load() != beforeFall {
		t.Fatal("requests did not exercise authoritative route")
	}
	t.Logf("MA3746 exact: %d whole and %d signed ranges each matched indexed archive bytes", allWhole, allRange)
}
