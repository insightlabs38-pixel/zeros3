package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA1371ManifestWorkerMix(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, width := range []int{1024, 4096} {
		for _, seed := range []int{0, 500} {
			t.Run(fmt.Sprintf("body-%d-seed-%d", width, seed), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				mustOK(t, s.CreateBucket("b"))
				want := map[string][]byte{}
				for i := range 1200 {
					k := fmt.Sprintf("folder/k-%06d", i)
					b := df72Text(i+seed, width)
					_, e := s.PutObject("b", k, b, "text/plain", nil)
					mustOK(t, e)
					want[k] = b
				}
				s.sealSegments()
				mustOK(t, s.Close())
				for _, workers := range []int{1, 2} {
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					t.Setenv("ZEROS3_MAINT_WORKERS", fmt.Sprint(workers))
					res, e := repackStore(dir, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 4 << 20, Compress: true})
					mustOK(t, e)
					if res.PacksWritten == 0 {
						t.Fatal("did not repack")
					}
					r, e := OpenStore(dir)
					mustOK(t, e)
					report, e := r.Verify(true)
					mustOK(t, e)
					if !report.OK() {
						t.Fatal("deep verify")
					}
					st := r.packSnap()
					var raw int
					var stored, pbytes int64
					var nativeEntries int
					for _, p := range st.packs {
						pbytes += p.size
						nativeEntries += p.native
					}
					for k, b := range want {
						obj, e := r.lookupObject("b", k)
						mustOK(t, e)
						loc, ok := st.lookup(obj.manifestSHA256)
						if !ok {
							t.Fatal("not packed", k)
						}
						stored += int64(loc.stored)
						if loc.codec == packCodecRaw {
							raw++
						}
						_, got, e := r.GetObject("b", k)
						mustOK(t, e)
						if !bytes.Equal(got, b) {
							t.Fatal("readback changed", k)
						}
					}
					mustOK(t, r.Close())
					t.Logf("MA1371 body=%d seed=%d workers=%d raw=%d manifest_stored=%d pack_bytes=%d native_records=%d", width, seed, workers, raw, stored, pbytes, nativeEntries)
				}
			})
		}
	}
}
