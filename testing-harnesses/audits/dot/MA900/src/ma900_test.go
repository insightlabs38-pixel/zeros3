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

func ma900CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA900SignedSQLiteRoster(t *testing.T) {
	for _, name := range []string{"small_pages_wide", "ordinary_wide", "small_control"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../data/" + name + ".db")
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("sample.db", data)
			root, _, e := l.s.repConstructAt(l.man("sample.db"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindSQLite {
				t.Fatal("not a native SQLite representation")
			}
			p, e := sqliteOf(call)
			mustOK(t, e)
			var split, plain []int
			for k := range p.nodes {
				v, e := p.loadNode(call, int64(k))
				mustOK(t, e)
				for j, entry := range v {
					idx := k*p.fanout + j
					if entry.split {
						split = append(split, idx)
					} else {
						plain = append(plain, idx)
					}
				}
			}
			src.close()
			if len(plain) == 0 {
				t.Fatal("no ordinary pages")
			}
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			cr := Credentials{AccessKeyID: "MA900_LOCAL_FIXTURE", SecretAccessKey: "local-generated-fixture-secret-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			client := srv.Client()
			for _, lane := range []string{"small4k", "large64k"} {
				w := 4096
				if lane == "large64k" {
					w = 65536
				}
				type rq struct {
					lo     int
					cr     string
					header map[string]string
				}
				is := make([]rq, 16)
				for i := range is {
					index := plain[(i*5)%len(plain)]
					if len(split) > 0 {
						index = split[(i*9)%len(split)]
					}
					delta := 2
					if lane != "small4k" {
						delta = 137
					}
					lo := min(len(data)-w, index*p.pageSize+delta)
					hi := lo + w - 1
					is[i] = rq{lo, fmt.Sprintf("bytes %d-%d/%d", lo, hi, len(data)), map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, hi)}}
				}
				read := func(i rq) {
					resp := doSignedRequest(t, client, srv.URL, sg, http.MethodGet, "/b/sample.db", nil, i.header)
					b, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					mustOK(t, e)
					if resp.StatusCode != 206 || resp.ContentLength != int64(w) || resp.Header.Get("Content-Range") != i.cr || !bytes.Equal(b, data[i.lo:i.lo+w]) {
						t.Fatal("signed read differs")
					}
				}
				for r := range 7 {
					for j := range 2 {
						arm := (r + j) % 2
						ma900Mode.Store(arm == 1)
						for _, a := range is {
							read(a)
						}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						nr, bs := l.s.rep.rangeReads.Load(), ma900Roster.Load()
						w0, cpu := time.Now(), ma900CPU()
						for _, q := range is {
							read(q)
						}
						et, ec := time.Since(w0).Microseconds(), ma900CPU()-cpu
						runtime.ReadMemStats(&b)
						body := ma900Roster.Load() - bs
						if l.s.rep.rangeReads.Load()-nr != 16 || (arm == 0 && body != 0) || (arm == 1 && body != 16) {
							t.Fatalf("range roster calls %d", body)
						}
						t.Logf("MA900 name=%s lane=%s r=%d arm=%d pages=%d split=%d ps=%d roster=%d nodes=%d cpu=%d wall=%d B=%d N=%d", name, lane, r, arm, p.pages, len(split), p.pageSize, body, len(p.nodes), ec, et, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma900Mode.Store(false)
}
