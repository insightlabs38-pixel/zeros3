package main

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestMA3634NativePruneFrames(t *testing.T) {
	useProductionLayout(t)
	defer ma3634ReuseFrames.Store(false)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			seed := df100PruneSeed(t)
			for _, fail := range []bool{false, true} {
				t.Run(fmt.Sprint(fail), func(t *testing.T) {
					type result struct {
						before, after    []byte
						versions, frames int
						saved            []int
					}
					run := func(reuse bool) result {
						t.Helper()
						ma3634ReuseFrames.Store(reuse)
						d := t.TempDir()
						copyTreeT(t, seed, d)
						s, e := openStore(d, true, false)
						mustOK(t, e)
						defer func() {
							if s != nil {
								s.Close()
							}
						}()
						opt := historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)}
						plan := mustPrunePlan(t, s, opt)
						if plan.HistoricalSelected != 180 {
							t.Fatal("invalid seeded plan")
						}
						old := testJournalFault
						injected := errors.New("temporary audit sync cut")
						calls := 0
						if fail {
							testJournalFault = func(point string, _ int) (int, error) {
								if point == faultJournalSync {
									calls++
									if calls == 2 {
										return 0, injected
									}
								}
								return 0, nil
							}
						}
						e = s.applyHistoryPrune(&plan, 3*pruneTestFrameTarget)
						testJournalFault = old
						if fail {
							if !errors.Is(e, injected) || plan.Applied || plan.JournalFrames != 1 {
								t.Fatalf("wrong failure boundary: %v frames=%d applied=%v", e, plan.JournalFrames, plan.Applied)
							}
						} else {
							mustOK(t, e)
							if !plan.Applied || plan.VersionsPruned != 180 {
								t.Fatal("prune did not converge")
							}
						}
						a := result{frames: plan.JournalFrames, versions: plan.VersionsPruned}
						mustOK(t, s.Close())
						s = nil
						a.before = journalBytes(t, d)
						s, e = openStore(d, true, false)
						mustOK(t, e)
						check := mustPrunePlan(t, s, opt)
						if fail {
							if check.HistoricalSelected >= 180 || check.HistoricalSelected == 0 {
								t.Fatal("invalid partial replay")
							}
							mustOK(t, s.applyHistoryPrune(&check, 3*pruneTestFrameTarget))
						} else if check.HistoricalSelected != 0 {
							t.Fatal("unexpected further prune work after reopen")
						}
						mustOK(t, s.Close())
						s = nil
						a.after = journalBytes(t, d)
						s, e = openStore(d, true, false)
						mustOK(t, e)
						for i := 0; i < 60; i++ {
							key := fmt.Sprintf("k/%03d", i)
							h, _, e := s.ListVersions("b", key)
							mustOK(t, e)
							_, v, e := s.GetObject("b", key)
							mustOK(t, e)
							if len(h) != 1 || !bytes.Equal(v, []byte(fmt.Sprintf("%s generation 4", key))) {
								t.Fatal("different live or retained history")
							}
							a.saved = append(a.saved, len(h))
						}
						return a
					}
					a, b := run(false), run(true)
					if !reflect.DeepEqual(a, b) {
						t.Fatalf("journal bytes, sync boundary or rows differ: frames %d/%d versions %d/%d", a.frames, b.frames, a.versions, b.versions)
					}
				})
			}
		})
	}
	t.Log("MA3634 exact: normal and controlled-failure journal bytes, native replay and final retention")
}
