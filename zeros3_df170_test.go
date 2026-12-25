package main

import (
	"encoding/hex"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// DF170: paged chunk lists as shared nodes of marks and scans, and audits that do not grow with the store. The
// oracles are df49Oracle and df82Oracle (which count the nodes with df170Closure, from the documented layout) and the
// scan that expands every list by itself (reachOpts.expand).

// df170Object publishes key with the given chunk list. Its chunks are tiny, so that long lists are cheap.
func df170Object(t testing.TB, s *Store, key string, rows []chunkRef, bodies map[string][]byte) {
	t.Helper()
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, ManifestUUID: newUUIDv7(), CDCFormatVersion: cdcFormatVersion,
		HashAlgorithm: "sha256", Chunks: slices.Clone(rows), ContentType: "application/octet-stream", CreatedAt: time.Now().UTC()}
	var all []byte
	for _, r := range rows {
		all = append(all, bodies[r.SHA256]...)
	}
	sum := sha256Sum(all)
	m.TotalLength, m.ObjectSHA256 = int64(len(all)), hex.EncodeToString(sum[:])
	m.ETag = m.ObjectSHA256[:32]
	id, sha, err := s.publishManifest(m)
	mustOKTB(t, err)
	_, err = s.commitObjectRoot("b", key, id, sha, m)
	mustOKTB(t, err)
}

// df170Rows stores n chunks of 24 to 63 random bytes.
func df170Rows(t testing.TB, s *Store, rng *rand.Rand, n int, bodies map[string][]byte) []chunkRef {
	t.Helper()
	out := make([]chunkRef, n)
	var recs []segRecord
	for i := range out {
		b := make([]byte, 24+rng.IntN(40))
		for j := range b {
			b[j] = byte(rng.Uint32())
		}
		sum := sha256Sum(b)
		out[i] = chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(b))}
		bodies[out[i].SHA256] = b
		recs = append(recs, segRecord{sum: sum, data: b})
	}
	for len(recs) > 0 {
		k := min(4096, len(recs))
		mustOKTB(t, s.segs.commit(recs[:k]))
		recs = recs[k:]
	}
	return out
}

// df170Same holds the scan that shares list nodes to the one that expands every list.
func df170Same(t *testing.T, s *Store, name string) (shared, whole reachabilityResult) {
	t.Helper()
	for _, dep := range []bool{false, true} {
		var err error
		shared, err = s.reachabilityScanOpts(reachOpts{dependencies: dep})
		mustOK(t, err)
		whole, err = s.reachabilityScanOpts(reachOpts{dependencies: dep, expand: true})
		mustOK(t, err)
		table := func(d *digestTable) map[[32]byte]int64 {
			m := map[[32]byte]int64{}
			if d != nil {
				for i, k := range d.keys {
					if m[k] = 0; d.lens != nil { // a set of manifests has no lengths
						m[k] = d.lens[i]
					}
				}
			}
			return m
		}
		issues := func(r reachabilityResult) []VerifyIssue {
			v := slices.Clone(r.Issues)
			slices.SortFunc(v, func(a, b VerifyIssue) int {
				return strings.Compare(a.Subject+a.Detail, b.Subject+b.Detail)
			})
			return v
		}
		if !maps.Equal(table(shared.tbl), table(whole.tbl)) || !maps.Equal(table(shared.manTbl), table(whole.manTbl)) ||
			!maps.Equal(table(shared.listNodes), table(whole.listNodes)) || !maps.Equal(table(shared.directChunks), table(whole.directChunks)) ||
			!maps.Equal(shared.manifestMap(), whole.manifestMap()) || shared.ManifestsChecked != whole.ManifestsChecked ||
			shared.ChunksChecked != whole.ChunksChecked || !reflect.DeepEqual(issues(shared), issues(whole)) ||
			shared.deletionSafe() != whole.deletionSafe() || !maps.Equal(maps.Collect(slices.All(shared.volumeNodesUnread)), maps.Collect(slices.All(whole.volumeNodesUnread))) {
			t.Fatalf("%s (dependencies %v): the shared scan differs: %d/%d chunks, %d/%d nodes, issues %v and %v", name, dep,
				shared.tbl.len(), whole.tbl.len(), len(table(shared.listNodes)), len(table(whole.listNodes)), shared.Issues, whole.Issues)
		}
	}
	return shared, whole
}

