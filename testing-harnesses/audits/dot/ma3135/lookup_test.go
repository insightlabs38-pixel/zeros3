package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMA3135CdcRepeatPricing(t *testing.T) {
	root := os.Getenv("MA3135_FIXTURES")
	if root == "" {
		t.Fatal("pinned fixture root required")
	}
	archive, err := os.ReadFile(filepath.Join(root, "lr735/fixture/curl-8.24.0.tar.gz"))
	mustOK(t, err)
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"natural", archive}, {"repeat", bytes.Repeat([]byte("repeat regions in a flat test image\n"), 256<<10)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newAuthLab(t)
			p := df24NoCache(OptimizePolicy{})
			l.put("object", tc.data)
			m := l.man("object")
			pieces, e := chunkPieces(m)
			mustOK(t, e)
			ids := map[[32]byte]bool{}
			for _, pc := range pieces {
				ids[pc.SHA] = true
			}
			if len(pieces) == 0 {
				t.Fatal("invalid fixture")
			}
			if tc.name == "repeat" && len(ids) >= len(pieces) {
				t.Fatal("did not exercise repeated chunks")
			}
			var baseline [32]byte
			var calls int64
			for _, arm := range []bool{false, true} {
				ma3135Enabled = arm
				ma3135Calls.Store(0)
				graph := df24Graph(t, l.s, p)
				opt := df24Sig(graph)
				graph.close()
				n := ma3135Calls.Load()
				if !arm {
					baseline, calls = opt, n
				} else {
					if opt != baseline || n > calls {
						t.Fatal("option graph or count regressed")
					}
					if tc.name == "repeat" && !(n < calls) {
						t.Fatal("no repeated existence check was removed")
					}
				}
				t.Logf("MA3135_LANE family=%s candidate=%v pieces=%d distinct=%d cas_stats=%d", tc.name, arm, len(pieces), len(ids), n)
			}
			ma3135Enabled = false
			l.close()
			l.open()
			l.exact("MA3135 after no-write option pricing")
		})
	}
	t.Log("MA3135 exact native graph arms=4")
}
