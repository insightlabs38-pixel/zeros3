package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"reflect"
	"sort"
	"testing"
)

type lr891Session struct {
	id, etag string
	payload  []byte
}

func TestLR891SignedMultipartModel(t *testing.T) {
	for _, detached := range []bool{false, true} {
		for _, seed := range []uint64{17, 41, 107} {
			t.Run(fmt.Sprintf("%v/%d", detached, seed), func(t *testing.T) {
				ma3278Detach.Store(detached)
				defer ma3278Detach.Store(false)
				dir := t.TempDir()
				var srv *httptest.Server
				var s *Store
				var signer testSigner
				open := func() {
					var e error
					s, e = OpenStore(dir)
					mustOK(t, e)
					api, k := newTestServerAndSignerFor(t, s)
					signer = k
					srv = httptest.NewServer(api)
				}
				open()
				defer func() { srv.Close(); s.Close() }()
				mustOK(t, s.CreateBucket("b"))
				slots := []string{"mp-a", "mp-b", "mp-c", "mp-d"}
				r := rand.New(rand.NewPCG(seed, 91))
				active := map[string]lr891Session{}
				objects := map[string][]byte{}
				ops := map[string]int{}
				type row struct {
					Key, Sum string
					Len      int64
				}
				verify := func(step int) {
					t.Helper()
					client, base := srv.Client(), srv.URL
					listed, code := doListMultipartUploads(t, client, base, signer, "b")
					if code != 200 || len(listed.Upload) != len(active) {
						t.Fatalf("step=%d uploads=%+v expected=%d status=%d", step, listed, len(active), code)
					}
					var got, want []row
					result, e := s.reachabilityScanOpts(reachOpts{dependencies: true, deep: true, snapRoots: true, obs: func(sc rootScope, _, key string, refs []chunkRef) {
						if sc == scopeMultipart {
							for _, p := range refs {
								got = append(got, row{key, p.SHA256, p.Length})
							}
						}
					}})
					mustOK(t, e)
					var activeKeys []string
					for key, u := range active {
						activeKeys = append(activeKeys, key)
						parts, code := doListParts(t, client, base, signer, "b", key, u.id)
						if code != 200 || len(parts.Part) != lr891Bool(u.payload != nil) {
							t.Fatalf("step=%d parts=%+v expected=%v status=%d", step, parts, u.payload != nil, code)
						}
						if u.payload != nil {
							if parts.Part[0].PartNumber != 1 || parts.Part[0].Size != int64(len(u.payload)) {
								t.Fatal("part order or length changed")
							}
							h := sha256.Sum256(u.payload)
							want = append(want, row{key, hex.EncodeToString(h[:]), int64(len(u.payload))})
						}
					}
					sort.Strings(activeKeys)
					for i, u := range listed.Upload {
						if k := activeKeys[i]; u.Key != k || u.UploadId != active[k].id {
							t.Fatal("unrelated signed multipart listing")
						}
					}
					sort.Slice(want, func(i, j int) bool { return want[i].Key < want[j].Key })
					if !result.OK() || !reflect.DeepEqual(got, want) || result.MultipartRootCount != len(want) {
						t.Fatalf("step=%d roots got=%+v want=%+v issues=%+v", step, got, want, result.Issues)
					}
					for _, key := range slots {
						resp := doSignedRequest(t, client, base, signer, "GET", "/b/"+key, nil, nil)
						body, e := io.ReadAll(resp.Body)
						resp.Body.Close()
						mustOK(t, e)
						if want, ok := objects[key]; ok {
							if resp.StatusCode != 200 || !bytes.Equal(body, want) {
								t.Fatalf("step=%d wrong published object key=%s status=%d", step, key, resp.StatusCode)
							}
						} else if resp.StatusCode != 404 {
							t.Fatalf("step=%d unpublished object visible status=%d", step, resp.StatusCode)
						}
					}
				}
				for i := range 120 {
					k := slots[r.IntN(len(slots))]
					u, has := active[k]
					c, b := srv.Client(), srv.URL
					switch {
					case i%23 == 22:
						srv.Close()
						mustOK(t, s.Close())
						open()
						ops["reopen"]++
					case !has:
						active[k] = lr891Session{id: doCreateMultipartUpload(t, c, b, signer, "b", k)}
						ops["create"]++
					default:
						switch q := r.IntN(5); {
						case q == 0:
							if code := doAbortMultipartUpload(t, c, b, signer, "b", k, u.id); code != 204 {
								t.Fatal("abort", code)
							}
							delete(active, k)
							ops["abort"]++
						case q == 1 && u.payload != nil:
							_, code, errBody := doCompleteMultipartUpload(t, c, b, signer, "b", k, u.id, []completedPartXML{{PartNumber: 1, ETag: u.etag}})
							if code != 200 {
								t.Fatal("complete", code, string(errBody))
							}
							objects[k] = u.payload
							delete(active, k)
							ops["complete"]++
						default:
							if u.payload != nil {
								ops["replace"]++
							}
							payload := []byte(fmt.Sprintf("seed=%03d step=%03d object=%s", seed, i, k))
							etag, code, errBody := doUploadPart(t, c, b, signer, "b", k, u.id, 1, payload)
							if code != 200 {
								t.Fatal("upload", code, string(errBody))
							}
							active[k] = lr891Session{u.id, etag, payload}
							ops["upload"]++
						}
					}
					verify(i)
				}
				for _, op := range []string{"reopen", "create", "upload", "replace", "complete", "abort"} {
					if ops[op] == 0 {
						t.Fatal("walk had no", op)
					}
				}
				t.Logf("LR891 exact steps=%d detached=%v seed=%d transitions=%+v", 120, detached, seed, ops)
			})
		}
	}
}
func lr891Bool(x bool) int {
	if x {
		return 1
	}
	return 0
}
