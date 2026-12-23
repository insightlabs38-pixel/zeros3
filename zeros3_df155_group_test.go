package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// TestDF155GroupLifecycle holds DF152-DF155 together in one served store with the scheduler's own slices and passes: a history in joint
// blocks, one of larger contents in edit stacks, two growing collections, archives that repeat, numbers and random data arrive release by release, the
// oldest are deleted, the store restarts and then rests for months. Everything reads back exactly at every step, whole and by range; packs
// are rewritten for what they held back, a family to a pack; what a peer imports is proven there; and in the end nothing is left to do.
// Without any of the shared forms the same store is exact too, and larger.
func TestDF155GroupLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	hsSmall(t)
	log.SetOutput(io.Discard)
	const releases = 6
	joint, large := jhHistory(155, 2*releases, 200<<10), hsHistory(155, releases, 1200<<10)
	a, b, arch := df137Schemas(155, 60), df137Schemas(156, 60), df155Archives(155, 60)
	put := map[int]map[string][]byte{}
	for rel := range releases {
		m := map[string][]byte{}
		for i := range 2 {
			m[fmt.Sprintf("joint/%02d", 2*rel+i)] = joint[2*rel+i]
		}
		m[fmt.Sprintf("large/%02d", rel)] = large[rel]
		m[fmt.Sprintf("num/%02d", rel)] = df155Numbers(uint64(rel), 40<<10)
		m[fmt.Sprintf("rnd/%02d", rel)] = genRandomBytes(int64(15500+rel), 150<<10)
		for p, objs := range map[string]map[string][]byte{"a/": a, "b/": b, "c/": arch} {
			for i, k := range df132Keys(objs) {
				if i%releases == rel {
					m[p+k] = objs[k]
				}
			}
		}
		put[rel] = m
	}
	run := func(t *testing.T, plain bool) int64 {
		move := df155Clock(t)
		pol := defaultServeOptimizePolicy()
		if plain {
			noPackRefs(t)
			pol.noJoint, pol.noStack, pol.noPackShare = true, true, true
		}
		l := newAuthLab(t)
		r := rand.New(rand.NewPCG(155, 2))
		var run *maintRunner
		serve := func(first bool) {
			l.close()
			var err error
			l.s, err = openStoreWith(l.dir, true, true, true)
			mustOK(t, err)
			q := newOptSched(pol, 10*time.Minute, time.Hour, 0)
			q.now = func() time.Time { return maintNow() }
			run = &maintRunner{s: l.s, opt: df155Opts(), keepLast: 0, kick: make(chan struct{}, 1), done: make(chan struct{}), sched: q}
			q.attach(l.s)
		}
		serve(true)
		paid, wrote := 0, int64(0)
		settle := func() {
			t.Helper()
			for range 40 {
				move(2 * time.Hour)
				did := run.optimizeDue(context.Background())
				if last := run.sched.status().Last; did && last != nil && last.Error != "" {
					t.Fatalf("slice: %s", last.Error)
				}
				run.passWith(context.Background(), true)
				rep := run.last
				if rep.Error != "" {
					t.Fatalf("pass: %s", rep.Error)
				}
				paid, wrote = paid+rep.RentPaid+rep.RepeatMerged, wrote+rep.BytesWritten
				if !did && !rep.continuation() {
					return
				}
			}
			t.Fatal("does not settle")
		}
		check := func(stage string) {
			t.Helper()
			l.exact(stage)
			for k, want := range l.want {
				for _, n := range []int{1, 5000, 90 << 10} {
					at := r.IntN(len(want))
					to := min(len(want)-1, at+n)
					if got := repReadAll(t, l.s, l.man(k), byteRange{int64(at), int64(to)}); !bytes.Equal(got, want[at:to+1]) {
						t.Fatalf("%s: %s [%d,%d] differs", stage, k, at, to)
					}
				}
			}
		}
		for rel := range releases {
			for _, k := range df132Keys(put[rel]) {
				l.put(k, put[rel][k])
			}
			if rel >= 4 { // the four newest are kept; what later versions are stated over goes with the rest
				for k := range put[rel-4] {
					mustOK(t, l.s.DeleteObject("b", k))
					delete(l.want, k)
				}
			}
			l.s.sealSegments()
			settle()
			if check(fmt.Sprintf("release %d", rel)); rel == 3 {
				if !plain && len(hsMembers(t, l)) == 0 {
					t.Error("no edit stack")
				}
				serve(false)
				check("restarted")
			}
		}
		for range 10 {
			move(10 * 24 * time.Hour)
			settle()
		}
		wrote = 0
		for range 3 { // at rest: months change nothing
			move(60 * 24 * time.Hour)
			settle()
		}
		if wrote != 0 {
			t.Errorf("%d bytes written at rest", wrote)
		}
		check("rested")
		l.verifyOK("rested")
		if plain {
			return df155Size(l.s)
		}
		if paid == 0 {
			t.Error("no pack paid for its rewrite")
		}
		stacks, blocks, c := hsMembers(t, l), jhMembers(t, l), df23Codecs(l.s)
		if len(stacks) == 0 || c[packCodecNum] == 0 || c[packCodecRel2] == 0 {
			t.Errorf("%d in stacks, %d in blocks, codecs %v", len(stacks), len(blocks), c)
		}
		// a peer takes the closures of all of them and proves each over the bases it then has
		dst := newAuthLab(t)
		sent := 0
		for _, k := range slices.Concat(df155Keys(stacks), df155Keys(blocks)) {
			var wire bytes.Buffer
			mustOK(t, l.s.ExportAuthorityClosure(sha256.Sum256(l.want[k]), &wire))
			mustOK(t, dst.s.ImportAuthorityClosure(&wire))
			dst.put(k, l.want[k])
			sent++
		}
		dst.exact("peer")
		dst.verifyOK("peer")
		t.Logf("%d stacks, %d joint, %d sent, %d packs paid, codecs %v", len(stacks), len(blocks), sent, paid, c)
		return df155Size(l.s)
	}
	var shared, plain int64
	t.Run("all forms", func(t *testing.T) { shared = run(t, false) })
	t.Run("none", func(t *testing.T) { plain = run(t, true) })
	if t.Failed() {
		return
	}
	if t.Logf("%d bytes in packs with the shared forms, %d without", shared, plain); shared >= plain {
		t.Fatal("sharing does not pay")
	}
}

func df155Keys(m map[string]*authRecord) (ks []string) {
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return
}
