package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA4760CleanRemoteRawCarry(t *testing.T) {
	mount := os.Getenv("MA4760_FS")
	if mount == "" {
		t.Fatal("missing fixture filesystem")
	}

	for _, survivors := range []int{8} {
		for _, cache := range []string{"clean", "header", "payload", "status"} {
			for _, geometry := range []string{"contiguous"} {
				if cache == "fallback" && (survivors != 8 || geometry != "contiguous") {
					continue
				}
				t.Run(fmt.Sprintf("live%d/%s/%s", survivors, cache, geometry), func(t *testing.T) {
					const rewrite = true
					must := func(e error) {
						t.Helper()
						if e != nil {
							t.Fatal(e)
						}
					}
					r, wire, gets, fail := remoteMA4760(t)
					root, e := os.MkdirTemp(mount, "ma4760-")
					must(e)
					defer os.RemoveAll(root)
					defer closeRemoteStore(root)
					s, e := OpenStore(root)
					must(e)
					defer func() {
						if s != nil {
							s.Close()
						}
					}()
					reopen := func() { s, e = OpenStore(root); must(e) }
					closeStore := func() { s.Close(); s = nil }
					must(s.CreateBucket("b"))
					const n = 32
					b, e := s.newPackBuilder(tierCold, nil, n)
					must(e)
					bodies := map[string][]byte{}
					for i := range n {
						p := df121Rand(uint64(i+1), 6144)
						sum := sha256.Sum256(p)
						key := fmt.Sprintf("k%02d", i)
						bodies[key] = p
						b.addEncoded(sum, len(p), p, packCodecRaw)
					}
					path, ent, e := b.Finish()
					must(e)
					if len(ent) != n {
						t.Fatal("missing initial pack rows", len(ent))
					}
					_, e = s.publishPack(tierCold, path, ent)
					must(e)
					for i := range n {
						key := fmt.Sprintf("k%02d", i)
						p := bodies[key]
						sum, md := sha256.Sum256(p), md5.Sum(p)

						refs := []chunkRef{{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))}}
						m := buildManifestV1FromRefs(refs, int64(len(p)), sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
						_, _, e = s.publish(publicationIntent{bucket: "b", key: key, man: m})
						must(e)
					}
					closeStore()
					df22Init(t, root, r, fmt.Sprintf("ma4760/%d/%s/%s", survivors, cache, geometry))
					reopen()
					opt := DefaultRemoteOffloadOptions()
					opt.Apply = true
					old, e := s.remoteOffload(opt)
					must(e)
					if old.Objects != 1 || old.VerifyBytes != old.ObjectBytes || old.ObjectBytes <= 0 {
						t.Fatalf("invalid initial offload %+v", old)
					}
					for i := range n {
						keep := i < survivors
						if geometry == "spread" {
							keep = (i+1)*survivors/n > i*survivors/n
						}
						if keep {
							continue
						}
						k := fmt.Sprintf("k%02d", i)
						must(s.DeleteObject("b", k))
						delete(bodies, k)
					}
					s.maintPruneHistory(0)
					closeStore()
					gc, e := gcCollect(root, true)
					must(e)
					if !gc.LiveSetOK {
						t.Fatal("incomplete live set")
					}
					reopen()
					rs, e := remoteStoreFor(root)
					must(e)
					list := func() (int, int64) {
						rows, e := rs.list(context.Background(), "")
						must(e)
						count := 0
						var size int64
						for _, row := range rows {
							if remoteObjectKeyOK(row.Key) {
								count++
								size += row.Size
							}
						}
						return count, size
					}
					beforeCount, before := list()
					if beforeCount != 1 || before != old.ObjectBytes {
						t.Fatal("initial retention differs", beforeCount, before)
					}
					var peak, after, graceBytes, read, upload, writes, proof, afterReopen, readCalls, elapsed int64
					var packID string
					if rewrite {
						closeStore()
						switch cache {
						case "header":
							fail.Store(1)
						case "payload":
							fail.Store(2)
						case "status":
							fail.Store(3)
						}
						defer func() { fail.Store(0) }()

						start, startCalls, t0 := wire.Load(), gets.Load(), time.Now()
						ro := repackOptions{Tier: "cold", TargetBytes: 512 << 10, MaxLivePercent: 100}
						rep, e := repackStore(root, ro)
						must(e)
						elapsed = time.Since(t0).Nanoseconds()
						read = wire.Load() - start
						readCalls = gets.Load() - startCalls
						fail.Store(0)
						writes = rep.BytesWritten
						if read <= 0 || writes <= 0 || rep.PacksRewritten != 1 || rep.RecordsCopied != survivors {
							t.Fatalf("repack did not fetch and copy exactly the live records read=%d report=%+v", read, rep)
						}
						reopen()
						for _, p := range s.packSnap().packs {
							if p.tier == tierCold {
								if packID != "" {
									t.Fatal("multiple replacement packs")
								}
								packID = p.id
							}
						}
						if packID == "" {
							t.Fatal("replacement ID missing")
						}

						const wantID = "3297a3d1eb4d976c1df00ce8192b9767b356c44bab74d7f2acab6f29a6021c08"
						if packID != wantID {
							t.Fatalf("canonical replacement %s differs from exact stock %s", packID, wantID)
						}
						var wantBytes, wantGets int64
						switch cache {
						case "clean":
							wantBytes, wantGets = 49280, 1
						case "header", "payload":
							wantBytes, wantGets = 114688+49280, 5
						case "status":
							wantBytes, wantGets = 114688, 5
						}
						if read != wantBytes || readCalls != wantGets {
							t.Fatalf("source archive bytes=%d gets=%d want %d/%d", read, readCalls, wantBytes, wantGets)
						}
						// The new pack must already serve after a restart, even though it is not offloaded yet.
						for k, p := range bodies {
							got := signedMA4760(t, s, k)
							if !bytes.Equal(got, p) {
								t.Fatal("repack changed before re-offload", k)
							}
							afterReopen += int64(len(got))
						}
						rep2, e := s.remoteOffload(opt)
						must(e)
						upload = rep2.ObjectBytes
						proof = rep2.VerifyBytes
						count, both := list()
						peak = both
						if count != 2 || both != before+upload || proof != upload || upload >= before {
							t.Fatalf("replacement overlap not observed count=%d total=%d wrote=%d proof=%d", count, both, upload, proof)
						}
						protected, e := s.remoteCollect(time.Hour, true)
						must(e)
						_, graceBytes = list()
						if len(protected.Deleted) != 0 || graceBytes != peak {
							t.Fatalf("grace did not retain old bytes: %+v bytes=%d", protected, graceBytes)
						}
						retired, e := s.remoteCollect(0, true)
						must(e)
						endCount, end := list()
						after = end
						if len(retired.Deleted) != 1 || endCount != 1 || end != upload {
							t.Fatalf("bad retirement %+v count=%d bytes=%d", retired, endCount, end)
						}
					} else {
						kept, e := s.remoteCollect(0, true)
						must(e)
						count, current := list()
						after = current
						peak = current
						graceBytes = current
						if len(kept.Deleted) != 0 || count != 1 || current != before {
							t.Fatalf("control lost remote data %+v", kept)
						}
					}
					closeStore()
					reopen()
					for k, p := range bodies {
						if !bytes.Equal(signedMA4760(t, s, k), p) {
							t.Fatal("post-offload signed body differs", k)
						}
					}
					v, e := s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatalf("deep verify %+v", v)
					}
					t.Logf("MA4760 cache=%s geometry=%s live=%d old=%d gets=%d ns=%d remote_read=%d local_write=%d pack_id=%s upload=%d verify=%d overlap=%d grace=%d final=%d pre_offload_reopen=%d", cache, geometry, survivors, before, readCalls, elapsed, read, writes, packID, upload, proof, peak, graceBytes, after, afterReopen)
				})
			}
		}
	}
}

