package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestMA4966RealBillableGeometry(t *testing.T) {
	r := newDF22Remote(t)
	type sample struct {
		report RemoteOffloadReport
		sizes  []int64
		billed int64
	}
	measure := func(name string, ignore, inline bool) sample {
		t.Helper()
		var dir string
		var want map[string][]byte
		var e error
		var s *Store
		if inline {
			dir = t.TempDir()
			s, e = OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want = map[string][]byte{}
			for i := range 6 {
				for j := range 3 {
					key := fmt.Sprintf("arrival-%02d-key-%02d", i, j)
					body := b4Body(i*3+j, 24000+j*73)
					_, e = s.PutObject("b", key, body, "application/octet-stream", nil)
					mustOK(t, e)
					want[key] = body
				}
				s.sealSegments()
			}
			mustOK(t, s.Close())
		} else {
			previous := b4FixturePackBytes
			b4FixturePackBytes = 72 << 10
			dir, want = func() (string, map[string][]byte) {
				defer func() { b4FixturePackBytes = previous }()
				return b4Fixture(t, 52, 9000)
			}()
		}
		_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
		mustOK(t, e)
		df22Init(t, dir, r, "ma4966/"+name)
		s, e = OpenStore(dir)
		mustOK(t, e)
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		opt.ignoreCohorts = ignore
		rep, e := s.remoteOffload(opt)
		mustOK(t, e)
		if rep.ObjectBytes != rep.VerifyBytes || inline && (rep.Objects != 0 || rep.KeptMetadata == 0) || !inline && (rep.Objects == 0 || rep.Packs == 0) {
			t.Fatalf("condition %s had unexpected remote eligibility: %+v", name, rep)
		}
		mustOK(t, s.Close())
		s, e = OpenStore(dir)
		mustOK(t, e)
		defer s.Close()
		df22ReadAll(t, s, want)
		v, e := s.Verify(true)
		mustOK(t, e)
		if !v.OK() {
			t.Fatalf("condition %s reopen verify: %+v", name, v.Issues)
		}
		m := map[string]int64{}
		for _, p := range s.packSnap().packs {
			b := remoteBodyAt(p.path)
			if b == nil {
				continue
			}
			old, ok := m[b.side.Key]
			if ok && old != b.side.ObjectSize {
				t.Fatal("different object sizes among members")
			}
			m[b.side.Key] = b.side.ObjectSize
		}
		var vsize []int64
		var bought, physical int64
		for _, n := range m {
			vsize = append(vsize, n)
			physical += n
			bought += max(n, 128<<10)
		}
		slices.Sort(vsize)
		if len(vsize) != rep.Objects || physical != rep.ObjectBytes {
			t.Fatalf("real object roster differs: objects %d/%d physical %d/%d", len(vsize), rep.Objects, physical, rep.ObjectBytes)
		}
		t.Logf("MA4966 arm=%s pack_count=%d pack_bytes=%d objects=%d sizes=%v physical=%d illustrative_floor=%d exact_bodies=%d", name, rep.Packs, rep.PackBytes, rep.Objects, vsize, physical, bought, len(want))
		if !inline && !ignore && len(vsize) > 0 && vsize[0] >= 128<<10 {
			t.Fatal("loose-pack fixture did not exercise subfloor geometry")
		}
		return sample{rep, vsize, bought}
	}
	_ = measure("inline-metadata-control", false, true)
	stock := measure("cohorts", false, false)
	cmp := measure("arrival-control", true, false)
	if stock.report.Packs != cmp.report.Packs || stock.report.PackBytes != cmp.report.PackBytes {
		t.Fatalf("different source pack geometry %d/%d, bytes %d/%d", stock.report.Packs, cmp.report.Packs, stock.report.PackBytes, cmp.report.PackBytes)
	}
}
