package main

// DF156-DF159 together.

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestDF159JoinedPackHeals: a served joined pack whose later references and footer are damaged reads exactly from its set and is
// restored with the same bytes beside the reads; a pack held by the damage is not joined meanwhile.
func TestDF159JoinedPackHeals(t *testing.T) {
	l := newDF159Lab(t, true)
	l.join(t)
	df155Pass(t, l.s)
	pack := l.live()[0].path
	mustOK(t, l.s.Close())
	good := df141Read(t, pack)
	s, h := df157Serve(t, l.dir)
	defer s.Close()
	_, es, err := loadPackFile(pack)
	mustOK(t, err)
	parts := 0
	for i, e := range es {
		if i > 0 && isRefRecord(e.codec) && !isRefRecord(es[i-1].codec) && parts < 2 {
			parts++
			df141Overwrite(t, pack, int64(e.off), make([]byte, 5000))
		}
	}
	df141Overwrite(t, pack, int64(len(good)-60), make([]byte, 60))
	refPageCache.mu.Lock() // decoded pages would hide the damage
	clear(refPageCache.m)
	refPageCache.lru.Init()
	refPageCache.n = 0
	refPageCache.mu.Unlock()
	s.purgeReadCaches()
	b4Check(t, s, l.want)
	st := h.status()
	if parts != 2 || st.Queued != 1 || st.DegradedReads == 0 {
		t.Fatalf("%d parts damaged: %+v", parts, st)
	}
	if st = h.drain(t); !st.Clean || st.PacksRepaired != 1 || !bytes.Equal(df141Read(t, pack), good) {
		t.Fatalf("repair: %+v", st)
	}
	if err := os.Remove(pack); err != nil { // k > m: the parity alone does not bring back a lost file, and says so
		t.Fatal(err)
	}
	s.purgeReadCaches()
	for k := range l.want {
		if _, _, err := s.GetObject("b", k); err == nil {
			continue // held open, or read before
		}
	}
	h.drain(t)
	if st = h.status(); st.Clean || protExists(pack) {
		t.Fatalf("a lost pack beyond its set: %+v", st)
	}
	mustOK(t, os.WriteFile(pack, good, 0o644))
}

// TestDF159GroupsCoverMetadata: sets and metadata written before two groups were declared are moved so that either group gives the store back.
func TestDF159GroupsCoverMetadata(t *testing.T) {
	l := newDF141Lab(t, 6, 2, 2)
	for i := range l.doms { // all columns of the metadata in the first domains: the worst a placement can be
		for _, f := range df159MetaSets(l.doms[i]) {
			for j := range i {
				if to := strings.Replace(f, fmt.Sprintf("/d%d/", i), fmt.Sprintf("/d%d/", j), 1); len(df159MetaSets(l.doms[j])) == 0 {
					mustOK(t, os.Rename(f, to))
					break
				}
			}
		}
	}
	var o protInitOptions
	for i, d := range l.doms {
		o.Domains = append(o.Domains, "AAABBB"[i:i+1]+"="+d)
	}
	o.K, o.M, o.SharedDevice = 2, 2, true
	l.init(t, o)
	if st := l.status(t); st.Crowded == 0 {
		t.Fatalf("nothing stands too close: %+v", st)
	}
	if rep := l.sync(t); rep.MovedBytes == 0 || rep.Meta == nil || rep.Meta.Deferred != "" || len(rep.Bad) != 0 {
		t.Fatalf("sync: %+v %+v", rep, rep.Meta)
	}
	if st := l.status(t); st.Crowded != 0 {
		t.Fatalf("after the sync: %+v", st)
	}
	for _, gone := range []int{0, 3} {
		for _, d := range l.doms[gone : gone+3] {
			mustOK(t, os.Rename(d, d+".away"))
		}
		dest, _ := df156Restore(t, l.doms)
		here := l.dir
		l.dir = dest
		l.exact(t)
		l.dir = here
		for _, d := range l.doms[gone : gone+3] {
			mustOK(t, os.Rename(d+".away", d))
		}
	}
}

