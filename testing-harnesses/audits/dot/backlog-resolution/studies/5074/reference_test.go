package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type event5074 struct {
	phase string
	pos   int
	at    time.Duration
}
type gap5074 struct {
	from, to event5074
	gap      time.Duration
}

func TestArchiveLZRCStageAttribution5074(t *testing.T) {
	defer func() { lzrcStage5074 = nil }()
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
		var ma, mb runtime.MemStats
		runtime.ReadMemStats(&ma)
		var events []event5074
		start = time.Now()
		events = append(events, event5074{"outer-start", 0, 0})
		lzrcStage5074 = func(phase string, pos int) { events = append(events, event5074{phase, pos, time.Since(start)}) }
		got := encodeArchiveBlock(raw, archLZMA)
		elapsed := time.Since(start)
		lzrcStage5074 = nil
		events = append(events, event5074{"outer-return", len(raw), elapsed})
		runtime.ReadMemStats(&mb)
		if got.codec != stock.codec || got.raw != stock.raw || got.sha != stock.sha || !bytes.Equal(got.data, stock.data) {
			t.Fatal("wire mismatch")
		}
		decoded, e := decodeArchiveBlock(&got.archiveRow, got.data)
		if e != nil || !bytes.Equal(decoded, raw) {
			t.Fatal("decode")
		}
		by := map[string][]time.Duration{}
		var gaps []gap5074
		for i := 1; i < len(events); i++ {
			a, b := events[i-1], events[i]
			g := b.at - a.at
			gaps = append(gaps, gap5074{a, b, g})
			key := a.phase + "->" + b.phase
			by[key] = append(by[key], g)
		}
		keys := make([]string, 0, len(by))
		for k := range by {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		t.Logf("label=%s input=%d sha=%x encoded_sha=%x callbacks=%d stock_ms=%.3f traced_ms=%.3f gc=%d gc_pause_ms=%.3f exact=true", p.label, len(raw), sha256.Sum256(raw), sha256.Sum256(got.data), len(events), float64(base.Microseconds())/1000, float64(elapsed.Microseconds())/1000, mb.NumGC-ma.NumGC, float64(mb.PauseTotalNs-ma.PauseTotalNs)/1e6)
		for _, k := range keys {
			v := by[k]
			sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
			t.Logf("label=%s transition=%s samples=%d p95_ms=%.3f max_ms=%.3f", p.label, k, len(v), float64(v[(len(v)-1)*95/100].Microseconds())/1000, float64(v[len(v)-1].Microseconds())/1000)
		}
		sort.Slice(gaps, func(i, j int) bool { return gaps[i].gap > gaps[j].gap })
		for _, g := range gaps[:min(len(gaps), 8)] {
			t.Logf("label=%s top_gap=%s->%s positions=%d..%d ms=%.3f", p.label, g.from.phase, g.to.phase, g.from.pos, g.to.pos, float64(g.gap.Microseconds())/1000)
		}
	}
}
