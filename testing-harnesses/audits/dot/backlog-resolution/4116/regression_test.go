package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogNativePriceJobs4116(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	gopath := os.Getenv("ZS4116_GO")
	owner, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile(filepath.Join(gopath, "pkg/tool/linux_amd64/compile"))
	must(e)
	if len(elf) > 16<<20 {
		elf = elf[:16<<20]
	}
	// Neither repeated stream nor zero-rich stream is claimed as an authentic unmodified file.
	piece := owner[:min(4<<20, len(owner))]
	cases := []struct {
		name string
		data []byte
	}{
		{"owner", owner}, {"compiler-prefix", elf}, {"controlled-appended-owner", bytes.Repeat(piece, 4)},
		{"controlled-sparse-regions", bytes.Join([][]byte{make([]byte, 4<<20), piece, make([]byte, 4<<20), piece}, nil)},
	}
	for _, q := range cases {
		t.Run(q.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			batch := s.newCASBatch()
			defer batch.Abort()
			ch := newCDCChunker(bytes.NewReader(q.data))
			defer ch.release()
			var ps []authPiece
			expect := map[[32]byte]int64{}
			for {
				b, e := ch.nextView()
				if e == io.EOF {
					break
				}
				must(e)
				h, e := batch.Add(b)
				must(e)
				ps = append(ps, authPiece{h, int64(len(b))})
				if _, ok := expect[h]; !ok {
					expect[h] = packPriceLen(b)
				}
			}
			must(batch.Flush())
			id := sha256.Sum256(q.data)
			raw, unique := 0, map[[32]byte]bool{}
			for _, p := range ps {
				if loc, ok := s.packLookup(p.SHA); ok && loc.codec != packCodecRaw && !isRelRecord(loc.codec) {
					continue
				}
				raw++
				unique[p.SHA] = true
			}
			if raw == 0 {
				t.Fatal("no native raw jobs")
			}
			// Fresh plan cache key for each independent arm, and fresh in-memory price memo.
			clearMemo := func() { s.prices.mu.Lock(); s.prices.cur = nil; s.prices.old = nil; s.prices.mu.Unlock() }
			run := func(label string, observe bool) (jobs int, receipt []byte, elapsed time.Duration) {
				clearMemo()
				g := &rgGraph{s: s, pc: s.newPlanCache(OptimizePolicy{})}
				if g.pc == nil {
					t.Fatal("plan cache")
				}
				arm := append(append([]byte(nil), id[:]...), []byte(label)...)
				if observe {
					rgParallelOrder = func(n int) []int {
						jobs += n
						a := make([]int, n)
						for i := range a {
							a[i] = i
						}
						return a
					}
					defer func() { rgParallelOrder = nil }()
				}
				start := time.Now()
				g.keepPrices(arm, ps)
				elapsed = time.Since(start)
				for h := range unique {
					if v, ok := s.prices.get(h); !ok || v != expect[h] {
						t.Fatal("memo mismatch", h, v, ok, expect[h])
					}
				}
				k := g.pc.key('H', arm)
				receipt = g.pc.get('H', k)
				if receipt == nil {
					t.Fatal("missing persisted receipt")
				}
				r := rgPR{b: receipt}
				if r.n(1) != len(ps) {
					t.Fatal("receipt piece count")
				}
				for _, p := range ps {
					v := r.u()
					if unique[p.SHA] && v != 1+uint64(p.Len-expect[p.SHA]) {
						t.Fatal("receipt mismatch", v)
					}
				}
				if !r.done() {
					t.Fatal("receipt tail")
				}
				start = time.Now()
				g.keepPrices(arm, ps)
				warm := time.Since(start)
				t.Logf("%s bytes=%d sha=%x pieces=%d rawOccurrences=%d rawUnique=%d jobs=%d workers=%d coldNS=%d warmNS=%d receiptBytes=%d", label, len(q.data), id, len(ps), raw, len(unique), jobs, g.planWorkers(), elapsed.Nanoseconds(), warm.Nanoseconds(), len(receipt))
				return
			}
			jobs, a, _ := run("observed-serial", true)
			if jobs != raw {
				t.Fatal("dispatch count", jobs, raw)
			}
			for i := 0; i < 3; i++ {
				_, b, _ := run(fmt.Sprintf("native-parallel-%d", i), false)
				if !bytes.Equal(a, b) {
					t.Fatal("receipt ordering")
				}
			}
			// A separate exact tracked reference executes the same verified read and price
			// sequence as contentPrice. It measures overlapping compute, not just job count.
			var all, distinct [][32]byte
			seen := map[[32]byte]bool{}
			for _, p := range ps {
				if unique[p.SHA] {
					all = append(all, p.SHA)
					if !seen[p.SHA] {
						seen[p.SHA] = true
						distinct = append(distinct, p.SHA)
					}
				}
			}
			type metrics struct{ attempts, completed, logical atomic.Int64 }
			arm := func(jobs [][32]byte) (int64, int64, int64, time.Duration) {
				clearMemo()
				var m metrics
				start := time.Now()
				rgParallel(len(jobs), min(runtime.GOMAXPROCS(0), 8), func(i int) {
					h := jobs[i]
					if _, ok := s.prices.get(h); ok {
						return
					}
					m.attempts.Add(1)
					data, e := s.casRead(h)
					if e != nil {
						t.Error(e)
						return
					}
					m.logical.Add(int64(len(data)))
					price := packPriceLen(data)
					s.prices.put(h, price)
					m.completed.Add(1)
				})
				elapsed := time.Since(start)
				for h := range unique {
					if v, ok := s.prices.get(h); !ok || v != expect[h] {
						t.Fatal("tracked exact price")
					}
				}
				return m.attempts.Load(), m.completed.Load(), m.logical.Load(), elapsed
			}
			for rep := 0; rep < 3; rep++ {
				for order := 0; order < 2; order++ {
					choice := order ^ (rep % 2)
					j := all
					if choice == 1 {
						j = distinct
					}
					a, c, b, wall := arm(j)
					t.Logf("tracked reference rep=%d grouped=%t dispatched=%d attempts=%d completed=%d verifiedLogicalBytes=%d ns=%d", rep, choice == 1, len(j), a, c, b, wall.Nanoseconds())
				}
			}
			t.Logf("runtime processors=%d repeatedRawOccurrences=%d", runtime.GOMAXPROCS(0), raw-len(unique))
		})
	}
}
