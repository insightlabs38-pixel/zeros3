package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestMA1208SignedCacheFrame(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lim := range []int64{32 << 20, 0} {
		for pair := 0; pair < 2; pair++ {
			t.Run(fmt.Sprintf("%d/%d", lim, pair), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				keys := []string{"curl", "pingora"}
				bodies := make(map[string][]byte)
				for _, f := range []struct{ k, p string }{{"curl", "../../lr430/inputs/curl-8.14.1.tar.gz"}, {"pingora", "../../lr442/inputs/pingora-0.6.0.tar.gz"}} {
					body, e := os.ReadFile(f.p)
					mustOK(t, e)
					bodies[f.k] = body
					_, e = s.PutObject("b", f.k, body, "application/octet-stream", nil)
					mustOK(t, e)
					s.sealSegments()
				}
				mustOK(t, s.Close())
				_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, e)
				backend := newDF22Remote(t)
				df22Init(t, root, backend, "ma1208")
				remoteDiskCacheBytes = lim
				s, e = OpenStore(root)
				mustOK(t, e)
				o := DefaultRemoteOffloadOptions()
				o.Apply = true
				o.BundleBelow = 0
				off, e := s.remoteOffload(o)
				mustOK(t, e)
				if off.VerifyBytes != off.ObjectBytes {
					t.Fatal("did not verify offload")
				}
				mustOK(t, s.Close())
				closeRemoteStore(root)
				for _, cold := range []bool{true, false} {
					s, e = OpenStore(root)
					mustOK(t, e)
					rs, e := remoteStoreFor(root)
					mustOK(t, e)
					startStats := rs.snapshot()
					h, signer := newTestServerAndSignerFor(t, s)
					srv := httptest.NewServer(h)
					var all sync.WaitGroup
					for _, k := range keys {
						all.Go(func() {
							body := bodies[k]
							n := 1
							if !cold {
								n = 12
							}
							for i := 0; i < n; i++ {
								l, r := 0, len(body)
								header := map[string]string(nil)
								code := 200
								if !cold {
									l = 128 + (i*137733)%(len(body)-4096)
									r = l + 4096
									header = map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", l, r-1)}
									code = 206
								}
								res := doSignedRequest(t, srv.Client(), srv.URL, signer, "GET", "/b/"+k, nil, header)
								got, e := io.ReadAll(res.Body)
								res.Body.Close()
								if e != nil || res.StatusCode != code || !bytes.Equal(got, body[l:r]) {
									t.Errorf("signed content mismatch %s case %d: %v", k, i, e)
									return
								}
							}
						})
					}
					all.Wait()
					stop := time.Now().Add(6 * time.Second)
					for rs.ahead.Load() != 0 && time.Now().Before(stop) {
						time.Sleep(time.Millisecond)
					}
					if rs.ahead.Load() != 0 {
						t.Fatal("pending prefetch")
					}
					st := rs.snapshot()
					writes, gets, wire := st.DiskWrites-startStats.DiskWrites, st.Gets-startStats.Gets, st.GetBytes-startStats.GetBytes
					if lim == 0 && writes != 0 {
						t.Fatal("disabled disk wrote")
					}
					if lim != 0 && cold && writes == 0 {
						t.Fatal("cold path did not write cache")
					}
					if lim != 0 && !cold && gets != 0 {
						t.Fatal("warm persisted path fetched again", gets)
					}
					t.Logf("limit=%d repeat=%d cold=%t wire=%d gets=%d writes=%d", lim, pair, cold, wire, gets, writes)
					srv.Close()
					mustOK(t, s.Close())
					closeRemoteStore(root)
				}
			})
		}
	}
}

func TestMA1208SlotWire(t *testing.T) {
	for _, page := range []int64{16 << 10, 32 << 10} {
		t.Run(fmt.Sprint(page), func(t *testing.T) {
			old := remotePageBytes
			remotePageBytes = page
			t.Cleanup(func() { remotePageBytes = old })
			c := openRemoteDiskCache(t.TempDir(), 4<<20, new(remoteStats))
			if c == nil {
				t.Fatal("open cache")
			}
			const name = "wire.rpc"
			for i, n := range []int64{page, page, 911} {
				data := genRandomBytes(int64(120800+i), int(n))
				c.put(name, int64(i), data)
				got, ok := c.get(name, int64(i), int(n))
				if !ok || !bytes.Equal(got, data) {
					t.Fatal("get changed", page, i)
				}
				physical, e := os.ReadFile(filepath.Join(c.dir, name))
				mustOK(t, e)
				at := int64(i) * (page + 8)
				expected := append(bytes.Clone(data), remoteDiskMagic...)
				expected = binary.LittleEndian.AppendUint32(expected, remoteDiskCRC(int64(i), data))
				if !bytes.Equal(physical[at:], expected) {
					t.Fatal("wire slot changed", page, i)
				}
			}
			c.close()
		})
	}
}
