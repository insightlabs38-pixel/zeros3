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

func TestMA3142ReleasePrune(t *testing.T) {
	root := os.Getenv("MA3142_FIXTURES")
	if root == "" {
		t.Fatal("need pinned release directory")
	}
	defer ma3113Arm.Store(0)
	var trees []map[string][]byte
	for v := 19; v <= 24; v++ {
		f := filepath.Join(root, fmt.Sprintf("curl-8.%d.0.tar.gz", v))
		trees = append(trees, ma3120Tree(t, f))
	}
	type member struct {
		path  string
		moves int
	}
	var all []member
	for p, b := range trees[0] {
		m := member{path: p}
		live := true
		prior := b
		for _, tree := range trees[1:] {
			next, ok := tree[p]
			live = live && ok
			if ok && !bytes.Equal(prior, next) {
				m.moves++
			}
			if ok {
				prior = next
			}
		}
		if live && m.moves > 0 {
			all = append(all, m)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].path < all[j].path })
	var short, long []member
	for _, m := range all {
		if m.moves > 2 {
			long = append(long, m)
		} else {
			short = append(short, m)
		}
	}
	short = short[:min(300, len(short))]
	long = long[:min(130, len(long))]
	members := append(short, long...)
	if len(members) < 128 || len(long) < 12 || len(short) < 100 {
		t.Fatal("unqualified release roster", len(short), len(long))
	}
	l := newAuthLab(t)
	for _, m := range members {
		key := "short/" + m.path
		if m.moves > 2 {
			key = "long/" + m.path
		}
		var prior []byte
		for _, tree := range trees {
			data := tree[m.path]
			if !bytes.Equal(prior, data) {
				l.put(key, data)
			}
			prior = data
		}
	}
	mustOK(t, l.s.nsConsolidate(true))
	k0, k2, k8 := 0, 2, 8
	cases := []historyPruneOptions{
		{Bucket: "b", KeepLast: &k0}, {Bucket: "b", KeepLast: &k2},
		{Bucket: "b", KeepLast: &k8}, {Bucket: "b", Prefix: "short/", KeepLast: &k2},
	}
	count := 0
	for i, query := range cases {
		ma3113Arm.Store(0)
		want, e := l.s.PlanHistoryPrune(query)
		mustOK(t, e)
		if i == 0 && want.HistoricalSelected == 0 || i == 1 && (want.HistoricalSelected == 0 || want.HistoricalSelected == want.HistoricalExamined) || i == 2 && want.HistoricalSelected != 0 {
			t.Fatal("retention fixture lacks controls", i, want.HistoricalExamined, want.HistoricalSelected)
		}
		for r, order := range [][]uint32{{0, 3, 7, 4}, {4, 7, 3, 0}, {3, 0, 4, 7}} {
			for _, a := range order {
				ma3113Arm.Store(a)
				var before, after runtime.MemStats
				var actual [4]HistoryPruneResult
				var errs [4]error
				runtime.ReadMemStats(&before)
				start := time.Now()
				for k := range actual {
					actual[k], errs[k] = l.s.PlanHistoryPrune(query)
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&after)
				for k, v := range actual {
					mustOK(t, errs[k])
					if !reflect.DeepEqual(want, v) {
						t.Fatal("release plan differs", i, a)
					}
					count++
				}
				t.Logf("MA3142_LANE lane=%d rep=%d arm=%d keys=%d examined=%d selected=%d ns=%d alloc=%d", i, r, a, want.KeysMatched, want.HistoricalExamined, want.HistoricalSelected, ns/4, (after.TotalAlloc-before.TotalAlloc)/4)
			}
		}
	}
	l.close()
	l.open()
	l.exact("MA3142 unchanged after pruning plans")
	t.Logf("MA3142 exact real release plans=%d", count)
}