// TestDF159CheckBesideRetirement: a check that listed a generation's root just before the server retired it lists again and does not call the
// store damaged; a root that is there and does not read is still reported.
func TestDF159CheckBesideRetirement(t *testing.T) {
	l := newDF141Lab(t, 4, 2, 2)
	root := func(dom string) string {
		fs, _ := filepath.Glob(filepath.Join(dom, protDomainSub, "*", protMetaDir, "gen-*"+protGenExt))
		if len(fs) != 1 {
			t.Fatalf("roots in %s: %v", dom, fs)
		}
		return fs[0]
	}
	path := root(l.doms[2])
	old := df141Read(t, path)
	s, err := OpenStore(l.dir)
	mustOK(t, err)
	df130Put(t, s, "later", genRandomBytes(159, 50_000))
	mustOK(t, s.Close())
	if rep := l.sync(t); rep.Meta == nil || !rep.Meta.Published || protExists(path) {
		t.Fatalf("second generation: %+v", rep.Meta)
	}
	for _, retired := range []bool{true, false} {
		mustOK(t, os.WriteFile(path, old, 0o644)) // the server is between two removals
		listed := 0
		withTestHook(t, func(p string) {
			if p == "protect-generations-listed" {
				if listed++; listed == 1 && retired {
					mustOK(t, os.Remove(path))
				} else if listed == 1 {
					mustOK(t, os.WriteFile(path, old[:len(old)/2], 0o644))
				}
			}
		})
		c := l.check(t)
		if m := c.Meta; m == nil || m.Seq != 2 || m.RootCopies != 4 || retired != (len(m.Damaged) == 0) || retired != (listed == 2) || len(m.Unavailable) != 0 {
			t.Fatalf("retired %v, listed %d times: %+v", retired, listed, m)
		}
	}
}

func df159MetaSets(dom string) []string {
	fs, _ := filepath.Glob(filepath.Join(dom, protDomainSub, "*", protMetaDir, "*"+protFileExt))
	return fs
}

// df159Kinds takes from a state the roots whose names begin with one of the prefixes.
func df159Kinds(state map[string]string, prefixes ...string) map[string]string {
	return maps.Collect(func(yield func(string, string) bool) {
		for k, v := range state {
			if slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(k, p) }) && !yield(k, v) {
				return
			}
		}
	})
}

