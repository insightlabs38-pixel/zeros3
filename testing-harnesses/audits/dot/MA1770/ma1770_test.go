package main

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestMA1770WideLooseStatsPreserveNativeLayout(t *testing.T) {
	g1CDCSpecific(t, "layout")
	df56Writer(t, false)
	old := smallObjectSegments
	defer func() { smallObjectSegments = old }()
	src, e := os.ReadFile("../tmp/ssa.tar")
	mustOK(t, e)
	for _, lane := range []string{"wide-loose", "small-loose", "json", "inline"} {
		t.Run(lane, func(t *testing.T) {
			smallObjectSegments = lane == "inline"
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			s.writeBinaryManifests = lane != "json"
			s.writeCompactManifests = lane != "json"
			mustOK(t, s.CreateBucket("b"))
			for i := range 5 {
				body := bytes.Clone(src)
				if lane != "wide-loose" {
					body = body[:4096]
				}
				copy(body[64+i*23:], fmt.Sprintf("fixture variant %d", i))
				_, e := s.PutObject("b", fmt.Sprintf("k-%04d", i), body, "application/octet-stream", nil)
				mustOK(t, e)
			}
			w, e := s.computeStatsLayout(statsScope{}, false)
			mustOK(t, e)
			got, e := s.computeStats(statsScope{})
			mustOK(t, e)
			if !reflect.DeepEqual(w, got) {
				t.Fatal("literal native report differs")
			}
			for i := range 5 {
				obj, e := s.lookupObject("b", fmt.Sprintf("k-%04d", i))
				mustOK(t, e)
				a := s.analyzeManifest(obj.manifestUUID, obj.manifestSHA256, nil)
				b := s.analyzeManifestLayout(obj.manifestUUID, obj.manifestSHA256, nil, true)
				if !a.loaded || !a.ok || a.sha != b.sha || a.total != b.total || b.wideStatsRows() != (lane == "wide-loose") {
					t.Fatalf("unexpected binary view for %s", lane)
				}
				if b.wideStatsRows() {
					j := 0
					walkWideManifestRows(b.sums, func(d [32]byte, n int64) {
						var before int64
						if j > 0 {
							before = a.ends[j-1]
						}
						if d != [32]byte(a.sums[j*32:j*32+32]) || n != a.ends[j]-before {
							t.Fatal("exact row differs")
						}
						j++
					})
					if j != len(a.ends) {
						t.Fatal("row count differs")
					}
				}
			}
		})
	}
}
