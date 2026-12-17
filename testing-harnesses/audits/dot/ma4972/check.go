package main

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type request struct {
	mask uint8
	need int64
}
type report struct{ SpaceDeferred int }
type fitSpace func(string, int64, int64) error

func (f fitSpace) spare(p string, n, d int64) error { return f(p, n, d) }

type Store struct {
	root  string
	space fitSpace
	prep  func(tier) error
}

func (s *Store) prepareTier(t tier) error { return s.prep(t) }

type checkedCall struct {
	path           string
	need, division int64
}

func ma4972CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		t.Fatal(e)
	}
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4972DestinationPaths(t *testing.T) {
	dir := t.TempDir()
	for _, tr := range []struct {
		name string
		n    int
		mask uint8
		fail int
	}{
		{"empty", 0, 0, -1}, {"tiny", 3, 1, -1}, {"dense", 3600, 7, -1}, {"mixed", 8192, 0, -1}, {"prepare-failure", 8192, 0, 2},
	} {
		t.Run(tr.name, func(t *testing.T) {
			rows := make([]request, tr.n)
			for i := range rows {
				mask := tr.mask
				if mask == 0 {
					mask = uint8(i%7) + 1
				}
				rows[i] = request{mask, int64((i*17)%512+1) << 12}
			}
			check := func(cached bool, full bool) ([]int, report, error, []checkedCall, []tier) {
				var obs []checkedCall
				var prepObs []tier
				count := 0
				s := &Store{root: dir, prep: func(t tier) error {
					prepObs = append(prepObs, t)
					if int(t) == tr.fail {
						return fmt.Errorf("synthetic unavailable tier %d: %w", t, syscall.ENOENT)
					}
					return nil
				}, space: func(p string, n, d int64) error {
					if full {
						obs = append(obs, checkedCall{p, n, d})
					}
					count++
					if (count%13 != 0 && n > int64((count*897)%2048+128)<<14) || count%61 == 0 {
						return syscall.ENOSPC
					}
					return nil
				}}
				fn := stockFit
				if cached {
					fn = cachedFit
				}
				sel, r, e := fn(s, rows)
				return sel, r, e, obs, prepObs
			}
			a, ar, ae, aa, at := check(false, true)
			b, br, be, bb, bt := check(true, true)
			if !slices.Equal(a, b) || ar != br || !slices.Equal(aa, bb) || !slices.Equal(at, bt) || fmt.Sprint(ae) != fmt.Sprint(be) {
				t.Fatalf("changed plan/trace/error: kept=%d/%d, checks=%d/%d, err=%v/%v", len(b), len(a), len(bb), len(aa), be, ae)
			}
			if tr.fail >= 0 && !errors.Is(ae, syscall.ENOENT) || tr.fail < 0 && ae != nil {
				t.Fatalf("unexpected prep %v", ae)
			}
			for _, tier := range at {
				if tier == tierHot {
					t.Fatal("hot preparation is not allowed in this shape")
				}
			}
			if tr.n > 10 && tr.fail < 0 && (ar.SpaceDeferred == 0 || len(a) == 0) {
				t.Fatalf("need both plan decisions: %d kept %d deferred", len(a), ar.SpaceDeferred)
			}
			for r := 0; r < 8; r++ {
				for j := 0; j < 3; j++ {
					arm := (r + j) % 3
					runtime.GC()
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					c := ma4972CPU(t)
					ts := time.Now()
					out, rep, e, _, set := check(arm == 1, false)
					elapsed := time.Since(ts).Nanoseconds()
					c = ma4972CPU(t) - c
					runtime.ReadMemStats(&post)
					if !slices.Equal(out, a) || rep != ar || !slices.Equal(set, at) || fmt.Sprint(e) != fmt.Sprint(ae) {
						t.Fatalf("timed replay changed arm %d", arm)
					}
					t.Logf("MA4972 shape=%s r=%d arm=%d calls=%d kept=%d deferred=%d prepares=%d alloc=%d cpu_ns=%d ns=%d", tr.name, r, arm, len(aa), len(out), rep.SpaceDeferred, len(set), post.TotalAlloc-pre.TotalAlloc, c, elapsed)
				}
			}
		})
	}
}