// TestDF170SharedNodes: over edits, forks, snapshots, retained versions, prunes, writes during a mark and a restart,
// marks count exactly what an independent walk counts, a scan finds what the expanding scan finds, and the work
// of a mark follows the changed nodes, not the length of the lists.
func TestDF170SharedNodes(t *testing.T) {
	g1CDCSpecific(t, "graph")
	df49Verify(t)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer func() { s.Close() }()
	mustOK(t, s.CreateBucket("b"))
	rng, bodies := rand.New(rand.NewPCG(170, 1)), map[string][]byte{}
	lists := map[string][]chunkRef{"a": df170Rows(t, s, rng, 9000, bodies), "z": nil}
	one := df170Rows(t, s, rng, 1, bodies)[0]
	for range 6000 { // equal rows: one leaf in many places
		lists["z"] = append(lists["z"], one)
	}
	for _, k := range []string{"a", "z"} {
		df170Object(t, s, k, lists[k], bodies)
	}
	if !df145Paged(t, s, "b", "a") || !df145Paged(t, s, "b", "z") {
		t.Fatal("the fixture is flat")
	}
	rr, rep := df49Mark(t, s, true)
	if !rr.OK() || !strings.HasPrefix(rep.GraphMark, "rebuild") {
		t.Fatalf("first mark %q: %+v", rep.GraphMark, rr.Issues)
	}
	df49Check(t, s, "first", rr)
	if len(s.graph.lists) < 100 {
		t.Fatalf("%d list nodes", len(s.graph.lists))
	}
	defer func(n int) { volAuditNodes = n }(volAuditNodes)
	volAuditNodes = 4
	var snaps []string
	most := 0
	for i := range 48 {
		keys := slices.Sorted(maps.Keys(lists))
		k := keys[rng.IntN(len(keys))]
		edit := func() {
			l := slices.Clone(lists[k])
			at := rng.IntN(len(l))
			l = slices.Concat(l[:at], df170Rows(t, s, rng, 1+rng.IntN(3), bodies), l[min(len(l), at+rng.IntN(3)):])
			lists[k] = l
			df170Object(t, s, k, l, bodies)
		}
		during := func() {}
		switch op := rng.IntN(8); {
		case op < 3:
			edit()
		case op == 3:
			c := fmt.Sprintf("c%d", i)
			_, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: k, DstBucket: "b", DstKey: c, Directive: metadataDirectiveCopy})
			mustOK(t, err)
			lists[c] = lists[k]
		case op == 4:
			snaps = append(snaps, df140Snap(t, s, "b"))
		case op == 5 && len(snaps) > 0:
			mustOK(t, s.deleteSnapshot(snaps[0]))
			snaps = snaps[1:]
		case op == 6:
			zero := 0
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
		case len(lists) > 2:
			mustOK(t, s.DeleteObject("b", k))
			delete(lists, k)
		default:
			during = edit // a root of a frame after the mark began
		}
		if i == 30 {
			mustOK(t, s.Close())
			s = b4OpenMaint(t, dir)
		}
		reuse := i%6 != 5
		name := fmt.Sprintf("mark %d", i)
		rr, rep := df49MarkDuring(t, s, reuse, during)
		mode := map[bool]string{true: "delta", false: "audit"}[reuse]
		if i == 30 {
			mode = "rebuild: no graph"
		}
		if rep.GraphMark != mode || !rr.OK() {
			t.Fatalf("%s: %q, want %q: %+v", name, rep.GraphMark, mode, rr.Issues)
		}
		if mode == "delta" {
			most = max(most, rep.GraphListReads)
		}
		df170Same(t, s, name)
		if rr, rep = df49Mark(t, s, true); rep.GraphMark != "delta" { // transient roots are persistent now
			t.Fatalf("%s, next: %q", name, rep.GraphMark)
		}
		df49Check(t, s, name, rr)
	}
	if n := len(s.graph.lists); most > n/2 {
		t.Fatalf("a mark read %d of about %d list nodes", most, n)
	}
}

