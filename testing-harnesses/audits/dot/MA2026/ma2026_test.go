package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"
)

func ma2026SignedPromoted(t *testing.T, s *Store, k string, want []byte, whole bool) {
	t.Helper()
	f, sig := newTestServerAndSignerFor(t, s)
	app := httptest.NewServer(f)
	defer app.Close()
	headers := map[string]string{}
	expected := http.StatusOK
	if !whole {
		headers["Range"] = "bytes=4096-8191"
		want = want[4096:8192]
		expected = http.StatusPartialContent
	}
	r := doSignedRequest(t, app.Client(), app.URL, sig, http.MethodGet, "/b/"+k, nil, headers)
	got, e := io.ReadAll(r.Body)
	r.Body.Close()
	if e != nil || r.StatusCode != expected || !bytes.Equal(got, want) {
		t.Fatalf("promoted %s request status=%d bytes=%d/%d error=%v", k, r.StatusCode, len(got), len(want), e)
	}
}
func TestMA2026ScopedVerifyOnReleaseHistories(t *testing.T) {
	r := newDF22Remote(t)
	oldDisk, oldMem := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldDisk, oldMem }()
	remoteCacheBytes = 1 << 20
	for _, family := range []string{"curl", "zstd"} {
		for _, cap := range []int64{2 << 20, 16 << 20} {
			for rep := range 2 {
				for _, scoped := range []bool{rep%2 != 0, rep%2 == 0} {
					remoteDiskCacheBytes = 0
					name := fmt.Sprintf("%s-%d-r%d-%t", family, cap, rep, scoped)
					dir, _, old := lr642Seed(t, family)
					var fs syscall.Statfs_t
					if e := syscall.Statfs(dir, &fs); e != nil || fs.Type != 0xef53 {
						t.Fatalf("ext4 %#x %v", fs.Type, e)
					}
					df22Init(t, dir, r, name)
					repack, e := tierRebalance(dir, rebalanceOptions{Apply: true, Offload: true, Compress: true, TargetBytes: 512 << 10})
					if e != nil || !repack.LiveSetOK || repack.Offload == nil || repack.Offload.Packs < 2 {
						t.Fatalf("remote history %v %+v", e, repack)
					}
					closeRemoteStore(dir)
					remoteDiskCacheBytes = cap
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					var keys = []string{"part-000", "part-001"}
					for _, k := range keys {
						h := historyFor(t, s, "b", k)
						if len(h) < 2 || len(old[k]) < 8192 {
							t.Fatalf("history required %s %d", k, len(h))
						}
						if _, _, e = s.RestoreObjectVersion("b", k, h[0].versionID); e != nil {
							t.Fatal(e)
						}
					}
					rs, e := remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					warm0 := rs.snapshot()
					for _, k := range keys {
						ma2026SignedPromoted(t, s, k, old[k], false)
					}
					df80Idle(t, rs)
					if rs.snapshot().GetBytes <= warm0.GetBytes {
						t.Fatal("expected prewarm to be real remote reads")
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					closeRemoteStore(dir)
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					rs, e = remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					start := rs.snapshot()
					for _, k := range keys {
						ma2026SignedPromoted(t, s, k, old[k], false)
					}
					df80Idle(t, rs)
					before := rs.snapshot()
					if before.GetBytes != start.GetBytes {
						t.Fatal("second prewarm should use retained pages")
					}
					v, e := s.ma2023Verify(true, scoped)
					df80Idle(t, rs)
					verified := rs.snapshot()
					if e != nil || !v.OK() || v.HistoricalRootCount == 0 {
						t.Fatalf("historical deep verify %v %+v", e, v.Issues)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					closeRemoteStore(dir)
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					rs, e = remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					post := rs.snapshot()
					for _, k := range keys {
						ma2026SignedPromoted(t, s, k, old[k], false)
					}
					df80Idle(t, rs)
					replay := rs.snapshot()
					// A normal foreground GET still gets the normal disk-cache policy
					// on the same store following the scoped maintenance operation.
					ma2026SignedPromoted(t, s, keys[0], old[keys[0]], true)
					df80Idle(t, rs)
					serving := rs.snapshot()
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					closeRemoteStore(dir)
					t.Logf("MA2026 row %s packs=%d roots=%d verify_bytes=%d verify_writes=%d verify_evictions=%d hot_bytes=%d hot_hits=%d normal_whole_wire=%d normal_whole_writes=%d normal_whole_evictions=%d",
						name, repack.Offload.Packs, v.HistoricalRootCount, verified.GetBytes-before.GetBytes, verified.DiskWrites-before.DiskWrites, verified.DiskEvictions-before.DiskEvictions, replay.GetBytes-post.GetBytes, replay.DiskHits-post.DiskHits, serving.GetBytes-replay.GetBytes, serving.DiskWrites-replay.DiskWrites, serving.DiskEvictions-replay.DiskEvictions)
				}
			}
		}
	}
}
