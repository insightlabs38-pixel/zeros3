package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestArchiveLZRCPace5060(t *testing.T) {
	defer func() { lzrcTrace5060 = nil }()
	src := os.Getenv("ZS_LZRC5060")
	for _, p := range []struct{ label, path string }{
		{"go-source", filepath.Join(src, "owner243/zeros3.go")},
		{"go-elf", filepath.Join(os.Getenv("ZS_GO_ROOT"), "bin/go")},
		{"position-plain", "/tmp/zs-parquet5035/plain.parquet"},
		{"position-zstd", "/tmp/zs-parquet5035/zstd.parquet"},
	} {
		f, e := os.Open(p.path)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := io.ReadAll(io.LimitReader(f, archiveBlockBytes))
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		start := time.Now()
		stock := encodeArchiveBlock(raw, archLZMA)
		base := time.Since(start)
		for _, step := range []int{64 << 10, 128 << 10, 256 << 10} {
			for _, park := range []bool{false, true} {
				var gaps []time.Duration
				next := step
				last := time.Now()
				calls := 0
				lastPos := 0
				parked := false
				lzrcTrace5060 = func(pos int) {
					calls++
					if pos >= next {
						n := time.Now()
						gaps = append(gaps, n.Sub(last))
						last = n
						next = pos + step
						lastPos = pos
						if park && !parked && pos >= len(raw)/2 {
							time.Sleep(30 * time.Millisecond)
							last = time.Now()
							parked = true
						}
					}
				}
				start = time.Now()
				got := encodeArchiveBlock(raw, archLZMA)
				elapsed := time.Since(start)
				lzrcTrace5060 = nil
				if got.codec != stock.codec || got.raw != stock.raw || got.sha != stock.sha || !bytes.Equal(got.data, stock.data) {
					t.Fatal("changed coding", p.label, step, park)
				}
				out, e := decodeArchiveBlock(&got.archiveRow, got.data)
				if e != nil || !bytes.Equal(out, raw) {
					t.Fatal("decode", p.label, e)
				}
				var max, p95 time.Duration
				if len(gaps) > 0 {
					sort.Slice(gaps, func(i, j int) bool { return gaps[i] < gaps[j] })
					max = gaps[len(gaps)-1]
					p95 = gaps[(len(gaps)-1)*95/100]
				}
				t.Logf("label=%s input=%d sha=%x codec=%d encoded=%d step=%d parse_callbacks=%d pace_points=%d last_position=%d gap_p95_ms=%.3f gap_max_ms=%.3f stock_ms=%.3f traced_ms=%.3f artificial_park=%v parked=%v exact=true", p.label, len(raw), sha256.Sum256(raw), got.codec, len(got.data), step, calls, len(gaps), lastPos, float64(p95.Microseconds())/1000, float64(max.Microseconds())/1000, float64(base.Microseconds())/1000, float64(elapsed.Microseconds())/1000, park, parked)
			}
		}
	}
}
