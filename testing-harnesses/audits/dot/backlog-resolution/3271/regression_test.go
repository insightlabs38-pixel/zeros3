package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash/crc32"
	"math"
	"testing"
)

func TestBacklogNativeParquetDeltaIndex3271(t *testing.T) {
	for _, c := range []struct {
		first, step int64
		sha         string
	}{{-200, 3, "fa8ce8f90753775a762786ad1b7765a480eb9e45a3c188a9bb380c4f8acc95e3"}, {100000000, -5, "89e696b9107e78e2fc82bf91d0e716d50300f6660ef9095e0ad2b41d0859c303"}} {
		const n = 10000003
		b, k, e := indexFile3271(c.first, c.step, n)
		if e != nil || k != 10 || len(b) != 12689 || fmt.Sprintf("%x", sha256.Sum256(b)) != c.sha {
			t.Fatal("actual external golden wire", e, len(b), k, fmt.Sprintf("%x", sha256.Sum256(b)))
		}
		r := bytes.NewReader(b)
		f, e := repPQOpen(r, int64(len(b)), repPQLimits{})
		if e != nil {
			t.Fatal(e)
		}
		count := int64(0)
		e = f.Pages(r, &f.RowGroups[0].Chunks[0], func(p *repPQPage, _ []byte) error {
			body, e := repPQReadPayload(r, p)
			if e != nil {
				return e
			}
			if !p.HasCRC || uint32(p.CRC) != crc32.ChecksumIEEE(body) {
				return fmt.Errorf("page crc")
			}
			used, e := pqDeltas(body, int(p.NumValues), false, func(x int64) error {
				want, _ := indexAt3271(c.first, c.step, uint64(count))
				if x != want {
					return fmt.Errorf("value %d: %d != %d", count, x, want)
				}
				count++
				return nil
			})
			if e != nil || used != len(body) {
				return fmt.Errorf("delta exact consumption %d/%d: %w", used, len(body), e)
			}
			return nil
		})
		if e != nil || count != n {
			t.Fatal("actual native delta row count", count, e)
		}
		t.Logf("actual external exact DELTA index %d rows step=%d file=%d native decoded=%d", n, c.step, len(b), count)
	}
	for _, c := range []struct {
		first, step int64
		k           uint64
		want        int64
		ok          bool
	}{
		{math.MinInt64, math.MaxInt64, 2, math.MaxInt64 - 1, true},
		{math.MaxInt64, math.MinInt64, 1, -1, true},
		{math.MinInt64, -1, 1, 0, false},
		{math.MaxInt64, 1, 1, 0, false},
		{0, math.MinInt64, 2, 0, false},
	} {
		got, ok := indexAt3271(c.first, c.step, c.k)
		if ok != c.ok || ok && got != c.want {
			t.Fatal("arithmetic range", c, got, ok)
		}
	}
}
