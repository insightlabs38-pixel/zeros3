//go:build linux

package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type ma36Walk interface {
	group() []locRec
	step()
	terminal() (uint32, error)
	partial(*bufio.Reader)
}
type ma36Lane struct {
	name  string
	start func(*locRunLevel) ma36Walk
}

var ma36Lanes = []ma36Lane{
	{"stock", func(q *locRunLevel) ma36Walk { return ma36NewStock(q) }},
	{"owned", func(q *locRunLevel) ma36Walk { return ma36NewOwned(q) }},
	{"peek", func(q *locRunLevel) ma36Walk { return ma36NewPeek(q) }},
	{"capped", func(q *locRunLevel) ma36Walk { return ma36NewCapped(q) }},
	{"owned-capped", func(q *locRunLevel) ma36Walk { return ma36NewOwnedCapped(q) }},
	{"peek-capped", func(q *locRunLevel) ma36Walk { return ma36NewPeekCapped(q) }},
}

func ma36Runs(t *testing.T, st *packState) []*locRunLevel {
	t.Helper()
	var rs []*locRunLevel
	for _, ix := range st.levels {
		if ix.run != nil && ix.run.fallback.Load() == nil {
			rs = append(rs, ix.run)
		}
	}
	if len(rs) == 0 {
		t.Fatal("expected real persisted runs")
	}
	return rs
}
func ma36Acquire(t *testing.T, n, per, resident int, seed uint64) (*Store, []*locRunLevel) {
	t.Helper()
	dir := t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: per, DupPermille: 103, Seed: seed})
	df21Resident(t, resident)
	s := df21Open(t, dir)
	t.Cleanup(func() { s.Close() })
	return s, ma36Runs(t, s.packSnap())
}

type ma36Proof struct {
	closed       uint32
	groups, rows int
	sum          uint64
}

func ma36Fold(rs []*locRunLevel, lane ma36Lane, rows *[]locRec) (ma36Proof, error) {
	var p ma36Proof
	for _, r := range rs {
		cur := lane.start(r)
		for cur.group() != nil && len(cur.group()) > 0 {
			p.groups++
			for _, row := range cur.group() {
				if rows != nil {
					*rows = append(*rows, row)
				}
				p.sum = p.sum*11119 + binary.LittleEndian.Uint64(row.sum[:8]) + row.off() + uint64(row.pack) + uint64(row.stored) + uint64(row.lc)
				p.rows++
			}
			cur.step()
		}
		nr, e := cur.terminal()
		p.closed += nr
		if e != nil {
			return p, e
		}
	}
	return p, nil
}

var ma36Result ma36Proof

func ma36CPU(t testing.TB) int64 {
	t.Helper()
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}
func ma36Exact(t *testing.T, rs []*locRunLevel, label string) ma36Proof {
	t.Helper()
	var ref []locRec
	p, e := ma36Fold(rs, ma36Lanes[0], &ref)
	if e != nil {
		t.Fatal(e)
	}
	for _, lan := range ma36Lanes[1:] {
		var out []locRec
		got, e := ma36Fold(rs, lan, &out)
		if e != nil || got != p || !slices.Equal(ref, out) {
			t.Fatalf("lane %s changed %s checked rows: %v %v", lan.name, label, got, e)
		}
	}
	t.Logf("MA36EXACT %s runs=%d physical=%d rebound=%d groups=%d", label, len(rs), p.closed, p.rows, p.groups)
	return p
}
func ma36Perf(t *testing.T, rs []*locRunLevel, label string) {
	t.Helper()
	for rep := 0; rep < 6; rep++ {
		for k := range ma36Lanes {
			lan := ma36Lanes[(k+rep)%len(ma36Lanes)]
			ma36Result, _ = ma36Fold(rs, lan, nil)
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu := ma36CPU(t)
			wall := time.Now()
			for j := 0; j < 5; j++ {
				got, e := ma36Fold(rs, lan, nil)
				if e != nil {
					t.Fatal(e)
				}
				ma36Result = got
			}
			c := ma36CPU(t) - cpu
			w := time.Since(wall).Microseconds()
			runtime.ReadMemStats(&b)
			t.Logf("MA36PERF %s lane=%s rep=%d iters=5 cpuUS=%d wallUS=%d bytes=%d allocs=%d", label, lan.name, rep, c, w, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
	}
}
func TestMA36VerifiedStreamAllocations(t *testing.T) {
	for _, shape := range []struct {
		n, pack, target int
		label           string
	}{
		{131072, 2048, 2500, "large"}, {16384, 256, 800, "small"}, {2048, 128, 160, "tiny"},
	} {
		t.Run(shape.label, func(t *testing.T) {
			_, rs := ma36Acquire(t, shape.n, shape.pack, shape.target, 3601)
			want := ma36Exact(t, rs, shape.label)
			// Start multiple independent readers on the same immutable run levels.
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func(k int) {
					defer wg.Done()
					got, e := ma36Fold(rs, ma36Lanes[k+1], nil)
					if e != nil || want != got {
						t.Errorf("concurrent cursor %d: %v %v", k, got, e)
					}
				}(i)
			}
			wg.Wait()
			if df18Env("MA36_TIMING", 1) != 2 {
				ma36Perf(t, rs, shape.label)
			}
		})
	}
}
func TestMA36PartialIOIdentity(t *testing.T) {
	_, rs := ma36Acquire(t, 1024, 128, 180, 3603)
	// Standard short I/O behavior of a buffered reader, not a store mutation.
	// Consume just one authentic row or ordinary handoff-short tail.
	var row [locRunRow]byte
	if _, e := rs[0].run.f.ReadAt(row[:], locRunHeader); e != nil {
		t.Fatal(e)
	}
	for j := 0; j <= locRunRow; j++ {
		var want string
		for _, lan := range ma36Lanes {
			c := lan.start(rs[0])
			c.partial(bufio.NewReader(bytes.NewReader(row[:j])))
			n, e := c.terminal()
			got := fmt.Sprintf("%d/%d/%v", n, len(c.group()), e)
			if lan.name == "stock" {
				want = got
			} else if got != want {
				t.Fatalf("ordinary partial I/O length %d %s got %s want %s", j, lan.name, got, want)
			}
			if j > 0 && j < locRunRow && (e != io.ErrUnexpectedEOF || !strings.Contains(got, "unexpected EOF")) {
				t.Fatal("partial read lost io.ErrUnexpectedEOF")
			}
		}
	}
}
