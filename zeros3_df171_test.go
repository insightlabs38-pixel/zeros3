package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// df171Lab is a store with a runner and a scheduler on a virtual clock that can be closed, reopened and left as a crash leaves it.
type df171Lab struct {
	t    *testing.T
	dir  string
	s    *Store
	q    *optSched
	r    *maintRunner
	c    *df27Clock
	pol  OptimizePolicy
	want map[string][]byte
}

func newDF171(t *testing.T, pol OptimizePolicy) *df171Lab {
	l := &df171Lab{t: t, dir: t.TempDir(), c: &df27Clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, pol: pol, want: map[string][]byte{}}
	l.open()
	mustOK(t, l.s.CreateBucket("b"))
	t.Cleanup(func() { l.s.Close() })
	return l
}

func (l *df171Lab) open() {
	l.t.Helper()
	s, err := openStoreWith(l.dir, true, true, true)
	mustOK(l.t, err)
	l.s, l.q = s, newOptSched(l.pol, time.Minute, time.Hour, 0)
	l.q.now = l.c.now
	l.q.attach(s)
	l.r = &maintRunner{s: s, opt: defaultMaintOptions(), keepLast: 0, kick: make(chan struct{}, 1), sched: l.q}
}

// reopen restarts: progress is kept as of the last slice or pass, and at shutdown when clean.
func (l *df171Lab) reopen(clean bool) {
	l.t.Helper()
	if clean {
		l.q.save()
	}
	l.s.optQ.Store(nil)
	mustOK(l.t, l.s.Close())
	l.open()
}

func (l *df171Lab) put(k string, v []byte) {
	l.t.Helper()
	_, err := l.s.PutObject("b", k, v, "application/octet-stream", nil)
	mustOK(l.t, err)
	l.want[k] = v
}

func (l *df171Lab) del(k string) {
	l.t.Helper()
	mustOK(l.t, l.s.DeleteObject("b", k))
	delete(l.want, k)
}

// settle runs what is due for an hour; it returns the scopes of the family slices and how many slices took the whole store.
func (l *df171Lab) settle() (whole int) {
	l.t.Helper()
	for range 30 {
		l.c.add(time.Hour)
		n := l.q.st.Slices
		did := l.r.optimizeDue(l.t.Context())
		if l.q.st.Slices > n && l.q.st.Last.Whole {
			whole++
		}
		if l.q.st.Last != nil && l.q.st.Last.Error != "" {
			l.t.Fatal(l.q.st.Last.Error)
		}
		l.r.passWith(l.t.Context(), true)
		if l.r.last.Error != "" {
			l.t.Fatal(l.r.last.Error)
		}
		if !did && !l.r.last.continuation() {
			return whole
		}
	}
	l.t.Fatal("does not settle")
	return
}

func (l *df171Lab) pending() (fams []string, whole bool) {
	l.q.mu.Lock()
	defer l.q.mu.Unlock()
	for sc := range l.q.fams {
		fams = append(fams, sc.Prefix)
	}
	slices.Sort(fams)
	return fams, l.q.all != nil
}

// forms is how every live content is stored.
func (l *df171Lab) forms() map[string]string {
	l.t.Helper()
	out := map[string]string{}
	for k := range l.want {
		_, m := repManifestOf(l.t, l.s, "b", k)
		sha, err := decodeHexSHA256(m.ObjectSHA256)
		mustOK(l.t, err)
		r, err := l.s.authLoad(sha)
		mustOK(l.t, err)
		if out[k] = "chunks"; r != nil {
			b, err := r.marshal()
			mustOK(l.t, err)
			out[k] = fmt.Sprintf("%x", b)
		}
	}
	return out
}

func (l *df171Lab) check() {
	l.t.Helper()
	for k, w := range l.want {
		_, got, err := l.s.GetObject("b", k)
		mustOK(l.t, err)
		if string(got) != string(w) {
			l.t.Fatalf("%s differs", k)
		}
	}
	res, err := l.s.Verify(true)
	mustOK(l.t, err)
	if !res.OK() {
		l.t.Fatalf("verify: %+v", res.Issues[0])
	}
}

