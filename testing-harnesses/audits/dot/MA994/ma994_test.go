package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA994ExecutableReplay(t *testing.T) {
	for _, name := range []string{"go-linux", "gofmt-windows.exe"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("../../ma990/data/" + name)
			mustOK(t, e)
			native, e := exeParse(b)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("exe", b)
			root, can, e := l.s.repConstructCanon(l.man("exe"), nil, 0, nil, true)
			mustOK(t, e)
			defer can.close()
			body, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
			mustOK(t, e)
			id, e := g1Pin(l.s, body)
			mustOK(t, e)
			if id != can.SHA {
				t.Fatal("canonical executable digest changed")
			}
			hash := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: hash, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: can.SHA, Size: can.Size}}, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
				if h != can.SHA || n != can.Size {
					return nil, errRepMissing
				}
				return can.File, nil
			}}
			cr := Credentials{AccessKeyID: "MA994_LOCAL", SecretAccessKey: "local-fixture-only"}
			signer := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			var code, pointer exeRegion
			for _, r := range native.regions {
				if r.code && r.size > code.size {
					code = r
				} else if !r.code && r.size > pointer.size {
					pointer = r
				}
			}
			if code.size < 8192 || pointer.size < 8192 {
				t.Fatal("insufficient native region fixtures")
			}
			call, e := env.open(root.Rep)
			mustOK(t, e)
			table, _, e := exeLoad(call)
			mustOK(t, e)
			order, want, e := exeParseUnits(exeUnitTable(native.units))
			mustOK(t, e)
			if len(order) != len(native.units) || !maps.Equal(table.units, want) {
				t.Fatal("unit lookup changed")
			}
			sizeUnits := len(want)
			var exact bytes.Buffer
			n, h, e := env.reconstruct(root.Rep, &exact)
			mustOK(t, e)
			if h != hash || n != int64(len(b)) || !bytes.Equal(exact.Bytes(), b) {
				t.Fatal("whole image changed")
			}
			t.Logf("MA994 units fixture=%s n=%d canonical=%x", name, sizeUnits, can.SHA)
			for _, fresh := range []bool{true, false} {
				for _, q := range []struct {
					lane   string
					off, n int64
				}{
					{"raw-header", 0, 100}, {"code-4k", code.off + 261, 4096}, {"pointer-4k", pointer.off + 109, 4096},
					{"wide-code", code.off + 32, min(2<<20, code.size-32)}, {"full-prefix", 0, min(2<<20, int64(len(b)))},
					{"tail", int64(len(b)) - 511, 511},
				} {
					headers := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", q.off, q.off+q.n-1)}
					exact := fmt.Sprintf("bytes %d-%d/%d", q.off, q.off+q.n-1, len(b))
					l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
					r0 := l.s.rep.rangeReads.Load()
					for range 3 {
						if fresh {
							l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
						}
						r := doSignedRequest(t, srv.Client(), srv.URL, signer, http.MethodGet, "/b/exe", nil, headers)
						got, e := io.ReadAll(r.Body)
						r.Body.Close()
						mustOK(t, e)
						if r.StatusCode != 206 || r.Header.Get("Content-Range") != exact || !bytes.Equal(got, b[q.off:q.off+q.n]) {
							t.Fatal("signed executable differs")
						}
					}
					if l.s.rep.rangeReads.Load() != r0+3 {
						t.Fatal("native range path not used")
					}
				}
			}
		})
	}
}
