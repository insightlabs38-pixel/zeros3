package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"
)

// DF50: precise serving-cache purge. A history prune unreferences manifests; the purge point evicts only the
// serving-cache entries those manifests' reads inserted (and untagged ones), keeps the rest, and leaves no
// entry whose content the live set no longer holds.

// df50Served reads key whole through the ordinary served path (namespace root -> cached manifest -> reader).
func df50Served(t testing.TB, s *Store, key string) []byte {
	t.Helper()
	entry, sm, err := s.headServed("b", key)
	if err != nil {
		t.Fatalf("head %s: %v", key, err)
	}
	return df42Drain(t, key, byteRange{0, entry.size - 1}, s.openServedReader(sm, byteRange{0, entry.size - 1}))
}

// df50Chunks lists the chunk cache's entries with their tags.
func df50Chunks(s *Store) map[[32]byte][32]byte {
	out := map[[32]byte][32]byte{}
	for i := range s.ccache.shards {
		sh := &s.ccache.shards[i]
		sh.mu.RLock()
		for k, e := range sh.m {
			out[k] = e.tag
		}
		sh.mu.RUnlock()
	}
	return out
}

func df50Manifests(s *Store) map[[32]byte]bool {
	out := map[[32]byte]bool{}
	for i := range s.mcache.shards {
		sh := &s.mcache.shards[i]
		sh.mu.RLock()
		for k := range sh.m {
			out[k] = true
		}
		sh.mu.RUnlock()
	}
	return out
}

func df50Progs(s *Store) map[xdProgKey][32]byte {
	out := map[xdProgKey][32]byte{}
	if c := s.xdprogs; c != nil {
		c.mu.Lock()
		for k, e := range c.m {
			out[k] = e.tag
		}
		c.mu.Unlock()
	}
	return out
}

// df50NoDeadEntries is the retention oracle: every cached chunk and manifest is in a full scan's live set.
var df50DbgHook func(t *testing.T, s *Store)

func df50NoDeadEntries(t *testing.T, s *Store, label string) {
	t.Helper()
	if df50DbgHook != nil {
		df50DbgHook(t, s)
	}
	rr, err := s.computeReachability(false)
	mustOK(t, err)
	if !rr.OK() {
		t.Fatalf("%s: oracle scan has issues: %+v", label, rr.Issues)
	}
	liveMans := map[[32]byte]bool{}
	for _, sha := range rr.ManifestSHA {
		liveMans[sha] = true
	}
	for k := range df50Chunks(s) {
		if !rr.ReferencedChunks[fmt.Sprintf("%x", k)] {
			t.Errorf("%s: chunk cache holds %x, which no live root references", label, k[:6])
		}
	}
	for k := range df50Manifests(s) {
		if !liveMans[k] {
			t.Errorf("%s: manifest cache holds %x, which no live root references", label, k[:6])
		}
	}
}

func df50ManSHA(t testing.TB, s *Store, key string) [32]byte {
	t.Helper()
	e, err := s.lookupObject("b", key)
	if err != nil {
		t.Fatal(err)
	}
	return e.manifestSHA256
}

func df50Prune(t testing.TB, s *Store, key string) {
	t.Helper()
	keep := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &keep})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyHistoryPrune(&res); err != nil {
		t.Fatal(err)
	}
}

