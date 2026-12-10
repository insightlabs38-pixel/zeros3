package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA924NativeCARAssembly(t *testing.T) {
	for _, f := range []struct {
		name            string
		refs, kind, pad int
	}{{"carv1", 511, 0, 0}, {"no-index", 513, 1, 0}, {"derived", 13123, 2, 511}, {"exact-partial", 9049, 3, 193}} {
		t.Run(f.name, func(t *testing.T) {
			blocks := repTestBlocks(f.refs, 88, int64(f.refs))
			if f.kind >= 2 {
				name := "../../ma849/archives/curl-8_17_0.tar.gz"
				if f.kind == 3 {
					name = "../../ma849/archives/release-1.29.4.tar.gz"
				}
				data, e := os.ReadFile(name)
				mustOK(t, e)
				off := 0
				for i, b := range blocks {
					n := len(b)
					if off+n > len(data) {
						t.Fatal("short archive input")
					}
					blocks[i] = data[off : off+n]
					off += n
				}
				t.Logf("source=%s sha256=%x", name, sha256.Sum256(data))
			}

			data1 := repTestCAR(blocks)
			data := data1
			start, stop, idxAt := 0, len(data1), len(data1)
			if f.kind > 0 {
				var idx []byte
				if f.kind >= 2 {
					sourceBlocks := blocks
					if f.kind == 3 {
						sourceBlocks = blocks[:len(blocks)/2]
					}
					wrapper := repTestCARv2(data1, sourceBlocks)
					idx = wrapper[int(binary.LittleEndian.Uint64(wrapper[carV2PragmaLen+32:])):]
				}
				h := carDeriveHeader(make([]byte, 16), f.pad, int64(len(data1)), f.pad, len(idx) > 0)
				data = append(append([]byte(nil), carV2Pragma...), h[:]...)
				data = append(data, make([]byte, f.pad)...)
				start = len(data)
				data = append(data, data1...)
				stop = len(data)
				data = append(data, make([]byte, f.pad)...)
				idxAt = len(data)
				data = append(data, idx...)
			}
			l := newAuthLab(t)
			l.put("sample.car", data)
			root, _, e := l.s.repConstructAt(l.man("sample.car"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			c, e := (&repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(32 << 20)}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindCAR {
				t.Fatal("expected native CAR")
			}
			p, e := carOf(c)
			mustOK(t, e)
			if p.indexMode != max(f.kind-1, 0) {
				t.Fatalf("index mode %d", p.indexMode)
			}
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			creds := Credentials{AccessKeyID: "MA924_LOCAL", SecretAccessKey: "local-test-secret"}
			sg := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			srv := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
			defer srv.Close()
			count := l.s.rep.rangeReads.Load()
			check := func(lo, n int) {
				var buf bytes.Buffer
				mustOK(t, carReadRange(c, int64(lo), int64(n), &buf))
				if !bytes.Equal(buf.Bytes(), data[lo:lo+n]) {
					t.Fatal("direct range differs")
				}
				end := lo + n - 1
				rh := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, end)}
				res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.car", nil, rh)
				b, e := io.ReadAll(res.Body)
				res.Body.Close()
				mustOK(t, e)
				if res.StatusCode != 206 || res.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", lo, end, len(data)) || !bytes.Equal(b, data[lo:lo+n]) {
					t.Fatalf("signed range differs status=%d off=%d n=%d", res.StatusCode, lo, n)
				}
				count++
				if count != l.s.rep.rangeReads.Load() {
					t.Fatal("not a native range")
				}
			}
			check(0, 32)
			check(start+73, 4096)
			check(stop-4096, 4096)
			if f.pad > 0 {
				check(stop-5, 5+f.pad)
				check(idxAt-17, 17)
			}
			if len(p.refs) != f.refs || (f.refs >= 4096 && len(c.Rep.Members) < 2) {
				t.Fatalf("wrong holdout coverage refs=%d members=%d", len(p.refs), len(c.Rep.Members))
			}
			if f.kind >= 2 {
				check(idxAt+9, 128)
				check(stop-17, idxAt-stop+79)
				check(len(data)-121, 121)
				if f.kind == 2 && !bytes.Equal(p.idxMemo, data[idxAt:]) {
					t.Fatal("tail read didn't memoize exact index")
				}
				if f.kind == 3 && len(p.idxMemo) != 0 {
					t.Fatal("stored index unexpectedly rebuilt")
				}
			}
			res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.car", nil, nil)
			b, e := io.ReadAll(res.Body)
			res.Body.Close()
			mustOK(t, e)
			if res.StatusCode != 200 || !bytes.Equal(b, data) {
				t.Fatal("whole archive differs")
			}
			t.Logf("case=%s bytes=%d mode=%d whole digest=%x signed range count=%d refs=%d members=%d", f.name, len(data), p.indexMode, d, count, len(p.refs), len(c.Rep.Members))
		})
	}
}
