package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"time"
)

// DF32 (Q1 handoff): a residual copy (tag 3) must stay inside its base. Q1 showed that removing the bound for
// tag 3 only survived the deterministic suite and 45 s fuzz windows; this hand-built frame kills that mutant.
func TestDF32ResidualCopyBound(t *testing.T) {
	const base = 64
	frame := func(off, ln uint64) (*xdHeader, []byte) {
		res := make([]byte, ln)
		prog := binary.AppendUvarint(nil, uint64(len(res)))
		prog = append(prog, res...)
		prog = append(prog, 3)
		prog = binary.AppendUvarint(prog, 0)      // base index
		prog = binary.AppendUvarint(prog, off<<1) // forward offset from tpos (shift starts at 0)
		prog = binary.AppendUvarint(prog, ln)
		h := &xdHeader{ver: xdVersionResid, size: int64(ln), bases: []xdBaseRef{{Size: base}},
			frames: []xdFrame{{span: int64(ln), mode: xdModeResid, plen: int64(len(prog))}}}
		return h, prog
	}
	for _, c := range []struct {
		name    string
		off, ln uint64
		ok      bool
	}{
		{"inside", 0, base, true},
		{"tail", base - 8, 8, true},
		{"past end", base - 8, 9, false},
		{"offset past end", base + 1, 1, false},
		{"offset at end", base, 1, false},
	} {
		h, prog := frame(c.off, c.ln)
		ops, err := xdDecodeFrameWith(h, 0, prog, nil)
		if (err == nil) != c.ok {
			t.Fatalf("%s: err=%v, want ok=%v", c.name, err, c.ok)
		}
		for _, o := range ops {
			if o.base >= 0 && o.off+o.n > base {
				t.Fatalf("%s: accepted op outside its base", c.name)
			}
		}
	}
}

// TestDF32Profile is a measurement harness, skipped unless ZEROS3_DF32_PROFILE_STORE names a scratch store: it runs
// the authority CLI's optimize in-process (same runtime policy) under a CPU profile written to ZEROS3_DF32_PROFILE_OUT,
// with ZEROS3_DF32_PROFILE_ARGS as extra CLI arguments (space-separated).
func TestDF32Profile(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF32_PROFILE_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF32_PROFILE_STORE to a scratch store")
	}
	f, err := os.Create(os.Getenv("ZEROS3_DF32_PROFILE_OUT"))
	mustOK(t, err)
	defer f.Close()
	mustOK(t, pprof.StartCPUProfile(f))
	defer pprof.StopCPUProfile()
	args := []string{"optimize", "-store", dir}
	args = append(args, strings.Fields(os.Getenv("ZEROS3_DF32_PROFILE_ARGS"))...)
	runAuthority(args)
}

// The offline soft limit never goes below the operator's bound and follows the live heap plus GOGC headroom above it.
func TestDF32SoftLimitPolicy(t *testing.T) {
	const mib = 1 << 20
	for _, c := range []struct{ bound, live, gogc, want int64 }{
		{192 * mib, 10 * mib, 25, 192 * mib},  // small heap: the bound
		{192 * mib, 400 * mib, 25, 500 * mib}, // live above the bound: live x 1.25
		{192 * mib, 400 * mib, 100, 800 * mib},
		{192 * mib, 400 * mib, -1, 400 * mib}, // GOGC=off reports no headroom: live itself
		{192 * mib, math.MaxInt64 / 2, 400, math.MaxInt64},
	} {
		if got := authSoftLimit(c.bound, c.live, c.gogc); got != c.want {
			t.Fatalf("authSoftLimit(%d, %d, %d) = %d, want %d", c.bound, c.live, c.gogc, got, c.want)
		}
	}
}

// df32Lab is df24Lab plus three edited version families, so shortlists verify several bases per block.
func df32Lab(t *testing.T) *authLab {
	l := df24Lab(t)
	for fam := range 3 {
		v := b5Text(uint64(3200+fam), 96<<10)
		for i := range 6 {
			l.put(fmt.Sprintf("fam%d/k%d", fam, i), v)
			v = b5Mutate(v, uint64(fam*100+i), 6)
		}
	}
	l.reclaim()
	return l
}

// df32Orders are the scheduling orders a parallel planning step must not depend on: the goroutine pool, and
// inline in reverse and in a seeded shuffle.
var df32Orders = map[string]func(n int) []int{
	"pool": nil,
	"reverse": func(n int) []int {
		out := make([]int, n)
		for i := range out {
			out[i] = n - 1 - i
		}
		return out
	},
	"shuffle": func(n int) []int {
		return rand.New(rand.NewPCG(uint64(n), 32)).Perm(n)
	},
}