// TestDF171SettledFamilies: skipping the offers of settled families changes no plan. Three histories live a life of arrivals and
// retirements in two stores, one of which offers blocks to every family in every slice; every record is the same after each step, and the
// other store reports settled families. A family that changes is planned again.
func TestDF171SettledFamilies(t *testing.T) {
	planEveryFamily(t)
	pol := defaultServeOptimizePolicy()
	a := newDF171(t, pol)
	pol.noFamilyMemo = true
	b := newDF171(t, pol)
	hist := [][][]byte{jhHistory(11, 14, 120<<10), jhHistory(12, 14, 90<<10), jhHistory(13, 14, 60<<10)}
	both := func(f func(l *df171Lab)) { f(a); f(b) }
	same := func(stage string) {
		t.Helper()
		x, y := a.forms(), b.forms()
		if !maps.Equal(x, y) {
			for k := range x {
				if x[k] != y[k] {
					t.Errorf("%s: %s is stored in another way", stage, k)
				}
			}
			t.FailNow()
		}
	}
	both(func(l *df171Lab) {
		for i := range 9 {
			for h := range hist {
				l.put(fmt.Sprintf("h%d/%02d", h, i), hist[h][i])
			}
		}
		l.settle()
	})
	same("loaded")
	joint := 0
	for _, f := range jhMembers(t, &authLab{t: t, s: a.s, want: a.want}) {
		joint += b2i(f != nil)
	}
	if joint == 0 {
		t.Fatal("no version lives in a block: the fixture tests nothing")
	}
	whole := func(l *df171Lab) *OptSliceReport {
		l.q.sweepDue()
		if l.settle() == 0 {
			t.Fatal("no whole-store slice")
		}
		return l.q.st.Last
	}
	both(func(l *df171Lab) {
		if r := whole(l); r.Changes != 0 {
			t.Fatalf("a settled store changed: %+v", r)
		}
	})
	sigs := func(l *df171Lab) (old, all int) {
		p := l.pol.norm()
		p.lean = true
		g, err := l.s.rgBuild(t.Context(), p)
		mustOK(t, err)
		defer g.close()
		mustOK(t, g.generate(t.Context()))
		return len(g.famOld), len(g.famSig)
	}
	if old, all := sigs(a); old == 0 || old != all {
		t.Fatalf("%d of %d contents in settled families", old, all)
	}
	if old, all := sigs(b); old+all != 0 {
		t.Fatal("the control has the memo")
	}
	for i := 9; i < 14; i++ {
		h := i % 3
		both(func(l *df171Lab) {
			l.put(fmt.Sprintf("h%d/%02d", h, i), hist[h][i])
			l.del(fmt.Sprintf("h%d/%02d", h, i-9))
		})
		if old, all := sigs(a); old == 0 || old == all {
			t.Fatalf("step %d: %d of %d settled after one family changed", i, old, all)
		}
		both(func(l *df171Lab) { l.settle() })
		same(fmt.Sprint("arrival ", i))
	}
	both(func(l *df171Lab) { whole(l) })
	same("swept")
	both((*df171Lab).check)
}

