package main

// DF53: apply encodes selected deltas from the trial's retained program instead of rebuilding indexes.

import (
	"bytes"
	"fmt"
	"testing"
)

// df53Store fills a store with versioned text and random families (deltas over one and several bases).
func df53Store(t *testing.T, seed int) (*Store, map[string][]byte) {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	cur := map[string][]byte{}
	for i := range 6 {
		k := fmt.Sprintf("f%d", i)
		if i%3 == 2 {
			cur[k] = genRandomBytes(int64(seed+i), 200<<10)
		} else {
			cur[k] = b5Text(uint64(seed+i), 150<<10)
		}
		for v := range 4 {
			if v > 0 {
				cur[k] = b5Mutate(cur[k], uint64(i*10+v), 6)
			}
			_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
			mustOK(t, err)
		}
	}
	return s, cur
}

func df53Optimize(t *testing.T, seed int, noReuse bool) (string, int64, int64) {
	t.Helper()
	s, cur := df53Store(t, seed)
	defer s.Close()
	h0, m0 := rgProgHits.Load(), rgProgMisses.Load()
	pol := defaultServeOptimizePolicy()
	pol.noProgReuse = noReuse
	rep, err := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if rep.Applied == 0 || rep.Failed != 0 {
		t.Fatalf("applied %d failed %d", rep.Applied, rep.Failed)
	}
	for k, want := range cur {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %v", k, err)
		}
	}
	return df39Outcome(t, s), rgProgHits.Load() - h0, rgProgMisses.Load() - m0
}

// TestDF53ProgramReuseExact: the optimizer with retained programs publishes exactly the records and pieces of
// the control that matches every selected delta again, and every selected delta reuses its program.
func TestDF53ProgramReuseExact(t *testing.T) {
	ref, h, _ := df53Optimize(t, 5300, true)
	if h != 0 {
		t.Fatalf("control reused %d programs", h)
	}
	got, h, m := df53Optimize(t, 5300, false)
	if got != ref {
		t.Fatalf("outcome differs:\n%s\n%s", got, ref)
	}
	if h == 0 || m != 0 {
		t.Fatalf("hits %d misses %d", h, m)
	}
}

// TestDF53TamperedProgramFallsBack: a retained program that no longer reproduces its envelope (a copy moved
// within its base, a literal turned into a copy, the tiling broken) is never published: the option is matched
// again and the outcome is the control's.
func TestDF53TamperedProgramFallsBack(t *testing.T) {
	ref, _, _ := df53Optimize(t, 5310, true)
	t.Cleanup(func() { rgProgTamper = nil })
	for name, tamper := range map[string]func([]rgProgOp){
		"shift-copy": func(p []rgProgOp) {
			for i := range p {
				if p[i].base >= 0 && p[i].off > 0 {
					p[i].off--
					return
				}
			}
		},
		"lit-to-copy": func(p []rgProgOp) {
			for i := range p {
				if p[i].base < 0 {
					p[i].base = 0
					return
				}
			}
		},
		"untiled": func(p []rgProgOp) { p[len(p)-1].n++ },
	} {
		rgProgTamper = tamper
		got, h, m := df53Optimize(t, 5310, false)
		if got != ref {
			t.Fatalf("%s: outcome differs", name)
		}
		if m == 0 && name != "untiled" {
			t.Fatalf("%s: no tampered program was refused (hits %d)", name, h)
		}
	}
}

// TestDF53ProgOpsBounds: a program is expanded only when it tiles the target exactly and every copy lies in
// a named base; literals are the target's bytes.
func TestDF53ProgOpsBounds(t *testing.T) {
	tgt, base := []byte("0123456789"), []byte("abcdefgh")
	ok := []rgProgOp{{n: 3, base: -1}, {off: 2, n: 4, base: 0}, {n: 3, base: -1}}
	ops := rgProgOps(ok, tgt, [][]byte{base})
	if len(ops) != 3 || !bytes.Equal(ops[0].Lit, tgt[:3]) || !bytes.Equal(ops[2].Lit, tgt[7:]) || ops[1].Off != 2 || ops[1].TPos != 3 || ops[2].TPos != 7 {
		t.Fatalf("expanded %+v", ops)
	}
	for name, p := range map[string][]rgProgOp{
		"short":      {{n: 9, base: -1}},
		"long":       {{n: 11, base: -1}},
		"base-range": {{n: 3, base: -1}, {off: 5, n: 4, base: 0}, {n: 3, base: -1}},
		"base-index": {{n: 3, base: -1}, {off: 0, n: 4, base: 1}, {n: 3, base: -1}},
		"neg-off":    {{n: 3, base: -1}, {off: -1, n: 4, base: 0}, {n: 3, base: -1}},
	} {
		if rgProgOps(p, tgt, [][]byte{base}) != nil {
			t.Fatalf("%s: accepted", name)
		}
	}
}

// TestDF53ProgramBudget: programs past the pass budget are not kept (the option is matched again at apply).
func TestDF53ProgramBudget(t *testing.T) {
	g := &rgGraph{progBytes: rgProgBudget - 16}
	o1, o2 := &rgOpt{}, &rgOpt{}
	ops := []dwDcoreOp{{N: 4, Base: -1, Lit: []byte("abcd")}}
	g.keepProg(o1, ops)
	g.keepProg(o2, ops)
	if o1.prog == nil || o2.prog != nil || g.progBytes != rgProgBudget {
		t.Fatalf("kept %v %v bytes %d", o1.prog != nil, o2.prog != nil, g.progBytes)
	}
}
