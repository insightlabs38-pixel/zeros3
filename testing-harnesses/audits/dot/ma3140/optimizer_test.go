//go:build linux

package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestMA3140OptimizeBetweenSignedReads(t *testing.T) {
	g1CDCSpecific(t, "hook")
	defer ma3125Mode.Store(0)
	n := 0
	for _, form := range []string{"xd", "windowed"} {
		t.Run(form, func(t *testing.T) {
			for _, cap := range []int64{128 << 10, 16 << 20} {
				var baseline OptimizeState
				for _, mode := range []uint32{0, 1} {
					t.Run(fmt.Sprintf("cap%d/arm%d", cap, mode), func(t *testing.T) {
						ma3125Mode.Store(0)
						var l *authLab
						if form == "xd" {
							l = df42Lab(t)
						} else {
							l = df42WindowedLab(t)
						}
						var key string
						for _, k := range []string{"v2", "v1", "v0"} {
							m := l.man(k)
							sha, e := decodeHexSHA256(m.ObjectSHA256)
							mustOK(t, e)
							c := l.s.newAuthScanCtx()
							b, _, e := c.body(sha, 0, 1)
							c.close()
							mustOK(t, e)
							switch a := b.(type) {
							case *authWinBody:
								if form == "windowed" && a.wr.segmented {
									key = k
								}
							case *authDeltaBody:
								if form == "xd" {
									key = k
								}
							}
							if key != "" {
								break
							}
						}
						if key == "" {
							t.Fatal("no matching cached representation")
						}
						pc := l.s.xdprogs
						pc.purge()
						pc.mu.Lock()
						pc.budget = cap
						pc.mu.Unlock()
						obj := df0Object{key: key, raw: l.want[key]}
						var q []df0Query
						for i := range 36 {
							off := (i%12)*4096 + len(l.want[key])/3
							q = append(q, df0Query{kind: "range4", off: off, n: 4096, id: i})
						}
						df0SignedRun(t, l, obj, q, 1, false)
						before := pc.stats()
						if before.Entries == 0 {
							t.Fatal("signed foreground replay did not warm programs")
						}
						c0, b0 := authSrcStats()
						ma3125Mode.Store(mode)
						ma3125ProbeHits.Store(0)
						pol := df24NoCache(b6Policy(OptimizePolicy{}))
						pol.Apply = false
						report, e := l.s.AuthorityOptimize(t.Context(), pol)
						mustOK(t, e)
						if report.Failed != 0 || report.Applied != 0 {
							t.Fatal("invalid plan-only optimizer")
						}
						if mode == 0 {
							baseline = report.Planned
						} else if !reflect.DeepEqual(baseline, report.Planned) {
							t.Fatal("plan changed")
						}
						c1, b1 := authSrcStats()
						after := pc.stats()
						if mode == 1 && (after.Admits != before.Admits || after.Evictions != before.Evictions) {
							t.Fatal("probe-only plan inserted or evicted programs")
						}
						probed := ma3125ProbeHits.Load()
						df0SignedRun(t, l, obj, q, 1, false)
						end := pc.stats()
						t.Logf("MA3140_LANE form=%s cap=%d arm=%d sources=%d source_bytes=%d plan_admits=%d plan_evictions=%d plan_probe_hits=%d fg_after_hits=%d fg_after_first=%d", form, cap, mode, c1-c0, b1-b0, after.Admits-before.Admits, after.Evictions-before.Evictions, probed, end.Hits-after.Hits, end.First-after.First)
						n += 2 * len(q)
					})
				}
			}
		})
	}
	t.Logf("MA3140 exact signed foreground ranges=%d", n)
}
