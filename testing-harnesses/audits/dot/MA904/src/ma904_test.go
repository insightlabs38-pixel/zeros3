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
	"syscall"
	"testing"
	"time"
)

func ma904CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA904NativeSQLiteLongGate(t *testing.T) {
	for _, name := range []string{"ordinary4k", "plain16k", "plain64k", "overflow16k", "overflow64k"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../data/" + name + ".db")
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("source.db", data)
			root, _, e := l.s.repConstructAt(l.man("source.db"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindSQLite {
				t.Fatal("not native SQLite")
			}
			p, e := sqliteOf(call)
			mustOK(t, e)
			src.close()
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			c := Credentials{AccessKeyID: "MA904_LOCAL_FIXTURE", SecretAccessKey: "local-generated-fixture-secret-only"}
			sg := testSigner{accessKey: c.AccessKeyID, secretKey: c.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, c, "us-east-1"))
			defer srv.Close()
			client := srv.Client()
			for _, w := range []int{65536, 512 << 10, len(data)} {
				if w > len(data) {
					continue
				}
				whole := w == len(data)
				type query struct {
					digest  [32]byte
					code    int
					span    string
					headers map[string]string
				}
				ranges := make([]query, 4)
				if whole {
					ranges = ranges[:2]
				}
				for i := range ranges {
					lo, hi := i*(len(data)-w)/5, i*(len(data)-w)/5+w-1
					q := query{digest: sha256.Sum256(data[lo : hi+1]), headers: map[string]string{}, code: 200}
					if !whole {
						q.code = 206
						q.span = fmt.Sprintf("bytes %d-%d/%d", lo, hi, len(data))
						q.headers["Range"] = fmt.Sprintf("bytes=%d-%d", lo, hi)
					}
					ranges[i] = q
				}
				read := func(q query) {
					rs := doSignedRequest(t, client, srv.URL, sg, http.MethodGet, "/b/source.db", nil, q.headers)
					h := sha256.New()
					size, e := io.Copy(h, rs.Body)
					rs.Body.Close()
					mustOK(t, e)
					if size != int64(w) || rs.ContentLength != int64(w) || rs.StatusCode != q.code || rs.Header.Get("Content-Range") != q.span || !bytes.Equal(h.Sum(nil), q.digest[:]) {
						t.Fatal("invalid normal range/whole receipt")
					}
				}
				for r := range 7 {
					for j := range 2 {
						arm := (r + j) % 2
						ma904Mode.Store(arm == 1)
						read(ranges[0])
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						n0, m0, f0 := l.s.rep.rangeReads.Load(), l.s.rep.reads.Load(), ma904Reuse.Load()
						w0, cpu := time.Now(), ma904CPU()
						for _, x := range ranges {
							read(x)
						}
						ec, et := ma904CPU()-cpu, time.Since(w0).Microseconds()
						runtime.ReadMemStats(&b)
						n, m, f := l.s.rep.rangeReads.Load()-n0, l.s.rep.reads.Load()-m0, ma904Reuse.Load()-f0
						active := arm == 1 && (name == "overflow16k" || name == "overflow64k") && (whole || w >= 512<<10)
						if (whole && (m != int64(len(ranges)) || n != 0)) || (!whole && (m != 0 || n != int64(len(ranges)))) || (active != (f > 0)) {
							t.Fatalf("unexpected native scratch route: expected=%v reuse=%d", active, f)
						}
						t.Logf("MA904 name=%s ps=%d width=%d whole=%t r=%d arm=%d reuse=%d calls=%d cpu=%d wall=%d B=%d N=%d", name, p.pageSize, w, whole, r, arm, f, len(ranges), ec, et, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma904Mode.Store(false)
}