// TestDF171Resume: a restart continues with exactly the families that were pending or that the journal names after the last save, be
// it a clean stop or a crash; a settled store has nothing to do, and what a crash left is planned like it would have been.
func TestDF171Resume(t *testing.T) {
	planEveryFamily(t)
	l := newDF171(t, defaultServeOptimizePolicy())
	if fams, whole := l.pending(); !whole || len(fams) != 0 {
		t.Fatal("a new store is not due as a whole")
	}
	vs := jhHistory(21, 10, 80<<10)
	for i, v := range vs[:5] {
		l.put(fmt.Sprintf("a/%d", i), v)
		l.put(fmt.Sprintf("b/%d", i), v[:len(v)/2])
	}
	l.put("c/x", b5Text(2171, 50<<10))
	l.settle()
	for _, clean := range []bool{true, false} {
		l.reopen(clean)
		if fams, whole := l.pending(); whole || len(fams) != 0 || !l.q.status().Resumed {
			t.Fatalf("clean %v: a settled store has %v due (whole %v)", clean, fams, whole)
		}
		if n := l.q.st.Slices; l.settle() != 0 || l.q.st.Slices != n {
			t.Fatal("a slice ran on a settled store")
		}
	}
	// after the last save: a put, an overwrite, a delete, a multipart upload and a prune of a key no other change names
	l.put("a/5", vs[5])
	l.put("c/x", b5Text(2172, 50<<10))
	l.r.sched.save()
	l.put("d/y/z", vs[6])
	l.del("b/0")
	id, err := l.s.CreateMultipartUpload("b", "m/up", "application/octet-stream", nil)
	mustOK(t, err)
	etag, err := l.s.UploadPart("b", "m/up", id, 1, vs[7])
	mustOK(t, err)
	_, _, err = l.s.CompleteMultipartUpload("b", "m/up", id, []completedPart{{PartNumber: 1, ETag: etag}})
	mustOK(t, err)
	l.want["m/up"] = vs[7]
	keep := 0
	res, err := l.s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "c/x", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, l.s.ApplyHistoryPrune(&res))
	before, _ := l.pending()
	l.reopen(false)
	fams, whole := l.pending()
	if want := []string{"a/", "b/", "c/", "d/y/", "m/"}; whole || !slices.Equal(fams, want) || !slices.Equal(before, want) {
		t.Fatalf("after a crash %v are due (whole %v), before it %v", fams, whole, before)
	}
	if !l.q.pruned {
		t.Fatal("the prune is forgotten")
	}
	l.c.add(time.Hour)
	if l.r.optimizeDue(t.Context()); l.q.st.Last == nil || l.q.st.Last.Whole || l.q.st.Last.Families != 5 {
		t.Fatalf("the first slice after the crash: %+v", l.q.st.Last)
	}
	l.settle()
	if f := df41Form(t, l.s, vs[4]); f.Form != authFormDelta {
		t.Fatalf("the arrival after the save was not planned: form %d", f.Form)
	}
	l.check()
}

