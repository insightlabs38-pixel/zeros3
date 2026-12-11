package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"testing"
)

func TestMA1367ManifestCompressionMix(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name     string
		metadata int
		body     int
	}{
		{"plain-tiny", 0, 1024}, {"plain-4k", 0, 4096}, {"repeated-metadata", 600, 1024}, {"opaque-metadata", 600, 4096},
	} {
		t.Run(lane.name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := map[string][]byte{}
			for i := range 1200 {
				key := fmt.Sprintf("folder/object-%06d", i)
				body := df72Text(i+500, lane.body)
				var meta map[string]string
				if lane.metadata > 0 {
					v := string(bytes.Repeat([]byte("x"), lane.metadata))
					if lane.name == "opaque-metadata" {
						v = base64.StdEncoding.EncodeToString(b4Body(i, lane.metadata))
					}
					meta = map[string]string{"trace": v}
				}
				_, e := s.PutObject("b", key, body, "text/plain", meta)
				mustOK(t, e)
				want[key] = body
			}
			s.sealSegments()
			measure := func(phase string) {
				rr, e := s.reachabilityScan(false, nil)
				mustOK(t, e)
				if !rr.OK() {
					t.Fatal("reachability")
				}
				live := rr.liveSet()
				st := s.packSnap()
				var raw, compressed, missing int
				var whole, manifestStored, manifestLogical int64
				for _, p := range st.packs {
					whole += p.size
				}
				for key := range want {
					obj, e := s.lookupObject("b", key)
					mustOK(t, e)
					if !live.hasManifest(obj.manifestSHA256) {
						t.Fatal("not live manifest")
					}
					loc, ok := st.lookup(obj.manifestSHA256)
					if !ok {
						missing++
						continue
					}
					manifestStored += int64(loc.stored)
					manifestLogical += int64(loc.logical)
					if loc.codec == packCodecRaw {
						raw++
					} else {
						compressed++
					}
				}
				if missing != 0 {
					t.Fatal("fixture has unpacked manifests", missing)
				}
				t.Logf("MA1367 lane=%s phase=%s raw=%d compressed=%d pack_bytes=%d manifest_stored=%d manifest_logical=%d", lane.name, phase, raw, compressed, whole, manifestStored, manifestLogical)
			}
			measure("raw")
			mustOK(t, s.Close())
			r, e := repackStore(root, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 4 << 20, Compress: true})
			mustOK(t, e)
			if r.PacksWritten == 0 {
				t.Fatal("fixture did not trigger compression", lane.name)
			}
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			measure("after")
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal("deep verify")
			}
			for key, w := range want {
				_, got, e := s.GetObject("b", key)
				mustOK(t, e)
				if !bytes.Equal(got, w) {
					t.Fatal("object readback", key)
				}
			}
		})
	}
}
