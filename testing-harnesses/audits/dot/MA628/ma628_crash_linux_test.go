package main

import (
	"os"
	"testing"
)

func TestMA628SecondGroupCutpoint(t *testing.T) {
	seed := os.Getenv("LR302_SEED")
	if seed == "" {
		t.Skip("owned loose-origin seed required")
	}
	for _, point := range []string{hookRebalancePublished, hookBeforePackDelete, hookPackAfterDirSync} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(seed)))
			calls, deletedGroups := 0, 0
			withTestHook(t, func(p string) {
				if p == hookPackDeleted {
					deletedGroups++
				}
				if p == point && deletedGroups == 1 {
					calls++
					panic(simulatedCrash{point: point})
				}
			})
			opt := rebalanceOptions{Apply: true, TargetBytes: 64 << 10}
			runExpectingSimulatedCrash(t, func() { _, _ = tierRebalance(dir, opt) })
			testHook = nil
			if calls != 1 || deletedGroups != 1 {
				t.Fatalf("cut did not follow exactly one full rewrite group: cuts=%d groups=%d", calls, deletedGroups)
			}
			tierCheckFixture(t, dir)
			_, e := tierRebalance(dir, opt)
			mustOK(t, e)
			tierCheckFixture(t, dir)
			tierAssertConverged(t, dir)
		})
	}
}
