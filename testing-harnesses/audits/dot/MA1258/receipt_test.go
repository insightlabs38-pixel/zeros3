package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA1258CohortIDs(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 64, 65, 66} {
		legacy := map[string]struct{}{}
		var got offloadOwnerSet
		for i := range n {
			root := fmt.Sprintf("current\x00b\x00key-%04d", n-i)
			legacy[root] = struct{}{}
			if n == 1 {
				got.first = root
			} else {
				if got.more == nil {
					got.more = map[string]struct{}{}
				}
				got.more[root] = struct{}{}
			}
		}
		for _, ignore := range []bool{false, true} {
			if got.cohort(ignore) != remoteCohort(legacy, ignore) {
				t.Fatal("cohort differs", n, ignore)
			}
		}
	}
}
func TestMA1258OrdinaryCohorts(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	for _, aliases := range []int{0, 80} {
		t.Run(fmt.Sprint(aliases), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			release, e := os.ReadFile("../../lr430/inputs/nginx-1.28.0.tar.gz")
			mustOK(t, e)
			_, e = s.PutObject("b", "heldout", release, "application/octet-stream", nil)
			mustOK(t, e)
			s.sealSegments()
			for i := range 15 {
				d := genRandomBytes(int64(125510+i), 2<<20)
				_, e = s.PutObject("b", fmt.Sprintf("root-%02d", i), d, "application/octet-stream", nil)
				mustOK(t, e)
				s.sealSegments()
			}
			for i := range aliases {
				_, e = s.PutObject("b", fmt.Sprintf("alias-%02d", i), release, "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			mustOK(t, e)
			_, e = s.repack(rr, repackOptions{MaxLivePercent: 100, TargetBytes: 256 << 10, ConsolidateBelow: 5 << 20, ConsolidateMin: 2})
			mustOK(t, e)
			mustOK(t, s.Close())
			_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			be := newDF22Remote(t)
			df22Init(t, root, be, "ma1258")
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			o := DefaultRemoteOffloadOptions()
			baseline, e := s.remoteOffload(o)
			mustOK(t, e)
			if baseline.Packs < 48 || baseline.Bundles < 1 {
				t.Fatal("wide fixture did not exercise bundle membership", baseline)
			}
			want, e := json.Marshal(baseline)
			mustOK(t, e)
			second, e := s.remoteOffload(o)
			mustOK(t, e)
			got, e := json.Marshal(second)
			mustOK(t, e)
			if !bytes.Equal(want, got) {
				t.Fatal("dry report changed")
			}
			o.Apply = true
			app, e := s.remoteOffload(o)
			mustOK(t, e)
			if app.Packs != baseline.Packs || app.Bundles != baseline.Bundles || app.VerifyBytes != app.ObjectBytes {
				t.Fatal("applied plan mismatch", app)
			}
			h, signer := newTestServerAndSignerFor(t, s)
			srv := httptest.NewServer(h)
			defer srv.Close()
			for _, lo := range []int{19, len(release) / 2, len(release) - 4096} {
				r := doSignedRequest(t, srv.Client(), srv.URL, signer, "GET", "/b/heldout", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+4095)})
				got, e := io.ReadAll(r.Body)
				r.Body.Close()
				mustOK(t, e)
				if r.StatusCode != 206 || !bytes.Equal(got, release[lo:lo+4096]) {
					t.Fatal("signed bundle readback changed")
				}
			}
			t.Logf("aliases=%d packs=%d groups=%d exact_signed=3", aliases, app.Packs, app.Bundles)
			deep, e := s.Verify(true)
			mustOK(t, e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
