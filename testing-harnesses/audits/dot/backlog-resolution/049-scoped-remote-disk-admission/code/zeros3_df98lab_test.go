//go:build df98lab

package main

// DF98 lab benchmarks (copy to the repository root as zeros3_df98lab_test.go
// (TestDF98LabSeedAdmission also needs code/seed_patch.py applied to zeros3.go)
// and run with -tags df98lab). Not part of any qualification lane.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkDF98DiskPut: one remote disk-cache page put (16 KiB page, CRC,
// pwrite, slot accounting, space check) into a cache larger than the run.
func BenchmarkDF98DiskPut(b *testing.B) {
	var st remoteStats
	c := openRemoteDiskCache(b.TempDir(), 1<<40, &st)
	defer c.close()
	page := make([]byte, remotePageBytes)
	b.SetBytes(remotePageBytes)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		c.put("a.rpc", int64(i%4096), page)
	}
}

// BenchmarkDF98Statfs: the space check alone.
func BenchmarkDF98Statfs(b *testing.B) {
	dir := b.TempDir()
	for b.Loop() {
		cacheSpare(dir, remotePageBytes)
	}
}

// TestDF98LabSeedAdmission: a store whose offloaded packs (24 MB) exceed the
// disk cache (8 MiB) and memory cache (2 MiB); a hot set of 4 objects is read
// warm, then verify -deep runs, then the hot set is read again. Logs the GETs
// and bytes of verify and of the re-read, with seeded pages allowed to evict
// (DF80/DF87 behaviour) and with seeds taking only free room.
func TestBacklogDF127RemoteVerifyCache(t *testing.T) {
	for _, evict := range []bool{true} {
		t.Run(fmt.Sprint(evict), func(t *testing.T) {
			r := newDF22Remote(t)
			oldD, oldM := remoteDiskCacheBytes, remoteCacheBytes
			t.Cleanup(func() { remoteDiskCacheBytes, remoteCacheBytes = oldD, oldM })
			remoteDiskCacheBytes, remoteCacheBytes = 8<<20, 2<<20
			root := t.TempDir()
			s, err := OpenStore(root)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			bodies := map[string][]byte{}
			var keys []string
			for i := range 20 {
				body := genRandomBytes(int64(900+i), 1_200_000)
				key := fmt.Sprintf("k%02d", i)
				_, err := s.PutObject("b", key, body, "application/octet-stream", nil)
				mustOK(t, err)
				bodies[key] = body
				keys = append(keys, key)
			}
			mustOK(t, s.Close())
			_, err = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, err)
			df22Init(t, root, r, "df98")
			s, err = OpenStore(root)
			mustOK(t, err)
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = true
			_, err = s.remoteOffload(opt)
			mustOK(t, err)
			mustOK(t, s.Close())
			closeRemoteStore(root)
			os.RemoveAll(filepath.Join(root, remoteDiskCacheDir))
			s, err = OpenStore(root)
			mustOK(t, err)
			defer s.Close()
			rs, err := remoteStoreFor(root)
			mustOK(t, err)
			hot := map[string][]byte{}
			for _, k := range keys[:4] {
				hot[k] = bodies[k]
			}
			df22ReadAll(t, s, hot)
			rs.fills.settle()
			df22ReadAll(t, s, hot)
			rs.fills.settle()
			a := rs.snapshot()
			df22ReadAll(t, s, hot)
			rs.fills.settle()
			b := rs.snapshot()
			res, err := s.Verify(true)
			mustOK(t, err)
			if !res.OK() {
				t.Fatalf("verify: %+v", res)
			}
			rs.fills.settle()
			c := rs.snapshot()
			df22ReadAll(t, s, hot)
			rs.fills.settle()
			d := rs.snapshot()
			w, v, h := remoteStatsDelta(b, a), remoteStatsDelta(c, b), remoteStatsDelta(d, c)
			t.Logf("remote admission fixture: warm hot read %d GETs %d B; verify -deep %d GETs %d B (disk writes %d, evictions %d, skips %d); hot re-read %d GETs %d B, disk hits %d",
				w.Gets, w.GetBytes, v.Gets, v.GetBytes, v.DiskWrites, v.DiskEvictions, v.DiskSkips, h.Gets, h.GetBytes, h.DiskHits)
			// Rotate the demand set (distinct from the first), then verify while
			// ordinary readers repeatedly fetch exact content from those objects.
			hot2 := map[string][]byte{}
			for _, k := range keys[8:12] {
				hot2[k] = bodies[k]
			}
			df22ReadAll(t, s, hot2)
			rs.fills.settle()
			df22ReadAll(t, s, hot2)
			rs.fills.settle()
			before := rs.snapshot()
			type verifyResult49 struct {
				report VerifyResult
				err    error
			}
			verified := make(chan verifyResult49, 1)
			go func() { result, err := s.Verify(true); verified <- verifyResult49{result, err} }()
			var readErr error
			for i := 0; i < 4; i++ {
				for _, k := range keys[8:12] {
					_, got, err := s.GetObject("b", k)
					if err != nil || !bytes.Equal(got, bodies[k]) {
						readErr = fmt.Errorf("concurrent foreground %s: %v", k, err)
					}
				}
			}
			result := <-verified
			mustOK(t, readErr)
			mustOK(t, result.err)
			if !result.report.OK() {
				t.Fatalf("concurrent verify: %+v", result.report)
			}
			rs.fills.settle()
			middle := rs.snapshot()
			df22ReadAll(t, s, hot2)
			rs.fills.settle()
			after := rs.snapshot()
			vr, hr := remoteStatsDelta(middle, before), remoteStatsDelta(after, middle)
			t.Logf("rotated concurrent verify+demand %d GETs %d B, disk evictions %d; subsequent hot read %d GETs %d B disk hits %d", vr.Gets, vr.GetBytes, vr.DiskEvictions, hr.Gets, hr.GetBytes, hr.DiskHits)

		})
	}
}
