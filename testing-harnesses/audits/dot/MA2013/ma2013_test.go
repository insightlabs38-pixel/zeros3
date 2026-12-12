package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func ma2013GetHot(t *testing.T, s *Store, hot []string, want map[string][]byte) {
	t.Helper()
	app, sig := newTestServerAndSignerFor(t, s)
	front := httptest.NewServer(app)
	defer front.Close()
	for i, k := range hot {
		off := 4096 + 1237*i
		resp := doSignedRequest(t, front.Client(), front.URL, sig, http.MethodGet, "/b/"+k, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)})
		got, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		if e != nil || resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, want[k][off:off+4096]) {
			t.Fatalf("exact post-verification read status=%d bytes=%d err=%v", resp.StatusCode, len(got), e)
		}
	}
}
func TestMA2013VerifyDiskAdmissionAndHotDemand(t *testing.T) {
	remote := newDF22Remote(t)
	oldMem := remoteCacheBytes
	defer func() { remoteCacheBytes = oldMem; ma2013Admission.Store(0) }()
	remoteCacheBytes = 1 << 20
	for _, lane := range []struct {
		name string
		n    int
		cap  int64
	}{
		{"whole-set-fits", 3, 4 << 20}, {"overflow", 14, 2 << 20},
	} {
		for rep := range 3 {
			for step := range 3 {
				mode := (rep + step) % 3
				label := fmt.Sprintf("verify-seed-%s-%d-%d", lane.name, rep, mode)
				remoteDiskCacheBytes = 0
				dir, want := df38Setup(t, remote, label, lane.n, 0)
				closeRemoteStore(dir)
				remoteDiskCacheBytes = lane.cap
				keys := slices.Sorted(maps.Keys(want))
				hot := []string{keys[0], keys[len(keys)-1]}
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				ma2013GetHot(t, s, hot, want)
				rs, e := remoteStoreFor(dir)
				if e != nil {
					t.Fatal(e)
				}
				df80Idle(t, rs)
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
				a := rs.snapshot()
				ma2013GetHot(t, s, hot, want)
				df80Idle(t, rs)
				warm := rs.snapshot()
				if warm.GetBytes-a.GetBytes != 0 {
					t.Fatalf("preexisting persistent hot set not warm: GET bytes %d", warm.GetBytes-a.GetBytes)
				}
				ma2013Admission.Store(int64(mode))
				began := time.Now()
				vr, e := s.Verify(true)
				df80Idle(t, rs)
				after := rs.snapshot()
				ns := time.Since(began).Nanoseconds()
				ma2013Admission.Store(0)
				if e != nil || !vr.OK() {
					t.Fatalf("real deep verification failed %v %+v", e, vr.Issues)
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
				ma2013GetHot(t, s, hot, want)
				df80Idle(t, rs)
				z := rs.snapshot()
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				closeRemoteStore(dir)
				t.Logf("MA2013 row %s rep=%d mode=%d verify_gets=%d verify_wire=%d verify_disk_writes=%d verify_ns=%d hot_gets=%d hot_wire=%d hot_diskhits=%d",
					lane.name, rep, mode, after.Gets-warm.Gets, after.GetBytes-warm.GetBytes, after.DiskWrites-warm.DiskWrites, ns, z.Gets-post.Gets, z.GetBytes-post.GetBytes, z.DiskHits-post.DiskHits)
			}
		}
	}
}