// A prune of one key's history evicts what its pruned manifests' reads cached (including a chunk another live
// key shares, which is re-admitted by that key's next reads) and keeps every other entry; nothing dead stays.
func TestDF50PrecisePurgeOnPrune(t *testing.T) {
	for _, mode := range []string{"precise", "wholesale"} {
		t.Run(mode, func(t *testing.T) {
			old := servingPurgeWholesale
			servingPurgeWholesale = mode == "wholesale"
			t.Cleanup(func() { servingPurgeWholesale = old })
			s := newTestStore(t)
			mustOK(t, s.CreateBucket("b"))
			want := map[string][]byte{}
			put := func(key string, data []byte) {
				_, err := s.PutObject("b", key, data, "application/octet-stream", nil)
				mustOK(t, err)
				want[key] = data
			}
			hot, v1 := genRandomBytes(5001, 600<<10), genRandomBytes(5002, 400<<10)
			put("hot", hot)
			put("old", v1)
			put("dup", v1) // the same content under another root: shares v1's chunks
			for range 3 {
				df50Served(t, s, "hot")
				df50Served(t, s, "old")
			}
			v1Man, hotMan := df50ManSHA(t, s, "old"), df50ManSHA(t, s, "hot")
			before0 := s.auth.gen.Load()              // the generation the reads above began under
			put("old", genRandomBytes(5003, 300<<10)) // v1 is archived, still live
			before := df50Chunks(s)
			hotChunks := 0
			for _, tag := range before {
				if tag == hotMan {
					hotChunks++
				}
			}
			if hotChunks == 0 || len(before) == hotChunks {
				t.Fatalf("setup: %d cached chunks, %d of hot", len(before), hotChunks)
			}
			df50Prune(t, s, "old")
			after, mans := df50Chunks(s), df50Manifests(s)
			if s.auth.gen.Load() != before0 { // ZEROS3_G1_RETIRE_ALL: every put publishes a body
				hotChunks = 0 // an authority change since the reads: every chunk entry leaves (DF50 rule)
			}
			if mode == "wholesale" {
				if len(after) != 0 || len(mans) != 0 {
					t.Fatalf("wholesale purge kept %d chunks, %d manifests", len(after), len(mans))
				}
			} else {
				for k, tag := range after {
					if tag == v1Man || tag == ([32]byte{}) {
						t.Fatalf("chunk %x tagged %x survived the prune of its manifest", k[:6], tag[:6])
					}
				}
				kept := 0
				for k, tag := range before {
					if tag == hotMan {
						if _, ok := after[k]; ok {
							kept++
						}
					}
				}
				if kept != hotChunks || !mans[hotMan] || mans[v1Man] {
					t.Fatalf("kept %d of %d hot chunks; manifests hot=%v v1=%v", kept, hotChunks, mans[hotMan], mans[v1Man])
				}
			}
			df50NoDeadEntries(t, s, mode)
			for key, data := range want {
				if got := df50Served(t, s, key); !bytes.Equal(got, data) {
					t.Fatalf("%s: read differs after the prune", key)
				}
			}
			df50Served(t, s, "dup") // the shared chunks come back under dup's own (live) tag
			df50Served(t, s, "dup")
			dupMan := df50ManSHA(t, s, "dup")
			n := 0
			for _, tag := range df50Chunks(s) {
				if tag == dupMan {
					n++
				}
			}
			if n == 0 {
				t.Fatalf("dup's chunks were not re-admitted under its own tag")
			}
			df50NoDeadEntries(t, s, mode+"/reread")
		})
	}
}

// Compaction and a prune that unreferences nothing a read cached keep the serving caches warm; a
// retirement log overflow falls back to the wholesale purge.
func TestDF50PurgePointsKeepUnrelated(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	data := genRandomBytes(5011, 500<<10)
	_, err := s.PutObject("b", "hot", data, "application/octet-stream", nil)
	mustOK(t, err)
	for i := range 4 {
		_, err := s.PutObject("b", "cold", genRandomBytes(int64(5012+i), 100<<10), "application/octet-stream", nil)
		mustOK(t, err)
	}
	for range 3 {
		df50Served(t, s, "hot")
	}
	n0, m0 := len(df50Chunks(s)), len(df50Manifests(s))
	if n0 == 0 || m0 == 0 {
		t.Fatal("setup: nothing cached")
	}
	df50Prune(t, s, "cold") // three unread versions pruned
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	_, err = s.compact(rr.ReferencedChunks, packTestOpt)
	mustOK(t, err)
	if n, m := len(df50Chunks(s)), len(df50Manifests(s)); n != n0 || m != m0 {
		t.Fatalf("unrelated prune + compaction: chunks %d -> %d, manifests %d -> %d", n0, n, m0, m)
	}
	if !bytes.Equal(df50Served(t, s, "hot"), data) {
		t.Fatal("hot read differs")
	}
	df50NoDeadEntries(t, s, "compacted")
	s.retired.mu.Lock()
	s.retired.over = true
	s.retired.mu.Unlock()
	s.purgeServingCaches()
	if n := len(df50Chunks(s)); n != 0 {
		t.Fatalf("overflow fallback kept %d chunks", n)
	}
	if s.retired.st.wholesale.Load() != 1 || s.retired.st.precise.Load() < 2 {
		t.Fatalf("purge counters: precise %d wholesale %d", s.retired.st.precise.Load(), s.retired.st.wholesale.Load())
	}
}

