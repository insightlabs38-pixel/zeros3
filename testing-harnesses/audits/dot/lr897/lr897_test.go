package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type lr897Fixture struct {
	File, SHA string
	Size      int
}

func lr897Adaptive(s *Store, group []string, cap int64) (width int) {
	if len(group) < 2 {
		return 1
	}
	first := map[[32]byte]int{}
	for _, id := range group {
		sha, e := lr894ID(id)
		if e != nil {
			return 1
		}
		rec, e := s.authLoad(sha)
		if e != nil || rec == nil || rec.Form != authFormPin || rec.Size <= cap || len(rec.Pieces) < 2 || len(rec.Bases) != 0 {
			return 1
		}
		first[rec.Pieces[0].SHA]++
	}
	aligned := 0
	for _, n := range first {
		if n >= 2 {
			aligned += n
		}
	}
	if aligned*2 < len(group) {
		return 1
	}
	return 8
}

func TestLR897AppendLogProofPhase(t *testing.T) {
	dir := os.Getenv("LR897_FIXTURE")
	if dir == "" {
		t.Skip("explicit fixture missing")
	}
	b, e := os.ReadFile(filepath.Join(dir, "bodies.json"))
	mustOK(t, e)
	var files [][]lr897Fixture
	mustOK(t, json.Unmarshal(b, &files))
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	var cohorts [][]string
	var all []string
	seen := map[string]bool{}
	for _, group := range files {
		var ids []string
		for _, f := range group {
			body, e := os.ReadFile(filepath.Join(dir, f.File))
			mustOK(t, e)
			h := sha256.Sum256(body)
			id := hex.EncodeToString(h[:])
			if id != f.SHA || len(body) != f.Size || seen[id] {
				t.Fatal("invalid holdout body", f)
			}
			seen[id] = true
			refs, e := s.authWritePieces(context.Background(), body)
			mustOK(t, e)
			mustOK(t, s.authPublish(&authRecord{SHA: h, Gen: 1, Size: int64(len(body)), Form: authFormPin, Pieces: refs}))
			ids = append(ids, id)
			all = append(all, id)
		}
		cohorts = append(cohorts, ids)
	}
	if len(all) != 18 || len(cohorts) != 3 {
		t.Fatal("unexpected roster")
	}
	sort.Strings(all)
	for _, mode := range []string{"cohorts", "digest"} {
		for _, cap := range []int64{128 << 10, 1 << 20} {
			for _, arm := range []int{0, 1, 2, 3, 4, 4, 3, 2, 1, 0} {
				var reads, claim int64
				ma3264BeforePieceStorage = func(_ *authCtx, p authPiece) { reads++; claim += p.Len }
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var errs []error
				var peak int64
				selected := 0
				groups := cohorts
				if mode == "digest" {
					groups = [][]string{all}
				}
				for _, group := range groups {
					var got []error
					var localPeak int64
					switch arm {
					case 0, 4:
						got, localPeak = lr894Ordinary(s, group, cap)
					case 1:
						got, localPeak = lr894Stripe(s, group, cap, 1)
					case 2:
						got, localPeak = lr894Stripe(s, group, cap, 8)
					case 3:
						width := lr897Adaptive(s, group, cap)
						if width > 1 {
							selected++
							got, localPeak = lr894Stripe(s, group, cap, width)
						} else {
							got, localPeak = lr894Ordinary(s, group, cap)
						}
					}
					peak = max(peak, localPeak)
					errs = append(errs, got...)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&z)
				ma3264BeforePieceStorage = nil
				if len(errs) != len(all) || peak > cap {
					t.Fatal("proof coverage or cap", len(errs), peak)
				}
				for _, e := range errs {
					if e != nil {
						t.Fatal(e)
					}
				}
				t.Logf("LR897 exact order=%s cap=%d arm=%d proofs=%d reads=%d claimed=%d pool=%d selected=%d elapsed=%d alloc=%d",
					mode, cap, arm, len(errs), reads, claim, peak, selected, elapsed.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
