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

	"sync/atomic"

	"testing"
)

type ma969Reads struct {
	r          io.ReaderAt
	calls, ask atomic.Int64
}

func (r *ma969Reads) ReadAt(p []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.ask.Add(int64(len(p)))
	return r.r.ReadAt(p, off)
}
func ma969Input(t *testing.T, big int) []byte {
	t.Helper()
	one, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
	mustOK(t, e)
	two, e := os.ReadFile("../../ma849/archives/release-1.29.4.tar.gz")
	mustOK(t, e)
	gz, e := gzip.NewReader(bytes.NewReader(one))
	mustOK(t, e)
	plain := make([]byte, 256<<10)
	_, e = io.ReadFull(gz, plain)
	mustOK(t, e)
	mustOK(t, gz.Close())

	var result bytes.Buffer
	z := zip.NewWriter(&result)
	for _, fixture := range []struct {
		name string
		kind uint16
		body []byte
	}{
		{"release-curl", zip.Store, one[:min(big, len(one))]},
		{"release-nginx", zip.Store, two[:min(big, len(two))]},
		{"release-tar-prefix", zip.Deflate, plain},
		{"small-leaf", zip.Store, two[:512]},
	} {
		w, e := z.CreateHeader(&zip.FileHeader{Name: fixture.name, Method: fixture.kind})
		mustOK(t, e)
		_, e = w.Write(fixture.body)
		mustOK(t, e)
	}
	mustOK(t, z.Close())
	return result.Bytes()
}
func TestMA969StoredRange(t *testing.T) {
	for _, target := range []int{64 << 10, 4 << 20} {
		t.Run(fmt.Sprint(target), func(t *testing.T) {
			data := ma969Input(t, target)
			l := newAuthLab(t)
			l.put("sample.zip", data)
			root, canon, e := l.s.repConstructCanon(l.man("sample.zip"), nil, 0, nil, false)
			mustOK(t, e)
			defer canon.close()
			source := l.s.newRepSource(root.Descs, nil)
			defer source.close()
			canonical, e := io.ReadAll(io.NewSectionReader(canon.File, 0, canon.Size))
			mustOK(t, e)
			id, e := g1Pin(l.s, canonical)
			mustOK(t, e)
			if id != canon.SHA {
				t.Fatal("wrong canonical body")
			}
			counts := &ma969Reads{r: canon.File}
			e0 := &repEnv{Src: source, Limits: repProdLimits, Cache: newRepReadCache(repReadCacheBytes), Body: func(k [32]byte, n int64) (io.ReaderAt, error) {
				if k != canon.SHA || n != canon.Size {
					return nil, errRepMissing
				}
				return counts, nil
			}}
			mustOK(t, l.s.authPublish(&authRecord{SHA: sha256.Sum256(data), Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Depth: 1, Bases: []xdBaseRef{{SHA: canon.SHA, Size: canon.Size}}, Sketch: make([]uint64, 16)}))
			cr := Credentials{AccessKeyID: "MA969_LOCAL", SecretAccessKey: "local-fixture-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, cr, "us-east-1"))
			defer srv.Close()

			c, e := e0.open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindZip {
				t.Fatal("expected native zip")
			}
			segs, e := zipParse(c)
			mustOK(t, e)
			var stored, deflate []zipSeg
			for _, s := range segs {
				switch s.kind {
				case zipSegStored:
					stored = append(stored, s)
				case zipSegDeflate:
					deflate = append(deflate, s)
				}
			}
			if len(stored) < 3 || len(deflate) == 0 {
				t.Fatalf("missing ZIP shapes %d/%d", len(stored), len(deflate))
			}
			var out bytes.Buffer
			n, d, e := e0.reconstruct(root.Rep, &out)
			mustOK(t, e)
			if n != int64(len(data)) || d != sha256.Sum256(data) || !bytes.Equal(out.Bytes(), data) {
				t.Fatal("native ZIP whole replay differs")
			}

			for _, lane := range []struct {
				name   string
				off, n int64
			}{
				{"stored-early", stored[0].out + 307, 4096}, {"stored-middle", stored[1].out + stored[1].outLen/2, 4096},
				{"stored-64k", stored[1].out + 32, min(64<<10, stored[1].outLen-32)},
				{"stored-512k", stored[1].out + 43, min(512<<10, stored[1].outLen-43)},
				{"stored-window-upper", stored[0].out + 73, min((1<<20)+23, stored[0].outLen-73)},
				{"header-to-stored", stored[0].out - 23, 4096}, {"deflate", deflate[0].out + 103, 4096},
				{"raw-directory", int64(len(data) - 42), 37}, {"tiny-stored", stored[2].out + 8, 96},
			} {
				end := lane.off + lane.n - 1
				header := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lane.off, end)}
				crange := fmt.Sprintf("bytes %d-%d/%d", lane.off, end, len(data))
				read := func() {
					res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.zip", nil, header)
					out, e := io.ReadAll(res.Body)
					res.Body.Close()
					mustOK(t, e)
					if res.StatusCode != 206 || res.Header.Get("Content-Range") != crange || !bytes.Equal(out, data[lane.off:lane.off+lane.n]) {
						t.Fatal("signed ZIP range differs")
					}
				}

				before := l.s.rep.rangeReads.Load()
				for range 4 {
					read()
				}
				if l.s.rep.rangeReads.Load()-before != 4 {
					t.Fatal("signed ZIP did not use the native range")
				}
				old := counts.ask.Load()
				var direct bytes.Buffer
				mustOK(t, zipReadRange(c, lane.off, lane.n, &direct))
				if !bytes.Equal(direct.Bytes(), data[lane.off:lane.off+lane.n]) {
					t.Fatal("direct ZIP response differs")
				}
				asked := counts.ask.Load() - old
				if target >= 4<<20 && (lane.name == "stored-early" || lane.name == "stored-middle" || lane.name == "stored-64k" || lane.name == "stored-512k" || lane.name == "stored-window-upper") && asked != lane.n {
					t.Fatal("still fetched past stored request")
				}
				if target >= 4<<20 && lane.name == "header-to-stored" && asked != lane.n-23 {
					t.Fatal("crossing overread")
				}
				if lane.name == "raw-directory" && asked != 0 {
					t.Fatal("raw ZIP lane shouldn't read canonical body")
				}
				if target == 64<<10 && lane.name == "stored-early" && asked <= lane.n {
					t.Fatal("small layout guard not exercised")
				}
				t.Logf("target=%d lane=%s signed=4 canonical=%d", target, lane.name, asked)
			}

		})
	}
}
