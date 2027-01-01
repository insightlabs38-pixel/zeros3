package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"
)

type window5165 struct {
	from, to int
	work     [13]uint64
	elapsed  time.Duration
}

func array5165(x lzrcWork5165T) [13]uint64 {
	return [13]uint64{x.Nodes, x.Reset, x.FindStep, x.FindCommon, x.FindMatched, x.RepCalls, x.RepCommon, x.RepMatched, x.RepRelax, x.MatchRelax, x.TailCalls, x.TailAccepted, x.SkipInsert}
}
func delta5165(a, b [13]uint64) [13]uint64 {
	for i := range a {
		a[i] -= b[i]
	}
	return a
}
func TestLZRCWorkFrontier5165(t *testing.T) {
	labels := [13]string{"nodes", "reset", "find_steps", "find_common", "find_logical_matched", "rep_calls", "rep_common", "rep_logical_matched", "rep_relax", "match_relax", "tail_calls", "tail_accepted", "skip_insert"}
	root := os.Getenv("ZS_ROOT5165")
	for _, p := range []struct {
		name, path string
		inflate    bool
	}{{"source", filepath.Join(root, "owner251/zeros3.go"), false}, {"elf", filepath.Join(os.Getenv("ZS_GO_ROOT"), "bin/go"), false}, {"pypi-json", filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"), true}, {"pypi-gzip", filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"), false}} {
		f, e := os.Open(p.path)
		if e != nil {
			t.Fatal(e)
		}
		var rd io.Reader = f
		if p.inflate {
			z, e := gzip.NewReader(f)
			if e != nil {
				t.Fatal(e)
			}
			defer z.Close()
			rd = z
		}
		raw, e := io.ReadAll(io.LimitReader(rd, archiveBlockBytes))
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		started := time.Now()
		stock := encodeArchiveBlock(raw, archLZMA)
		baseTime := time.Since(started)
		var firstTotal, firstMax [13]uint64
		for run := 0; run < 2; run++ {
			var w lzrcWork5165T
			var prev, start, maxNode [13]uint64
			var windows []window5165
			var prevPos, windowPos int
			var boundaries int
			baseline := time.Now()
			mark := baseline
			lzrcWork5165 = &w
			lzrcBoundary5165 = func(pos int, x lzrcWork5165T) {
				a := array5165(x)
				if boundaries > 0 {
					for i, d := range delta5165(a, prev) {
						maxNode[i] = max(maxNode[i], d)
					}
				}
				if boundaries == 0 {
					windowPos = pos
					start = a
					mark = time.Now()
				}
				if boundaries > 0 && boundaries%64 == 0 {
					now := time.Now()
					windows = append(windows, window5165{windowPos, pos, delta5165(a, start), now.Sub(mark)})
					start = a
					mark = now
					windowPos = pos
				}
				prev = a
				prevPos = pos
				boundaries++
			}
			got := encodeArchiveBlock(raw, archLZMA)
			elapsed := time.Since(baseline)
			lzrcBoundary5165 = nil
			lzrcWork5165 = nil
			total := array5165(w)
			if boundaries > 0 && prev != total {
				t.Fatal("terminal counter gap", prev, total)
			}
			if boundaries > 0 {
				windows = append(windows, window5165{windowPos, prevPos, delta5165(total, start), time.Since(mark)})
			}
			if got.codec != stock.codec || got.raw != stock.raw || got.sha != stock.sha || !bytes.Equal(got.data, stock.data) {
				t.Fatal("wire changed")
			}
			decoded, e := decodeArchiveBlock(&got.archiveRow, got.data)
			if e != nil || !reflect.DeepEqual(decoded, raw) {
				t.Fatal("decode")
			}
			var sum [13]uint64
			for _, v := range windows {
				for i, n := range v.work {
					sum[i] += n
				}
			}
			if sum != total {
				t.Fatal("window cover", sum, total)
			}
			if run == 0 {
				firstTotal, firstMax = total, maxNode
			} else if firstTotal != total || firstMax != maxNode {
				t.Fatal("nondeterministic work counts", firstTotal, total, firstMax, maxNode)
			}
			t.Logf("label=%s run=%d input=%d rawsha=%x encodedsha=%x codec=%d boundaries=%d stock_ms=%.3f counted_ms=%.3f exact=true", p.name, run, len(raw), sha256.Sum256(raw), got.sha, got.codec, boundaries, float64(baseTime.Microseconds())/1000, float64(elapsed.Microseconds())/1000)
			for i, l := range labels {
				t.Logf("label=%s run=%d counter=%s total=%d max_boundary_delta=%d", p.name, run, l, total[i], maxNode[i])
			}
			byTime := append([]window5165(nil), windows...)
			sort.Slice(byTime, func(i, j int) bool { return byTime[i].elapsed > byTime[j].elapsed })
			for _, v := range byTime[:min(5, len(byTime))] {
				t.Logf("label=%s run=%d top_wall_window=%d..%d ms=%.3f work=%v", p.name, run, v.from, v.to, float64(v.elapsed.Microseconds())/1000, v.work)
			}
			for _, c := range []int{2, 4, 7, 8, 9} {
				sort.Slice(windows, func(i, j int) bool { return windows[i].work[c] > windows[j].work[c] })
				if len(windows) > 0 {
					v := windows[0]
					t.Logf("label=%s run=%d top_work=%s range=%d..%d units=%d observed_ms=%.3f", p.name, run, labels[c], v.from, v.to, v.work[c], float64(v.elapsed.Microseconds())/1000)
				}
			}
		}
	}
}
