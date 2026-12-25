package main

import (
	"cmp"
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type t330result struct {
	base, loc            int
	cheap, final         int64
	cheapTime, finalTime time.Duration
}

func t330encode(t *testing.T, a, b []byte, ops []xdOp, level int) (int64, time.Duration, [32]byte) {
	t.Helper()
	backlogTrial330Level = level
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	target := sha256.Sum256(b)
	at := time.Now()
	blob, refs, e := xdEncodeOpsPol([]xdSrc{src}, ops, b, target, xdEncOpts{span: 1 << 20, program: 128 << 10, coding: true, resid: true, demote: true})
	if e != nil || len(refs) == 0 {
		t.Fatal("actual native choice", level, e, len(refs))
	}
	pub, e := xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
	dur := time.Since(at)
	if e != nil {
		t.Fatal(e)
	}
	price106Verify(t, blob, a, b)
	price106Verify(t, pub, a, b)
	// Charge the same real native final pack compressor independently of
	// the trial's internal DEFLATE level. No hypothetical raw-byte estimate.
	comp := newBlockCompressor(true, 0)
	var ps []authPiece
	seen := map[[32]byte]bool{}
	var price int64
	start := 0
	for _, end := range authPieceEnds(pub) {
		p := pub[start:end]
		k := sha256.Sum256(p)
		ps = append(ps, authPiece{k, int64(len(p))})
		if !seen[k] {
			wire, _ := comp.encode(p)
			price += int64(len(wire)) + packRecordBytes
			seen[k] = true
		}
		start = end
	}
	rec := authRecord{SHA: target, Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: 1, Sketch: make([]uint64, 16), Pieces: ps, Bases: refs}
	meta, e := rec.marshal()
	if e != nil {
		t.Fatal(e)
	}
	return price + int64(len(meta)), dur, sha256.Sum256(pub)
}
func t330panel(t *testing.T, name string, bases [][]byte, b []byte) {
	var rows []t330result
	var allCheap, allFull time.Duration
	for j, a := range bases {
		x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
		if e != nil {
			t.Fatal(e)
		}
		for _, loc := range []int{0, 16, 32, 64, 128} {
			ops := xdFromDw(x.MatchLocal(b, loc))
			var q t330result
			q.base, q.loc = j, loc
			if (j+loc/16)%2 == 0 {
				q.final, q.finalTime, _ = t330encode(t, a, b, ops, 6)
				q.cheap, q.cheapTime, _ = t330encode(t, a, b, ops, 1)
			} else {
				q.cheap, q.cheapTime, _ = t330encode(t, a, b, ops, 1)
				q.final, q.finalTime, _ = t330encode(t, a, b, ops, 6)
			}
			allCheap += q.cheapTime
			allFull += q.finalTime
			rows = append(rows, q)
			t.Logf("family=%s base=%d loc=%d actual6=%d actual1=%d encode6=%s encode1=%s", name, j, loc, q.final, q.cheap, q.finalTime, q.cheapTime)
		}
	}
	full := slices.Clone(rows)
	cheap := slices.Clone(rows)
	slices.SortFunc(full, func(a, b t330result) int {
		return cmp.Or(cmp.Compare(a.final, b.final), cmp.Compare(a.base, b.base), cmp.Compare(a.loc, b.loc))
	})
	slices.SortFunc(cheap, func(a, b t330result) int {
		return cmp.Or(cmp.Compare(a.cheap, b.cheap), cmp.Compare(a.base, b.base), cmp.Compare(a.loc, b.loc))
	})
	for _, k := range []int{1, 2, 3} {
		best := int64(1 << 62)
		var selectedDur time.Duration
		for _, r := range cheap[:min(k, len(cheap))] {
			x, e := dwDcoreBuildIndex([][]byte{bases[r.base]}, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			ops := xdFromDw(x.MatchLocal(b, r.loc))
			p, dur, _ := t330encode(t, bases[r.base], b, ops, 6)
			if p != r.final {
				t.Fatal("selected exact re-encode price", name, p, r.final)
			}
			selectedDur += dur
			best = min(best, p)
		}
		t.Logf("family=%s top=%d best6=%d best_after_cheap=%d regret_bytes=%d full_trial_encoder_wall=%s all_cheap_plus_reencode=%s", name, k, full[0].final, best, best-full[0].final, allFull, allCheap+selectedDur)
	}
}
func TestBacklogTrial330(t *testing.T) {
	defer func() { backlogTrial330Level = 6 }()
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	ids := []string{"6a8f18084021014b79f5b379c56c77554baa746e", "f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"}
	t.Run("source", func(t *testing.T) {
		var b [][]byte
		for _, id := range ids {
			b = append(b, pred91Read(t, filepath.Join(root, "wholetrace47/corpus", id+".go.txt")))
		}
		t330panel(t, "source", b[:2], b[2])
	})
	t.Run("elf", func(t *testing.T) {
		var b [][]byte
		for _, id := range ids {
			b = append(b, pred91ELF(t, filepath.Join(root, "exe71", id, "zeros3"), ".go.type"))
		}
		t330panel(t, "elf-type", b[:2], b[2])
	})
	t.Run("gateway", func(t *testing.T) {
		dirs := []string{filepath.Join(root, "ref72-structured/gateway-crd/01"), filepath.Join(root, "ref72-structured/gateway-crd/03"), filepath.Join(root, "ref72-structured/gateway-crd/05")}
		var paths []string
		err := filepath.WalkDir(dirs[2], func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || filepath.Ext(p) != ".yaml" {
				return nil
			}
			r, e := filepath.Rel(dirs[2], p)
			if e != nil {
				return e
			}
			for _, dir := range dirs[:2] {
				if _, e = os.Stat(filepath.Join(dir, r)); e != nil {
					return nil
				}
			}
			paths = append(paths, r)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(paths)
		all := make([][]byte, 3)
		for _, p := range paths {
			var v [3][]byte
			fits := true
			for i, dir := range dirs {
				v[i] = pred91Read(t, filepath.Join(dir, p))
				if len(all[i])+len(v[i]) > 4<<20 {
					fits = false
				}
			}
			if !fits {
				break
			}
			for i := range all {
				all[i] = append(all[i], v[i]...)
			}
		}
		if len(all[2]) == 0 {
			t.Fatal("no common target")
		}
		t330panel(t, "gateway", all[:2], all[2])
	})
	t.Run("cldr", func(t *testing.T) {
		a, b := pred91Directory(t, filepath.Join(root, "ref64-structured/cldr-dates/01"), filepath.Join(root, "ref64-structured/cldr-dates/02"), ".json", 4<<20)
		t330panel(t, "cldr", [][]byte{a}, b)
	})
}
