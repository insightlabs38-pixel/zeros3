package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func ma931NativePack(t *testing.T, corpus []byte, count, width int) []byte {
	pack := binary.BigEndian.AppendUint32([]byte("PACK"), 2)
	pack = binary.BigEndian.AppendUint32(pack, uint32(count))
	var stream bytes.Buffer
	z := zlib.NewWriter(&stream)
	for i := 0; i < count; i++ {
		a := i * width
		b := corpus[a : a+width]
		pack = repGTencodeEntryHeader(pack, 3, int64(len(b)))
		stream.Reset()
		z.Reset(&stream)
		_, e := z.Write(b)
		mustOK(t, e)
		mustOK(t, z.Close())
		pack = append(pack, stream.Bytes()...)
	}
	h := sha1.Sum(pack)
	return append(pack, h[:]...)
}
func TestMA931GitWholeNative(t *testing.T) {
	for _, name := range []string{"git-ofs", "git-ref", "libarchive-ofs", "libarchive-ref", "wide-blobs"} {
		t.Run(name, func(t *testing.T) {
			var data []byte
			if name == "wide-blobs" {
				corpus, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
				mustOK(t, e)
				data = ma931NativePack(t, corpus, 8, 128<<10)
			} else {
				var e error
				data, e = os.ReadFile("../../ma820/source/testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
				mustOK(t, e)
			}
			l := newAuthLab(t)
			l.put("sample.pack", data)
			root, _, e := l.s.repConstructAt(l.man("sample.pack"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindGit {
				t.Fatal("expected native Git")
			}
			_, tab, e := gitTable(c)
			mustOK(t, e)
			src.close()
			digest := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: digest, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			cr := Credentials{AccessKeyID: "MA931_LOCAL", SecretAccessKey: "local-fixture-only"}
			sg := testSigner{accessKey: cr.AccessKeyID, secretKey: cr.SecretAccessKey, region: "us-east-1"}
			done := make(chan struct{}, 1)
			api := NewServer(l.s, cr, "us-east-1")
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { api.ServeHTTP(w, r); done <- struct{}{} }))
			defer srv.Close()
			read := func() {
				res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.pack", nil, nil)
				h := sha256.New()
				n, e := io.Copy(h, res.Body)
				res.Body.Close()
				<-done
				mustOK(t, e)
				if res.StatusCode != 200 || n != int64(len(data)) || !bytes.Equal(h.Sum(nil), digest[:]) {
					t.Fatal("signed whole replay differs")
				}
			}
			read()
			reopened := l.s.newRepSource(root.Descs, nil)
			defer reopened.close()
			env := &repEnv{Src: reopened, Limits: repProdLimits}
			var out bytes.Buffer
			n, d, e := env.reconstruct(root.Rep, &out)
			mustOK(t, e)
			if n != int64(len(data)) || d != digest || !bytes.Equal(out.Bytes(), data) {
				t.Fatal("native fixture replay differs")
			}
			t.Logf("shape=%s input=%d pieces=%d digest=%x", name, len(data), len(tab), digest)

		})
	}
}

func TestMA931ValidMultiPieceReplay(t *testing.T) {
	p := bytes.Repeat([]byte("valid exact blob content\n"), 1001)
	a := ma931NativePack(t, p, 1, len(p))
	compressed := a[12+len(repGTencodeEntryHeader(nil, 3, int64(len(p)))) : len(a)-sha1.Size]
	l := len(compressed) / 2
	source := newRepMem()
	zc, explicit := repGTzhdrCode(compressed[:2])
	recipe := []byte{repGTmetaMagic, byte(repGTSHA1), 2, 1, 3 | byte(repGTModeZ)<<3 | zc<<4}
	if explicit {
		recipe = append(recipe, compressed[:2]...)
	}
	recipe = binary.AppendUvarint(recipe, uint64(len(p)))
	recipe = binary.AppendUvarint(recipe, 2)
	parts := []gitEntry{{source.put(compressed[:l]), int64(l)}, {source.put(compressed[l:]), int64(len(compressed) - l)}}
	backing := map[[32]byte][]byte{parts[0].sha: compressed[:l], parts[1].sha: compressed[l:]}
	{
		var got bytes.Buffer
		calls := 0
		mustOK(t, repGitRebuildEntries(recipe, parts, func(e gitEntry) ([]byte, error) {
			calls++
			b := backing[e.sha]
			if int64(len(b)) != e.size {
				t.Fatal("wrong native descriptor size")
			}
			return b, nil
		}, &got))
		if calls != 2 || !bytes.Equal(got.Bytes(), a) {
			t.Fatal("multi-piece exact replay differs")
		}
	}
}