// TestDF159GroupRecovery takes one store of every kind of root through what the group built. Its sets and metadata are spread over six domains in three
// declared groups. Damage under the running server is repaired in place (DF157). Then the store and one whole group are gone: the other two groups
// give back everything a user can reach (DF156), and an archive written before gives back the snapshots, volume generations and tree
// generations without the store or any domain (DF158). The rebuilt store takes the sets over and heals from them again.
func TestDF159GroupRecovery(t *testing.T) {
	g1CDCSpecific(t, "layout")
	root := filepath.Join(t.TempDir(), "S")
	vol, image, _, _ := df156Rich(t, root)
	s := b4OpenMaint(t, root)
	for k, b := range df159Families(2) { // packs with references
		_, err := s.PutObject("b", k, b, "text/plain", nil)
		mustOK(t, err)
	}
	s.sealSegments()
	for df155Pass(t, s).PacksWritten > 0 {
	}
	mustOK(t, s.Close())
	base := t.TempDir()
	var doms, declared []string
	for i := range 6 {
		doms = append(doms, filepath.Join(base, fmt.Sprintf("d%d", i)))
		declared = append(declared, fmt.Sprintf("host%d=%s", i/2, doms[i]))
	}
	init := func(root string, doms []string, adopt bool) {
		t.Helper()
		mustOK(t, protectInit(root, protInitOptions{K: 2, M: 2, Domains: doms, SharedDevice: true, Adopt: adopt}))
	}
	init(root, doms, false)
	if rep := df156Sync(t, root); rep.Meta == nil || !rep.Meta.Published || rep.Uncovered+len(rep.Bad) != 0 {
		t.Fatalf("first sync: %+v %+v", rep, rep.Meta)
	}
	init(root, declared, false) // sets of four columns in six domains: one group may hold no more than two, which is so by itself with pairs
	if rep := df156Sync(t, root); rep.Meta == nil || rep.Uncovered+len(rep.Bad) != 0 {
		t.Fatalf("second sync: %+v %+v", rep, rep.Meta)
	}
	st, err := protectStatus(root)
	if err != nil || st.Crowded != 0 || !strings.Contains(st.Class, "any 1 of the 3 declared groups") || st.Metadata.Seq == 0 {
		t.Fatalf("status: %v %+v", err, st)
	}

	// Damage beside requests.
	s, h := df157Serve(t, root)
	want := df156State(t, s)
	packs, orig := s.packSnap().packs, map[string][]byte{}
	for _, p := range packs {
		if !p.open {
			orig[p.path] = df141Read(t, p.path)
			df141Overwrite(t, p.path, p.size/2, make([]byte, 3000))
		}
	}
	s.purgeReadCaches()
	df156Same(t, "damaged packs", want, df156State(t, s))
	mustOK(t, h.request(nil))
	if hs := h.drain(t); !hs.Clean || hs.PacksRepaired != int64(len(orig)) {
		t.Fatalf("repair of %d packs: %+v", len(orig), hs)
	}
	for p, b := range orig {
		if !bytes.Equal(df141Read(t, p), b) {
			t.Fatalf("%s came back with other bytes", p)
		}
	}
	var archive bytes.Buffer
	roots, err := s.archiveRoots()
	mustOK(t, err)
	_, err = writeArchive(s, nil, roots, &archive, archiveOptions{codec: archLZMA})
	mustOK(t, err)
	mustOK(t, s.Close())

	// The store is gone, and a group with it.
	mustOK(t, os.RemoveAll(root))
	for _, d := range doms[2:4] {
		mustOK(t, os.Rename(d, d+".away"))
	}
	dest, _ := df156Restore(t, doms)
	s = b4OpenMaint(t, dest)
	df156Same(t, "rebuilt from two groups", want, df156State(t, s))
	df156CheckSession(t, s, vol, image)
	mustOK(t, s.Close())
	for _, d := range doms[2:4] {
		mustOK(t, os.Rename(d+".away", d))
	}

	// The archive alone. What it does not carry is what its format says: current objects, versions, uploads, edits in no generation.
	file, alone := filepath.Join(t.TempDir(), "all.tar"), filepath.Join(t.TempDir(), "A")
	mustOK(t, os.WriteFile(file, archive.Bytes(), 0o644))
	if res, err := importArchiveFiles(alone, []string{file}, nil); err != nil || len(res.Imported) != len(roots) {
		t.Fatalf("import: %v %+v", err, res)
	}
	df158Verify(t, alone)
	a := b4OpenMaint(t, alone)
	mustOK(t, a.CreateBucket("b")) // an archive has no buckets of its own
	held := []string{"snapshot ", "volume ", "tree "}
	df156Same(t, "archive", df159Kinds(want, held...), df159Kinds(df156State(t, a), held...))
	mustOK(t, a.Close())
	if len(df159Kinds(want, held...)) < 40 {
		t.Fatal("the fixture's archive holds next to nothing")
	}

	// The rebuilt store goes on with the same sets.
	init(dest, declared, true)
	if rep := df156Sync(t, dest); rep.Uncovered+len(rep.Bad) != 0 || rep.Encoded.Packs > 2 {
		t.Fatalf("after the takeover: %+v %+v", rep, rep.Meta)
	}
	s, h = df157Serve(t, dest)
	want = df156State(t, s) // the session above published its edits
	var pack packInfo
	for _, p := range s.packSnap().packs {
		if !p.open && p.size > pack.size {
			pack = p
		}
	}
	df141Overwrite(t, pack.path, pack.size/3, make([]byte, 5000))
	mustOK(t, h.request(nil))
	if hs := h.drain(t); !hs.Clean || hs.PacksRepaired != 1 {
		t.Fatalf("repair in the rebuilt store: %+v", hs)
	}
	df156Same(t, "after its own repair", want, df156State(t, s))
	mustOK(t, s.Close())
}