// TestDF170DamageIsReportedAsBefore: whichever node or leaf row is lost, the shared scan reports exactly what the
// expanding scan reports, for the same roots, and nothing may be deleted when a node is lost.
func TestDF170DamageIsReportedAsBefore(t *testing.T) {
	g1CDCSpecific(t, "damage")
	src := t.TempDir()
	s := OpenStoreT(t, src)
	mustOK(t, s.CreateBucket("b"))
	rng, bodies := rand.New(rand.NewPCG(170, 2)), map[string][]byte{}
	rows := df170Rows(t, s, rng, 9000, bodies)
	df170Object(t, s, "a", rows, bodies)
	df140Snap(t, s, "b")
	df170Object(t, s, "a", append(slices.Clone(rows[:8000]), rows[8100:]...), bodies)
	df170Object(t, s, "other", rows[:700], bodies)
	e := df145Root(t, s, "b", "a")
	nodes, _ := df145Nodes(t, s, e.manifestUUID, e.manifestSHA256)
	leaf, err := decodeHexSHA256(rows[10].SHA256)
	mustOK(t, err)
	s.sealSegments()
	mustOK(t, s.Close())
	for i, sum := range [][32]byte{nodes[0].sum, nodes[1].sum, nodes[2].sum, nodes[len(nodes)-1].sum, leaf} {
		dir := filepath.Join(t.TempDir(), "store")
		mustOK(t, os.CopyFS(dir, os.DirFS(src)))
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		df140Damage(t, s, sum)
		s.purgeReadCaches()
		shared, whole := df170Same(t, s, fmt.Sprintf("victim %d", i))
		if isNode := i < 4; shared.OK() == isNode || isNode && shared.deletionSafe() {
			t.Fatalf("victim %d: ok %v, deletion safe %v", i, shared.OK(), shared.deletionSafe())
		}
		rr, rep := df49Mark(t, s, true)
		if i < 4 && (rr.OK() || s.graph != nil || !strings.HasPrefix(rep.GraphMark, "none")) {
			t.Fatalf("victim %d: mark %q, ok %v, graph %v", i, rep.GraphMark, rr.OK(), s.graph != nil)
		}
		// The mark's scan starts again from the roots it captured: it must know every one of them.
		if len(rr.Issues) != len(whole.Issues) || rr.CurrentRootCount != whole.CurrentRootCount || rr.HistoricalRootCount != whole.HistoricalRootCount ||
			rr.SnapshotRootCount != whole.SnapshotRootCount || !maps.Equal(rr.manifestMap(), whole.manifestMap()) || rr.JournalOK != whole.JournalOK {
			t.Fatalf("victim %d: the mark found %d issues, %d current roots; the scan %d and %d", i, len(rr.Issues), rr.CurrentRootCount, len(whole.Issues), whole.CurrentRootCount)
		}
		mustOK(t, s.Close())
	}
}

