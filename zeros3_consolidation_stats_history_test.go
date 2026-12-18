package main

import (
	"fmt"
	"testing"
	"time"
)

func TestConsolidationStatsRawHistoryTotalsMatchDecoder(t *testing.T) {
	for n := 1; n <= 32; n++ {
		rows := make([]*historyVersionEntry, 0, n)
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("12345678-1234-4321-8765-%012x", i)
			v, tag := id, "0123456789abcdef0123456789abcdef"
			ts := time.Unix(int64(i-18), 42123).UTC()
			if i%3 == 1 {
				ts, id, tag = ts.In(time.FixedZone("legacy", 3600)), fmt.Sprintf("legacy-%d", i), "quoted legacy"
			}
			if i%4 == 2 {
				v = fmt.Sprintf("archived version %d", i)
			}
			rows = append(rows, &historyVersionEntry{seq: uint64(i + 1), manifestUUID: id, versionID: v, etag: tag,
				archivedAt: ts, size: int64(i * i), reason: "replaced", contentType: "text/plain"})
		}
		d := newNSDict(nil)
		payload, err := d.appendHistory(nil, rows)
		mustOK(t, err)
		g := nsGen{strs: d.strs}
		full, err := g.decodeHistory(payload)
		mustOK(t, err)
		var want int64
		for _, v := range full {
			want += v.size
		}
		count, sum, ok := statsEncodedHistoryTotals(payload, d.strs)
		if !ok || count != int64(len(full)) || sum != want {
			t.Fatalf("raw totals got %d/%d/%t for %d/%d", count, sum, ok, len(full), want)
		}
		if _, _, ok := statsEncodedHistoryTotals(payload[:len(payload)-1], d.strs); ok {
			t.Fatal("truncated value was not sent back to the full decoder")
		}
	}
}
