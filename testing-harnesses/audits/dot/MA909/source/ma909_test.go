package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMA909NativeCAROwnedIndex(t *testing.T) {
	for _, codec := range []uint64{carIdxSorted, carIdxMultihash} {
		for _, n := range []int{731, 8192} {
			t.Run(fmt.Sprintf("%d/%d", codec, n), func(t *testing.T) {
				blocks := repTestBlocks(n, 96, int64(n)+int64(codec))
				d0 := repTestCAR(blocks[:1])
				hl, nl := binary.Uvarint(d0)
				v1 := append([]byte(nil), d0[:int(hl)+nl]...)
				recs := []carIndexRec{}
				for i, body := range blocks {
					if i > 0 && i%11 == 0 {
						body = blocks[i/11]
					}
					cid := repCIDv1(body)
					mh := uint64(carMhSHA2_256)
					if i > 0 && i%7 == 0 {
						h := sha512.Sum512(body)
						cid = append([]byte{1, 0x55, 0x13, 0x40}, h[:]...)
						mh = 0x13
					} else if i > 0 && i%13 == 0 {
						body = body[:min(48, len(body))]
						cid = append(binary.AppendUvarint([]byte{1, 0x55, 0}, uint64(len(body))), body...)
						mh = 0
					}
					if mh != 0 {
						digest := cid[4:]
						if codec == carIdxSorted {
							mh = 0
						}
						recs = append(recs, carIndexRec{mh: mh, digest: digest, offset: uint64(len(v1))})
					}
					v1 = binary.AppendUvarint(v1, uint64(len(cid)+len(body)))
					v1 = append(v1, cid...)
					v1 = append(v1, body...)
				}
				exact := ma909Oracle(codec, recs)
				built := buildCARIndex(codec, recs)
				if !bytes.Equal(exact, built) || len(built) != cap(built) {
					t.Fatalf("owned size or byte mismatch %d/%d", len(built), cap(built))
				}
				// Caller rows, including repeated digest offsets, remain in original sequence.
				for i := 1; i < len(recs); i++ {
					if recs[i-1].offset >= recs[i].offset {
						t.Fatal("unchecked mutation of caller order")
					}
				}
				hdr := carDeriveHeader(make([]byte, 16), 0, int64(len(v1)), 0, true)
				archive := append(append([]byte(nil), carV2Pragma...), hdr[:]...)
				archive = append(archive, v1...)
				idxAt := len(archive)
				archive = append(archive, exact...)
				l := newAuthLab(t)
				l.put("sample.car", archive)
				root, _, e := l.s.repConstructAt(l.man("sample.car"), nil, nil, 0, true)
				mustOK(t, e)
				source := l.s.newRepSource(root.Descs, nil)
				defer source.close()
				c, e := (&repEnv{Src: source, Limits: repProdLimits}).open(root.Rep)
				mustOK(t, e)
				if c.Rep.Kind != repKindCAR {
					t.Fatal("not CAR")
				}
				p, e := carOf(c)
				mustOK(t, e)
				if p.indexMode != carIndexDerived || p.indexCodec != codec || !bytes.Equal(p.indexBytesOrRebuilt(), exact) {
					t.Fatal("native derived vs oracle mismatch")
				}
				sum := sha256.Sum256(archive)
				mustOK(t, l.s.authPublish(&authRecord{SHA: sum, Size: int64(len(archive)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
				creds := Credentials{AccessKeyID: "MA909_LOCAL", SecretAccessKey: "local-fixture-key-only"}
				sg := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
				srv := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
				defer srv.Close()
				nr := l.s.rep.rangeReads.Load()
				for _, lo := range []int{idxAt - 83, idxAt, idxAt + 327, len(archive) - 199} {
					const w = 181
					res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.car", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+w-1)})
					data, e := io.ReadAll(res.Body)
					res.Body.Close()
					mustOK(t, e)
					if res.StatusCode != 206 || res.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", lo, lo+w-1, len(archive)) || !bytes.Equal(data, archive[lo:lo+w]) {
						t.Fatal("signed range differs")
					}
				}
				if l.s.rep.rangeReads.Load()-nr != 4 {
					t.Fatal("not native ranges")
				}
				res := doSignedRequest(t, srv.Client(), srv.URL, sg, http.MethodGet, "/b/sample.car", nil, nil)
				data, e := io.ReadAll(res.Body)
				res.Body.Close()
				mustOK(t, e)
				if res.StatusCode != 200 || !bytes.Equal(data, archive) {
					t.Fatal("signed whole differs")
				}
				t.Logf("codec=%d refs=%d exact index bytes=%d archive digest=%x signed ranges=%d", codec, n, len(exact), sum, 4)
			})
		}
	}
}
