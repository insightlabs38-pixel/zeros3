package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
 "math/rand/v2"
 "slices"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA1004ExeSymbolScan(t *testing.T) {
	for _, name := range []string{"go-linux", "gofmt-windows.exe"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("../../ma990/data/" + name)
			mustOK(t, e)
			data := bytes.Clone(b)
			im, e := exeParse(data)
			mustOK(t, e)
			_, e = exeNormalize(data, im)
			mustOK(t, e)
			data = append(data, exeUnitTable(im.units)...)
			wantCan := sha256.Sum256(data)
			l := newAuthLab(t)
			l.put("unit", b)
			root, can, e := l.s.repConstructCanon(l.man("unit"), nil, 0, nil, true)
			mustOK(t, e)
			defer can.close()
            // Exact rooted table+body IDs from the pinned MA990 stock run.
            wantRoot:=map[string]string{
                "go-linux":"f1eab048f6772304d401a775e04bfdb8cc980fce36c7047fed83aab0aa619e25",
                "gofmt-windows.exe":"36912db46e51113a439b5aaf47ba281ddd2f0abb194d892a1e52f8312ef2f644",
            }
            if fmt.Sprintf("%x",root.Rep)!=wantRoot[name]{t.Fatal("stock representation root changed")}
			if can.SHA != wantCan {
				t.Fatal("canonical bytes differ from original append")
			}
			canonical, e := io.ReadAll(io.NewSectionReader(can.File, 0, can.Size))
			mustOK(t, e)
			if !bytes.Equal(canonical, data) {
				t.Fatal("canonical stream differs")
			}
			id, e := g1Pin(l.s, canonical)
			mustOK(t, e)
			if id != can.SHA {
				t.Fatal("native pin digest difference")
			}
			mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: can.SHA, Size: can.Size}}, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
				if h != can.SHA || n != can.Size {
					return nil, errRepMissing
				}
				return can.File, nil
			}}
			var out bytes.Buffer
			n, h, e := env.reconstruct(root.Rep, &out)
			mustOK(t, e)
			if n != int64(len(b)) || h != sha256.Sum256(b) || !bytes.Equal(out.Bytes(), b) {
				t.Fatal("restored executable differs")
			}
			cr := Credentials{AccessKeyID: "MA1004_LOCAL", SecretAccessKey: "local-fixture-only"}
			auth := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()
			off := int64(-1)
			for _, r := range im.regions {
				if r.code && r.size >= 8192 {
					off = r.off + 115
					break
				}
			}
			if off < 0 {
				t.Fatal("missing code-lane fixture")
			}
			for _, q := range []struct{ off, n int64 }{{0, 100}, {off, 4096}, {int64(len(b)) - 511, 511}, {max(0, off-120), 512}} {
				hdr := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", q.off, q.off+q.n-1)}
				rangeHeader := fmt.Sprintf("bytes %d-%d/%d", q.off, q.off+q.n-1, len(b))
				r0 := l.s.rep.rangeReads.Load()
				for range 2 {
					r := doSignedRequest(t, srv.Client(), srv.URL, auth, http.MethodGet, "/b/unit", nil, hdr)
					actual, e := io.ReadAll(r.Body)
					r.Body.Close()
					mustOK(t, e)
					if r.StatusCode != 206 || r.Header.Get("Content-Range") != rangeHeader || !bytes.Equal(actual, b[q.off:q.off+q.n]) {
						t.Fatal("wrong exact signed executable region")
					}
				}
				if l.s.rep.rangeReads.Load()-r0 != 2 {
					t.Fatal("expected native executable signed range")
				}
			}
		})
	}
}


func TestMA1004SymbolParity(t *testing.T){
 r:=rand.New(rand.NewPCG(190,4))
 for i:=range 300{
  var input []exeUnit
  for j:=0;j<r.IntN(200)+i%100;j++{input=append(input,exeUnit{va:uint64(r.IntN(100)+i),hash:r.Uint32()%200})}
  want:=ma1004StockUnits(slices.Clone(input))
  got:=exeUniqueUnits(slices.Clone(input))
  if !slices.Equal(want,got){t.Fatal("unit conflict selection changed")}
 }
}
