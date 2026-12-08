package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMA618DryPlanNativeExact(t *testing.T) {
	gold := os.Getenv("MA616_GOLD")
	if gold == "" {
		t.Skip("paired owned snapshot/history fixture required")
	}
	g1CDCSpecific(t, "cdcbaseline")
	for _, n := range []int{256, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(gold, fmt.Sprint(n)))))
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			pol, e := loadTierPolicy(dir)
			mustOK(t, e)
			rs := pol.resolver()
			// An additional uppercase spelling is not one of the native file names.
			b := b4Body(616000, 1024)
			sum := sha256.Sum256(b)
			p := s.chunkPath(sum)
			mustOK(t, os.MkdirAll(filepath.Dir(p), 0755))
			mustOK(t, os.WriteFile(filepath.Join(filepath.Dir(p), strings.ToUpper(filepath.Base(p))), b, 0644))
			mustOK(t, os.WriteFile(filepath.Join(filepath.Dir(p), "not-a-digest"), b, 0644))
			old := &tierTargets{want: map[string]chunkWant{}}
			r0, e := s.computeReachabilityObserved(false, old.observer(rs))
			mustOK(t, e)
			next := &tierTargets{raw616: map[[32]byte]chunkWant{}}
			r1, e := s.tierPlacementScan618(next, rs, false)
			mustOK(t, e)
			if !r0.OK() || !r1.OK() || r1.tbl == nil || r1.ReferencedChunks != nil || r1.ChunkLength != nil || r1.ValidChunks != nil {
				t.Fatal("thin scan materialized text unexpectedly or changed liveness")
			}
			l0, e := s.scanLooseLive(r0.ReferencedChunks)
			mustOK(t, e)
			l1, e := s.scanLooseLive618(r1.tbl)
			mustOK(t, e)
			if len(l0) == 0 || !reflect.DeepEqual(l0, l1) {
				t.Fatal("loose enumeration differs")
			}
			for _, opt := range []rebalanceOptions{{TargetBytes: defaultPackTargetBytes}, {TargetBytes: defaultPackTargetBytes, MinMisplacedPercent: 25, Compress: true}} {
				a, e := s.rebalance(r0, old, opt)
				mustOK(t, e)
				b, e := s.rebalance(r1, next, opt)
				mustOK(t, e)
				if !reflect.DeepEqual(a, b) || a.RootCounts["multipart"] != 1 || a.ChunksPromotedBySharing == 0 {
					t.Fatal("native dry-run equality failed")
				}
			}
			if r1.ChunkLength != nil {
				t.Fatal("dry-run secretly materialized maps")
			}
		})
	}
}
