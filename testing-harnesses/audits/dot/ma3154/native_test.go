package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestMA3154ProtectedDecoder(t *testing.T) {
	times := []time.Time{
		time.Unix(-99, 0).UTC(), time.Unix(1_000_000, 11).UTC(),
		time.Unix(100_000, 37).In(time.FixedZone("stored", 5*3600+30*60)),
	}
	for i, stamp := range times {
		d := newNSDict(nil)
		row := []*historyVersionEntry{
			{seq: 29, archivedAt: stamp, reason: "test", contentType: "application/octet-stream", manifestUUID: "normal", versionID: "different", etag: "ordinary", size: int64(8 + i)},
			{seq: 45, archivedAt: stamp.Add(time.Second), reason: "old", contentType: "application/octet-stream", manifestUUID: "98ce7b1e-9138-5073-ad25-bda09dc2dcac", versionID: "98ce7b1e-9138-5073-ad25-bda09dc2dcac", etag: "dfb34ae758e627defdd963e41d94a0f9", size: 17},
		}
		data, err := d.appendHistory(nil, row)
		mustOK(t, err)
		gen := nsGen{strs: d.strs}
		if got, err := gen.decodeHistory(data); err != nil || len(got) != 2 {
			t.Fatalf("broken owner encoding: %v", err)
		}
		var storage [36]byte
		if n, _, yes := countProtectedHistory(data, d.strs, storage[:0], 2); !yes || n != 2 {
			t.Fatal("matching protection did not recognize the valid row")
		}
		for _, keep := range []int{-1, 0, 1} {
			if _, _, yes := countProtectedHistory(data, d.strs, storage[:0], keep); yes {
				t.Fatal("protected more history than requested")
			}
		}
		for n := 0; n < len(data); n++ {
			prefix := data[:n]
			if _, err := gen.decodeHistory(prefix); err == nil {
				t.Fatal("expected incomplete local row")
			}
			if _, _, yes := countProtectedHistory(prefix, d.strs, storage[:0], 2); yes {
				t.Fatal("incomplete row bypassed the original decoder")
			}
		}
	}
	t.Log("MA3154 protected decoder controls=3")
}

func TestMA3154RealPrunePlans(t *testing.T) {
	root := os.Getenv("MA3154_FIXTURES")
	if root == "" {
		t.Fatal("pinned archive fixture required")
	}
	var trees []map[string][]byte
	for v := 19; v <= 24; v++ {
		trees = append(trees, ma3120Tree(t, filepath.Join(root, fmt.Sprintf("curl-8.%d.0.tar.gz", v))))
	}
	keys := make([]string, 0, len(trees[0]))
	for path := range trees[0] {
		keys = append(keys, path)
	}
	sort.Strings(keys)
	lab := newAuthLab(t)
	budget := [2]int{96, 48}
	for _, key := range keys {
		var changed [][]byte
		complete := true
		for _, tr := range trees {
			value, ok := tr[key]
			if !ok {
				complete = false
				break
			}
			if len(changed) == 0 || !bytes.Equal(changed[len(changed)-1], value) {
				changed = append(changed, value)
			}
		}
		if !complete || len(changed) < 2 {
			continue
		}
		group := 0
		if len(changed) >= 4 {
			group = 1
		}
		if budget[group] == 0 {
			continue
		}
		budget[group]--
		for _, body := range changed {
			lab.put(fmt.Sprintf("group-%d/%s", group, key), body)
		}
	}
	if budget != [2]int{} {
		t.Fatalf("release strata not filled: %v", budget)
	}
	mustOK(t, lab.s.nsConsolidate(true))
	keep0, keep1, keep9 := 0, 1, 9
	cases := []historyPruneOptions{
		{Bucket: "b", KeepLast: &keep0},
		{Bucket: "b", KeepLast: &keep1},
		{Bucket: "b", KeepLast: &keep9},
		{Bucket: "b", Prefix: "group-0/", KeepLast: &keep1, OlderThan: time.Nanosecond, Now: time.Now().UTC().Add(time.Hour)},
		{Bucket: "b", Key: "absent", KeepLast: &keep9},
		{Bucket: "b", KeepLast: &keep0, OlderThan: 24 * time.Hour, Now: time.Now().UTC()},
	}
	n := 0
	for ix, opts := range cases {
		want, err := lab.s.ma3154StockPlan(opts)
		mustOK(t, err)
		if ix == 0 && want.HistoricalSelected == 0 || ix == 1 && (want.HistoricalSelected == 0 || want.HistoricalSelected == want.HistoricalExamined) || ix == 2 && want.HistoricalSelected != 0 {
			t.Fatal("unexercised prune fixture")
		}
		for rep, order := range [3][3]int{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}} {
			var delta [3]uint64
			for _, a := range order {
				var got [6]HistoryPruneResult
				var errs [6]error
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				for j := range got {
					if a == 1 {
						got[j], errs[j] = lab.s.PlanHistoryPrune(opts)
					} else {
						got[j], errs[j] = lab.s.ma3154StockPlan(opts)
					}
				}
				runtime.ReadMemStats(&after)
				for j, item := range got {
					mustOK(t, errs[j])
					if !reflect.DeepEqual(item, want) {
						t.Fatalf("plan differs lane=%d rep=%d arm=%d", ix, rep, a)
					}
					n++
				}
				delta[a] = (after.TotalAlloc - before.TotalAlloc) / uint64(len(got))
			}
			t.Logf("MA3154_LANE lane=%d rep=%d examined=%d selected=%d stock=%d candidate=%d reference=%d", ix, rep, want.HistoricalExamined, want.HistoricalSelected, delta[0], delta[1], delta[2])
		}
	}
	lab.close()
	lab.open()
	lab.exact("MA3154 release history and objects unchanged after planning")
	t.Logf("MA3154 exact release plans=%d", n)
}
