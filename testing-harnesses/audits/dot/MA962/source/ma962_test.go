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
	"testing"
)

func ma962Archive(t *testing.T, filename string, mixed bool) []byte {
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
func TestMA962ZipParallel(t *testing.T) {
	for _, input := range []struct{ name, path string }{{"curl", "../../ma849/archives/curl-8_15_0.tar.gz"}, {"nginx", "../../ma849/archives/release-1.26.3.tar.gz"}} {
		t.Run(input.name, func(t *testing.T) {
			l := newAuthLab(t)
			archives := map[string][]byte{}
			for _, name := range []string{"stored", "mixed"} {
				b := ma962Archive(t, input.path, name == "mixed")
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

			cr := Credentials{AccessKeyID: "MA962_LOCAL", SecretAccessKey: "local-fixture-only"}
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
			for _, lane := range []struct {
				name   string
				off, n int
			}{
				{"stored", 0, 0}, {"stored", 153, 4096}, {"stored", 153, 390 << 10},
				{"mixed", 0, 0}, {"mixed", 1112, 4096}, {"mixed", 153, 390 << 10},
				{"mixed", len(archives["mixed"]) - 42, 37},
			} {
				routes := l.s.rep.rangeReads.Load()
				read(lane.name, lane.off, lane.n)
				if lane.n != 0 && l.s.rep.rangeReads.Load() != routes+1 {
					t.Fatal("wrong native range route", lane)
				}
			}
		})
	}
}
