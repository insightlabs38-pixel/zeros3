package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestDF195GroupLifecycle: one served store through what DF192 to DF195 built. A program arrives under a directory that says nothing of its relatives and is
// stored over one of them, found by its sketch (DF192), because machine code adds enough to its pack for a delta (DF195); its chunks are code records
// (DF193). Small documents, whose family the pack holds, get no delta though they are named as badly, and their pack is read by the unit against an
// anchor (DF194). Then the process dies, most of the content goes and packs are rewritten. Every byte is compared, whole and in ranges.
func TestDF195GroupLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := maintNow
	t.Cleanup(func() { maintNow = old })
	l := newDF171(t, defaultServeOptimizePolicy())
	l.c.t = time.Now()
	maintNow = l.c.now
	days := func(n int) {
		t.Helper()
		for range n {
			l.c.add(24 * time.Hour)
			l.settle()
		}
	}
	codecs := func() map[byte]int {
		t.Helper()
		out, st := map[byte]int{}, l.s.packSnap()
		for i, p := range st.packs {
			if !p.open && !st.isGone(uint32(i)) {
				_, es, err := loadPackFile(p.path)
				mustOK(t, err)
				for c, n := range df137Codecs(es) {
					out[c] += n
				}
			}
		}
		return out
	}
	ranges := func(stage string) {
		t.Helper()
		l.check()
		r := rand.New(rand.NewPCG(195, 4))
		l.s.purgeReadCaches()
		for k, want := range l.want {
			_, m := repManifestOf(t, l.s, "b", k)
			for range 3 {
				at := r.Int64N(m.TotalLength)
				n := min(1+r.Int64N(20<<10), m.TotalLength-at)
				if got := repReadAll(t, l.s, m, byteRange{at, at + n - 1}); !bytes.Equal(got, want[at:at+n]) {
					t.Fatalf("%s: %s differs in %d bytes at %d", stage, k, n, at)
				}
			}
		}
	}

	prog := df193X86(1, 700<<10)
	next := func(b []byte, seed uint64) []byte { // functions are inserted and replaced
		b = slices.Clone(b)
		for i := range 6 {
			b = slices.Insert(b, (i+1)*(90<<10), df193X86(seed*10+uint64(i), 9<<10)...)
		}
		return b
	}
	l.put("bin/amber/tool", prog)
	docs := jhHistory(1950, 7, 100<<10)
	for i, v := range docs[:5] {
		l.put(fmt.Sprintf("doc/amber/%d", i), v)
	}
	for k, v := range df194Collection(195, 400) {
		l.put("set/"+k, v)
	}
	l.s.sealSegments()
	days(2)
	v2 := next(prog, 2)
	if n := l.arrive("bin/birch/tool", v2); n == 0 || !l.over("bin/birch/tool", "bin/amber/tool") && !l.over("bin/amber/tool", "bin/birch/tool") {
		t.Fatalf("a program: %d nominated, no delta between versions", n)
	}
	l.arrive("bin/cedar/tool", next(v2, 3))
	for i, d := range []string{"birch", "cedar"} {
		n := l.arrive("doc/"+d+"/text", docs[i+5])
		if last := l.q.st.Last; n == 0 || last.PackHeld == 0 {
			t.Fatalf("a document: %d nominated, %+v", n, last)
		}
	}
	if n := l.records("doc/"); n != 0 {
		t.Fatalf("%d documents of a family that its pack holds became records", n)
	}
	days(6)
	c := codecs()
	t.Logf("codecs %v, features %v", c, l.s.formatSnapshot().Features)
	if c[packCodecCode] == 0 || c[packCodecRefUnits] == 0 || c[packCodecRel2] == 0 {
		t.Fatalf("not all forms are there: %v", c)
	}
	for _, f := range []string{packCodeFeature, packRef3Feature} {
		if !slices.Contains(l.s.formatSnapshot().Features, f) {
			t.Fatalf("no feature %s", f)
		}
	}
	ranges("settled")

	l.reopen(false)
	ranges("after a crash")
	i := 0
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range l.want {
			if !yield(k) {
				return
			}
		}
	}) {
		if i++; strings.HasPrefix(k, "set/") && i%4 != 0 || k == "bin/amber/tool" || k == "doc/amber/0" {
			l.del(k)
		}
	}
	l.put("bin/dune/tool", next(l.want["bin/cedar/tool"], 4))
	l.put("doc/heath/text", append(slices.Clone(docs[6]), fmt.Sprintln("the end")...))
	days(12)
	if n := l.records("doc/"); n != 0 {
		t.Fatalf("%d documents became records after the deletions", n)
	}
	ranges("after deletions")
	l.reopen(true)
	if vr, err := l.s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}
}
