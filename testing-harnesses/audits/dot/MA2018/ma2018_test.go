package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2018GetHot(t *testing.T, s *Store, hot []string, want map[string][]byte) {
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
func TestMA2018VerifyDiskAdmissionAndHotDemand(t *testing.T) {
	t.Setenv("TMPDIR", os.Getenv("MA2018_EXT4"))
	remote := newDF22Remote(t)
	oldMem := remoteCacheBytes
	defer func() { remoteCacheBytes = oldMem; ma2018Admission.Store(0) }()
	remoteCacheBytes = 1 << 20
	for _, lane := range []struct {
		name string
		n    int
		cap  int64
	}{
		{"whole-set-fits", 3, 4 << 20}, {"near-cap", 5, 4 << 20}, {"overflow", 14, 2 << 20},
	} {
		for rep := range 3 {
			for step := range 3 {
				mode := []int{0, 2, 3}[(rep+step)%3]
				label := fmt.Sprintf("verify-seed-%s-%d-%d", lane.name, rep, mode)
				remoteDiskCacheBytes = 0
				dir, want := auditExt4Setup(t, remote, label, lane.n, 0, os.Getenv("MA2018_EXT4"))
				closeRemoteStore(dir)
				remoteDiskCacheBytes = lane.cap
				keys := slices.Sorted(maps.Keys(want))
				hot := []string{keys[0], keys[len(keys)-1]}
				var diskFS syscall.Statfs_t
				if e := syscall.Statfs(dir, &diskFS); e != nil || diskFS.Type != 0xef53 {
					t.Fatalf("ext4 required: %#x %v", diskFS.Type, e)
				}
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				ma2018GetHot(t, s, hot, want)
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
				ma2018GetHot(t, s, hot, want)
				df80Idle(t, rs)
				warm := rs.snapshot()
				if warm.GetBytes-a.GetBytes != 0 {
					t.Fatalf("preexisting persistent hot set not warm: GET bytes %d", warm.GetBytes-a.GetBytes)
				}
				oldDisk := ma2018Blocks(t, dir)
				ma2018Admission.Store(int64(mode))
				began := time.Now()
				vr, e := s.Verify(true)
				df80Idle(t, rs)
				after := rs.snapshot()
				ns := time.Since(began).Nanoseconds()
				verifyDisk := ma2018Blocks(t, dir)
				ma2018Admission.Store(0)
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
				ma2018GetHot(t, s, hot, want)
				df80Idle(t, rs)
				z := rs.snapshot()
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				closeRemoteStore(dir)
				t.Logf("MA2018 row %s rep=%d mode=%d verify_gets=%d verify_wire=%d verify_disk_writes=%d verify_evictions=%d ext4_before=%d ext4_after=%d verify_ns=%d hot_gets=%d hot_wire=%d hot_diskhits=%d",
					lane.name, rep, mode, after.Gets-warm.Gets, after.GetBytes-warm.GetBytes, after.DiskWrites-warm.DiskWrites, after.DiskEvictions-warm.DiskEvictions, oldDisk, verifyDisk, ns, z.Gets-post.Gets, z.GetBytes-post.GetBytes, z.DiskHits-post.DiskHits)
			}
		}
	}
}

func ma2018Blocks(t *testing.T, dir string) int64 {
	t.Helper()
	files, e := os.ReadDir(filepath.Join(dir, remoteDiskCacheDir))
	if e != nil {
		t.Fatal(e)
	}
	var size int64
	for _, f := range files {
		if !f.Type().IsRegular() {
			continue
		}
		i, e := f.Info()
		if e != nil {
			t.Fatal(e)
		}
		size += i.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return size
}