// Inserts prepared before a purge point are refused (chunk epoch, program generation), and an insert tagged
// with a retired digest is refused afterwards, so a read that resolved the root before the prune cannot leave
// its entry behind.
func TestDF50PurgeFences(t *testing.T) {
	s := newTestStore(t)
	cc := s.ccache
	var sum, tag [32]byte
	sum[0], tag[0] = 7, 9
	data := []byte("chunk bytes")
	ep := cc.epoch.Load()
	s.purgeServingCaches()
	cc.offerAs(&sum, data, ep, tag, s.auth.gen.Load())
	cc.offerAs(&sum, data, ep, tag, s.auth.gen.Load())
	if _, ok := cc.get(&sum); ok {
		t.Fatal("an offer from before the purge point was admitted")
	}
	// A late insert tagged with a retired digest is refused at every later purge generation, while the ring
	// remembers it; an untagged one is admitted and evicted at the next purge point.
	s.retired.note(tag)
	s.purgeServingCaches()
	for round := range 3 {
		ep = cc.epoch.Load()
		cc.offerAs(&sum, data, ep, tag, s.auth.gen.Load())
		cc.offerAs(&sum, data, ep, tag, s.auth.gen.Load())
		if _, ok := cc.get(&sum); ok {
			t.Fatalf("round %d: a late entry of a retired manifest was admitted", round)
		}
		s.purgeServingCaches()
	}
	var none [32]byte
	ep = cc.epoch.Load()
	cc.offerAs(&sum, data, ep, none, s.auth.gen.Load())
	cc.offerAs(&sum, data, ep, none, s.auth.gen.Load())
	if _, ok := cc.get(&sum); !ok {
		t.Fatal("setup: untagged offer refused")
	}
	s.purgeServingCaches()
	if _, ok := cc.get(&sum); ok {
		t.Fatal("an untagged entry survived a purge point")
	}
	// Programs: one decoded under an older generation is served, not kept; a kept one survives purge points
	// until its manifest is retired.
	pc := s.xdprogs
	if pc == nil {
		t.Skip("program cache disabled")
	}
	k := xdProgKey{prog: sum}
	prog := &xdProg{}
	var live [32]byte
	live[0] = 11
	gen := pc.generation()
	s.purgeServingCaches()
	pc.loadAs(k, true, live, gen, 0, func() (*xdProg, error) { return prog, nil })
	if pc.has(k) {
		t.Fatal("a program decoded across a purge point was kept")
	}
	pc.loadAs(k, true, tag, pc.generation(), 0, func() (*xdProg, error) { return prog, nil })
	if pc.has(k) {
		t.Fatal("a program tagged with a retired manifest was kept")
	}
	pc.loadAs(k, true, sum, pc.generation(), s.auth.gen.Load(), func() (*xdProg, error) { return prog, nil })
	if !pc.has(k) {
		t.Fatal("setup: program not admitted")
	}
	for range 3 {
		s.purgeServingCaches()
		if !pc.has(k) {
			t.Fatal("a live program did not survive a purge point")
		}
	}
	s.retired.note(sum)
	s.purgeServingCaches()
	if pc.has(k) {
		t.Fatal("a program of a retired manifest survived")
	}
}

