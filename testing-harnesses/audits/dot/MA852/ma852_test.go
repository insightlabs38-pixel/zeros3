package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma852CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}
func TestMA852SignedSizeHintAblation(t *testing.T) {
	l := newAuthLab(t)
	cred := Credentials{AccessKeyID: "MA852_LOOPBACK", SecretAccessKey: "only-generated-local-http-fixture"}
	ts := httptest.NewServer(NewServer(l.s, cred, "us-east-1"))
	defer ts.Close()
	signer := testSigner{accessKey: cred.AccessKeyID, secretKey: cred.SecretAccessKey, region: "us-east-1"}
	defer ma852Disable.Store(false)
	for _, v := range ma851Cases(t) {
		l.put(v.name, v.data)
		man := l.man(v.name)
		root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
		mustOK(t, e)
		d := sha256.Sum256(v.data)
		mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(v.data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
		for _, n := range []int{1, 4096, 65536, len(v.data)} {
			start := 0
			status := http.StatusOK
			h := map[string]string{}
			wantRange := ""
			if n < len(v.data) {
				start = (len(v.data) - n) / 2
				status = http.StatusPartialContent
				h["Range"] = fmt.Sprintf("bytes=%d-%d", start, start+n-1)
				wantRange = fmt.Sprintf("bytes %d-%d/%d", start, start+n-1, len(v.data))
			}
			want := v.data[start : start+n]
			exact := func() {
				resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+v.name, nil, h)
				b, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				mustOK(t, e)
				if !bytes.Equal(b, want) || resp.StatusCode != status || resp.ContentLength != int64(n) || resp.Header.Get("Content-Range") != wantRange {
					t.Fatal("signed bytes, extent or status differ")
				}
			}
			exact()
			for r := 0; r < 7; r++ {
				for j := range 2 {
					m := (r + j) % 2
					ma852Disable.Store(m == 0)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					hint0 := ma852Hints.Load()
					read0 := l.s.rep.reads.Load() + l.s.rep.rangeReads.Load()
					now, c0 := time.Now(), ma852CPU()
					for range 8 {
						exact()
					}
					cpu, wall := ma852CPU()-c0, time.Since(now).Microseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA852 kind=%s n=%d r=%d m=%d hints=%d rep_reads=%d cpu=%d wall=%d B=%d N=%d", v.name, n, r, m, ma852Hints.Load()-hint0, l.s.rep.reads.Load()+l.s.rep.rangeReads.Load()-read0, cpu, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		}
	}
}