// TestDF170ServedLists: authoritative bodies take objects over and give them back; the nodes stay live on both sides,
// what they name only on the manifests' own, as df82Oracle counts it.
func TestDF170ServedLists(t *testing.T) {
	g1CDCSpecific(t, "sides")
	df49Verify(t)
	s, _ := df48Store(t)
	defer func() { s.Close() }()
	rng, bodies := rand.New(rand.NewPCG(170, 3)), map[string][]byte{}
	base := df170Rows(t, s, rng, 3000, bodies)
	flat := func(rows []chunkRef) (out []byte) {
		for _, r := range rows {
			out = append(out, bodies[r.SHA256]...)
		}
		return out
	}
	version := func(v int) []chunkRef {
		return slices.Concat(base[:100*v], df170Rows(t, s, rand.New(rand.NewPCG(uint64(v), 3)), 2, bodies), base[100*v:])
	}
	for v := range 4 {
		df170Object(t, s, fmt.Sprintf("k%d", v), version(v+1), bodies)
	}
	df49Mark(t, s, true)
	step := func(name string, f func()) {
		t.Helper()
		f()
		for _, reuse := range []bool{true, false, true} {
			rr, rep := df49Mark(t, s, reuse)
			if !rr.OK() || rep.GraphMark != map[bool]string{true: "delta", false: "audit"}[reuse] {
				t.Fatalf("%s: %q %+v", name, rep.GraphMark, rr.Issues)
			}
			df82Check(t, s, name, rr)
		}
		df170Same(t, s, name)
	}
	var served [32]byte
	step("one served", func() { served = df82Delta(t, s, flat(base), flat(version(1))) })
	if c := s.graph.lists; func() (n int) {
		for _, l := range c {
			if l.rows < l.own {
				n++
			}
		}
		return n
	}() == 0 {
		t.Fatal("no node is held by a served manifest")
	}
	step("all served", func() {
		for v := 1; v < 4; v++ {
			df82Delta(t, s, flat(base), flat(version(v+1)))
		}
	})
	step("a new version of a served object", func() { df170Object(t, s, "k3", version(9), bodies) })
	step("published while its object is served", func() { df170Object(t, s, "k5", version(3), bodies) })
	step("served ones left", func() {
		zero := 0
		mustOK(t, s.DeleteObject("b", "k5"))
		mustOK(t, s.DeleteObject("b", "k2"))
		res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&res))
	})
	during := func() { df170Object(t, s, "k6", version(1), bodies) } // served, after the mark began
	if rr, rep := df49MarkDuring(t, s, true, during); !rr.OK() || rep.GraphMark != "delta" {
		t.Fatalf("a served transient root: %q %+v", rep.GraphMark, rr.Issues)
	} else if got, _ := df49Sets(rr); len(got) != func() int { shared, _ := df170Same(t, s, "transient"); return shared.tbl.len() }() {
		t.Fatalf("a served transient root: %d chunks live", len(got))
	}
	// A list whose nodes only a served manifest holds, and one written during the mark that shares them and is not
	// served: what the shared leaves name must be live, on a delta mark and on a rebuild.
	lone := df170Rows(t, s, rng, 2500, bodies)
	df170Object(t, s, "lone", lone, bodies)
	step("a served list of its own", func() { df82Delta(t, s, flat(lone[:2400]), flat(lone)) })
	for i, mode := range []string{"delta", "rebuild"} {
		if mode == "rebuild" {
			s.graphDrop()
		}
		more := append(slices.Clone(lone), df170Rows(t, s, rng, 1+i, bodies)...)
		rr, rep := df49MarkDuring(t, s, true, func() { df170Object(t, s, "lone2", more, bodies) })
		if !rr.OK() || !strings.HasPrefix(rep.GraphMark, mode) {
			t.Fatalf("shared with a served list, %s: %q %+v", mode, rep.GraphMark, rr.Issues)
		}
		got, _ := df49Sets(rr)
		for _, r := range more {
			sum, err := decodeHexSHA256(r.SHA256)
			mustOK(t, err)
			if got[sum] != r.Length {
				t.Fatalf("shared with a served list, %s: chunk %s of a transient root is not live", mode, r.SHA256[:8])
			}
		}
		mustOK(t, s.DeleteObject("b", "lone2"))
		zero := 0
		res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&res))
		df49Mark(t, s, true)
	}
	step("given back", func() { mustOK(t, s.authRetire(served)) })
	step("deleted", func() { mustOK(t, s.DeleteObject("b", "k1")) })
}

