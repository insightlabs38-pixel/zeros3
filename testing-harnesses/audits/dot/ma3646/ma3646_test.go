package main

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

func ma3646OriginalApply(t *testing.T, s *Store, plan *HistoryPruneResult, target int) error {
	t.Helper()
	frames, e := buildPruneFrames(plan.Versions, target)
	if e != nil {
		return e
	}
	if e = s.ensureStoreFormat(storeFormatVersionHistoryPrune); e != nil {
		return e
	}
	for _, payload := range frames {
		p, e := parsePruneHistoryPayload(payload)
		if e != nil {
			return e
		}
		if e = s.applyPruneFrame(plan, p, payload); e != nil {
			return e
		}
		plan.JournalFrames++
	}
	plan.Applied = true
	return nil
}
func TestMA3646LargeNativeFrames(t *testing.T) {
	useProductionLayout(t)
	const keyCount = 128
	keys := make([]string, keyCount)
	for i := range keys {
		keys[i] = fmt.Sprintf("k/%04d", i)
	}
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			base, source := pruneFixture(t, keys, 66)
			mustOK(t, source.Close())
			for _, fault := range []bool{false, true} {
				t.Run(fmt.Sprint(fault), func(t *testing.T) {
					measure := func(candidate bool) (first, last []byte) {
						d := t.TempDir()
						copyTreeT(t, base, d)
						s, e := openStore(d, true, false)
						mustOK(t, e)
						defer func() {
							if s != nil {
								s.Close()
							}
						}()
						opt := historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)}
						p := mustPrunePlan(t, s, opt)
						if len(p.Versions) != 8320 {
							t.Fatal("clean large guard not exercised")
						}
						inject := errors.New("controlled clean prune sync cut")
						hooks := testJournalFault
						if fault {
							seen := 0
							testJournalFault = func(point string, _ int) (int, error) {
								if point == faultJournalSync {
									seen++
									if seen == 2 {
										return 0, inject
									}
								}
								return 0, nil
							}
						}
						const target = 64 << 10
						if candidate {
							e = s.applyHistoryPrune(&p, target)
						} else {
							e = ma3646OriginalApply(t, s, &p, target)
						}
						testJournalFault = hooks
						if fault {
							if !errors.Is(e, inject) || p.Applied || p.JournalFrames != 1 {
								t.Fatalf("large failure boundary: %v %d", e, p.JournalFrames)
							}
						} else {
							mustOK(t, e)
							if p.VersionsPruned != 8320 || p.JournalFrames < 2 {
								t.Fatal("wrong complete prune receipt")
							}
						}
						mustOK(t, s.Close())
						s = nil
						first = journalBytes(t, d)
						s, e = openStore(d, true, false)
						mustOK(t, e)
						pending := mustPrunePlan(t, s, opt)
						if fault {
							if pending.HistoricalSelected == 0 || pending.HistoricalSelected >= 8320 {
								t.Fatal("partial durable prefix diverged")
							}
							if candidate {
								e = s.applyHistoryPrune(&pending, target)
							} else {
								e = ma3646OriginalApply(t, s, &pending, target)
							}
							mustOK(t, e)
						} else if pending.HistoricalSelected != 0 {
							t.Fatal("idempotent plan after reopen differs")
						}
						mustOK(t, s.Close())
						s = nil
						last = journalBytes(t, d)
						s, e = openStore(d, true, false)
						mustOK(t, e)
						for _, k := range keys {
							h, _, e := s.ListVersions("b", k)
							mustOK(t, e)
							_, b, e := s.GetObject("b", k)
							mustOK(t, e)
							if len(h) != 1 || string(b) != fmt.Sprintf("%s generation 66", k) {
								t.Fatal("expected durable current and retained generation")
							}
						}
						return
					}
					a, b := measure(false)
					c, d := measure(true)
					if !bytes.Equal(a, c) || !bytes.Equal(b, d) {
						t.Fatal("large sealed journal prefix or replay bytes differ")
					}
				})
			}
		})
	}
	t.Log("MA3646 exact: 8320 selected versions, two layouts and real retained journal bytes with bounded scratch")
}