// TestDF171ResumeRefused: progress that does not describe this journal, build or policy is not used, nor is any kept while the whole
// store is due.
func TestDF171ResumeRefused(t *testing.T) {
	l := newDF171(t, defaultServeOptimizePolicy())
	path := filepath.Join(l.dir, rgPlanCacheDir, optProgressFile)
	l.q.save()
	if fileExists(path) {
		t.Fatal("progress was written while the whole store is due")
	}
	v := b5Text(2173, 90<<10)
	l.put("a/0", v)
	l.put("a/1", b5Mutate(v, 1, 5))
	l.settle()
	good, err := os.ReadFile(path)
	mustOK(t, err)
	refused := func(what string, want bool) {
		t.Helper()
		l.s.optQ.Store(nil)
		mustOK(t, l.s.Close())
		l.open()
		if _, whole := l.pending(); whole != want || l.q.status().Resumed == want {
			t.Fatalf("%s: whole store due %v, want %v", what, whole, want)
		}
	}
	refused("intact", false)
	for _, at := range []int{0, 5, len(good) / 2, len(good) - 1} {
		bad := slices.Clone(good)
		bad[at] ^= 1
		mustOK(t, os.WriteFile(path, bad, 0o644))
		refused(fmt.Sprint("byte ", at), true)
	}
	mustOK(t, os.WriteFile(path, good[:len(good)/2], 0o644))
	refused("torn", true)
	mustOK(t, os.Remove(path))
	refused("lost", true)
	mustOK(t, os.WriteFile(path, good, 0o644))
	l.pol.MaxDepth++
	refused("another policy", true)
	l.pol.MaxDepth--
	mustOK(t, os.WriteFile(path, good, 0o644))
	refused("restored", false)
	// a journal that is shorter, or as long with other bytes: another store's progress
	other := newDF171(t, l.pol)
	mustOK(t, os.MkdirAll(filepath.Join(other.dir, rgPlanCacheDir), 0o755))
	for i := range 6 {
		other.put(fmt.Sprint("o/", i), []byte("x"))
	}
	mustOK(t, os.WriteFile(filepath.Join(other.dir, rgPlanCacheDir, optProgressFile), good, 0o644))
	other.reopen(false)
	if _, whole := other.pending(); !whole {
		t.Fatal("took another store's progress")
	}
	// a copy of the store that went another way and has a journal of the same length: only its bytes tell
	l.s.optQ.Store(nil)
	mustOK(t, l.s.Close())
	twin := &df171Lab{t: t, dir: filepath.Join(t.TempDir(), "twin"), c: l.c, pol: l.pol, want: map[string][]byte{}}
	mustOK(t, os.CopyFS(twin.dir, os.DirFS(l.dir)))
	l.open()
	twin.open()
	t.Cleanup(func() { twin.s.Close() })
	l.put("n/1", []byte("x"))
	twin.put("n/2", []byte("x"))
	l.q.save()
	if a, b := l.s.projectionCursor(), twin.s.projectionCursor(); a != b {
		t.Fatalf("the journals differ in length: %+v, %+v", a, b)
	}
	ours, err := os.ReadFile(path)
	mustOK(t, err)
	twin.s.optQ.Store(nil)
	mustOK(t, twin.s.Close())
	mustOK(t, os.WriteFile(filepath.Join(twin.dir, rgPlanCacheDir, optProgressFile), ours, 0o644))
	twin.open()
	if _, whole := twin.pending(); !whole {
		t.Fatal("took the progress of a store that went another way")
	}
	// history folded past the saved position holds the net effect only
	df144Small(t, 1<<20)
	for i := range 200 {
		l.put("f/k", fmt.Append(nil, i))
	}
	l.s.optQ.Store(nil)
	if _, err := l.s.maintainJournalSeal(1); err != nil {
		t.Fatal(err)
	}
	if m := l.s.journal.log.st.Load().lastRun(); m == nil {
		t.Fatal("the fixture folded nothing")
	}
	refused("folded", true)
}

// TestDF171SweepPays: the whole store is due for its dead cache entries when their bytes times the time they were held equal the price
// of looking at it, at once when they are a quarter of the cache or a snapshot went, and never when nothing was removed.
func TestDF171SweepPays(t *testing.T) {
	const day, snap = 24 * time.Hour, "01710171-0171-4171-8171-017101710171"
	l := newDF171(t, OptimizePolicy{})
	q, c := l.q, l.c
	converge := func(took time.Duration, cache int64) {
		q.finish(nil, true, optConverged, took, &OptSliceReport{Reuse: &PlanReuse{Bytes: cache}})
		if q.all != nil {
			t.Fatal("still due")
		}
	}
	due := func() bool {
		_, whole, _, ok := q.take()
		if ok {
			q.running = false
		}
		return ok && whole
	}
	slice := func(cache int64) {
		q.finish(nil, false, optConverged, time.Second, &OptSliceReport{Reuse: &PlanReuse{Bytes: cache}})
	}
	converge(7*time.Second, 40e6) // 7 s are worth 100 MB for a day
	q.removed(&MaintReport{LiveSetOK: true, manifests: 1000})
	slice(50e6)
	q.removed(&MaintReport{LiveSetOK: true, manifests: 1000})
	if c.add(1000 * day); due() {
		t.Fatal("due though nothing was removed")
	}
	if _, ok := q.nextDue(); ok {
		t.Fatal("a wake-up without a reason")
	}
	q.removed(&MaintReport{LiveSetOK: true, manifests: 1000, ManifestsDeleted: 5}) // 10 MB more than 1000 contents took: 10 days
	if st := q.status(); st.DeadCacheBytes != 10e6 || st.SweepDue == nil {
		t.Fatalf("%+v", st)
	}
	c.add(4 * day)
	slice(52e6)
	q.removed(&MaintReport{LiveSetOK: true, manifests: 1000}) // 40 MB-days are paid; 12 MB pay the other 60 in 5
	for _, d := range []time.Duration{5*day - time.Hour, 2 * time.Hour} {
		if c.add(d); due() != (d == 2*time.Hour) {
			t.Fatalf("due at the wrong time (%v)", d)
		}
	}
	converge(14*time.Second, 41e6)
	if q.price != 14 || q.held != 0 || q.rent != 0 || q.pruned {
		t.Fatalf("after a slice: price %v held %v rent %v", q.price, q.held, q.rent)
	}
	q.removed(&MaintReport{LiveSetOK: true, manifests: 1000})
	q.removed(&MaintReport{LiveSetOK: true, manifests: 740, ManifestsDeleted: 260}) // a quarter of the store is gone
	if !due() {
		t.Fatal("not due with a quarter of the cache dead")
	}
	converge(14*time.Second, 41e6)
	q.removed(&MaintReport{LiveSetOK: true, ManifestsDeleted: 1000})
	if !due() {
		t.Fatal("not due with nothing left")
	}
	converge(time.Second, 16e6)
	// a snapshot that goes frees versions no commit names
	l.put("s/x", []byte("x"))
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "b"}))
	q.removed(&MaintReport{LiveSetOK: true, manifests: 1})
	if due() {
		t.Fatal("due for a new snapshot")
	}
	mustOK(t, l.s.deleteSnapshot(snap))
	q.removed(&MaintReport{LiveSetOK: true, manifests: 1})
	if c.add(time.Hour); !due() {
		t.Fatal("not due after a snapshot went")
	}
}

