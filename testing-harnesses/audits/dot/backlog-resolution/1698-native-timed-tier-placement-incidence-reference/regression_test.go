package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

type live1698 struct {
	scope       rootScope
	bucket, key string
	chunks      []string
	born        int
}
type share1698 struct {
	n  uint32
	hw tierHW
}

func TestBacklogNativeTimedTierProjection1698(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	const keys = 384
	for _, bucket := range []string{"left", "right"} {
		ok(s.CreateBucket(bucket))
		ok(s.KeepVersions(bucket))
	}
	for phase := range 3 {
		for i := range keys {
			bucket := []string{"left", "right"}[i%2]
			key := fmt.Sprintf("group/%02d/file-%04d", i%8, i)
			off := ((i*7 + phase*(1+i%3)) % 96) * (64 << 10)
			_, e = s.PutObject(bucket, key, source[off:off+(64<<10)], "", nil)
			ok(e)
		}
		for _, bucket := range []string{"left", "right"} {
			_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: bucket}, s.publishSnapshotData)
			ok(e)
		}
	}
	var roots []live1698
	var scopes [numScopes]int
	_, e = s.reachabilityScan(false, func(sc rootScope, bucket, key string, chunks []chunkRef) {
		// actual root incidence; synthetic assigned age, not provider lifecycle.
		// Same repeated body can carry different root ages and must not be merged.
		r := live1698{scope: sc, bucket: bucket, key: key}
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d/%s/%s/%d", sc, bucket, key, len(roots))))
		r.born = -int(binary.LittleEndian.Uint32(sum[:4]) % 90)
		for _, c := range chunks {
			r.chunks = append(r.chunks, c.SHA256)
		}
		roots = append(roots, r)
		scopes[sc]++
	})
	ok(e)
	if scopes[scopeCurrent] != keys || scopes[scopeHistory] < keys || scopes[scopeSnapshot] < keys {
		t.Fatal("actual native root incidence", scopes)
	}
	thresholds := func(r live1698, epoch int) (hot, warm int) {
		hot, warm = 14+epoch*5, 60+epoch*7
		if r.scope == scopeHistory || r.scope == scopeSnapshot {
			hot /= 2
			warm -= 14
		}
		return
	}
	wantTier := func(r live1698, day, epoch int) tier {
		age := day - r.born
		hot, warm := thresholds(r, epoch)
		if age < hot {
			return tierHot
		}
		if age < warm {
			return tierWarm
		}
		return tierCold
	}
	full := func(day, epoch int) map[string]share1698 {
		out := map[string]share1698{}
		for _, r := range roots {
			tr := wantTier(r, day, epoch)
			for _, k := range r.chunks {
				v := out[k]
				hw, yes := v.hw.add(v.n, tierOne(tr, 1))
				if !yes {
					t.Fatal("oracle shares")
				}
				v.n++
				v.hw = hw
				out[k] = v
			}
		}
		return out
	}
	type event struct {
		day, i   int
		old, new tier
	}
	build := func(day, epoch int) (map[string]share1698, []event, map[string]tier) {
		shares := full(day, epoch)
		effective := make(map[string]tier, len(shares))
		for k, v := range shares {
			effective[k] = v.hw.at()
		}
		var events []event
		for i, r := range roots {
			old := wantTier(r, day, epoch)
			hot, warm := thresholds(r, epoch)
			for _, d := range []int{r.born + hot, r.born + warm} {
				if d <= day {
					continue
				}
				n := wantTier(r, d, epoch)
				if n != old {
					events = append(events, event{d, i, old, n})
					old = n
				}
			}
		}
		slices.SortFunc(events, func(a, b event) int {
			if a.day != b.day {
				return a.day - b.day
			}
			return a.i - b.i
		})
		return shares, events, effective
	}
	var fullNS, deltaNS int64
	var visits, changes, incidences, tiersChanged, rebuilds int
	for _, epoch := range []int{0, 1} {
		begin := time.Now()
		shares, events, effective := build(0, epoch)
		deltaNS += time.Since(begin).Nanoseconds()
		at := 0
		prior := 0
		for _, day := range append(slices.Collect(func(yield func(int) bool) {
			for i := 0; i <= 120; i++ {
				if !yield(i) {
					return
				}
			}
		}), 20, 40, 120) {
			start := time.Now()
			if day < prior {
				shares, events, effective = build(day, epoch)
				at = 0
				rebuilds++
			}
			for at < len(events) && events[at].day <= day {
				ev := events[at]
				at++
				changes++
				r := roots[ev.i]
				delta := tierOne(ev.old, -1)
				delta[ev.new]++
				for _, k := range r.chunks {
					v := shares[k]
					old := v.hw.at()
					hw, yes := v.hw.add(v.n, delta)
					if !yes {
						t.Fatal("delta shares", ev, k)
					}
					v.hw = hw
					shares[k] = v
					incidences++
					if old != hw.at() {
						effective[k] = hw.at()
						tiersChanged++
					}
				}
			}
			deltaNS += time.Since(start).Nanoseconds()
			start = time.Now()
			want := full(day, epoch)
			fullNS += time.Since(start).Nanoseconds()
			visits += len(roots)
			if len(want) != len(shares) || len(want) != len(effective) {
				t.Fatal("inventory")
			}
			for k, v := range want {
				if shares[k] != v || effective[k] != v.hw.at() {
					t.Fatal("exact tier/share", day, epoch, k)
				}
			}
			prior = day
		}
	}
	t.Logf("timed1698 scopes=%v roots=%d full_visits=%d due_events=%d touched_incidence=%d tier_changes=%d rollback_rebuilds=%d full_ns=%d delta_ns=%d", scopes, len(roots), visits, changes, incidences, tiersChanged, rebuilds, fullNS, deltaNS)
	// Current data and actual native source graph untouched.
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
