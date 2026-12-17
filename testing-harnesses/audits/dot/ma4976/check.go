package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

func TestMA4976SignedHeldOffloadExact(t *testing.T) {
	r := newDF22Remote(t)
	type output struct {
		plan    [10]int64
		members []string
	}
	measure := func(name string, useStock bool) output {
		t.Helper()
		old := b4FixturePackBytes
		b4FixturePackBytes = 72 << 10
		dir, want := func() (string, map[string][]byte) {
			defer func() { b4FixturePackBytes = old }()
			return b4Fixture(t, 104, 9000)
		}()
		s, e := OpenStore(dir)
		mustOK(t, e)
		defer func() {
			if s != nil {
				s.Close()
			}
		}()
		for j := range 16 {
			key := fmt.Sprintf("k%03d", j)
			alias := fmt.Sprintf("alias%03d", j)
			_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: key, DstBucket: "b", DstKey: alias})
			mustOK(t, e)
			want[alias] = want[key]
		}
		entries, e := s.captureSnapshotEntries("b", "")
		mustOK(t, e)
		snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
		mustOK(t, s.publishSnapshot(snap))
		oldBytes := want["k073"]
		mustOK(t, s.DeleteObject("b", "k073"))
		delete(want, "k073")
		zero := 0
		plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "k073", KeepLast: &zero})
		mustOK(t, e)
		mustOK(t, s.ApplyHistoryPrune(&plan))
		next := b4Body(4100, 11000)
		_, e = s.PutObject("b", "k075", next, "application/octet-stream", nil)
		mustOK(t, e)
		want["k075"] = next
		upload, e := s.CreateMultipartUpload("b", "active", "", nil)
		mustOK(t, e)
		partBody := b4Body(5500, 70<<10)
		_, e = s.UploadPart("b", "active", upload, 1, partBody)
		mustOK(t, e)
		s.sealSegments()
		mustOK(t, s.Close())
		_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
		mustOK(t, e)
		df22Init(t, dir, r, "ma4976/"+name)
		s, e = OpenStore(dir)
		mustOK(t, e)
		t0 := time.Now().Add(-36 * time.Hour)
		for _, p := range s.packSnap().packs {
			if p.tier == tierCold {
				mustOK(t, os.Chtimes(p.path, t0, t0))
			}
		}
		opt := DefaultRemoteOffloadOptions()
		opt.Apply, opt.online = true, true
		opt.BundleBelow, opt.BundleTarget = 128<<10, 384<<10
		fn := s.remoteOffload
		if useStock {
			fn = s.ma4976StockOffload
		}
		rep, e := fn(opt)
		mustOK(t, e)
		if rep.Packs < 8 || rep.Bundles < 2 || rep.HeldPacks != 0 || rep.VerifyBytes != rep.ObjectBytes || rep.Remote.Puts == 0 {
			t.Fatalf("%s did not publish verified old arrival bundles: %+v", name, rep)
		}
		mustOK(t, s.Close())
		s, e = OpenStore(dir)
		mustOK(t, e)
		result := output{plan: [10]int64{int64(rep.Packs), int64(rep.Objects), int64(rep.Bundles), rep.PackBytes, rep.ObjectBytes, rep.VerifyBytes, rep.StubBytes, int64(rep.KeptMetadata), rep.Remote.Puts, rep.Remote.PutBytes}}
		for _, p := range s.packSnap().packs {
			if b := remoteBodyAt(p.path); b != nil {
				result.members = append(result.members, fmt.Sprintf("%s:%s:%d:%d:%d", p.id, b.side.ObjectSHA256, b.side.Offset, b.side.Size, b.side.ObjectSize))
			}
		}
		slices.Sort(result.members)
		parts, e := s.ListParts("b", "active", upload)
		mustOK(t, e)
		if len(parts) != 1 {
			t.Fatal("lost previously admitted part")
		}
		_, _, e = s.CompleteMultipartUpload("b", "active", upload, []completedPart{{PartNumber: 1, ETag: parts[0].etag}})
		mustOK(t, e)
		want["active"] = partBody
		df22ReadAll(t, s, want)
		saved, e := s.readSnapshot(snap.SnapshotID)
		mustOK(t, e)
		found := false
		for _, x := range saved.Entries {
			if x.Key == "k073" {
				d, e := decodeHexSHA256(x.ManifestSHA256)
				mustOK(t, e)
				m, _, e := s.readManifestSHA(x.ManifestUUID, d)
				mustOK(t, e)
				b, e := s.readManifestRange(m, byteRange{0, m.TotalLength - 1})
				mustOK(t, e)
				if !bytes.Equal(b, oldBytes) {
					t.Fatal("deleted snapshot body differs")
				}
				found = true
			}
		}
		if !found {
			t.Fatal("missing snapshot selection")
		}
		vr, e := s.Verify(true)
		mustOK(t, e)
		if !vr.OK() {
			t.Fatalf("deep verification: %+v", vr.Issues)
		}
		t.Logf("MA4976 %s durable=%v members=%d bodies=%d snapshot+part=same", name, result.plan, len(result.members), len(want))
		return result
	}
	a := measure("stock", true)
	b := measure("candidate", false)
	if a.plan != b.plan || !slices.Equal(a.members, b.members) {
		t.Fatalf("different signed offload result: plan=%v/%v members=%d/%d", a.plan, b.plan, len(a.members), len(b.members))
	}
}
