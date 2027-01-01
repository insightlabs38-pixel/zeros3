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

type point5068 struct {
	at  time.Duration
	pos int
}

func TestArchiveLZRCDeadline5068(t *testing.T) {
	defer func() { lzrcTrace5060 = nil }()
	for _, p := range []struct{ label, path string }{
		{"go-source", filepath.Join(os.Getenv("ZS_LZRC5060"), "owner243/zeros3.go")},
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
		var pts []point5068
		start = time.Now()
		pts = append(pts, point5068{0, 0})
		lzrcTrace5060 = func(pos int) { pts = append(pts, point5068{time.Since(start), pos}) }
		got := encodeArchiveBlock(raw, archLZMA)
		elapsed := time.Since(start)
		lzrcTrace5060 = nil
		pts = append(pts, point5068{elapsed, len(raw)})
		if got.codec != stock.codec || got.raw != stock.raw || got.sha != stock.sha || !bytes.Equal(got.data, stock.data) {
			t.Fatal("changed wire", p.label)
		}
		full, e := decodeArchiveBlock(&got.archiveRow, got.data)
		if e != nil || !bytes.Equal(full, raw) {
			t.Fatal("decode", p.label, e)
		}
		for _, mode := range []struct {
			label    string
			bytes    int
			duration time.Duration
		}{
			{"every-callback", 0, 0}, {"64KiB", 65536, 0}, {"20ms", 0, 20 * time.Millisecond}, {"50ms", 0, 50 * time.Millisecond}, {"100ms", 0, 100 * time.Millisecond},
			{"20ms/64KiB", 65536, 20 * time.Millisecond},
		} {
			var gap []time.Duration
			last := pts[0]
			for i, q := range pts[1:] {
				due := mode.bytes == 0 && mode.duration == 0 || mode.bytes > 0 && q.pos-last.pos >= mode.bytes || mode.duration > 0 && q.at-last.at >= mode.duration || i == len(pts)-2
				if due {
					gap = append(gap, q.at-last.at)
					last = q
				}
			}
			if len(gap) == 0 {
				t.Fatal("no terminal gap")
			}
			sort.Slice(gap, func(i, j int) bool { return gap[i] < gap[j] })
			t.Logf("label=%s input=%d input_sha=%x encoded_sha=%x callbacks=%d mode=%s observations=%d gap_p50_ms=%.3f gap_p95_ms=%.3f max_ms=%.3f stock_ms=%.3f traced_ms=%.3f exact=true", p.label, len(raw), sha256.Sum256(raw), sha256.Sum256(got.data), len(pts)-2, mode.label, len(gap), float64(gap[(len(gap)-1)/2].Microseconds())/1000, float64(gap[(len(gap)-1)*95/100].Microseconds())/1000, float64(gap[len(gap)-1].Microseconds())/1000, float64(base.Microseconds())/1000, float64(elapsed.Microseconds())/1000)
		}
	}
}