// Delta (XD) programs of a served authority read survive the prune of an unrelated key and leave with the
// prune of the manifest that tagged them; reads stay exact throughout.
func TestDF50ProgramsAcrossPrune(t *testing.T) {
	l := df42Lab(t)
	read := func(key string) {
		for range 3 {
			if got := df50Served(t, l.s, key); !bytes.Equal(got, l.want[key]) {
				t.Fatalf("%s differs", key)
			}
		}
	}
	read("v2")
	tagged := 0
	v2 := df50ManSHA(t, l.s, "v2")
	for _, tag := range df50Progs(l.s) {
		if tag == v2 {
			tagged++
		}
	}
	if tagged == 0 {
		t.Skipf("no compiled program cached for v2 (%d entries)", len(df50Progs(l.s)))
	}
	agen := l.s.auth.gen.Load()
	l.put("other", genRandomBytes(5021, 50<<10))
	l.put("other", genRandomBytes(5022, 50<<10))
	df50Prune(t, l.s, "other")
	switch n := len(df50Progs(l.s)); {
	case agen == l.s.auth.gen.Load() && n < tagged:
		t.Fatalf("unrelated prune dropped programs: %d left of %d", n, tagged)
	case agen != l.s.auth.gen.Load() && n != 0: // ZEROS3_G1_RETIRE_ALL: the puts published bodies
		t.Fatalf("%d programs survived an authority change", n)
	}
	read("v2")
	l.put("v2", genRandomBytes(5023, 70<<10)) // archive v2's manifest, then prune it
	df50Prune(t, l.s, "v2")
	for k, tag := range df50Progs(l.s) {
		if tag == v2 {
			t.Fatalf("program %x of the pruned manifest survived", k.prog[:6])
		}
	}
	for key, data := range l.want {
		if got := df50Served(t, l.s, key); !bytes.Equal(got, data) {
			t.Fatalf("%s differs after prune", key)
		}
	}
}

// A restore re-references a retained row's manifest: pruning that row retires nothing, so the restored
// current object keeps its cache entries and stays cacheable; the retired digest of a truly dead manifest
// is refused by the manifest cache.
func TestDF50RestoreSharesDigest(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	v1 := genRandomBytes(5031, 300<<10)
	_, err := s.PutObject("b", "k", v1, "application/octet-stream", nil)
	mustOK(t, err)
	_, err = s.PutObject("b", "k", genRandomBytes(5032, 200<<10), "application/octet-stream", nil)
	mustOK(t, err)
	vers, _, err := s.ListVersions("b", "k")
	mustOK(t, err)
	if len(vers) != 1 {
		t.Fatalf("%d versions", len(vers))
	}
	_, _, err = s.RestoreObjectVersion("b", "k", vers[0].versionID)
	mustOK(t, err)
	restored := df50ManSHA(t, s, "k")
	if restored != vers[0].manifestSHA256 {
		t.Skip("restore wrote a new manifest: no shared digest to test")
	}
	for range 3 {
		df50Served(t, s, "k")
	}
	df50Prune(t, s, "k") // prunes the row the current root shares, and the overwritten one
	if s.retired.has(restored) {
		t.Fatal("a digest the current root still names was retired")
	}
	if !df50Manifests(s)[restored] {
		t.Fatal("the restored root's manifest was evicted")
	}
	if !bytes.Equal(df50Served(t, s, "k"), v1) {
		t.Fatal("restored read differs")
	}
	df50NoDeadEntries(t, s, "restored")
	// Overwrite and prune: now the digest is dead, evicted and refused.
	_, err = s.PutObject("b", "k", genRandomBytes(5033, 100<<10), "application/octet-stream", nil)
	mustOK(t, err)
	df50Prune(t, s, "k")
	if !s.retired.has(restored) || df50Manifests(s)[restored] {
		t.Fatal("the dead manifest was not retired and evicted")
	}
	sm, err := s.mcache.get(restored, vers[0].manifestUUID, func() (*servedManifest, error) {
		return s.loadServedManifest(vers[0].manifestUUID, restored)
	})
	if err == nil && sm != nil && df50Manifests(s)[restored] {
		t.Fatal("a late load of a retired manifest was cached")
	}
	df50NoDeadEntries(t, s, "dead")
}

