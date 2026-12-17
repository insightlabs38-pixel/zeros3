package main

import (
	"context"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA4978DeadOnlyLateReuseCanStage(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, tc := range []struct {
		name string
		cap  int64
	}{{"tight", 256}, {"roomy", 0}} {
		t.Run(tc.name, func(t *testing.T) {
			old := b4FixturePackBytes
			b4FixturePackBytes = 48 << 10
			dir, want := func() (string, map[string][]byte) {
				defer func() { b4FixturePackBytes = old }()
				return b4Fixture(t, 36, 8<<10)
			}()
			s := b4OpenMaint(t, dir)
			defer s.Close()
			byPack := map[int32][]string{}
			for _, key := range slices.Sorted(maps.Keys(want)) {
				sums := fb03Chunks(t, s, "b", key)
				if len(sums) != 1 {
					t.Fatalf("ordinary test body %q has %d chunks", key, len(sums))
				}
				loc, ok := s.packLookup(sums[0])
				if !ok {
					t.Fatalf("%q never entered a pack", key)
				}
				byPack[loc.pack] = append(byPack[loc.pack], key)
			}
			var keys []string
			var oldPack packInfo
			for _, i := range slices.Sorted(maps.Keys(byPack)) {
				if len(byPack[i]) > 1 {
					oldPack = s.packSnap().packs[i]
					keys = byPack[i]
					break
				}
			}
			if len(keys) < 2 {
				t.Fatal("no candidate fully dead pack")
			}
			body := want[keys[0]]
			for _, k := range keys {
				mustOK(t, s.DeleteObject("b", k))
				delete(want, k)
			}
			b4Prune(t, s)
			// The stock B4 hook runs after the reconciled journal endpoint was
			// captured and before packs are condemned. It is an ordinary writer.
			var once sync.Once
			var wrote bool
			var writeErr error
			testHook = func(p string) {
				if p == hookMaintReconciled {
					once.Do(func() {
						_, writeErr = s.PutObject("b", "revived", body, "application/octet-stream", nil)
						wrote = true
					})
				}
			}
			defer func() { testHook = nil }()
			time.Sleep(10 * time.Millisecond)
			opt := b4Opts()
			opt.Repack, opt.RecompressRaw, opt.Placement = false, false, false
			opt.MaxStageBytes = tc.cap
			rep, e := s.maintainOnline(context.Background(), opt)
			testHook = nil
			mustOK(t, e)
			if !wrote {
				t.Fatal("writer hook not exercised")
			}
			mustOK(t, writeErr)
			if rep.CandidatePacks == 0 {
				t.Fatalf("dead pack was not selected: %+v", rep)
			}
			_, exists := os.Stat(oldPack.path)
			if tc.cap > 0 {
				if !strings.Contains(rep.Deferred, "staging byte budget") || exists != nil || rep.PacksRetired != 0 {
					t.Fatalf("late reuse did not meet explicit stage ceiling without retiring source: stat=%v rep=%+v", exists, rep)
				}
			} else if rep.Deferred != "" || !os.IsNotExist(exists) || rep.LateRecords < 1 || rep.PacksRetired != 1 {
				t.Fatalf("roomy late carry not distinguished from the cap: stat=%v rep=%+v", exists, rep)
			}
			want["revived"] = body
			b4Check(t, s, want)
			t.Logf("MA4978 mode=%s cap=%d candidates=%d retired=%d late=%d deferral=%q exact=%d", tc.name, tc.cap, rep.CandidatePacks, rep.PacksRetired, rep.LateRecords, rep.Deferred, len(want))
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}