// TestDF32ParallelGenerateExact: the graph a parallel pass builds (options, their order and components, discovery
// counts) is the serial pass's, for several generation policies, with and without the plan cache, at one and four
// workers and in any scheduling order.
func TestDF32ParallelGenerateExact(t *testing.T) {
	l := df32Lab(t)
	prev := runtime.GOMAXPROCS(4)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev); rgParallelOrder = nil })
	for _, p := range []OptimizePolicy{
		{},
		{Discovery: "sketch"},
		{SparseFiles: true, Locality: []int{0, 32}},
		{AuthPolicy: AuthPolicy{Order: "newest"}},
	} {
		for _, cache := range []bool{false, true} {
			graph := func(procs int, order func(int) []int) *rgGraph {
				os.RemoveAll(filepath.Join(l.s.root, rgPlanCacheDir))
				runtime.GOMAXPROCS(procs)
				rgParallelOrder = order
				defer func() { rgParallelOrder = nil }()
				q := p
				if !cache {
					q = df24NoCache(q)
				}
				return df24Graph(t, l.s, q)
			}
			ref := graph(1, nil)
			if ref.encs == 0 || p.Discovery == "" && ref.disc.Verified == 0 {
				t.Fatalf("%+v: fixture encodes %d, verifies %d", p, ref.encs, ref.disc.Verified)
			}
			for name, order := range df32Orders {
				g := graph(4, order)
				if df24Sig(g) != df24Sig(ref) || g.encs != ref.encs || g.disc.Verified != ref.disc.Verified || g.work != ref.work {
					t.Fatalf("%+v cache=%v %s: graph differs (encodes %d/%d verified %d/%d)", p, cache, name, g.encs, ref.encs, g.disc.Verified, ref.disc.Verified)
				}
				if cache && g.pc.st != ref.pc.st {
					t.Fatalf("%+v %s: plan cache use differs: %+v vs %+v", p, name, g.pc.st, ref.pc.st)
				}
			}
		}
	}
}

// TestDF32ParallelApplyExact: two identical stores optimized and applied serially and with prepared parallel
// encodes publish the same records (same pieces), report the same changes, and read back exactly.
func TestDF32ParallelApplyExact(t *testing.T) {
	prev := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev); rgParallelOrder = nil })
	type out struct {
		rep  OptimizeReport
		recs map[[32]byte]string
	}
	run := func(procs int, order func(int) []int, prep int64) out {
		runtime.GOMAXPROCS(1)
		l := df32Lab(t)
		runtime.GOMAXPROCS(procs)
		rgParallelOrder = order
		old := rgPrepBytes
		rgPrepBytes = prep
		defer func() { rgParallelOrder, rgPrepBytes = nil, old }()
		rep := df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
		if rep.Applied == 0 || rep.Failed != 0 {
			t.Fatalf("procs=%d: applied %d failed %d", procs, rep.Applied, rep.Failed)
		}
		files, err := l.s.authFiles()
		mustOK(t, err)
		recs := map[[32]byte]string{}
		for _, f := range files {
			r, err := l.s.authLoad(f)
			mustOK(t, err)
			if r != nil {
				recs[f] = fmt.Sprintf("%d %d %v %v %v", r.Form, r.Depth, r.Bases, r.Pieces, r.Root)
			}
		}
		l.verifyOK("applied")
		l.exact("applied")
		l.offline(func() {})
		l.verifyOK("reopened")
		l.exact("reopened")
		rep.Seconds, rep.CandidateSeconds, rep.EncodeSeconds, rep.SearchSeconds, rep.ApplySeconds, rep.HeapMiB = 0, 0, 0, 0, 0, 0
		rep.Discovery, rep.Reuse = nil, nil
		return out{rep, recs}
	}
	ref := run(1, nil, rgPrepBytes)
	for _, c := range []struct {
		name  string
		order func(int) []int
		prep  int64
	}{{"pool", nil, rgPrepBytes}, {"reverse", df32Orders["reverse"], rgPrepBytes}, {"one-per-batch", nil, 1}} {
		got := run(4, c.order, c.prep)
		if got.rep.PreparedEncodes == 0 && c.prep > 1 || ref.rep.PreparedEncodes != 0 {
			t.Fatalf("%s: prepared %d (serial %d)", c.name, got.rep.PreparedEncodes, ref.rep.PreparedEncodes)
		}
		got.rep.PreparedEncodes = 0
		if fmt.Sprint(got.rep.Changes) != fmt.Sprint(ref.rep.Changes) || got.rep.Applied != ref.rep.Applied || got.rep.Written != ref.rep.Written {
			t.Fatalf("%s: report differs:\n%v\n%v", c.name, got.rep.Changes, ref.rep.Changes)
		}
		if fmt.Sprint(got.recs) != fmt.Sprint(ref.recs) {
			t.Fatalf("%s: published records differ", c.name)
		}
	}
}

// TestDF32ParallelCancel: a pass canceled while its workers encode or prepare returns the cancellation, leaves no
// goroutine behind and leaves a store that verifies and reads exactly (records published before the cancellation
// were proven first).
func TestDF32ParallelCancel(t *testing.T) {
	l := df32Lab(t)
	prev := runtime.GOMAXPROCS(4)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev) })
	before := runtime.NumGoroutine()
	canceled := 0
	for _, after := range []time.Duration{0, time.Millisecond, 20 * time.Millisecond, 200 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(context.Background(), after)
		rep, err := l.s.AuthorityOptimize(ctx, df24Policy(df24NoCache(OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})))
		cancel()
		if err == nil {
			continue // finished before the deadline: nothing to check
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("after %v: err=%v applied=%d", after, err, rep.Applied)
		}
		l.verifyOK("canceled")
		canceled++
	}
	if canceled < 2 {
		t.Fatalf("only %d passes were canceled", canceled)
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before+2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before+2 {
		t.Fatalf("%d goroutines after canceled passes, %d before", n, before)
	}
	l.verifyOK("canceled")
	l.exact("canceled")
}

// TestDF32OnlineSerial: an online pass (paced by the DF27 scheduler's yield) plans on one goroutine.
func TestDF32OnlineSerial(t *testing.T) {
	g := &rgGraph{pol: OptimizePolicy{}}
	if g.planWorkers() < 1 {
		t.Fatal("no planning worker")
	}
	g.pol.yield = func() {}
	if g.planWorkers() != 1 {
		t.Fatal("an online pass plans in parallel")
	}
}
