package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type count2710 struct {
	n      uint32
	length int64
}

func graphCounts2710(g *liveGraph) (map[[32]byte]count2710, map[[32]byte]uint32) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	c := map[[32]byte]count2710{}
	m := map[[32]byte]uint32{}
	for i, k := range g.chunks.keys {
		if g.chunks.cnt[i] > 0 {
			c[k] = count2710{g.chunks.cnt[i], g.chunks.lens[i]}
		}
	}
	for i, k := range g.mans.keys {
		if g.mans.cnt[i] > 0 {
			m[k] = g.mans.cnt[i]
		}
	}
	return c, m
}

var testEarlyGraph2720 bool

func TestBacklogGraphPaired2720(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	var keys []string
	var bodies [][]byte
	var staged []TransactionChange
	flush := func() {
		if len(staged) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
			must(e)
			staged = nil
		}
	}
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 2048 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 8192 {
			return nil
		}
		k, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, k)
		bodies = append(bodies, v)
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
		if len(staged) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	if len(keys) < 1024 {
		t.Fatal("native corpus")
	}
	must(s.Close())
	for _, scenario := range []struct {
		ratio  int
		pinned bool
	}{{10, false}, {75, false}, {100, false}, {75, true}} {
		t.Run(fmt.Sprint(scenario), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			var oracleC map[[32]byte]count2710
			var oracleM map[[32]byte]uint32
			for rep := 0; rep < 4; rep++ {
				testEarlyGraph2720 = rep == 1 || rep == 2
				path := filepath.Join(t.TempDir(), "same-generation")
				cmd := exec.Command("cp", "-a", root, path)
				b, e := cmd.CombinedOutput()
				if e != nil {
					t.Fatal(e, string(b))
				}
				s, e := openStoreWith(path, true, nsCheckpointDefault(), true)
				must(e)
				if scenario.pinned {
					_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
					must(e)
				}
				opt := MaintOptions{reuse: true, Wait: time.Second}
				initial, e := s.maintainOnline(t.Context(), opt)
				must(e)
				if !initial.LiveSetOK || s.graph == nil {
					t.Fatal("initial native graph", initial.GraphMark, initial.Issues)
				}
				changed := len(keys) * scenario.ratio / 100
				var group []TransactionChange
				for i := 0; i < changed; i++ {
					v := append(bytes.Clone(bodies[i]), []byte("\n// deterministic later revision\n")...)
					group = append(group, TransactionChange{Put: "s3://fixture/" + keys[i], Base64: v})
					if len(group) >= 128 {
						_, e = s.Transact(t.Context(), TransactionRequest{Version: 1, Do: group})
						must(e)
						group = nil
					}
				}
				if len(group) > 0 {
					_, e = s.Transact(t.Context(), TransactionRequest{Version: 1, Do: group})
					must(e)
				}
				keep := 0
				p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
				must(e)
				must(s.ApplyHistoryPrune(&p))
				for arm := 0; arm < 2; arm++ {
					if arm == 1 {
						s.graphDrop()
					}
					runtime.GC()
					var a, bm runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					rep, e := s.maintainOnline(t.Context(), opt)
					must(e)
					wall := time.Since(at)
					runtime.ReadMemStats(&bm)
					if !rep.LiveSetOK || s.graph == nil {
						t.Fatal("actual graph", rep.GraphMark, rep.Issues)
					}
					if arm == 0 {
						want := testEarlyGraph2720 && !scenario.pinned && scenario.ratio >= 75
						got := rep.GraphMark == "rebuild: large namespace rewrite"
						if want != got || !want && rep.GraphMark != "delta" {
							t.Fatal("actual early adaptive dispatch", scenario, rep.GraphMark)
						}
					}
					c, m := graphCounts2710(s.graph)
					if arm == 0 {
						oracleC, oracleM = c, m
					} else if !maps.Equal(c, oracleC) || !maps.Equal(m, oracleM) {
						t.Fatal("exact native delta and rebuild counts differ")
					}
					t.Logf("ratio=%d pinned=%t early=%v arm=%d actual changed=%d pruned=%d graph=%s chunks=%d manifests=%d mark wall=%s allocation=%d", scenario.ratio, scenario.pinned, testEarlyGraph2720, arm, changed, len(p.Versions), rep.GraphMark, len(c), len(m), wall, bm.TotalAlloc-a.TotalAlloc)
				}
				for i, k := range keys {
					_, v, e := s.GetObject("fixture", k)
					must(e)
					want := bodies[i]
					if i < changed {
						want = append(bytes.Clone(want), []byte("\n// deterministic later revision\n")...)
					}
					if !bytes.Equal(v, want) {
						t.Fatal("current", i)
					}
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				must(s.Close())
			}
		})
	}
}
