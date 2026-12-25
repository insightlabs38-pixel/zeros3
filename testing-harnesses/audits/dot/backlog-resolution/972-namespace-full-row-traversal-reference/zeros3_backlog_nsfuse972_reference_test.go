package main

import (
	"bytes"
	"encoding/binary"
	"maps"
	"runtime"
	"testing"
	"time"
)

// Test-only healthy page structure/payload traversal. Replicate the complete
// existing validation checks, retaining structural-before-payload error
// precedence. No alternate production reader or acceptance rule.
func nsFuse972(b, first, next []byte, hist bool, strs []string, scratch *[]byte, buckets map[string]int) (int, error) {
	p, err := nsParsePage(b)
	if err != nil {
		return 0, err
	}
	want := uint64(binary.LittleEndian.Uint32(b[len(b)-8:]))
	nr := len(p.restarts) / 4
	var key, prev, payload []byte
	var payloadErr error
	rows, decoded := 0, 0
	for pos := 0; pos < len(p.rows); rows++ {
		if rows%nsRestartEvery == 0 {
			if r := rows / nsRestartEvery; r >= nr || p.restart(r) != pos {
				return 0, errNSCorrupt
			}
			if shared, n := binary.Uvarint(p.rows[pos:]); n < 1 || shared != 0 {
				return 0, errNSCorrupt
			}
			key = key[:0]
		}
		if pos, key, payload, err = p.row(pos, key); err != nil {
			return 0, err
		}
		sep := bytes.IndexByte(key, 0)
		if sep < 0 || (rows == 0 && !bytes.Equal(key, first)) || (rows > 0 && bytes.Compare(prev, key) >= 0) {
			return 0, errNSCorrupt
		}
		prev = append(prev[:0], key...)
		if payloadErr == nil {
			if hist {
				*scratch, payloadErr = historyRoots(payload, *scratch, strs, func([]byte, [32]byte) {})
			} else {
				*scratch, _, payloadErr = objectRoot(payload, (*scratch)[:0], strs)
				buckets[string(key[:sep])]++
			}
			if payloadErr == nil {
				decoded++
			}
		}
	}
	if rows == 0 || uint64(rows) != want || nr != (rows+nsRestartEvery-1)/nsRestartEvery || (next != nil && bytes.Compare(prev, next) >= 0) {
		return 0, errNSCorrupt
	}
	if payloadErr != nil {
		return decoded, payloadErr
	}
	return rows, nil
}

func measureNSFuse972(t *testing.T, g *nsGen) {
	obj, hist := g.tables()
	for _, tab := range []*nsTable{obj, hist} {
		if tab.pages() == 0 {
			t.Logf("empty hist=%t", tab.hist)
			continue
		}
		pages := make([][]byte, tab.pages())
		var total int64
		for i := range pages {
			p, e := tab.readPage(i, nil)
			if e != nil {
				t.Fatal(e)
			}
			pages[i] = p
			total += int64(len(p))
		}
		wanted := map[string]int{}
		n0 := 0
		for _, p := range pages {
			var scratch []byte
			n, e := nsCheckRows(p, tab.hist, g.strs, &scratch, wanted)
			if e != nil {
				t.Fatal(e)
			}
			n0 += n
		}
		if n0 != tab.dir.Rows {
			t.Fatal("native full row census")
		}
		for trial := 0; trial < 8; trial++ {
			for j := 0; j < 2; j++ {
				alt := (trial+j)%2 == 1
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				startCPU := cpuns972()
				start := time.Now()
				var scratch []byte
				count := map[string]int{}
				n := 0
				for rep := 0; rep < 32; rep++ {
					clear(count)
					n = 0
					for i, p := range pages {
						var next []byte
						if i+1 < len(pages) {
							next = tab.firstKey(i + 1)
						}
						var k int
						var e error
						if alt {
							k, e = nsFuse972(p, tab.firstKey(i), next, tab.hist, g.strs, &scratch, count)
						} else {
							if e = nsValidatePage(p, tab.firstKey(i), next); e == nil {
								k, e = nsCheckRows(p, tab.hist, g.strs, &scratch, count)
							}
						}
						if e != nil {
							t.Fatal(e)
						}
						n += k
					}
				}
				wall, cpu := time.Since(start), cpuns972()-startCPU
				runtime.ReadMemStats(&b)
				if n != n0 || !maps.Equal(count, wanted) {
					t.Fatal("exact native payload and bucket counts", n, n0)
				}
				t.Logf("ns972 hist=%t trial=%d alt=%t pages=%d rows=%d bytes=%d repetitions=32 cpu_ns=%d wall=%s alloc=%d", tab.hist, trial, alt, len(pages), n, total, cpu, wall, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
