package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

func TestMA1352RepackPrimaryScope(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, name := range []string{"compressible-copies", "incompressible", "compressible-owner"} {
		t.Run(name, func(t *testing.T) {
			s, root := df49LooseStore(t)
			want := map[string][]byte{}
			keep := func(b []byte) []byte {
				key := fmt.Sprintf("object-%03d", len(want))
				_, e := s.PutObject("b", key, b, "application/octet-stream", nil)
				mustOK(t, e)
				want[key] = b
				return b
			}
			var shared, prim [][]byte
			for i := range 20 {
				v := b4Body(2200+i, 4096)
				if name == "compressible-copies" {
					v = df72Text(2200+i, 4096)
				}
				shared = append(shared, keep(v))
			}
			for i := range 80 {
				v := b4Body(2400+i, 4096)
				if name == "compressible-owner" {
					v = df72Text(2400+i, 4096)
				}
				prim = append(prim, keep(v))
			}
			a := append(append([][]byte(nil), shared...), keep(b4Body(2501, 4096)))
			b := append(append([][]byte(nil), shared...), prim...)
			fb07AddRawPack(t, s, a...)
			pb, _ := fb07AddRawPack(t, s, b...)
			// In the owned fixture, remove only shadows proven to already
			// hold exactly the same body in a sealed pack. Leave manifests.
			for _, data := range want {
				sum := sha256.Sum256(data)
				loc, ok := s.packLookup(sum)
				if !ok {
					t.Fatal("fixture body not packed")
				}
				got, e := s.packSnap().readPacked(sum, loc)
				mustOK(t, e)
				if !bytes.Equal(got, data) {
					t.Fatal("fixture packed body not exact")
				}
				if e := os.Remove(s.chunkPath(sum)); e != nil && !os.IsNotExist(e) {
					t.Fatal(e)
				}
			}
			before, e := s.Verify(true)
			mustOK(t, e)
			if !before.OK() {
				t.Fatal("fixture verification before")
			}
			rr, e := s.reachabilityScan(false, nil)
			mustOK(t, e)
			live := rr.liveSet()
			var u packUsage
			found := false
			for _, v := range s.packUsagesLive(live) {
				if v.ID == pb.id {
					u, found = v, true
					break
				}
			}
			if !found || u.LiveRecords != 80 || u.Records != 100 {
				t.Fatal("unexpected fixture primary population", u.LiveRecords, u.Records)
			}
			old := newRawSampler(s.packSnap(), live, 0)
			new := newRawSampler(s.packSnap(), live, 0)
			fa, e := old.saving(u, rawPassSampleBytes)
			mustOK(t, e)
			fb, e := new.savingRepackPrimary(u, rawPassSampleBytes)
			mustOK(t, e)
			old.close()
			new.close()
			opts := repackOptions{MaxLivePercent: 50, TargetBytes: 4 << 20, Compress: true, RawMinBenefit: archiveMinBenefit, DryRun: true}
			dry, e := s.repack(rr, opts)
			mustOK(t, e)
			picked := false
			for _, v := range dry.Selected {
				if v.ID == pb.id {
					picked = true
				}
			}
			threshold := archiveMinBenefit * float64(u.Size)
			if picked != (float64(u.gainOf(fb)) >= threshold) {
				t.Fatal("modeled incumbent must match native dry select", picked)
			}
			var online MaintReport
			onlineKeep := s.maintScreenRaw(s.packSnap(), live, []packUsage{u}, 0, &online)
			if (len(onlineKeep) > 0) != (float64(u.gainOf(fa)) >= threshold) {
				t.Fatal("changed online estimator")
			}
			var effect RepackResult
			mustOK(t, s.replacePacksLive([]packUsage{u}, live, 4<<20, opts.encoding(), &effect))
			if effect.PacksDeleted != 1 || effect.BytesDeleted != u.Size {
				t.Fatal("source charge differs", effect.PacksDeleted, effect.BytesDeleted, u.Size)
			}
			if _, e := os.Stat(pb.path); !os.IsNotExist(e) {
				t.Fatal("old source path survived", e)
			}
			mustOK(t, s.Close())
			after, e := OpenStore(root)
			mustOK(t, e)
			defer after.Close()
			vv, e := after.Verify(true)
			mustOK(t, e)
			if !vv.OK() {
				t.Fatal("fixture verification after")
			}
			for k, w := range want {
				_, g, e := after.GetObject("b", k)
				mustOK(t, e)
				if !bytes.Equal(w, g) {
					t.Fatal("inexact " + k)
				}
			}
			t.Logf("MA1352 lane=%s source_bytes=%d stock=%d native_pick=%t corrected=%d threshold=%.0f corrected_pick=%t copied=%d reclaimed=%d recreated=%d",
				name, u.Size, u.gainOf(fa), picked, u.gainOf(fb), threshold, float64(u.gainOf(fb)) >= threshold, effect.RecordsCopied, effect.BytesDeleted-effect.BytesWritten, effect.BytesWritten)
		})
	}
}
