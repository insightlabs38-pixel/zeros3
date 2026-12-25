package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func vp375Trace(s *Store) (*packTrace, *[6]atomic.Int64) {
	var counters [6]atomic.Int64
	tr := &packTrace{
		OnRecord: func(_ *[32]byte, _ int32, _ int64, stored, logical uint32, codec byte, _ int64, _ int64) {
			counters[0].Add(int64(stored))
			counters[1].Add(int64(logical))
			counters[2].Add(1)
			if isBlockedCodec(codec) {
				counters[3].Add(1)
			}
		},
		OnRun: func(records, stored, logical int) { counters[4].Add(int64(stored)); counters[5].Add(int64(logical)) },
	}
	s.packTrace = tr
	return tr, &counters
}
func vp375Reset(s *Store) {
	s.purgeReadCaches()
	s.vols.cache.mu.Lock()
	s.vols.cache.cur = nil
	s.vols.cache.old = nil
	s.vols.cache.bytes = 0
	s.vols.cache.mu.Unlock()
}
func TestBacklogVolumeProof375(t *testing.T) {
	root := filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ext94")
	for _, tag := range []string{"A", "B"} {
		t.Run(tag, func(t *testing.T) {
			img, files, ext := en370Load(t, root, tag)
			tree := filepath.Join(root, "tree"+tag)
			want := sha256.Sum256(img)
			// Deterministic image-uniform and file-extent-byte-weighted query sets.
			rng := rand.New(rand.NewPCG(375, 45))
			uniform, hot := make([]int64, 1024), make([]int64, 1024)
			var weights []int64
			var total int64
			for _, x := range ext {
				total += x.size
				weights = append(weights, total)
			}
			for i := range uniform {
				uniform[i] = rng.Int64N(int64(len(img)-4096)/4096) * 4096
				p := rng.Int64N(total)
				j, _ := slices.BinarySearch(weights, p+1)
				base := int64(0)
				if j > 0 {
					base = weights[j-1]
				}
				hot[i] = (ext[j].phys + p - base) / 4096 * 4096
			}
			for _, log := range []uint8{0, 14, 12} {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				man := en370Seed(t, s, tree, files)
				v, shared, _ := en370Mapped(t, s, img, tree, ext, man)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				prior := en370Disk(t, dir)
				now := time.Now()
				rep, e := repackStore(dir, repackOptions{Tier: "all", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: log})
				if e != nil || !rep.LiveSetOK {
					t.Fatal("actual repack", e, rep.Issues)
				}
				rw := time.Since(now)
				after := en370Disk(t, dir)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				sum, _, e := s.VolumeDigest(v.Volume, v.Gen)
				if e != nil || sum != want {
					t.Fatal("native full digest after repack", e)
				}
				check, e := s.Verify(true)
				if e != nil || !check.OK() {
					t.Fatal("deep repacked", e, check.Issues)
				}
				t.Logf("image=%s block_log=%d mapped=%d before_physical=%d after_physical=%d after_logical=%d packs_rewritten=%d repack_wall=%s", tag, log, shared, prior.physical, after.physical, after.logical, rep.PacksRewritten, rw)
				for i, qs := range [][]int64{uniform, hot, hot} {
					if i != 2 {
						vp375Reset(s)
					}
					tr, c := vp375Trace(s)
					rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
					if e != nil {
						t.Fatal(e)
					}
					b := make([]byte, 4096)
					ds := make([]time.Duration, 0, len(qs))
					start := time.Now()
					for _, off := range qs {
						now := time.Now()
						n, e := rd.ReadAt(b, off)
						ds = append(ds, time.Since(now))
						if n != len(b) || e != nil || !bytes.Equal(b, img[off:off+4096]) {
							t.Fatal("exact random native read", off, e)
						}
					}
					elapsed := time.Since(start)
					rd.Close()
					s.packTrace = nil
					slices.Sort(ds)
					t.Logf("image=%s log=%d lane=%d n=%d wall=%s p50=%s p95=%s trace_record_stored=%d trace_record_logical=%d trace_records=%d blocked_record_calls=%d plan_run_stored=%d plan_run_logical=%d trace_run_bytes=%d trace_window_bytes=%d", tag, log, i, len(qs), elapsed, ds[len(ds)/2], ds[len(ds)*95/100], c[0].Load(), c[1].Load(), c[2].Load(), c[3].Load(), c[4].Load(), c[5].Load(), tr.StoredBytes.Load(), tr.WinBytes.Load())
				}
				vp375Reset(s)
				tr, c := vp375Trace(s)
				now = time.Now()
				sum, _, e = s.VolumeDigest(v.Volume, v.Gen)
				wall := time.Since(now)
				s.packTrace = nil
				if e != nil || sum != want {
					t.Fatal(e)
				}
				t.Logf("image=%s log=%d full_native_wall=%s trace_record_logical=%d trace_run_bytes=%d", tag, log, wall, c[1].Load(), tr.StoredBytes.Load())
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if e = os.RemoveAll(dir); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
