package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA902NativeSQLiteBodyProof(t *testing.T) {
	for _, name := range []string{"ordinary4k", "overflow4k", "overflow16k", "overflow64k"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("../data/" + name + ".db")
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("shape.db", b)
			root, _, e := l.s.repConstructAt(l.man("shape.db"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != repKindSQLite {
				t.Fatal("not SQLite")
			}
			p, e := sqliteOf(call)
			mustOK(t, e)
			var idx int
			var hit bool
			for k := range p.nodes {
				es, e := p.loadNode(call, int64(k))
				mustOK(t, e)
				for j, r := range es {
					if r.split {
						idx = k*p.fanout + j
						full, e := p.page(call, r, int64(idx))
						mustOK(t, e)
						hi := int64(min(len(full), 4100))
						part, e := sqliteSplitBodySlice(call, p, r, int64(idx), 4, hi)
						mustOK(t, e)
						if !bytes.Equal(part, full[4:hi]) || !bytes.Equal(part, b[idx*p.pageSize+4:idx*p.pageSize+int(hi)]) {
							t.Fatal("checked body span differs")
						}
						hit = true
						break
					}
				}
				if hit {
					break
				}
			}
			src.close()
			if (name == "ordinary4k") == hit {
				t.Fatal("fixture split coverage differs")
			}
			d := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			creds := Credentials{AccessKeyID: "MA902_LOCAL_FIXTURE", SecretAccessKey: "local-generated-fixture-secret-only"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
			defer srv.Close()
			base := idx * p.pageSize
			cases := [][2]int{{0, 1}, {0, 4096}, {base, 4}, {base + 2, 4096}, {base + 4, 4096}, {base + 137, 4096}, {base + p.pageSize - 128, 4096}, {base + 57, 65536}, {len(b) - 32, 32}, {0, len(b)}}
			n0, m0 := l.s.rep.rangeReads.Load(), l.s.rep.reads.Load()
			for _, z := range cases {
				lo, hi := z[0], min(z[0]+z[1], len(b))
				if hi <= lo {
					t.Fatal("empty case")
				}
				hdr := map[string]string{}
				status := 200
				span := ""
				if hi-lo != len(b) {
					status = 206
					hdr["Range"] = fmt.Sprintf("bytes=%d-%d", lo, hi-1)
					span = fmt.Sprintf("bytes %d-%d/%d", lo, hi-1, len(b))
				}
				rsp := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/shape.db", nil, hdr)
				h := sha256.New()
				n, e := io.Copy(h, rsp.Body)
				rsp.Body.Close()
				mustOK(t, e)
				expected := sha256.Sum256(b[lo:hi])
				if n != int64(hi-lo) || rsp.ContentLength != n || rsp.StatusCode != status || rsp.Header.Get("Content-Range") != span || !bytes.Equal(h.Sum(nil), expected[:]) {
					t.Fatal("signed exact check differed")
				}
			}
			if l.s.rep.rangeReads.Load()-n0 != 9 || l.s.rep.reads.Load()-m0 != 1 {
				t.Fatal("signed native routes did not run")
			}
			l.verifyOK("SQLite exact body")
		})
	}
}
