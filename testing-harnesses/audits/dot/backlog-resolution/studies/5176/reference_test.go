package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type window5165 struct {
	from, to     int
	work         [13]uint64
	elapsed, cpu time.Duration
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
func threadCPU5176() time.Duration {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_THREAD, &u); e != nil {
		panic(e)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}
func TestLZRCThreadCPU5176(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	start := time.Now()
	c := threadCPU5176()
	time.Sleep(35 * time.Millisecond)
	sleepWall, sleepCPU := time.Since(start), threadCPU5176()-c
	start = time.Now()
	c = threadCPU5176()
	var v uint64 = 1
	for threadCPU5176()-c < 25*time.Millisecond {
		for i := 0; i < 4096; i++ {
			v = v*6364136223846793005 + 1
		}
	}
	t.Logf("calibration sleep_wall=%v sleep_cpu=%v spin_wall=%v spin_cpu=%v value=%d", sleepWall, sleepCPU, time.Since(start), threadCPU5176()-c, v)
	if sleepCPU > sleepWall || sleepWall < 30*time.Millisecond {
		t.Fatal("clock calibration")
	}

	labels := [13]string{"nodes", "reset", "find_steps", "find_common", "find_logical_matched", "rep_calls", "rep_common", "rep_logical_matched", "rep_relax", "match_relax", "tail_calls", "tail_accepted", "skip_insert"}
	root := os.Getenv("ZS_ROOT5176")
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
			cpuMark := threadCPU5176()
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
					cpuMark = threadCPU5176()
				}
				if boundaries > 0 && boundaries%64 == 0 {
					now := time.Now()
					cpuNow := threadCPU5176()
					windows = append(windows, window5165{windowPos, pos, delta5165(a, start), now.Sub(mark), cpuNow - cpuMark})
					cpuMark = cpuNow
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
				windows = append(windows, window5165{windowPos, prevPos, delta5165(total, start), time.Since(mark), threadCPU5176() - cpuMark})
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
			byCPU := append([]window5165(nil), windows...)
			sort.Slice(byCPU, func(i, j int) bool { return byCPU[i].cpu > byCPU[j].cpu })
			var sumWall, sumCPU time.Duration
			for _, v := range windows {
				sumWall += v.elapsed
				sumCPU += v.cpu
			}
			if len(windows) > 0 {
				n := len(windows)
				p99 := n - 1 - (n-1)*99/100
				t.Logf("cpu-summary label=%s run=%d windows=%d totalwall=%v totalcpu=%v wall_p50=%v wall_p99=%v wall_max=%v cpu_p50=%v cpu_p99=%v cpu_max=%v", p.name, run, n, sumWall, sumCPU, byTime[n/2].elapsed, byTime[p99].elapsed, byTime[0].elapsed, byCPU[n/2].cpu, byCPU[p99].cpu, byCPU[0].cpu)
				for _, v := range byCPU[:min(5, n)] {
					t.Logf("top_cpu label=%s run=%d range=%d..%d wall=%v cpu=%v work=%v", p.name, run, v.from, v.to, v.elapsed, v.cpu, v.work)
				}
			}
			for _, v := range byTime[:min(5, len(byTime))] {
				t.Logf("label=%s run=%d top_wall_window=%d..%d ms=%.3f cpu_ms=%.3f work=%v", p.name, run, v.from, v.to, float64(v.elapsed.Microseconds())/1000, float64(v.cpu.Microseconds())/1000, v.work)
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
