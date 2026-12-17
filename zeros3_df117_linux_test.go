package main

import (
	"bytes"
	"context"
	"fmt"
	"testing"
	"time"
)

// DF117 x DF118: a placement store with a remote that writes below DF37's rotation threshold. DF117's quiet seal
// places the history its active segment held (under the online misplaced share); DF118's bundle hold keeps the
// small cold packs local until they fall due, then offloads them together; every version stays exact.
func TestDF117QuietPlacementOffloadHold(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts cold packs and stubs
	oldRot, oldMin := segRotateMinBytes, segMinSealBytes
	segRotateMinBytes, segMinSealBytes = 1<<62, 256<<10
	t.Cleanup(func() { segRotateMinBytes, segMinSealBytes = oldRot, oldMin })
	r := newDF22Remote(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	df22Init(t, dir, r, "df117/quiet")
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer func() { s.Close() }()
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	vers := map[string][][]byte{}
	sealed := int64(0)
	for round := range 4 {
		for k := range 5 {
			key := fmt.Sprintf("k%d", k)
			body := b4Body(1000*round+k, 60<<10)
			_, err := s.PutObject("b", key, body, "application/octet-stream", nil)
			mustOK(t, err)
			vers[key] = append(vers[key], body)
		}
		for range 3 {
			rep, err := s.maintainOnline(context.Background(), opt)
			mustOK(t, err)
			sealed += rep.RotatedBytes
			if rep.Placement.RotatedBytes != 0 {
				t.Fatalf("DF37 rotation fired below its threshold: %+v", rep.Placement)
			}
		}
		df118Age(t, dir, time.Hour)
	}
	_, cold, stubs := df31Census(s)
	if sealed == 0 || cold == 0 || stubs != 0 {
		t.Fatalf("before the hold: sealed %d bytes, %d local cold packs, %d stubs", sealed, cold, stubs)
	}
	df118Age(t, dir, remoteBundleHold)
	for range 3 {
		_, err := s.maintainOnline(context.Background(), opt)
		mustOK(t, err)
	}
	if _, _, stubs = df31Census(s); stubs == 0 {
		t.Fatal("nothing offloaded after the hold")
	}
	if d := df117Placed(t, s, df117Oracle(t, s)); len(d) > 0 {
		t.Fatalf("%d live chunks are not in their target tier: %v", len(d), d[:min(len(d), 6)])
	}
	for key, vs := range vers {
		_, got, err := s.GetObject("b", key)
		mustOK(t, err)
		if !bytes.Equal(got, vs[len(vs)-1]) {
			t.Fatalf("%s: current differs", key)
		}
		old, _, err := s.ListVersions("b", key)
		mustOK(t, err)
		for i, e := range old {
			man, err := s.readVerifiedManifest(e.manifestUUID, e.manifestSHA256)
			mustOK(t, err)
			b, err := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
			mustOK(t, err)
			if !bytes.Equal(b, vs[i]) {
				t.Fatalf("%s version %d differs", key, i)
			}
		}
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("verify -deep: %+v", v.Issues)
	}
}
