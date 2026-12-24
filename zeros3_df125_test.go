package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func df125Cache(dir string) *rgPlanCache {
	return &rgPlanCache{dir: dir, budget: 1 << 30, start: time.Now(), used: map[string]bool{}}
}

func df125Key(i int) (k [32]byte) {
	k[0], k[1], k[31] = byte(i), byte(i>>8), 7
	return k
}

// TestDF125PlanSegments: small entries share segments across passes; a rewritten entry replaces the older one
// whatever file either lives in, a removed one stays removed, and a damaged segment is a miss that is dropped.
func TestDF125PlanSegments(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pc")
	val := func(i, gen int) []byte { return fmt.Appendf(nil, "entry %d generation %d", i, gen) }
	big := genRandomBytes(5, 3*rgPlanSmallEntry)
	files := func(pat string) []string { m, _ := filepath.Glob(filepath.Join(dir, pat)); return m }
	want := map[int][]byte{}
	put := func(c *rgPlanCache, i int, b []byte) { c.put('E', df125Key(i), b); want[i] = b }
	check := func(what string) {
		t.Helper()
		c := df125Cache(dir)
		for i := range 60 {
			if got := c.get('E', df125Key(i)); string(got) != string(want[i]) {
				t.Fatalf("%s: entry %d reads %d bytes, want %d", what, i, len(got), len(want[i]))
			}
			if c.has('E', df125Key(i)) != (want[i] != nil) {
				t.Fatalf("%s: has(%d) disagrees", what, i)
			}
		}
		if c.st.Corrupt != 0 {
			t.Fatalf("%s: %d corrupt", what, c.st.Corrupt)
		}
	}
	c := df125Cache(dir)
	for i := range 40 {
		put(c, i, val(i, 0))
	}
	c.finish(false)
	if len(files("B*")) != 1 || len(files("E*")) != 0 || c.st.Files != 1 || c.st.Entries != 40 {
		t.Fatalf("40 small entries: %d segments, %d files, %+v", len(files("B*")), len(files("E*")), c.st)
	}
	check("first pass")
	c = df125Cache(dir) // grow one past the bound, replace one, add one
	put(c, 3, big)
	put(c, 4, val(4, 1))
	put(c, 40, val(40, 1))
	c.finish(false)
	if len(files("B*")) != 2 || len(files("E*")) != 1 {
		t.Fatalf("second pass: %d segments, %d files", len(files("B*")), len(files("E*")))
	}
	check("grown and replaced")
	c = df125Cache(dir) // and back
	put(c, 3, val(3, 2))
	c.finish(false)
	if len(files("E*")) != 0 {
		t.Fatal("the shrunk entry's file is left")
	}
	check("shrunk")
	for gen := 3; gen < 3+2*rgPlanSmallSegs; gen++ {
		c = df125Cache(dir)
		put(c, gen%40, val(gen%40, gen))
		c.finish(false)
		if n := len(files("B*")); n > rgPlanSmallSegs {
			t.Fatalf("%d segments", n)
		}
		check(fmt.Sprint("generation ", gen))
	}
	c = df125Cache(dir) // a complete pass keeps what it used
	for i := range 41 {
		if i%2 == 0 {
			c.touch('E', df125Key(i))
		} else {
			delete(want, i)
		}
	}
	c.start = time.Now().Add(time.Second) // file times come from a coarser clock: a short pass starts "after" its files
	c.finish(true)
	if c.st.Entries != 21 || c.st.Files != 1 {
		t.Fatalf("complete pass: %+v", c.st)
	}
	check("complete pass")
	segs := files("B*")
	b, err := os.ReadFile(segs[0])
	mustOK(t, err)
	for _, bad := range [][]byte{nil, b[:3], b[:len(b)/2], append(slices.Clone(b[:9]), append([]byte{b[9] ^ 1}, b[10:]...)...)} {
		mustOK(t, os.WriteFile(segs[0], bad, 0o644))
		c = df125Cache(dir)
		if c.get('E', df125Key(0)) != nil || c.st.Corrupt != 1 || fileExists(segs[0]) {
			t.Fatalf("a segment damaged to %d bytes: %+v", len(bad), c.st)
		}
		mustOK(t, os.WriteFile(segs[0], b, 0o644))
	}
	check("restored")
}

