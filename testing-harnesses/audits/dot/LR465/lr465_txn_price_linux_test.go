package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func lr465FileBytes(t *testing.T, root string) (logical, physical int64) {
	t.Helper()
	mustOK(t, filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			fi, e := d.Info()
			if e != nil {
				return e
			}
			st, ok := fi.Sys().(*syscall.Stat_t)
			if !ok {
				t.Fatal("missing Linux blocks")
			}
			logical += fi.Size()
			physical += st.Blocks * 512
		}
		return nil
	}))
	return
}
func TestLR465PublicationBytePrice(t *testing.T) {
	for _, size := range []int{1024, 64 * 1024, 1024 * 1024} {
		for _, on := range []bool{false, true} {
			t.Run(fmt.Sprintf("size-%d-txn-%t", size, on), func(t *testing.T) {
				df56Writer(t, on)
				dir := t.TempDir()
				s, e := OpenStore(dir)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				rng := rand.New(rand.NewPCG(550, 465))
				want := map[string][]byte{}
				for i := range 36 {
					key := fmt.Sprintf("object-%02d", i%12)
					b := df56Body(rng, size)
					_, e := s.PutObject("b", key, b, "application/octet-stream", map[string]string{"test": fmt.Sprint(i)})
					mustOK(t, e)
					want[key] = b
				}
				keys := make([]string, 12)
				for i := range keys {
					keys[i] = fmt.Sprintf("object-%02d", i)
				}
				versions := df56Versions(t, s, keys)
				// Sealing syncs the publication journal before source names can change.
				s.sealSegments()
				j, e := os.Open(filepath.Join(dir, "journal", "visibility.log"))
				mustOK(t, e)
				defer j.Close()
				rr, e := s.computeReachability(true)
				mustOK(t, e)
				if !rr.OK() {
					t.Fatal("deep reachability failed")
				}
				live := rr.liveSet()
				verify := func() (units int, frames, shadow, files int64) {
					p := s.packSnap()
					if p == nil {
						return
					}
					for _, p := range p.packs {
						_, entries, e := loadPackFile(p.path)
						mustOK(t, e)
						fi, e := os.Stat(p.path)
						mustOK(t, e)
						files += fi.Size()
						if !on {
							continue
						}
						u, e := readTxnUnits(p.path, entries, s.txnKey, s.txnTag)
						mustOK(t, e)
						for _, a := range u {
							b := make([]byte, len(a.frames))
							if _, e := j.ReadAt(b, a.off); e != nil || !bytes.Equal(b, a.frames) {
								t.Fatal("durable duplicate differs", e)
							}
							d := encodeTxnUnit(s.txnKey, s.txnTag, a)
							found := false
							for _, row := range entries {
								if row.sha == sha256.Sum256(d) {
									if live.has(row.sha) || int(row.stored) != len(d) {
										t.Fatal("unexpected unit liveness or storage")
									}
									shadow += int64(row.stored) + int64(row.recHdr()) + packIndexEntrySize
									found = true
									break
								}
							}
							if !found {
								t.Fatal("missing authenticated unit in census")
							}
							frames += int64(len(b))
							units++
						}
					}
					return
				}
				units, frames, shadow, packs := verify()
				if on && units == 0 {
					t.Fatal("no authenticated publication units")
				}
				_, allocated := lr465FileBytes(t, dir)
				p50, e := s.repack(rr, repackOptions{DryRun: true, MaxLivePercent: 50, TargetBytes: 4 << 20})
				mustOK(t, e)
				p100, e := s.repack(rr, repackOptions{DryRun: true, MaxLivePercent: 100, TargetBytes: 4 << 20})
				mustOK(t, e)
				// Independent control uses existing explicit repack, never changes a default.
				a, e := s.repack(rr, repackOptions{MaxLivePercent: 100, TargetBytes: 4 << 20})
				mustOK(t, e)
				unitsAfter, _, afterShadow, afterPacks := verify()
				if unitsAfter != 0 || afterShadow != 0 {
					t.Fatal("units survived selected repack")
				}
				mustOK(t, s.Close())
				after := df56Check(t, dir, want)
				if df56Versions(t, after, keys) != versions {
					t.Fatal("retained versions changed after repack")
				}
				mustOK(t, after.Close())
				_, afterAllocated := lr465FileBytes(t, dir)
				t.Logf("LR465 size=%d txn=%t units=%d duplicated_frames=%d shadow_physical=%d journal=%d sealed_packs=%d allocated=%d selected50=%d selected100=%d carry=%d reclaim=%d after_packs=%d after_allocated=%d",
					size, on, units, frames, shadow, df56JournalSize(t, dir), packs, allocated, p50.PacksSelected, p100.PacksSelected, a.BytesWritten, a.BytesReclaimed, afterPacks, afterAllocated)
			})
		}
	}
}