// TestDF171DraftsOfDeletedDirectories: an entry whose slice also covered a directory that has since been deleted is superseded by the
// next slice over the others; an unfinished slice over the whole store claims nothing.
func TestDF171DraftsOfDeletedDirectories(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pc")
	a, b := optScope{"b", "a/"}, optScope{"b", "b/"}
	drafts := &rgPlanDrafts{}
	pass := func(whole, settled bool, sc []optScope, lives map[optScope]bool, keys ...int) {
		c := df125Cache(dir)
		c.drafts, c.scopes, c.settled, c.lives = drafts, sc, settled, lives
		for _, i := range keys {
			if c.get('P', df125Key(i)) == nil {
				c.put('P', df125Key(i), []byte("x"))
			}
		}
		c.finish(whole && settled)
	}
	holds := func(what string, keys ...int) {
		t.Helper()
		c := df125Cache(dir)
		for i := range 9 {
			if got := c.has('P', df125Key(i)); got != slices.Contains(keys, i) {
				t.Fatalf("%s: entry %d present=%v", what, i, got)
			}
		}
	}
	both := map[optScope]bool{a: true, b: true}
	pass(true, false, nil, nil, 0)
	pass(false, true, []optScope{a, b}, both, 1, 2)
	pass(false, true, []optScope{b}, both, 2)
	holds("a lives", 0, 1, 2)
	pass(false, true, []optScope{b}, map[optScope]bool{b: true}, 3)
	holds("a is gone", 0, 3)
}