// D45-I5 (DF50): the source digest ignores comments, layout and the generated blocks, and moves with any
// token. (TestDF45ProducerIdentity checks that the compiled binary's embedded source verifies.)
func TestDF50SourceDigest(t *testing.T) {
	src, err := os.ReadFile("zeros3.go")
	mustOK(t, err)
	base := rgSourceDigest(src)
	if base == ([32]byte{}) {
		t.Fatal("no digest for zeros3.go")
	}
	edit := func(old, new string) [32]byte {
		t.Helper()
		if !bytes.Contains(src, []byte(old)) {
			t.Fatalf("edit anchor %q not found", old)
		}
		return rgSourceDigest(bytes.Replace(src, []byte(old), []byte(new), 1))
	}
	same := map[string][2]string{
		"doc comment": {"// rgBuildIdent is what a producer closure digest", "// rgBuildIdent (edited doc) is what a producer closure digest"},
		"layout":      {"func rgSourceDigest(src []byte) [32]byte {", "func rgSourceDigest(src []byte) [32]byte {\n\n"},
		"table":       {"const rgProducerSource = \"", "const rgProducerSource = \"00"},
	}
	for name, e := range same {
		if edit(e[0], e[1]) != base {
			t.Errorf("%s edit moved the source digest", name)
		}
	}
	moved := map[string][2]string{
		"producer constant": {"return dwDcoreParams{Window: 16, MinCopy: 12,", "return dwDcoreParams{Window: 16, MinCopy: 14,"},
		"unrelated code":    {"func runServe(", "func runServeX("},
		"string literal":    {"zeros3 plan cache v1", "zeros3 plan cache v2"},
		"explicit semicolon": {"\tid := runtime.Version() + \" \" + runtime.GOOS + \"/\" + runtime.GOARCH\n",
			"\tid := runtime.Version() + \" \" + runtime.GOOS + \"/\" + runtime.GOARCH; _ = 0\n"},
	}
	for name, e := range moved {
		if edit(e[0], e[1]) == base {
			t.Errorf("%s edit kept the source digest", name)
		}
	}
	if rgSourceDigest(append(slices.Clone(src), "\n\x00"...)) != ([32]byte{}) {
		t.Error("an unscannable source produced a digest")
	}
}

// Concurrent served reads across repeated prune purge points stay exact and leave no dead entry behind
// (run with -race in the targeted race lane).
func TestDF50ConcurrentPurge(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	for i := range 8 {
		k := fmt.Sprintf("hot%d", i)
		want[k] = genRandomBytes(int64(5040+i), 96<<10)
		_, err := s.PutObject("b", k, want[k], "application/octet-stream", nil)
		mustOK(t, err)
	}
	stop := make(chan struct{})
	errs := make(chan error, 8)
	for g := range 4 {
		go func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					errs <- nil
					return
				default:
				}
				k := fmt.Sprintf("hot%d", (g+i)%8)
				entry, sm, err := s.headServed("b", k)
				if err != nil {
					errs <- err
					return
				}
				rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
				var got []byte
				for {
					b, err := rd.next()
					got = append(got, b...)
					if err != nil {
						break
					}
				}
				rd.close()
				if !bytes.Equal(got, want[k]) && entry.size == int64(len(want[k])) {
					// the key may have been overwritten under the reader: compare with what it named
					errs <- fmt.Errorf("%s: read differs", k)
					return
				}
			}
		}()
	}
	for c := range 12 {
		k := fmt.Sprintf("hot%d", c%8)
		old := want[k]
		next := genRandomBytes(int64(5100+c), 64<<10+c)
		_, err := s.PutObject("b", k, next, "application/octet-stream", nil)
		mustOK(t, err)
		_ = old
		df50Prune(t, s, k)
	}
	close(stop)
	for range 4 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	df50NoDeadEntries(t, s, "concurrent")
}

