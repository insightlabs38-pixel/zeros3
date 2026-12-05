package main

import "testing"

func TestMA89QueuePrice(t *testing.T) {
	for _, name := range []string{"nyc-lz4-small.parquet", "nyc-lz4-large.parquet"} {
		_, r, get := ma89Large(t, name)
		d := repPQnewDecoder(r, get, repPQLimits{Hard: true})
		var q []int64
		var sum, high, large int64
		for i, s := range r.Segs {
			if s.Comp < repPQcompHard || (s.Kind != repPQSegData && s.Kind != repPQSegDict) {
				q = q[:0]
				sum = 0
				continue
			}
			j, e := d.pagePrep(i)
			if e != nil {
				t.Fatal(e)
			}
			cost := int64(len(j.levels)) + int64(len(j.values)) + int64(len(j.rec.Cmds)) + int64(len(j.rec.Zstd)) + int64(len(j.rec.LZ4)) + s.Total
			large = max(large, cost)
			q = append(q, cost)
			sum += cost
			if len(q) > 4 {
				sum -= q[0]
				q = q[1:]
			}
			high = max(high, sum)
		}
		t.Logf("price %s largestPage=%d maxFour=%d", name, large, high)
	}
}