// TestDF125DraftEviction: a finished family slice removes the entries only its own families' earlier slices used,
// and nothing a whole-store pass or another family's slice may read again.
func TestDF125DraftEviction(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pc")
	a, b := optScope{"b", "a/"}, optScope{"b", "b/"}
	drafts := &rgPlanDrafts{}
	big := genRandomBytes(6, 3*rgPlanSmallEntry) // odd keys get files of their own
	body := func(i int) []byte {
		if i%2 == 1 {
			return big
		}
		return []byte("small")
	}
	pass := func(settled bool, sc []optScope, keys ...int) *rgPlanCache {
		c := df125Cache(dir)
		c.drafts, c.scopes, c.settled = drafts, sc, settled
		for _, i := range keys {
			if c.get('P', df125Key(i)) == nil {
				c.put('P', df125Key(i), body(i))
			}
		}
		c.finish(sc == nil && settled)
		return c
	}
	holds := func(what string, keys ...int) {
		t.Helper()
		c := df125Cache(dir)
		for i := range 20 {
			if got := c.has('P', df125Key(i)); got != slices.Contains(keys, i) {
				t.Fatalf("%s: entry %d present=%v", what, i, got)
			}
		}
	}
	pass(true, nil, 0, 1)                       // the whole store
	pass(false, []optScope{a}, 2, 3)            // an unfinished slice of a
	pass(true, []optScope{b}, 4, 5)             // b
	pass(false, []optScope{a}, 6, 7)            // a again, unfinished: 2 and 3 may still be wanted
	holds("unfinished", 0, 1, 2, 3, 4, 5, 6, 7) //
	pass(true, []optScope{a, b}, 4, 5, 6, 8, 9) // both: 2, 3 and 7 are superseded, the whole pass's entries are not
	holds("both families", 0, 1, 4, 5, 6, 8, 9)
	pass(true, []optScope{a}, 10) // a alone does not see what the joint slice used
	holds("one family", 0, 1, 4, 5, 6, 8, 9, 10)
	pass(true, []optScope{a}, 11)
	holds("one family again", 0, 1, 4, 5, 6, 8, 9, 11)
	pass(true, nil, 0, 11)
	holds("whole store", 0, 11)
	if len(drafts.by) != 1 { // 11, which the pass used: since DF171 a's next slice may still replace it
		t.Fatalf("%d drafts after a whole pass", len(drafts.by))
	}
}

// TestDF125ObjectiveBelow: the bounded objective is the exact one below its limit and +Inf otherwise, over random
// walks that leave reads unpriced, and never disturbs the exact objective.
func TestDF125ObjectiveBelow(t *testing.T) {
	l := df24Lab(t)
	for _, w := range []struct{ read, whole float64 }{{0, 0}, {40, 0}, {0, 0.2}, {40, 0.2}} {
		g := df24Graph(t, l.s, OptimizePolicy{ReadWeight: w.read, WholeWeight: w.whole})
		sel := make([]int32, len(g.nodes))
		e, ref := newRGEval(g, sel), newRGEval(g, sel)
		rnd := rand.New(rand.NewPCG(125, 1))
		cut := 0
		for step := range 600 {
			v := rnd.IntN(len(g.nodes))
			o := int32(rnd.IntN(len(g.nodes[v].opts)))
			old := e.sel[v]
			e.set(int32(v), o)
			ref.set(int32(v), o)
			if !e.feasible(int32(v)) {
				e.set(int32(v), old)
				ref.set(int32(v), old)
				continue
			}
			j := ref.objective()
			limit := j + []float64{-5000, -1, 1, 5000, math.Inf(1)}[step%5]
			got := e.objectiveBelow(limit)
			if j < limit && math.Abs(got-j) > 1e-3 || j >= limit && !math.IsInf(got, 1) && math.Abs(got-j) > 1e-3 {
				t.Fatalf("step %d weights %v: objective %f below %f reads %f", step, w, j, limit, got)
			}
			if math.IsInf(got, 1) {
				cut++
			}
		}
		if d := e.objective() - ref.objective(); math.Abs(d) > 1e-3 {
			t.Fatalf("weights %v: %f apart after cuts", w, d)
		}
		if (w.read > 0 || w.whole > 0) && cut == 0 {
			t.Fatalf("weights %v: nothing cut", w)
		}
	}
}