// TestDF170Tiers: with a placement policy every chunk and node has the hottest tier any root asks for, as the full
// scan's observer gives it, when roots at different tiers share nodes and come and go.
func TestDF170Tiers(t *testing.T) {
	g1CDCSpecific(t, "tiers")
	s, dir := df48Store(t)
	defer s.Close()
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "cold", Tier: "cold"},
		{Scope: "current", Bucket: "b", Prefix: "warm", Tier: "warm"}, {Scope: "current", Bucket: "b", Prefix: "hot", Tier: "hot"},
		{Scope: "history", Tier: "cold"}, {Scope: "snapshot", Tier: "warm"}}}))
	rng, bodies := rand.New(rand.NewPCG(170, 4)), map[string][]byte{}
	rows := df170Rows(t, s, rng, 4000, bodies)
	mark := func(name string, reuse bool, want string, during func()) {
		t.Helper()
		s.maintMu.Lock()
		defer s.maintMu.Unlock()
		ep, err := s.maintBegin()
		mustOK(t, err)
		defer s.maintEnd(ep)
		if during != nil {
			during()
		}
		jEnd, _ := s.journalEnd()
		mans, parts, err := s.journalRoots(ep.jOff, jEnd, ep.jSeq)
		mustOK(t, err)
		opt := defaultMaintOptions()
		opt.reuse = reuse
		var rep MaintReport
		tg, _ := s.maintPlacementTargets(&PlacementReport{})
		rr, err := s.markLive(ep, &maintMark{ep: ep, mans: mans, parts: parts, jEnd: jEnd}, opt, tg, &rep)
		if err != nil || !rr.OK() || !strings.HasPrefix(rep.GraphMark, want) {
			t.Fatalf("%s: mark %q, want %q: %v %+v", name, rep.GraphMark, want, err, rr.Issues)
		}
		n := 0
		for sum, w := range df117Observed(t, s) {
			if got, live := tg.of(sum); !live || got.t != w.t {
				t.Fatalf("%s: chunk %x at %v (live %v), want %v", name, sum[:4], got.t, live, w.t)
			}
			n++
		}
		if during == nil {
			if n != s.graph.chunks.live {
				t.Fatalf("%s: %d chunks live, want %d", name, s.graph.chunks.live, n)
			}
			for sum, c := range s.graph.lists {
				if got := s.graph.chunks.tierAt(s.graph.chunks.find(sum)); got != c.state().own {
					t.Fatalf("%s: node %x at %v, counted %v", name, sum[:4], got, c.state().own)
				}
			}
		}
	}
	df170Object(t, s, "cold", rows, bodies)
	mark("first", true, "rebuild", nil)
	df170Object(t, s, "warm", rows[:3500], bodies)
	mark("a warm prefix", true, "delta", nil)
	mark("a hot root during the mark", true, "delta", func() { df170Object(t, s, "hot", rows[500:], bodies) })
	mark("hot", true, "delta", nil)
	mark("audited", false, "audit", nil)
	snap := df140Snap(t, s, "b")
	mustOK(t, s.DeleteObject("b", "hot"))
	mark("hot left, history and snapshot stay", true, "delta", nil)
	mark("audited again", false, "audit", nil)
	mustOK(t, s.deleteSnapshot(snap))
	mark("snapshot left", true, "delta", nil)
	df170Object(t, s, "cold", rows[:10], bodies)
	mark("the cold list is only history", true, "delta", nil)
	mark("audited at last", false, "audit", nil)
	var base, body []byte
	for i, r := range rows[:3500] {
		body = append(body, bodies[r.SHA256]...)
		if i != 700 {
			base = append(base, bodies[r.SHA256]...)
		}
	}
	df82Delta(t, s, base, body)
	mark("warm is served", true, "delta", nil)
	df170Object(t, s, "warm", rows[:600], bodies)
	mark("its served version is history", true, "delta", nil)
	mark("audited while served", false, "audit", nil)
}

