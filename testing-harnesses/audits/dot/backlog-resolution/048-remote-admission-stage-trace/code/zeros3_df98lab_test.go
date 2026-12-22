//go:build df98lab

package main

// DF98 lab benchmarks (copy to the repository root as zeros3_df98lab_test.go
// (TestDF98LabSeedAdmission also needs code/seed_patch.py applied to zeros3.go)
// and run with -tags df98lab). Not part of any qualification lane.

import (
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
			phasePrev := b
			seedPrev, fillPrev := backlogRemoteSeedOffer48.Load(), backlogRemoteFillOffer48.Load()
			backlogRemotePhase48 = func(phase string) {
				now := rs.snapshot()
				d := remoteStatsDelta(now, phasePrev)
				seed, fill := backlogRemoteSeedOffer48.Load(), backlogRemoteFillOffer48.Load()
				t.Logf("phase=%s GETs=%d B=%d writes=%d evict=%d seed-page-offers=%d fill-page-offers=%d", phase, d.Gets, d.GetBytes, d.DiskWrites, d.DiskEvictions, seed-seedPrev, fill-fillPrev)
				phasePrev, seedPrev, fillPrev = now, seed, fill
			}
			res, err := s.Verify(true)
			backlogRemotePhase48 = nil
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
			t.Logf("DF135 rolling27 cache: warm hot read %d GETs %d B; verify -deep %d GETs %d B (disk writes %d, evictions %d, skips %d); hot re-read %d GETs %d B, disk hits %d",
				w.Gets, w.GetBytes, v.Gets, v.GetBytes, v.DiskWrites, v.DiskEvictions, v.DiskSkips, h.Gets, h.GetBytes, h.DiskHits)
		})
	}
}