type countMA4760 struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w countMA4760) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w countMA4760) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	return n, e
}

func remoteMA4760(t *testing.T) (*df22Remote, *atomic.Int64, *atomic.Int64, *atomic.Int64) {
	t.Helper()
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	t.Cleanup(func() { remoteDiskCacheBytes = oldDisk })
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	c := Credentials{AccessKeyID: "AKIAMA4760REMOTEACCESS", SecretAccessKey: "MA4760LocalFixtureSecret01234567890"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", c.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", c.SecretAccessKey)
	handler := NewServer(s, c, "us-east-1")
	var n, gets atomic.Int64
	var fail atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (strings.Contains(r.URL.Path, "/packs/") || strings.Contains(r.URL.Path, "/bundles/")) {
			gets.Add(1)
			if mode := fail.Load(); mode != 0 && r.Header.Get("Range") == "bytes=16-49295" && fail.CompareAndSwap(mode, 0) {
				if mode == 3 {
					w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
					return
				}

				off := 0
				if mode == 2 {
					off = 128
				}
				w = &flipMA4760{ResponseWriter: w, offset: off}
			}

			w = countMA4760{w, &n}
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return &df22Remote{url: srv.URL, store: s, bucket: "remote-packs"}, &n, &gets, &fail
}

func signedMA4760(t *testing.T, s *Store, k string) []byte {
	t.Helper()
	c := Credentials{AccessKeyID: "AKIAMA4760LOCALFIXTURE", SecretAccessKey: "MA4760SignedServingFixture1234567890"}
	req := httptest.NewRequest(http.MethodGet, "/b/"+k, nil)
	empty := sha256.Sum256(nil)
	if e := signSigV4Request(req, c, "us-east-1", hex.EncodeToString(empty[:]), time.Now()); e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	NewServer(s, c, "us-east-1").ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("signed GET %s returned %d", k, w.Code)
	}
	return w.Body.Bytes()
}

// Local response injection only: the stored remote object is not changed.
type flipMA4760 struct {
	http.ResponseWriter
	offset, written int
}

func (w *flipMA4760) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *flipMA4760) Write(p []byte) (int, error) {
	at := w.offset - w.written
	if at >= 0 && at < len(p) {
		p = bytes.Clone(p)
		p[at] ^= 1
	}
	n, e := w.ResponseWriter.Write(p)
	w.written += n
	return n, e
}
