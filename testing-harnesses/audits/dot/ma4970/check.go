package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma4970CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		t.Fatal(e)
	}
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA4970OffloadDiscardedCohorts(t *testing.T) {
	r := newDF22Remote(t)
	saved := b4FixturePackBytes
	b4FixturePackBytes = 128 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = saved }()
		return b4Fixture(t, 384, 9000)
	}()
	s, e := OpenStore(dir)
	mustOK(t, e)
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for i, k := range keys {
		if i%3 != 0 {
			continue
		}
		body := b4Body(7000+i, 7900+i%19)
		_, e = s.PutObject("b", k, body, "application/octet-stream", nil)
		mustOK(t, e)
		want[k] = body
	}
	s.sealSegments()
	mustOK(t, s.Close())
	_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	df22Init(t, dir, r, "ma4970/wide")
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	prev := maintNow
	prevHold := remoteBundleHold
	maintNow = func() time.Time { return now }
	t.Cleanup(func() { maintNow = prev; remoteBundleHold = prevHold })
	for i, p := range s.packSnap().packs {
		if p.tier != tierCold {
			continue
		}
		at := now.Add(-36 * time.Hour)
		if i%7 == 0 {
			at = now.Add(-2 * time.Hour)
		}
		mustOK(t, os.Chtimes(p.path, at, at))
	}
	for _, c := range []struct {
		name           string
		online, ignore bool
		hold           time.Duration
		max            int64
	}{
		{"online-hold", true, false, 24 * time.Hour, 1 << 19},
		{"online-hold-no-cap", true, false, 24 * time.Hour, 0},
		{"online-disabled", true, false, 0, 0},
		{"offline-cohorts", false, false, 24 * time.Hour, 0},
		{"offline-ignore-control", false, true, 24 * time.Hour, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			remoteBundleHold = c.hold
			opt := DefaultRemoteOffloadOptions()
			opt.online, opt.ignoreCohorts, opt.maxBytes = c.online, c.ignore, c.max
			if c.max > 0 {
				opt.BundleTarget = 384 << 10
			}
			ordinary := c.ignore || c.online && c.hold > 0
			observe := func(dst *[32]byte) func(string, [][]offloadMember) {
				h := sha256.New()
				return func(phase string, groups [][]offloadMember) {
					_, _ = fmt.Fprintf(h, "%s:%d\n", phase, len(groups))
					for _, g := range groups {
						_, _ = fmt.Fprintf(h, "group:%d\n", len(g))
						for _, x := range g {
							_, _ = io.WriteString(h, x.info.id)
							_, _ = io.WriteString(h, "\x00"+x.cohort+"\n")
						}
					}
					h.Sum((*dst)[:0])
				}
			}
			var proof [32]byte
			var expected ma4970Work
			wantRep, e := s.ma4970Offload(opt, 0, &expected, observe(&proof))
			mustOK(t, e)
			if c.max > 0 && wantRep.PendingPacks == 0 {
				t.Fatalf("cap control did not defer any older groups: %+v", wantRep)
			}
			if proof == ([32]byte{}) {
				t.Fatal("missing group fingerprint")
			}
			if wantRep.Packs+wantRep.HeldPacks+wantRep.PendingPacks < 12 || expected.roots < 384 || expected.lookups < 384 {
				t.Fatalf("weak real fixture: %+v %+v", wantRep, expected)
			}
			for r := 0; r < 5; r++ {
				for j := 0; j < 4; j++ {
					arm := (r + j) % 4
					mode := arm
					if mode == 3 {
						mode = 0
					}
					var out [32]byte
					var work ma4970Work
					var a, b runtime.MemStats
					hook := observe(&out)
					runtime.GC()
					runtime.ReadMemStats(&a)
					cpu := ma4970CPU(t)
					ts := time.Now()
					got, e := s.ma4970Offload(opt, mode, &work, hook)
					ns := time.Since(ts).Nanoseconds()
					cpu = ma4970CPU(t) - cpu
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if got != wantRep || out != proof {
						t.Fatalf("plan changed for mode=%d: %+v vs %+v", mode, got, wantRep)
					}
					if (!ordinary || mode == 0) && work != expected || ordinary && mode != 0 && work.lookups != 0 || ordinary && mode == 1 && work.roots != expected.roots || ordinary && mode == 2 && work.roots != 0 {
						t.Fatalf("work totals differ for mode=%d: %+v/%+v", mode, work, expected)
					}
					t.Logf("MA4970 shape=%s r=%d arm=%d roots=%d lookups=%d packs=%d bundles=%d held=%d pending=%d alloc=%d cpu_ns=%d ns=%d", c.name, r, arm, work.roots, work.lookups, got.Packs, got.Bundles, got.HeldPacks, got.PendingPacks, b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
	b4Check(t, s, want)
}
