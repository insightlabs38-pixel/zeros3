package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func wm438IO(t *testing.T) map[string]uint64 {
	t.Helper()
	b, e := os.ReadFile("/proc/self/io")
	if e != nil {
		t.Fatal(e)
	}
	m := map[string]uint64{}
	for _, l := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		n, e := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		m[k] = n
	}
	return m
}
func TestBacklogWatermark449(t *testing.T) {
	const n = 96
	data := make([][]byte, n)
	r := rand.New(rand.NewPCG(438, 151))
	for i := range data {
		data[i] = make([]byte, 1024)
		for j := range data[i] {
			data[i][j] = byte(r.Uint32())
		}
	}
	for _, concurrency := range []int{1, 8} {
		for _, pattern := range []string{"steady", "idle-burst"} {
			for rep := range 3 {
				for j := range 2 {
					mode := []string{"lazy", "sync"}[(rep+j)%2]
					t.Run(fmt.Sprintf("%d/%s/%d/%s", concurrency, pattern, rep, mode), func(t *testing.T) {
						t.Setenv("ZEROS3_JOURNAL_WATERMARK", mode)
						dir := journal449Dir(t)
						s, e := OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						defer func() { s.Close() }()
						if e = s.CreateBucket("b"); e != nil {
							t.Fatal(e)
						}
						if s.journal.wm == nil {
							t.Fatal("native watermark writer absent")
						}
						start := s.journal.wm.last.Gen
						beginSeq := s.journal.wm.last.Seq
						journalStart := s.journal.writeOffset
						before := wm438IO(t)
						begin := time.Now()
						durations := make([]time.Duration, n)
						errs := make([]error, n)
						put := func(i int) {
							at := time.Now()
							done := s.beginOp()
							ing, e := s.ingestStream(bytes.NewReader(data[i]), true, ingestOptions{size: int64(len(data[i])), overlapFlush: true})
							if e == nil {
								_, e = s.commitIngested("b", fmt.Sprintf("key/%03d", i), ing, "application/octet-stream", nil, putCondition{})
							}
							done()
							errs[i] = e
							durations[i] = time.Since(at)
						}
						var wg sync.WaitGroup
						if pattern == "steady" {
							for worker := range concurrency {
								wg.Go(func() {
									for i := worker; i < n; i += concurrency {
										put(i)
									}
								})
							}
							wg.Wait()
						} else {
							for i := 0; i < n; i += concurrency {
								time.Sleep(25 * time.Millisecond)
								for k := i; k < min(n, i+concurrency); k++ {
									wg.Go(func() { put(k) })
								}
								wg.Wait()
							}
						}
						elapsed := time.Since(begin)
						after := wm438IO(t)
						for _, e := range errs {
							if e != nil {
								t.Fatal(e)
							}
						}
						w := s.journal.wm.last
						if w.Seq-beginSeq < n || w.Gen <= start || w.Offset != s.journal.writeOffset || w.synced() != (mode == "sync") {
							t.Fatal("watermark accounting", w, beginSeq, start)
						}
						groups := w.Gen - start
						slices.Sort(durations)
						t.Logf("mode=%s pattern=%s clients=%d rep=%d groups=%d frames=%d slot_payload=%d page_upper_bound=%d journal_append_bytes=%d proc_write_bytes=%d proc_syscw=%d wchars=%d p50=%s p95=%s elapsed=%s gather_waits=%d", mode, pattern, concurrency, rep, groups, w.Seq-beginSeq, groups*journalWatermarkSlot, groups*journalWatermarkPage, s.journal.writeOffset-journalStart, after["write_bytes"]-before["write_bytes"], after["syscw"]-before["syscw"], after["wchar"]-before["wchar"], durations[n/2], durations[n*95/100], elapsed, s.commits.gather.waits)
						for i, b := range data {
							o438Check(t, s, fmt.Sprintf("key/%03d", i), b)
						}
						o438Deep(t, s)
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						for i, b := range data {
							o438Check(t, s, fmt.Sprintf("key/%03d", i), b)
						}
						o438Deep(t, s)
					})
				}
			}
		}
	}
}
