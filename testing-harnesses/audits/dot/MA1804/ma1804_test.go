package main

import (
	"crypto/sha256"
	"encoding/binary"
	"runtime"
	"testing"
	"time"
)

func TestMA1804CompactCondemnProjection(t *testing.T) {
	for _, n := range []int{4096, 32768} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.newPackBuilder(tierHot, nil, n)
		if e != nil {
			t.Fatal(e)
		}
		for i := range n {
			p := binary.LittleEndian.AppendUint64(make([]byte, 64), uint64(i))
			b.Add(sha256.Sum256(p), p)
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.publishPack(tierHot, path, entries)
		if e != nil {
			t.Fatal(e)
		}
		for _, perc := range []int{5, 50, 95} {
			current := &liveSet{chunks: newDigestTable(n), manifests: newDigestTable(0)}
			var expected []compactCandidate
			for i, en := range entries {
				if i%100 >= perc {
					current.chunks.put(en.sha, 0)
				} else {
					expected = append(expected, compactCandidate{sum: en.sha, size: int64(en.logical)})
				}
			}
			for pair := range 5 {
				for step := range 2 {
					arm := (pair + step) % 2
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					const rounds = 7
					var ns int64
					for range rounds {
						start := time.Now()
						if arm == 0 {
							_, rows, e := loadPackFile(p.path)
							if e != nil {
								t.Fatal(e)
							}
							seen := 0
							for _, r := range rows {
								if !current.has(r.sha) {
									if seen >= len(expected) || r.sha != expected[seen].sum || int64(r.logical) != expected[seen].size {
										t.Fatal("old projection differs")
									}
									seen++
								}
							}
							if seen != len(expected) {
								t.Fatal("old count differs")
							}
						} else {
							rows, e := ma1804CondemnRows(p.path, current)
							if e != nil {
								t.Fatal(e)
							}
							if len(rows.dead) != len(expected) {
								t.Fatal("row count differs")
							}
							for j, r := range rows.dead {
								if rows.sums[r.row] != expected[j].sum || int64(r.logical) != expected[j].size {
									t.Fatal("projected bytes/order differ")
								}
							}
						}
						ns += time.Since(start).Nanoseconds()
					}
					runtime.ReadMemStats(&b)
					t.Logf("MA1804 row n=%d dead=%d pair=%d arm=%d ns_op=%d alloc_op=%d allocs_op=%d", n, perc, pair, arm, ns/rounds, (b.TotalAlloc-a.TotalAlloc)/rounds, (b.Mallocs-a.Mallocs)/rounds)
				}
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