// TestDF125AnalysisSlices: a budgeted analysis-only pass caches its work and publishes nothing; repeated ones reach
// the plan and the published bytes of an unbounded pass, and a lean pass publishes what a reporting pass does.
func TestDF125AnalysisSlices(t *testing.T) {
	l, m := df28Lab0(t, 6), df28Lab0(t, 6)
	full := df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
	slicesRun := 0
	for {
		rep := df24Optimize(t, m, OptimizePolicy{WorkBudget: 2 << 20, analyze: true, lean: true, AuthPolicy: AuthPolicy{Apply: true}})
		if rep.Deferred == 0 {
			if rep.Applied != full.Applied || len(rep.Changes) != len(full.Changes) {
				t.Fatalf("applied %d of %d, unbounded %d of %d", rep.Applied, len(rep.Changes), full.Applied, len(full.Changes))
			}
			break
		}
		if len(rep.Changes) != 0 || rep.Applied != 0 {
			t.Fatalf("a deferred analysis pass published: %+v", rep.Changes)
		}
		if slicesRun++; slicesRun > 60 {
			t.Fatal("analysis passes do not converge")
		}
	}
	if slicesRun < 2 {
		t.Fatalf("the budget deferred only %d passes", slicesRun)
	}
	a, b := df24Optimize(t, l, OptimizePolicy{}), df24Optimize(t, m, OptimizePolicy{})
	if a.Current != b.Current {
		t.Fatalf("published states differ:\n%+v\n%+v", a.Current, b.Current)
	}
	l.exact("unbounded")
	m.exact("sliced")
}

// df28Lab0 is df28Lab's history before any optimization.
func df28Lab0(t *testing.T, fams int) *authLab {
	l := newAuthLab(t)
	for fam := range fams {
		v := b5Text(uint64(9000+fam), 192<<10)
		for i := range 3 {
			l.put(fmt.Sprintf("f%03d/v%d", fam, i), v)
			v = b5Mutate(v, uint64(fam*100+i), 10)
		}
	}
	l.reclaim()
	return l
}

// TestDF125DefaultLocality: every entry point plans with the one default slack, and a trial at the verify slack
// reuses the verified program instead of matching again.
func TestDF125DefaultLocality(t *testing.T) {
	want := []int{rgDefaultLocality}
	if p := (OptimizePolicy{}).norm(); !slices.Equal(p.Locality, want) || !slices.Equal(defaultServeOptimizePolicy().Locality, want) {
		t.Fatalf("defaults %v and %v", p.Locality, defaultServeOptimizePolicy().Locality)
	}
	l := df24Lab(t)
	for _, loc := range [][]int{{32}, {0}, {0, 32, 256}, {256, 0}} {
		var sig [2]string
		for i, off := range []bool{false, true} {
			p := df24NoCache(OptimizePolicy{Locality: loc})
			p.noWarmVerify = off
			sig[i] = fmt.Sprint(df24Sig(df24Graph(t, l.s, p)))
		}
		if sig[0] != sig[1] {
			t.Fatalf("locality %v: verification ahead changes the graph (%d and %d bytes of signature)", loc, len(sig[0]), len(sig[1]))
		}
	}
}

