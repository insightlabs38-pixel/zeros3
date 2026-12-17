package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestMA5016KeptSingletonLeavesNoRetirement(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, case_ := range []struct {
		stage     int64
		layout    packLayout
		wantWrite bool
	}{{0, layoutLocality, false}, {1 << 20, layoutLocality, true}, {0, layoutDigest, true}} {
		t.Run(fmt.Sprintf("%s-stage-%d", case_.layout, case_.stage), func(t *testing.T) {
			dir, want := buildMA5004(t)
			for epoch := range 3 {
				s := b4OpenMaint(t, dir)
				before, oldBytes := inventoryMA5004(t, s)
				opt := df72TestOpts()
				opt.MaxSourcePacks, opt.MaxStageBytes, opt.Layout = 1, case_.stage, case_.layout
				rep := df85Pass(t, s, opt)
				after, actualBytes := inventoryMA5004(t, s)
				if rep.SmallMerged != smallMergeFanIn || rep.PacksRetired != 0 || !slices.Equal(before, after) || oldBytes != actualBytes {
					t.Fatalf("cap scope or pack identity changed: %+v", rep)
				}
				if wrote := rep.PacksWritten != 0 || rep.BytesWritten != 0; wrote != case_.wantWrite {
					t.Fatalf("staging behavior %v != %v: %+v", wrote, case_.wantWrite, rep)
				}
				if pending, b := s.retire.pending(); pending != 0 || b != 0 {
					t.Fatalf("a kept/re-published source remained queued for retirement: %d %d", pending, b)
				}
				t.Logf("MA5016 epoch=%d layout=%s stage_cap=%d packs=%d bytes_written=%d pending_retire=0", epoch, case_.layout, case_.stage, len(after), rep.BytesWritten)
				mustOK(t, s.Close())
			}
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			server, signer := newTestServerAndSignerFor(t, s)
			ts := httptest.NewServer(server)
			defer ts.Close()
			for _, k := range slices.Sorted(maps.Keys(want)) {
				resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+k, nil, nil)
				got, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				mustOK(t, e)
				if resp.StatusCode != http.StatusOK || !bytes.Equal(got, want[k]) {
					t.Fatalf("signed reopened %s changed", k)
				}
			}
			check, e := s.Verify(true)
			mustOK(t, e)
			if !check.OK() {
				t.Fatalf("deep verification failed: %+v", check.Issues)
			}
		})
	}
}