// TestDF171SignatureInputs: what the offers and the search read is in a family's signature: change any of it and the family is planned again.
func TestDF171SignatureInputs(t *testing.T) {
	l := newDF171(t, defaultServeOptimizePolicy())
	for i, v := range jhHistory(15, 9, 90<<10) {
		l.put(fmt.Sprintf("h/%d", i), v)
	}
	l.settle()
	pol := l.pol.norm()
	pol.lean, pol.noFamilyMemo = true, true
	g, err := l.s.rgBuild(t.Context(), pol)
	mustOK(t, err)
	defer g.close()
	mustOK(t, g.generate(t.Context()))
	g.pol.noFamilyMemo = false
	var fam []int32
	for i, nd := range g.nodes {
		if nd.live && nd.obj != nil {
			fam = append(fam, int32(i))
		}
	}
	near := map[int32][]int32{}
	link := func(a, b int32) { near[a], near[b] = append(near[a], b), append(near[b], a) }
	for i := 1; i < len(fam); i++ {
		link(fam[i-1], fam[i])
	}
	sig := func() [32]byte {
		t.Helper()
		g.signFamilies(map[int32][]int32{fam[0]: fam}, near)
		s, signed, _ := g.famSettled(fam)
		if !signed {
			t.Fatal("not signed")
		}
		return s
	}
	base := sig()
	slices.Reverse(near[fam[1]])
	if sig() != base {
		t.Fatal("the order in which edges were found counts")
	}
	a, b := g.nodes[fam[0]], g.nodes[fam[2]]
	comp := a.opts[a.curOpt].comps[0]
	for name, change := range map[string]func() func(){
		"edge": func() func() {
			old := maps.Clone(near)
			near[fam[0]] = []int32{fam[4]} // as many as before
			return func() { near = old }
		},
		"age": func() func() {
			a.obj.t, b.obj.t = b.obj.t, a.obj.t
			return func() { a.obj.t, b.obj.t = b.obj.t, a.obj.t }
		},
		"price":         func() func() { g.cphys[comp]++; return func() { g.cphys[comp]-- } },
		"outside use":   func() func() { g.ext[comp]++; return func() { g.ext[comp]-- } },
		"newest":        func() func() { a.newest = !a.newest; return func() { a.newest = !a.newest } },
		"options":       func() func() { o := b.opts; b.opts = append(slices.Clone(o), o[0]); return func() { b.opts = o } },
		"policy weight": func() func() { g.pol.ReadWeight *= 2; return func() { g.pol.ReadWeight /= 2 } },
		"block sizes": func() func() {
			o := jhPlanSizes
			jhPlanSizes = [][2]int{{8, 8 << 10}}
			return func() { jhPlanSizes = o }
		},
		"executable": func() func() {
			o := rgExecSum
			rgExecSum = func() ([32]byte, error) { return [32]byte{1}, nil }
			return func() { rgExecSum = o }
		},
	} {
		undo := change()
		if sig() == base {
			t.Errorf("%s is not in the signature", name)
		}
		if undo(); sig() != base {
			t.Fatalf("%s: not undone", name)
		}
	}
	g.famGap = true
	if _, signed, _ := g.famSettled(fam); signed {
		t.Error("a pass that could not read everything settles families")
	}
	g.famGap, a.extDep = false, 1
	if g.signFamilies(map[int32][]int32{fam[0]: fam}, near); len(g.famSig) != 0 {
		t.Error("a family held back from outside is signed")
	}
}

// TestDF171ComposedLiterals: edits composed from many short pieces are the program that applying the edits one after the other gives, with no
// literal after another.
func TestDF171ComposedLiterals(t *testing.T) {
	for seed := range uint64(6) {
		vs, blob := jhTestBlock(t, 1710+seed, 20)
		h, err := jhOpen(blob)
		mustOK(t, err)
		all := &jhBlock{bases: h.bases}
		for i := range h.m {
			ops, err := h.program(i)
			mustOK(t, err)
			all.add([32]byte{byte(i)}, h.m[i].size, h.m[i].parent, ops)
		}
		for i := range all.m {
			ops, err := all.ops(i, true)
			mustOK(t, err)
			var out []byte
			lit := false
			for _, o := range ops {
				if o.TPos != int64(len(out)) || o.Base < 0 && (lit || int64(len(o.Lit)) != o.N) {
					t.Fatalf("seed %d member %d: op at %d, output at %d, literal after literal %v", seed, i, o.TPos, len(out), lit)
				}
				if lit = o.Base < 0; lit {
					out = append(out, o.Lit...)
				} else {
					out = append(out, vs[0][o.Off:o.Off+o.N]...)
				}
			}
			if string(out) != string(vs[i+1]) {
				t.Fatalf("seed %d member %d differs", seed, i)
			}
		}
	}
}
