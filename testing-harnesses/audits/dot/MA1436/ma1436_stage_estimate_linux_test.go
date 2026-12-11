package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"syscall"
	"testing"
)

func TestMA1436StageEstimate(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, mixed := range []bool{false, true} {
		source := ma1436Corpus(t, mixed)
		for _, noise := range []int{0, 4, 2} {
			for _, pruned := range []bool{false, true} {
				t.Run(fmt.Sprintf("mixed=%t/noise=%d/pruned=%t", mixed, noise, pruned), func(t *testing.T) {
					root := t.TempDir()
					s, e := OpenStore(root)
					mustOK(t, e)
					mustOK(t, s.CreateBucket("b"))
					want := make([][]byte, len(source))
					for i, x := range source {
						if noise > 0 && i%noise == 0 {
							x = b4Body(7200+i, len(x))
						}
						want[i] = x
						_, e = s.PutObject("b", fmt.Sprintf("k%06d", i), x, "application/octet-stream", nil)
						mustOK(t, e)
					}
					s.sealSegments()
					if pruned {
						for i := 0; i < len(want); i += 13 {
							mustOK(t, s.DeleteObject("b", fmt.Sprintf("k%06d", i)))
							want[i] = nil
						}
						k := 0
						prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
						mustOK(t, e)
						mustOK(t, s.ApplyHistoryPrune(&prune))
					}
					rr, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					live := rr.liveSet()
					usage := s.packUsagesLive(live)
					if len(usage) != 1 || !usage[0].rawCandidate() {
						t.Fatal("need exactly one actual raw source pack")
					}
					u := usage[0]
					probe := newRawSampler(s.packSnap(), live, 0)
					f, e := probe.saving(u, math.MaxInt64)
					mustOK(t, e)
					probe.close()
					// Match the online screen's persisted float32 estimate and preflight upper bound.
					gain := u.gainOf(float64(float32(f)))
					estimate := u.Size - gain
					worst := u.LiveBytes + u.overhead + int64(u.LiveRecords)*packRecordBytes + packHeaderSize + packFooterSize
					admitted := float64(gain) >= archiveMinBenefit*float64(u.Size)
					mustOK(t, s.Close())
					// Force one real offline rebuild even for estimates the online threshold declines.
					rep, e := repackStore(root, repackOptions{TargetBytes: 64 << 20, Compress: true, Recompress: true, MaxLivePercent: 100})
					mustOK(t, e)
					if rep.PacksWritten != 1 {
						t.Fatalf("expected one actual replacement: %+v", rep)
					}
					files := packFiles(t, root)
					if len(files) != 1 {
						t.Fatal("ambiguous replacement file count")
					}
					st, e := os.Stat(files[0])
					mustOK(t, e)
					if st.Size() != rep.BytesWritten {
						t.Fatal("physical-file accounting mismatch")
					}
					fs, ok := st.Sys().(*syscall.Stat_t)
					if !ok {
						t.Fatal("missing native block accounting")
					}
					r, e := OpenStore(root)
					mustOK(t, e)
					defer r.Close()
					v, e := r.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatalf("deep verify: %+v", v)
					}
					for i, body := range want {
						_, data, e := r.GetObject("b", fmt.Sprintf("k%06d", i))
						if body == nil {
							if e == nil {
								t.Fatal("deleted object still visible")
							}
							continue
						}
						mustOK(t, e)
						if !bytes.Equal(data, body) {
							t.Fatal("retained bytes changed", i)
						}
					}
					t.Logf("MA1436 mixed=%t noise=%d pruned=%t source=%d live_rows=%d probe=%d admitted=%t estimate=%d worst=%d actual=%d blocks=%d",
						mixed, noise, pruned, u.Size, u.LiveRecords, probe.read, admitted, estimate, worst, rep.BytesWritten, fs.Blocks*512)
				})
			}
		}
	}
}
