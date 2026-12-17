package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA4762RemoteRepackProcessCuts(t *testing.T) {
	mount := os.Getenv("MA4762_FS")
	if mount == "" {
		t.Fatal("missing fixture filesystem")
	}

	for _, survivors := range []int{8} {
		for _, cache := range []string{hookPackBeforeSync, hookPackPublished, hookBeforePackDelete, hookPackDeleted} {
			for _, geometry := range []string{"contiguous"} {
				if cache == "fallback" && (survivors != 8 || geometry != "contiguous") {
					continue
				}
				t.Run(fmt.Sprintf("live%d/%s/%s", survivors, cache, geometry), func(t *testing.T) {

					must := func(e error) {
						t.Helper()
						if e != nil {
							t.Fatal(e)
						}
					}
					r, wire, gets, _ := remoteMA4762(t)
					root, e := os.MkdirTemp(mount, "ma4762-")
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
					df22Init(t, root, r, fmt.Sprintf("ma4762/%d/%s/%s", survivors, cache, geometry))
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
					closeStore()
					beforeBytes, beforeGets := wire.Load(), gets.Load()
					self, e := os.Executable()
					must(e)
					child := exec.Command(self, "-test.run=^TestMA4762CutWorker$", "-test.count=1")
					child.Env = append(os.Environ(), "MA4762_CUT_ROOT="+root, "MA4762_CUT_POINT="+cache)
					childLog, e := child.CombinedOutput()
					var exit *exec.ExitError
					if !errors.As(e, &exit) || exit.ExitCode() != 83 || !strings.Contains(string(childLog), "CUT "+cache) {
						t.Fatalf("worker did not exit at exact cut %s: %v %s", cache, e, childLog)
					}
					observed, request := wire.Load()-beforeBytes, gets.Load()-beforeGets
					if observed != 49280 || request != 1 {
						t.Fatalf("cut did not first use the new raw transport %d bytes/%d GETs", observed, request)
					}
					reopen()
					for k, p := range bodies {
						if !bytes.Equal(signedMA4762(t, s, k), p) {
							t.Fatal("signed read after cut changed", k)
						}
					}
					v, e := s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatalf("deep verify after cut %+v", v)
					}
					oldCount, oldBytes := list()
					if oldCount != 1 || oldBytes != 198864 {
						t.Fatal("original remote object lost before verified replacement")
					}
					closeStore()
					_, e = repackStore(root, repackOptions{Tier: "cold", TargetBytes: 512 << 10, MaxLivePercent: 100})
					must(e)
					reopen()
					wantID := "3297a3d1eb4d976c1df00ce8192b9767b356c44bab74d7f2acab6f29a6021c08"
					livePackID := ""
					for _, p := range s.packSnap().packs {
						if p.tier == tierCold {
							if livePackID != "" {
								t.Fatal("repack retry left multiple cold packs")
							}
							livePackID = p.id
						}
					}
					if livePackID != wantID {
						t.Fatalf("retry canonical pack %s want %s", livePackID, wantID)
					}
					rep, e := s.remoteOffload(opt)
					must(e)
					if rep.VerifyBytes != 49776 || rep.ObjectBytes != 49776 {
						t.Fatalf("incomplete proof after retry %+v", rep)
					}
					kept, e := s.remoteCollect(time.Hour, true)
					must(e)
					remoteCount, peak := list()
					if len(kept.Deleted) != 0 || remoteCount != 2 || peak != 248640 {
						t.Fatalf("old remote copy lost during grace %+v bytes=%d", kept, peak)
					}
					retired, e := s.remoteCollect(0, true)
					must(e)
					remoteCount, remain := list()
					if len(retired.Deleted) != 1 || remoteCount != 1 || remain != 49776 {
						t.Fatalf("retry collection did not converge %+v bytes=%d", retired, remain)
					}
					closeStore()
					reopen()
					for k, p := range bodies {
						if !bytes.Equal(signedMA4762(t, s, k), p) {
							t.Fatal("signed read after collection changed", k)
						}
					}
					v, e = s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatalf("deep verify after retry %+v", v)
					}
					t.Logf("MA4762 cut=%s exit=83 source_bytes=%d source_gets=%d pack=%s overlap=%d final=%d", cache, observed, request, livePackID, peak, remain)
				})
			}
		}
	}
}

func TestMA4762CutWorker(t *testing.T) {
	root, point := os.Getenv("MA4762_CUT_ROOT"), os.Getenv("MA4762_CUT_POINT")
	if root == "" {
		t.Skip("subprocess-only worker")
	}
	withTestHook(t, func(p string) {
		if p == point {
			fmt.Printf("CUT %s\n", p)
			os.Exit(83)
		}
	})
	rep, e := repackStore(root, repackOptions{Tier: "cold", TargetBytes: 512 << 10, MaxLivePercent: 100})
	t.Fatalf("did not see process cut: %+v %v", rep, e)
}

type countMA4762 struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w countMA4762) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w countMA4762) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	return n, e
}

func remoteMA4762(t *testing.T) (*df22Remote, *atomic.Int64, *atomic.Int64, *atomic.Int64) {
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
	c := Credentials{AccessKeyID: "AKIAMA4762REMOTEACCESS", SecretAccessKey: "MA4762LocalFixtureSecret01234567890"}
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
				w = &flipMA4762{ResponseWriter: w, offset: off}
			}

			w = countMA4762{w, &n}
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return &df22Remote{url: srv.URL, store: s, bucket: "remote-packs"}, &n, &gets, &fail
}

func signedMA4762(t *testing.T, s *Store, k string) []byte {
	t.Helper()
	c := Credentials{AccessKeyID: "AKIAMA4762LOCALFIXTURE", SecretAccessKey: "MA4762SignedServingFixture1234567890"}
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
type flipMA4762 struct {
	http.ResponseWriter
	offset, written int
}

func (w *flipMA4762) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *flipMA4762) Write(p []byte) (int, error) {
	at := w.offset - w.written
	if at >= 0 && at < len(p) {
		p = bytes.Clone(p)
		p[at] ^= 1
	}
	n, e := w.ResponseWriter.Write(p)
	w.written += n
	return n, e
}
