package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestMA2664PrefetchRetainsDemandPagesUnderBudget(t *testing.T) {
	const page = int64(16 << 10)
	oldPage, oldCache, oldGap, oldAdaptive, oldAhead := remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive, remoteReadahead
	remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive, remoteReadahead = page, 8*page, 3*page, false, false
	t.Cleanup(func() {
		remotePageBytes, remoteCacheBytes, remoteGapBytes, remoteAdaptive, remoteReadahead = oldPage, oldCache, oldGap, oldAdaptive, oldAhead
	})
	for _, lane := range []struct {
		name                         string
		spans                        [][2]int64
		pages                        []int64
		old, new, oldBytes, newBytes int64
	}{
		{"collapsing_sparse", [][2]int64{{5*page + 7, 5*page + 19}, {7, 19}, {3*page + 7, 3*page + 19}}, []int64{0, 3, 5}, 0, 3, 0, 3 * page},
		{"useful_join", [][2]int64{{7, 19}, {2*page + 7, 2*page + 19}}, []int64{0, 2}, 1, 1, 3 * page, 3 * page},
		{"later_small_group", [][2]int64{{0, 5 * page}, {13*page + 4, 13*page + 20}}, []int64{0, 13}, 0, 1, 0, page},
		{"adjacent_tail", [][2]int64{{14*page + 7, 15*page + 19}, {15*page + 4, 15*page + 21}}, []int64{14, 15}, 1, 1, page + 21, page + 21},
	} {
		t.Run(lane.name, func(t *testing.T) {
			rs, origin := df88RemoteStore(t, int(15*page+21), "")
			rs.prefetch(df88Key, int64(len(origin.data)), slices.Clone(lane.spans))
			rs.fills.settle()
			got, wire := origin.gets.Load(), rs.stats.GetBytes.Load()
			expect, expectBytes := lane.new, lane.newBytes
			if os.Getenv("MA2664_ARM") == "stock" {
				expect, expectBytes = lane.old, lane.oldBytes
			}
			if got != expect || wire != expectBytes {
				t.Fatalf("prefetch requests/bytes: %d/%d want %d/%d", got, wire, expect, expectBytes)
			}
			requestsBefore := origin.gets.Load()
			for _, pg := range lane.pages {
				start := pg * page
				stop := min(start+page, int64(len(origin.data)))
				dst := make([]byte, stop-start)
				mustOK(t, rs.readAt(df88Key, int64(len(origin.data)), dst, start, true))
				if !bytes.Equal(dst, origin.data[start:stop]) {
					t.Fatal("demand returned wrong bytes")
				}
			}
			demand := origin.gets.Load() - requestsBefore
			t.Logf("MA2664 lane=%s arm=%s prefetch_gets=%d prefetch_bytes=%d demand_gets=%d total_gets=%d total_bytes=%d",
				lane.name, os.Getenv("MA2664_ARM"), got, wire, demand, origin.gets.Load(), rs.stats.GetBytes.Load())
			df88Quiet(t, rs)
		})
	}
}