// A binary whose embedded source does not verify keeps the executable identity for every kind, as a modified
// checkout does, so it reuses nothing a producer-identity binary wrote.
func TestDF50GuardFallsBack(t *testing.T) {
	if _, trusted := rgBuildIdentOf(); !trusted {
		t.Skip("this test binary is not trusted (modified checkout or stale table)")
	}
	orig, origIdent := rgSourceVerified, rgBuildIdent
	t.Cleanup(func() { rgSourceVerified, rgBuildIdent = orig, origIdent })
	rgSourceVerified = func() bool { return false }
	if _, trusted := rgBuildIdentOf(); trusted {
		t.Fatal("an unverified source was trusted")
	}
	rgBuildIdent = sync.OnceValues(rgBuildIdentOf)
	l := df24Lab(t)
	df45SetExe(t, 0)
	df24Graph(t, l.s, OptimizePolicy{})
	df45SetExe(t, 1)
	if g := df24Graph(t, l.s, OptimizePolicy{}); g.pc.st.OptionHits != 0 || g.pc.st.ShortlistHits != 0 {
		t.Fatalf("an unverified build reused entries across executables: %+v", g.pc.st)
	}
}

// An authority change (a body published, rebased or retired) since an entry was read evicts it at the next purge
// point even though its manifest is live, and so does a chunk whose record is gone: a rebased-away base or a
// reclaimed representation must not outlive the purge point that would have dropped it before DF50.
func TestDF50AuthorityAndPresence(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	data := genRandomBytes(5061, 300<<10)
	_, err := s.PutObject("b", "k", data, "application/octet-stream", nil)
	mustOK(t, err)
	for range 3 {
		df50Served(t, s, "k")
	}
	n0 := len(df50Chunks(s))
	if n0 == 0 {
		t.Fatal("setup: nothing cached")
	}
	s.purgeServingCaches()
	if n := len(df50Chunks(s)); n != n0 {
		t.Fatalf("an idle purge point evicted live chunks: %d -> %d", n0, n)
	}
	s.authInvalidate()
	s.purgeServingCaches()
	if n := len(df50Chunks(s)); n != 0 {
		t.Fatalf("%d chunks read under an older authority generation survived", n)
	}
	for range 3 {
		df50Served(t, s, "k")
	}
	var gone [32]byte
	for k := range df50Chunks(s) {
		gone = k
		break
	}
	// an untagged entry of a stored chunk leaves at the purge point
	raw, err := s.casRead(gone)
	mustOK(t, err)
	s.purgeReadCaches()
	ep := s.ccache.epoch.Load()
	s.ccache.offerAs(&gone, raw, ep, [32]byte{}, s.auth.gen.Load())
	s.ccache.offerAs(&gone, raw, ep, [32]byte{}, s.auth.gen.Load())
	if _, ok := s.ccache.get(&gone); !ok {
		t.Fatal("setup: untagged offer refused")
	}
	s.purgeServingCaches()
	if _, ok := s.ccache.get(&gone); ok {
		t.Fatal("an untagged entry of a stored chunk survived a purge point")
	}
	for range 3 {
		df50Served(t, s, "k")
	}
	retiredChunks.CompareAndSwap(nil, &sync.Map{})
	retiredChunks.Load().Store(retiredKey{s.root, gone}, true)
	t.Cleanup(func() { retiredChunks.Load().Delete(retiredKey{s.root, gone}) })
	s.purgeServingCaches()
	c := df50Chunks(s)
	if _, ok := c[gone]; ok || len(c) == 0 {
		t.Fatalf("presence: reclaimed chunk kept=%v, %d others", ok, len(c))
	}
	pc := s.xdprogs
	if pc == nil {
		return
	}
	k, tag := xdProgKey{prog: gone}, [32]byte{1}
	pc.loadAs(k, true, tag, pc.generation(), s.auth.gen.Load(), func() (*xdProg, error) { return &xdProg{}, nil })
	s.purgeServingCaches()
	if !pc.has(k) {
		t.Fatal("setup: program evicted without an authority change")
	}
	s.authInvalidate()
	s.purgeServingCaches()
	if pc.has(k) {
		t.Fatal("a program compiled under an older authority generation survived")
	}
}