// TestDF170AuditTurns: a store with more than a mark reads again gets a longer turn, never past its limit, and
// damage anywhere is found within one turn while the live set stands. A snapshot file that changed is read at once.
func TestDF170AuditTurns(t *testing.T) {
	g1CDCSpecific(t, "turns")
	for n, want := range map[int]uint64{0: 8, 800: 8, 801: 16, 1601: 32, 3300: 64, 1 << 30: 64} {
		if got := graphTurn(n, 100); got != want {
			t.Fatalf("graphTurn(%d, 100) = %d, want %d", n, got, want)
		}
	}
	defer func(r, e, v int) { graphAuditRecords, graphAuditEntries, volAuditNodes = r, e, v }(graphAuditRecords, graphAuditEntries, volAuditNodes)
	graphAuditRecords, graphAuditEntries, volAuditNodes = 8, 40, 4
	old := smallObjectSegments
	defer func() { smallObjectSegments = old }()
	for _, victim := range []string{"none", "manifest", "list node", "snapshot", "snapshot in place"} {
		t.Run(victim, func(t *testing.T) {
			smallObjectSegments = old
			s, _ := df48Store(t)
			defer s.Close()
			rng, bodies := rand.New(rand.NewPCG(170, 5)), map[string][]byte{}
			df170Object(t, s, "long", df170Rows(t, s, rng, 4000, bodies), bodies)
			for i := range 99 {
				_, err := s.PutObject("b", fmt.Sprintf("k%02d", i), b4Body(i, 200), "application/octet-stream", nil)
				mustOK(t, err)
			}
			var snaps []string
			for range 6 {
				snaps = append(snaps, df140Snap(t, s, "b"))
			}
			s.sealSegments()
			df49Mark(t, s, true)
			rr, _ := df49Mark(t, s, true)
			intact, _ := df49Sets(rr)
			switch victim {
			case "manifest":
				df140Damage(t, s, df145Root(t, s, "b", "k50").manifestSHA256)
			case "list node":
				e := df145Root(t, s, "b", "long")
				nodes, _ := df145Nodes(t, s, e.manifestUUID, e.manifestSHA256)
				df140Damage(t, s, nodes[len(nodes)/2].sum)
			case "snapshot", "snapshot in place":
				p := s.snapshotPath(snaps[3])
				b, err := os.ReadFile(p)
				mustOK(t, err)
				b[len(b)/2] ^= 1
				mustOK(t, os.WriteFile(p, b, 0o644))
				if victim == "snapshot" { // damage below the file system changes no stamp
					s.snapMemoStamp(snaps[3], s.snapMemoGet(snaps[3]), fileStampOf(p))
				}
			}
			s.purgeReadCaches()
			turn, reads, kept, found := graphTurn(100, 8), 0, 0, 0
			for p := 1; p <= int(turn) && found == 0; p++ {
				rr, rep := df49Mark(t, s, true)
				if rep.GraphMark != "delta" {
					if rr.OK() {
						t.Fatalf("mark %d: %q", p, rep.GraphMark)
					}
					found = p
					break
				}
				reads, kept = reads+rep.GraphReads, kept+rep.GraphSnapshotsKept
				if got, _ := df49Sets(rr); !maps.Equal(got, intact) {
					t.Fatalf("mark %d: the live set changed", p)
				}
			}
			switch victim {
			case "none":
				if found != 0 || reads != 100 || kept == 0 {
					t.Fatalf("one turn of %d marks read %d manifests, kept %d snapshots, found damage at %d", turn, reads, kept, found)
				}
			case "snapshot in place":
				if found != 1 {
					t.Fatalf("a changed snapshot was read at mark %d", found)
				}
			default:
				if found == 0 {
					t.Fatalf("damage not found in %d marks", turn)
				}
			}
		})
	}
}

// TestDF170DriftIsCaught: counts of list nodes that are wrong are found by the rotation and by an explicit pass.
func TestDF170DriftIsCaught(t *testing.T) {
	g1CDCSpecific(t, "drift")
	s, _ := df48Store(t)
	defer s.Close()
	rng, bodies := rand.New(rand.NewPCG(170, 6)), map[string][]byte{}
	rows := df170Rows(t, s, rng, 3000, bodies)
	df170Object(t, s, "a", rows, bodies)
	df170Object(t, s, "c", rows[:2900], bodies)
	for _, reuse := range []bool{true, false} {
		for name, f := range map[string]func(c *listCount){"lost": func(c *listCount) { c.own, c.rows = 0, 0 }, "extra": func(c *listCount) { c.own++; c.rows++ },
			"rows only by a body": func(c *listCount) { c.rows = 0 }} {
			if name == "extra" && reuse {
				continue // it keeps too much; only a recount shows it
			}
			df49Mark(t, s, true)
			for sum, c := range s.graph.lists {
				if c.ref.level == 0 {
					f(&c)
					s.graph.lists[sum] = c
					break
				}
			}
			why := ""
			for range graphTurn(len(s.graph.lists), volAuditNodes) {
				rr, rep := df49Mark(t, s, reuse)
				if !rr.OK() {
					t.Fatalf("%s: %+v", name, rr.Issues)
				}
				if why = rep.GraphMark; why != "delta" {
					break
				}
			}
			if want := map[bool]string{true: "none: rotation list audit", false: "none: audit: chunk lists"}[reuse]; why != want {
				t.Fatalf("%s: %q, want %q", name, why, want)
			}
			rr, _ := df49Mark(t, s, true)
			df49Check(t, s, name, rr)
		}
	}
}