// TestDF125OverlappedReads: long whole reads of delta records are exact at every size around the step bounds, can
// be abandoned after any piece, and with damaged base bytes end in an error after exact bytes only.
func TestDF125OverlappedReads(t *testing.T) {
	l := newAuthLab(t)
	base := b5Text(1251, 5<<20+3)
	sizes := []int{authOverlapMin - 1, authOverlapMin, authOverlapMin + 1, authReadPiece + authOverlapPiece, authReadPiece + authOverlapPiece + 1,
		authReadPiece + 3*authOverlapPiece, 5<<20 + 3}
	l.put("base", base)
	for i, n := range sizes {
		l.put(fmt.Sprintf("v%d", i), b5Mutate(base[:n], uint64(i), 40))
	}
	l.reclaim()
	df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, noJoint: true}}) // v6 has to stay a plain delta: its base is damaged below
	l.reclaim()
	deltas := 0
	read := func(key string, stop int) ([]byte, error) {
		want := l.want[key]
		rd := l.s.openObjectReader(l.man(key), byteRange{0, int64(len(want)) - 1})
		defer rd.close()
		in := rd
		if p, ok := in.(*primedReader); ok {
			in = p.rd
		}
		if r, ok := in.(*authObjReader); ok {
			deltas++
			if r.overlap != (len(want) >= authOverlapMin) {
				t.Fatalf("%s of %d bytes: overlap %v", key, len(want), r.overlap)
			}
		}
		var got []byte
		for k := 0; k != stop; k++ {
			b, err := rd.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				if _, again := rd.next(); again == nil || again == io.EOF {
					t.Fatalf("%s: a failed read continued: %v", key, again)
				}
				return got, err
			}
			got = append(got, b...)
		}
		return got, nil
	}
	for key, want := range l.want {
		for stop := -1; stop < 7; stop++ {
			got, err := read(key, stop)
			if err != nil || stop < 0 && !bytes.Equal(got, want) || !bytes.HasPrefix(want, got) {
				t.Fatalf("%s stopped after %d: %d of %d bytes, %v", key, stop, len(got), len(want), err)
			}
		}
	}
	if deltas == 0 {
		t.Fatal("no authority reads")
	}
	if n := l.s.auth.active.Load(); n != 0 {
		t.Fatalf("%d reads still active", n)
	}
	// Damage one component of the largest delta's closure, past its first pieces.
	sha, err := decodeHexSHA256(l.man("v6").ObjectSHA256)
	mustOK(t, err)
	rec, err := l.s.authLoad(sha)
	mustOK(t, err)
	if rec == nil || len(rec.Bases) == 0 {
		t.Skip("the largest version kept no delta")
	}
	brec, err := l.s.authLoad(rec.Bases[0].SHA)
	mustOK(t, err)
	corruptChunkAnyLayout(t, l.s, brec.Pieces[len(brec.Pieces)*3/4].SHA)
	l.offline(func() {})
	got, err := read("v6", -1)
	if err == nil || !bytes.HasPrefix(l.want["v6"], got) || len(got) == 0 || len(got) == len(l.want["v6"]) {
		t.Fatalf("damaged base: %d exact=%v bytes, error %v", len(got), bytes.HasPrefix(l.want["v6"], got), err)
	}
}

// TestDF125SiblingDirectories: a slice of one new version directory plans it against its recent siblings, whichever
// directory level holds the version, within the bound, and leaves other directories alone.
func TestDF125SiblingDirectories(t *testing.T) {
	for _, c := range []struct {
		prefix     string
		n          int
		shape, dir string
	}{
		{"pkg/v1.2.3/", 2, "pkg/v#/", "pkg/v1.2.3/"}, {"pkg/v1.2.3/lib/", 2, "pkg/v#/", "pkg/v1.2.3/"},
		{"pkg/v1.2.3/lib/", 3, "pkg/v#/lib/", "pkg/v1.2.3/lib/"}, {"pkg/lib/", 2, "", ""}, {"", 0, "", ""},
		{"2026/12/22/", 3, "#/#/#/", "2026/12/22/"}, {"a1/", 2, "", ""},
	} {
		if shape, dir := optDirShape(c.prefix, c.n); shape != c.shape || dir != c.dir {
			t.Fatalf("%q at %d: %q %q", c.prefix, c.n, shape, dir)
		}
	}
	x := newOptSiblings([]optScope{{"b", "p/v9/"}, {"b", "plain/"}})
	at := time.Unix(1e9, 0)
	add := func(bucket, key string, age int, size int64) bool {
		return x.add(liveMan{bucket: bucket, key: key, man: manifestV1{TotalLength: size, CreatedAt: at.Add(-time.Duration(age) * time.Hour)}})
	}
	for i := range 12 {
		if !add("b", fmt.Sprintf("p/v%d/lib/f", 100-i), i, 1<<20) {
			t.Fatal("a sibling was not recognized")
		}
	}
	if add("c", "p/v1/f", 0, 1) || add("b", "q/v1/f", 0, 1) || add("b", "p/f", 0, 1) || add("b", "plain2/f", 0, 1) {
		t.Fatal("a directory of another bucket or shape was taken")
	}
	in, rest := x.pick()
	if len(in) != optSiblingDirs || len(rest) != 12-optSiblingDirs || in[0].scope != (optScope{"b", "p/v100/"}) || in[7].scope.Prefix != "p/v93/" {
		t.Fatalf("picked %d, left %d", len(in), len(rest))
	}
	x = newOptSiblings([]optScope{{"b", "p/v9/"}})
	add("b", "p/v8/f", 1, optSiblingBytes/2)
	add("b", "p/v7/f", 2, optSiblingBytes)
	add("b", "p/v6/f", 3, 1)
	if in, rest := x.pick(); len(in) != 1 || len(rest) != 2 {
		t.Fatalf("content bound: picked %d, left %d", len(in), len(rest))
	}

	l := newAuthLab(t)
	v := b5Text(1252, 300<<10)
	for i := range 4 {
		l.put(fmt.Sprintf("pkg/v1.%d/bin/tool", i), v)
		l.put(fmt.Sprintf("other/x%d/tool", i), b5Text(uint64(1260+i), 60<<10))
		v = b5Mutate(v, uint64(i), 12)
	}
	l.reclaim()
	rep := df24Optimize(t, l, OptimizePolicy{scopes: []optScope{{"b", "pkg/v1.3/bin/"}}, AuthPolicy: AuthPolicy{Apply: true}})
	if rep.Nodes < 4 || rep.Nodes >= 8 || rep.Failed != 0 { // (retire-all keeps an intermediate record)
		t.Fatalf("slice planned %d contents, failed %d", rep.Nodes, rep.Failed)
	}
	linked := false
	for _, ch := range rep.Changes {
		linked = linked || ch.Status == "done" && len(ch.Bases) > 0
		if !strings.HasPrefix(ch.Key, "pkg/") {
			t.Fatalf("changed %s", ch.Key)
		}
	}
	if !linked {
		t.Fatalf("no version became a delta of a sibling: %+v", rep.Changes)
	}
	l.exact("siblings")
}

