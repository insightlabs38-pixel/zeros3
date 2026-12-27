package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"

	"fmt"

	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"

	"testing"
	"time"
)

func TestBacklogRawCarryFallback2070(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2055", SecretAccessKey: "OwnedRawCarryReference"}
	var measuring atomic.Bool
	var gets, written, rejected atomic.Int64
	serverHandler := NewServer(remote, cred, "us-east-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if measuring.Load() && r.Method == "GET" {
			gets.Add(1)
			var lo, hi int64
			if n, _ := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &lo, &hi); n == 2 && hi-lo+1 > 8192 {
				rejected.Add(1)
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			serverHandler.ServeHTTP(&carryCounter2062{ResponseWriter: w, bytes: &written}, r)
			return
		}
		serverHandler.ServeHTTP(w, r)
	}))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_CACHE_MIB", "0")
	oldDisk, oldCache := remoteDiskCacheBytes, remoteCacheBytes
	remoteDiskCacheBytes = 0
	remoteCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk; remoteCacheBytes = oldCache }()
	raw, e := os.ReadFile("/tmp/zs-base215/zeros3.go")
	must(e)
	for _, width := range []int{6144} {
		for _, geometry := range []string{"contiguous"} {
			t.Run(fmt.Sprintf("%d/%s", width, geometry), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				must(e)
				must(s.CreateBucket("actual"))
				for _, n := range []int{0, 1, 2 * stageWindowRecords, 2*stageWindowRecords + 1} {
					calls := 0
					fallback := func([32]byte) ([]byte, error) { calls++; return []byte("fallback"), nil }
					read := s.remoteRawCarryRead(make([]compactCandidate, n), fallback)
					data, e := read([32]byte{})
					must(e)
					if calls != 1 || !bytes.Equal(data, []byte("fallback")) {
						t.Fatal("native guard did not fallback", n)
					}
				}
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				var ids [][32]byte
				var bodies [][]byte
				p, e := s.newPackBuilder(tierCold, nil, 32)
				must(e)
				for i := 0; i < 32; i++ {
					b := raw[i*width : (i+1)*width]
					id := sha256.Sum256(b)
					p.Add(id, b)
					ids = append(ids, id)
					bodies = append(bodies, b)
				}
				path, entries, e := p.Finish()
				must(e)
				_, e = s.publishPack(tierCold, path, entries)
				must(e)
				for i, id := range ids {
					b := bodies[i]
					md := md5.Sum(b)
					refs := []chunkRef{{SHA256: hex.EncodeToString(id[:]), Length: int64(len(b))}}
					m := buildManifestV1FromRefs(refs, int64(len(b)), id, hex.EncodeToString(md[:]), "application/octet-stream", nil)
					_, _, e = s.publish(publicationIntent{bucket: "actual", key: fmt.Sprintf("k%02d", i), man: m})
					must(e)
				}
				must(s.Close())
				s = nil
				must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("carry2055-%d", width), Region: "us-east-1"}))
				reopen := func() { s, e = OpenStore(root); must(e) }
				closeS := func() { must(s.Close()); s = nil }
				reopen()
				opt := DefaultRemoteOffloadOptions()
				opt.Apply = true
				old, e := s.remoteOffload(opt)
				must(e)
				if old.Objects != 1 || old.VerifyBytes != old.ObjectBytes {
					t.Fatal("actual verified old offload", old)
				}
				closeS()
				expectedID := map[string]string{
					"6144/contiguous":  "01f17cd9db3622429ddf91abb94139d7f791015d02fc6b1ea3665e629475a6bf",
					"49152/contiguous": "62036d2da07b4edb78a4986b1ca185f704aaba7df8c2e8e8eb7a4cf7df138db5",
					"6144/spread":      "8d56f118dbb089c9dc3909d1a3de14051efb15ccb3a45d0900f54422abc97ccb",
					"49152/spread":     "651c42bcda2bb30799680bd79cfce1779af03c38d04f91ec9d1a465c69c076d2",
				}[fmt.Sprintf("%d/%s", width, geometry)]
				keep := func(i int) bool {
					if geometry == "spread" {
						return i%4 == 0
					}
					return i < 8
				}
				reopen()
				for i := 0; i < 32; i++ {
					if !keep(i) {
						must(s.DeleteObject("actual", fmt.Sprintf("k%02d", i)))
					}
				}
				s.maintPruneHistory(0)
				closeS()
				gc, e := gcCollect(root, true)
				must(e)
				if !gc.LiveSetOK {
					t.Fatal("native live set")
				}
				gets.Store(0)
				written.Store(0)
				measuring.Store(true)
				start := time.Now()
				rep, e := repackStore(root, repackOptions{Tier: "cold", TargetBytes: 512 << 10, MaxLivePercent: 100})
				measuring.Store(false)
				t.Logf("actual complete offline fallback width=%d geometry=%s GETs=%d rejected=%d provider-bytes=%d wall=%v", width, geometry, gets.Load(), rejected.Load(), written.Load(), time.Since(start))
				must(e)
				if rejected.Load() < 1 || written.Load() != 49280 || gets.Load() <= rejected.Load() {
					t.Fatal("grouped refusal not exercised or individual bytes differ")
				}

				if rep.PacksRewritten != 1 || rep.RecordsCopied != 8 {
					t.Fatal("actual stock repack", rep)
				}
				reopen()
				actualID := ""
				for _, info := range s.packSnap().packs {
					if info.tier == tierCold {
						if actualID != "" {
							t.Fatal("multiple cold replacements")
						}
						actualID = info.id
					}
				}
				if actualID != expectedID {
					t.Fatal("actual stock/native reference exact canonical replacement", actualID, expectedID)
				}
				newOff, e := s.remoteOffload(opt)
				must(e)
				if newOff.Packs != 1 || newOff.VerifyBytes != newOff.ObjectBytes {
					t.Fatal("actual reoffload", newOff)
				}
				for i := 0; i < 32; i++ {
					if !keep(i) {
						continue
					}
					_, b, e := s.GetObject("actual", fmt.Sprintf("k%02d", i))
					must(e)
					if !bytes.Equal(b, bodies[i]) {
						t.Fatal("exact offloaded survivor")
					}
				}
				rec, e := s.remoteRecall([]string{actualID}, true)
				must(e)
				t.Logf("actual replacement=%s recalled=%+v", actualID, rec)
				for i := 0; i < 32; i++ {
					if !keep(i) {
						continue
					}
					_, b, e := s.GetObject("actual", fmt.Sprintf("k%02d", i))
					must(e)
					if !bytes.Equal(b, bodies[i]) {
						t.Fatal("exact recalled survivor")
					}
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				closeS()
			})
		}
	}
}

type carryCounter2062 struct {
	http.ResponseWriter
	bytes *atomic.Int64
}

func (w *carryCounter2062) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.bytes.Add(int64(n))
	return n, e
}
func (w *carryCounter2062) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
