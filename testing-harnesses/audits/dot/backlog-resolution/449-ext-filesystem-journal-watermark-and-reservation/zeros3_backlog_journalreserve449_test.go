package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogJournalReserve449(t *testing.T) {
	const n = 256
	r := rand.New(rand.NewPCG(439, 151))
	data := make([][]byte, n)
	for i := range data {
		data[i] = make([]byte, 1024)
		for j := range data[i] {
			data[i][j] = byte(r.Uint32())
		}
	}
	for rep := range 3 {
		for a := range 2 {
			reserve := (rep+a)%2 == 1
			t.Run(fmt.Sprintf("%d/%t", rep, reserve), func(t *testing.T) {
				dir := journal449Dir(t)
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				f := s.journal.f
				before, e := f.Stat()
				if e != nil {
					t.Fatal(e)
				}
				allocated := func() int64 {
					q, e := s.journal.f.Stat()
					if e != nil {
						t.Fatal(e)
					}
					return q.Sys().(*syscall.Stat_t).Blocks * 512
				}
				allocBefore := allocated()
				reserveCost := time.Duration(0)
				if reserve {
					at := time.Now()
					e = syscall.Fallocate(int(f.Fd()), 1, before.Size(), 1<<20)
					if e != nil {
						t.Fatal(e)
					}
					if e = f.Sync(); e != nil {
						t.Fatal(e)
					}
					reserveCost = time.Since(at)
				}
				post, e := f.Stat()
				if e != nil || post.Size() != before.Size() {
					t.Fatal("keep-size reservation altered logical journal", e)
				}
				allocReserved := allocated()
				durations := make([]time.Duration, n)
				at := time.Now()
				for i, b := range data {
					start := time.Now()
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("key/%04d", i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					durations[i] = time.Since(start)
				}
				wall := time.Since(at)
				end, e := s.journal.f.Stat()
				if e != nil {
					t.Fatal(e)
				}
				allocEnd := allocated()
				slices.Sort(durations)
				for i, b := range data {
					o439Check(t, s, fmt.Sprintf("key/%04d", i), b)
				}
				o439Deep(t, s)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				for i, b := range data {
					o439Check(t, s, fmt.Sprintf("key/%04d", i), b)
				}
				o439Deep(t, s)
				reopened, e := s.journal.f.Stat()
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("reserve=%t rep=%d logical_before=%d logical_end=%d logical_reopen=%d physical_before=%d physical_reserved=%d physical_end=%d physical_reopen=%d reservation=%s wall=%s total=%s p50=%s p95=%s", reserve, rep, before.Size(), end.Size(), reopened.Size(), allocBefore, allocReserved, allocEnd, allocated(), reserveCost, wall, wall+reserveCost, durations[n/2], durations[n*95/100])
			})
		}
	}
}