// TestDF125SearchHints: a hinted search returns what the plain one does, whatever the hint.
func TestDF125SearchHints(t *testing.T) {
	rnd := rand.New(rand.NewPCG(125, 2))
	for n := range 40 {
		us, cs := make([]rgUnit, n), make([]rgCopy, n)
		var at int64
		for i := range n {
			at += int64(rnd.IntN(3))
			ln := int64(1 + rnd.IntN(9))
			us[i], cs[i] = rgUnit{tpos: at, tend: at + ln}, rgCopy{tpos: at, n: ln}
			at += ln
		}
		for a := int64(-1); a <= at+1; a++ {
			u, c := rgFirstUnit(us, a), rgFirstCopy(cs, a)
			for h := range n + 3 {
				if rgFirstUnitFrom(us, a, h) != u || rgFirstCopyFrom(cs, a, h) != c {
					t.Fatalf("%d items, position %d, hint %d", n, a, h)
				}
			}
		}
	}
}

// df125LooseOver sums the loose chunk files larger than a filesystem block.
func df125LooseOver(t *testing.T, l *authLab) (n int64) {
	for sum := range df101LooseFiles(t, l.s.root) {
		if fi, err := os.Stat(l.s.chunkPath(sum)); err == nil && fi.Size() > 4096 {
			n += fi.Size()
		}
	}
	return n
}

// TestDF125MaterializedChunksPacked: the CDC chunks of a delta turned back into CDC, and of a container's decoded
// stream, are written compressed into packs, not left as raw loose files no online pass would pack.
func TestDF125MaterializedChunksPacked(t *testing.T) {
	base := b8Tree(125, 40)
	text := func(k uint64) []byte { return b8Tar(t, b8Edit(base, k), int64(k)) }
	t.Run("revert", func(t *testing.T) {
		l := newAuthLab(t)
		for i := range 3 {
			l.put(fmt.Sprintf("k%d", i), text(uint64(i)))
		}
		l.migrate(AuthPolicy{MinSaving: 0.05})
		l.reclaim()
		before := df125LooseOver(t, l)
		st, _ := l.s.AuthorityStatus()
		if st.ByForm["delta"] == 0 {
			t.Fatalf("no delta body: %+v", st)
		}
		for range 2 {
			for k := range l.want {
				sha, _ := decodeHexSHA256(l.man(k).ObjectSHA256)
				if err := l.s.AuthorityRevert(sha); err != nil {
					t.Fatal(err)
				}
			}
		}
		if after := df125LooseOver(t, l); after > before+materialFlushMin {
			t.Errorf("large loose chunks %d -> %d bytes", before, after)
		}
		l.exact("reverted")
		l.reclaim()
		l.exact("reclaimed")
		l.verifyOK("reclaimed")
	})
	t.Run("canonical", func(t *testing.T) {
		l := newAuthLab(t)
		raw := b5Text(9, 700<<10)
		for _, level := range []int{1, 6, 9} { // one stream, three containers
			l.put(fmt.Sprintf("r%d.gz", level), b8Gzip(t, raw, level))
		}
		before := df125LooseOver(t, l) // retire-all: the containers' own record pieces
		rep := b8Optimize(t, l, OptimizePolicy{})
		if rep.Canon == nil || rep.Canon.Materialized == 0 {
			t.Fatalf("no canonical stream was materialized: %+v", rep.Canon)
		}
		if after := df125LooseOver(t, l); after > before+materialFlushMin {
			t.Errorf("large loose chunks %d -> %d bytes after adopting the stream", before, after)
		}
		l.exact("canonical")
		l.verifyOK("canonical")
	})
}

