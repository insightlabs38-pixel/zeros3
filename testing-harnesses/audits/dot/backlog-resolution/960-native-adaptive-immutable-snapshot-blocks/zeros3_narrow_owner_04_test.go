package main

// Exact owner test helper declarations extracted from zeros3_df170_test.go.
import (
	"fmt"
	"encoding/hex"
	"maps"
	"os"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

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
					m[k] = d.lens[i]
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
			!maps.Equal(shared.ReferencedManifests, whole.ReferencedManifests) || shared.ManifestsChecked != whole.ManifestsChecked ||
			shared.ChunksChecked != whole.ChunksChecked || !reflect.DeepEqual(issues(shared), issues(whole)) ||
			shared.deletionSafe() != whole.deletionSafe() || !maps.Equal(maps.Collect(slices.All(shared.volumeNodesUnread)), maps.Collect(slices.All(whole.volumeNodesUnread))) {
			t.Fatalf("%s (dependencies %v): the shared scan differs: %d/%d chunks, %d/%d nodes, issues %v and %v", name, dep,
				shared.tbl.len(), whole.tbl.len(), len(table(shared.listNodes)), len(table(whole.listNodes)), shared.Issues, whole.Issues)
		}
	}
	return shared, whole
}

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
