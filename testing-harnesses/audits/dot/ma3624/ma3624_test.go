package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma3624Payload(t *testing.T, n int, legacy, wrap bool) ([]byte, *nsGen, time.Time) {
	t.Helper()
	base := time.Unix(1760000000, 0).UTC()
	zone := time.FixedZone("legacy", -5*3600)
	list := make([]*historyVersionEntry, n)
	for i := range list {
		id := fmt.Sprintf("%08x-7cb1-7b86-ba63-%012x", i, i*7)
		name, etag, at := id, fmt.Sprintf("%032x", i), base.Add(time.Duration(i-n/2)*time.Second)
		if i%3 == 0 {
			name = fmt.Sprintf("%08x-85c3-7094-86a0-%012x", i, i*13)
		}
		if legacy && i%7 == 0 {
			at = at.In(zone)
			name = fmt.Sprintf("legacy#%d", i)
			id = fmt.Sprintf("root%d", i)
			etag = fmt.Sprintf("weak-%d", i)
		}
		if i > n/3 && i%31 == 0 {
			at = base.Add(-time.Second)
		}
		v := &historyVersionEntry{versionID: name, manifestUUID: id, etag: etag, reason: historyReasonOverwritten, size: int64(472 * i), contentType: "application/std", seq: uint64(i + 4), archivedAt: at}
		v.manifestSHA256[0] = byte(i)
		if i%11 == 0 {
			v.reason = historyReasonDeleted
		}
		list[i] = v
	}
	if wrap && n > 8 {
		list[3].seq, list[5].seq = list[5].seq, list[3].seq
	}
	d := newNSDict(nil)
	p, e := d.appendHistory(nil, list)
	mustOK(t, e)
	return p, &nsGen{strs: d.strs}, base
}
func TestMA3624Formats(t *testing.T) {
	for _, n := range []int{1, 11, 513} {
		for _, legacy := range []bool{false, true} {
			for _, wrap := range []bool{false, true} {
				p, g, at := ma3624Payload(t, n, legacy, wrap)
				keep := n / 3
				parity := func(b []byte) {
					stock, ct, e := ma3624StockHistory(g, b, "b", "key", &keep, &at)
					trial, ct2, e2 := ma3624ProjectHistory(g, b, "b", "key", &keep, &at)
					if fmt.Sprint(e) != fmt.Sprint(e2) || ct != ct2 || !reflect.DeepEqual(stock, trial) {
						t.Fatal("projected order, receipts, count, or validation error differs")
					}
				}
				parity(p)
				for _, k := range []int{0, 1, len(p) / 2, len(p) - 1} {
					parity(p[:k])
				}
				parity(append(append([]byte(nil), p...), 0))
			}
		}
	}
	t.Log("MA3624 exact: packed/legacy identities and times, sequence-wrap fallback, and truncated row validation")
}
func TestMA3624Pricing(t *testing.T) {
	for _, n := range []int{1024, 65536} {
		p, g, at := ma3624Payload(t, n, true, false)
		for _, shape := range []string{"count-mostly-protected", "half-by-date", "all-protected"} {
			t.Run(fmt.Sprintf("%d-%s", n, shape), func(t *testing.T) {
				keep := n - n/127
				var cutoff *time.Time
				if shape == "half-by-date" {
					cutoff = &at
					keep = 0
				}
				if shape == "all-protected" {
					keep = n
				}
				expected, total, e := ma3624StockHistory(g, p, "bucket", "prefix/key", &keep, cutoff)
				mustOK(t, e)
				rounds := 5
				if os.Getenv("MA3624_RACE") == "1" {
					rounds = 1
				}
				for r := 0; r < rounds; r++ {
					seq := []int{0, 1, 2}
					if r%2 != 0 {
						seq = []int{2, 1, 0}
					}
					for _, m := range seq {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						var got []historyPruneVersion
						var k int
						if m == 1 {
							got, k, e = ma3624ProjectHistory(g, p, "bucket", "prefix/key", &keep, cutoff)
						} else {
							got, k, e = ma3624StockHistory(g, p, "bucket", "prefix/key", &keep, cutoff)
						}
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						if k != total || !reflect.DeepEqual(got, expected) {
							t.Fatal("not the same plan rows")
						}
						t.Logf("MA3624 price n=%d shape=%s r=%d mode=%d ns=%d alloc=%d count=%d", n, shape, r, m, ns, b.TotalAlloc-a.TotalAlloc, len(got))
					}
				}
			})
		}
	}
	t.Log("MA3624 exact: binary generation projections equal the stock selected facts")
}