// TestDF125OnlineWorkers: an online slice leaves processors to requests; other passes use them, paced ones stay serial.
func TestDF125OnlineWorkers(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	for _, c := range []struct {
		pol  OptimizePolicy
		want int
	}{{OptimizePolicy{}, 4}, {(&optSched{}).slicePolicy(), 2}, {OptimizePolicy{lean: true, yield: func() {}}, 1}} {
		if n := (&rgGraph{pol: c.pol}).planWorkers(); n != c.want {
			t.Errorf("lean %v paced %v: %d workers, want %d", c.pol.lean, c.pol.yield != nil, n, c.want)
		}
	}
	runtime.GOMAXPROCS(1)
	if n := (&rgGraph{pol: OptimizePolicy{lean: true}}).planWorkers(); n != 1 {
		t.Errorf("one processor: %d workers", n)
	}
}

// TestDF125LooseChunksPacked: raw loose chunks of ordinary size (a restored bundle, an older build's revert) join
// compressed packs, block-filling ones included; incompressible ones stay; the idle gate keeps the due time.
func TestDF125LooseChunksPacked(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts loose chunk files
	fixture := func(t *testing.T, text func(i int) bool) (string, *Store, map[string][]byte) {
		dir := t.TempDir()
		s := b4OpenMaint(t, dir)
		mustOK(t, s.CreateBucket("b"))
		want := map[string][]byte{}
		df85Put(t, s, want, "seed", df72Text(1, 2<<10))
		s.sealSegments()
		defer func(a bool, b int64) { smallObjectSegments, directPackMinBytes = a, b }(smallObjectSegments, directPackMinBytes)
		smallObjectSegments, directPackMinBytes = false, 0
		r := rand.New(rand.NewPCG(125, 7))
		for i := range 48 {
			n := 32 << 10 // fills its blocks
			if i%2 == 1 {
				n += 2000
			}
			b := df72Text(100+i, n)[:n]
			if !text(i) {
				for j := range b {
					b[j] = byte(r.Uint32())
				}
			}
			df85Put(t, s, want, fmt.Sprintf("k%03d", i), b)
		}
		return dir, s, want
	}
	for _, c := range []struct {
		name     string
		text     func(i int) bool
		min, max int
	}{
		{"text", func(int) bool { return true }, 44, 1 << 20},
		{"filled-random", func(i int) bool { return i%2 == 1 }, 20, 40}, // the random half must not hold back the text half
		{"random", func(int) bool { return false }, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, s, want := fixture(t, c.text)
			df101Age(t, dir, 1000*time.Hour)
			before := df101LiveLoose(t, s, dir)
			rep := df85Pass(t, s, df72TestOpts())
			if before < 48 || rep.LoosePacked < c.min || rep.LoosePacked > c.max {
				t.Errorf("packed %d of %d loose files, want %d to %d", rep.LoosePacked, before, c.min, c.max)
			}
			b4Check(t, s, want)
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
	t.Run("idle", func(t *testing.T) {
		_, s, _ := fixture(t, func(int) bool { return true })
		defer s.Close()
		time.Sleep(10 * time.Millisecond) // every file predates the mark
		var rep MaintReport
		for range 4 {
			if rep = df85Pass(t, s, df72TestOpts()); s.maintIdleAt.Load() != nil {
				break
			}
		}
		k := s.maintIdleAt.Load()
		if k == nil || rep.LooseDue == nil {
			t.Fatalf("no idle state (%v) or no due time (%v)", k, rep.LooseDue)
		}
		if k.due.IsZero() || k.due.After(*rep.LooseDue) {
			t.Errorf("an idle store wakes at %v, its loose files fall due at %v", k.due, *rep.LooseDue)
		}
	})
}
