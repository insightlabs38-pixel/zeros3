package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// manifestMap is a scan's live manifests: UUID and digest.
func (r reachabilityResult) manifestMap() map[string][32]byte { return maps.Collect(r.mans.all) }

// uuidMap is the graph's count of roots for each manifest UUID.
func (g *liveGraph) uuidMap() map[string]uint32 {
	m := map[string]uint32{}
	for id, n := range g.uuidCounts {
		if n < 0 || m[id] != 0 {
			panic("manifest UUID count")
		}
		m[id] = uint32(n)
	}
	return m
}

func df189ID(n int) string {
	var u [16]byte
	binary.BigEndian.PutUint64(u[:], uint64(n/64)) // alike in most bytes, as UUIDs of one moment are
	u[15] = byte(n % 64)
	return string(nsAppendUUID(nil, u[:]))
}

// TestDF189RootLog holds the log to a list of what was written: names that share much, little and nothing, that are empty, long
// or hold NULs; UUIDs that come again, are not canonical, or are given another digest; steps that are no roots.
func TestDF189RootLog(t *testing.T) {
	type step struct {
		kind    uint8
		scope   rootScope
		jr      bool
		aux     int
		sha     [32]byte
		size    int64
		b, k, x string
		id      string
	}
	for seed := range uint64(6) {
		rng := rand.New(rand.NewPCG(189, seed))
		l := &rootLog{}
		if seed%2 == 0 {
			l.mans.reserve(rng.IntN(300))
		}
		sha := func(n int) [32]byte { return sha256.Sum256(fmt.Append(nil, n)) }
		var want []step
		pos := map[string]int{}
		first := map[string][32]byte{}
		uses := map[string]uint32{}
		key, x := "", ""
		for i := range 4000 {
			if rng.IntN(50) == 0 {
				st := step{kind: []uint8{stepMultipart, stepIssue}[rng.IntN(2)], aux: rng.IntN(1 << 30)}
				l.other(st.kind, st.aux)
				want = append(want, st)
				continue
			}
			st := step{kind: stepManifest, scope: rootScope(rng.IntN(int(numScopes))), jr: rng.IntN(9) == 0, size: rng.Int64N(1 << 50), b: "bucket" + fmt.Sprint(i/900)}
			switch rng.IntN(12) {
			case 0:
				key = ""
			case 1:
				key = strings.Repeat("k", 3000+rng.IntN(3000))
			case 2:
				key = "\x00" + key[:len(key)/2] + "\x00\xff"
			case 3: // as before
			default:
				key = key[:min(len(key), rng.IntN(20))] + fmt.Sprint(i)
			}
			st.k = key
			n := i
			if rng.IntN(3) == 0 {
				n = rng.IntN(i + 1)
			}
			st.id, st.sha = df189ID(n+1), sha(n)
			switch {
			case n%17 == 0:
				st.id = fmt.Sprintf("odd-%d", n)
			case n == 1:
				st.id = "00000000-0000-0000-0000-000000000000"
			case n%19 == 0:
				st.id = strings.ToUpper(st.id) + "A"
			}
			if rng.IntN(20) == 0 {
				st.sha = sha(-n)
			}
			switch st.scope {
			case scopeHistory:
				if st.x = st.id; rng.IntN(3) == 0 {
					st.x = "v" + fmt.Sprint(rng.IntN(1000))
				}
			case scopeSnapshot:
				if rng.IntN(10) == 0 || x == "" {
					x = "snap" + fmt.Sprint(i)
				}
				st.x = x
			}
			if _, ok := pos[st.id]; !ok {
				pos[st.id], first[st.id] = len(pos), st.sha
			}
			uses[st.id]++
			st.aux = pos[st.id]
			l.root(st.scope, st.jr, append(append([]byte(st.b), 0), st.k...), st.x, st.id, st.sha, st.size)
			want = append(want, st)
		}
		for round := range 2 { // a second scan of the same roots reads them again
			c := rootLogCursor{l: l}
			for i, w := range want {
				if !c.next() {
					t.Fatalf("seed %d, round %d: the log ends at step %d of %d", seed, round, i, len(want))
				}
				g := &c.st
				if g.kind != w.kind || int(g.aux) != w.aux {
					t.Fatalf("seed %d, step %d: kind %d at %d, want %d at %d", seed, i, g.kind, g.aux, w.kind, w.aux)
				}
				if w.kind != stepManifest {
					continue
				}
				b, k := g.names()
				if g.scope != w.scope || g.jr != w.jr || g.sha != w.sha || g.size != w.size || b != w.b || k != w.k || g.uuid() != w.id {
					t.Fatalf("seed %d, step %d: %+v, want %+v", seed, i, g, w)
				}
				if w.x != "" && g.second() != w.x {
					t.Fatalf("seed %d, step %d: second name %q, want %q", seed, i, g.second(), w.x)
				}
			}
			if c.next() {
				t.Fatal("the log has more steps than were written")
			}
		}
		if l.mans.len() != len(pos) || len(l.refs) != len(pos) {
			t.Fatalf("%d manifests, want %d", l.mans.len(), len(pos))
		}
		for id, p := range pos {
			if l.mans.at(id) != p || l.mans.id(p) != id || l.mans.shas[p] != first[id] || l.refs[p] != uses[id] {
				t.Fatalf("seed %d: manifest %q", seed, id)
			}
		}
		if l.mans.at(df189ID(1<<20)) >= 0 || l.mans.at("odd-1") >= 0 {
			t.Fatal("found a manifest nobody named")
		}
		bad := make([]bool, len(pos))
		for i := range bad {
			bad[i] = i%3 == 0
		}
		l.mans.bad = bad
		d := l.mans.digests()
		n := map[[32]byte]bool{}
		for id, sum := range l.mans.all {
			if pos[id]%3 == 0 || !l.mans.has(id) || d.find(sum) < 0 {
				t.Fatalf("manifest %q", id)
			}
			n[sum] = true
		}
		if d.len() != len(n) {
			t.Fatalf("%d digests, want %d", d.len(), len(n))
		}
	}
}

// TestDF189GraphUUIDs: roots may name one manifest by several UUIDs, or by names that are none, and a manifest may die and come
// back under another. The graph's counts for each UUID, after rebuilds, delta marks, reopens and compactions of its tables, are
// those of the roots.
func TestDF189GraphUUIDs(t *testing.T) {
	df49Verify(t)
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	type man struct {
		m   manifestV1
		id  string
		sha [32]byte
	}
	var mans []man
	grow := func(n int) {
		for range n {
			body := b4Body(18900+len(mans), 300)
			_, err := s.PutObject("b", "seed", body, "x/y", nil)
			mustOK(t, err)
			e, err := s.lookupObject("b", "seed")
			mustOK(t, err)
			m, _, err := s.readManifestSHA(e.manifestUUID, e.manifestSHA256)
			mustOK(t, err)
			mans = append(mans, man{m, e.manifestUUID, e.manifestSHA256})
		}
	}
	grow(24)
	rng := rand.New(rand.NewPCG(189, 2))
	root := func(key string, m man, id string) {
		_, err := s.commitObjectRoot("b", key, id, m.sha, m.m)
		mustOK(t, err)
	}
	for i := range 24 {
		root(fmt.Sprintf("k%02d", i), mans[i], mans[i].id)
	}
	kinds := map[string]int{}
	mark := func(name string, reuse bool) {
		rr, rep := df49Mark(t, s, reuse)
		if !rr.OK() {
			t.Fatal(name, rr.Issues)
		}
		kind, _, _ := strings.Cut(rep.GraphMark, ":")
		kinds[kind]++
		if s.graph == nil {
			t.Fatalf("%s: mark %q left no graph", name, rep.GraphMark)
		}
		df82Check(t, s, name, rr)
	}
	mark("first", true)
	drop := func() {
		res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&res))
	}
	for step := range 60 {
		for range 1 + rng.IntN(6) {
			n := rng.IntN(len(mans))
			key, m := fmt.Sprintf("k%02d", rng.IntN(24)), mans[n]
			switch rng.IntN(6) {
			case 0:
				root(key, m, df189ID(1000+2*n+rng.IntN(2))) // (one UUID for two manifests is damage)
			case 1:
				root(key, m, fmt.Sprintf("name-%d", n))
			case 2:
				if _, err := s.lookupObject("b", key); err == nil {
					mustOK(t, s.DeleteObject("b", key))
				}
			default:
				root(key, m, m.id)
			}
		}
		if rng.IntN(3) == 0 {
			drop()
		}
		if step%20 == 19 {
			mustOK(t, s.Close())
			s = b4OpenMaint(t, dir)
		}
		mark(fmt.Sprintf("step %d", step), step%7 != 6)
	}
	if kinds["delta"] < 30 || kinds["audit"] < 5 || kinds["rebuild"] < 4 {
		t.Fatalf("marks: %v", kinds)
	}
}

// TestDF189GraphTables: the tables of a graph alone, against maps: entries that die, come back under other UUIDs and are compacted away.
func TestDF189GraphTables(t *testing.T) {
	g := newLiveGraph(0)
	rng := rand.New(rand.NewPCG(189, 3))
	sum := func(n int) [32]byte { return sha256.Sum256(fmt.Append(nil, n)) }
	type root struct {
		n  int
		id string
	}
	var roots []root
	mans, ids := map[[32]byte]uint32{}, map[string]uint32{}
	change := func(n int, id string, d int64) {
		sha := sum(n)
		u, ok := indexUUID(id)
		if !ok {
			t.Fatal(id)
		}
		// as graphMark applies a change: the counts wanted, then the manifest, then what the UUIDs have beside it
		want := map[[16]byte]int64{u: g.idCount(u) + d}
		if p := g.mans.find(sha); p >= 0 && g.mans.ids[p] != [16]byte{} && g.mans.ids[p] != u {
			want[g.mans.ids[p]] = g.idCount(g.mans.ids[p])
		}
		p := g.mans.slot(sha)
		if g.mans.cnt[p] == 0 {
			g.setID(p, sha, id)
		}
		if !g.mans.add(p, d) {
			t.Fatal("underflow")
		}
		for u, n := range want {
			g.idSet(u, n)
		}
		g.compactMans()
		if mans[sha] += uint32(d); mans[sha] == 0 {
			delete(mans, sha)
		}
		if ids[id] += uint32(d); ids[id] == 0 {
			delete(ids, id)
		}
	}
	compactions, had := 0, 0
	for i := range 60000 {
		grow := i%30000 < 15000
		if grow == (rng.IntN(10) != 0) || len(roots) == 0 {
			r := root{n: rng.IntN(20000)}
			if r.id = df189ID(r.n + 1); rng.IntN(8) == 0 {
				r.id = df189ID(1 + rng.IntN(20100))
			}
			roots = append(roots, r)
			change(r.n, r.id, 1)
		} else {
			k := rng.IntN(len(roots))
			change(roots[k].n, roots[k].id, -1)
			roots[k] = roots[len(roots)-1]
			roots = roots[:len(roots)-1]
		}
		if len(g.mans.keys) < had {
			compactions++
		}
		had = len(g.mans.keys)
		if i%5000 != 4999 {
			continue
		}
		got := map[[32]byte]uint32{}
		for p, n := range g.mans.cnt {
			if n > 0 {
				got[g.mans.keys[p]] = n
			}
		}
		if !maps.Equal(got, mans) || g.mans.live != len(mans) || !maps.Equal(g.uuidMap(), ids) {
			t.Fatalf("after %d changes: %d manifests and %d UUIDs, want %d and %d", i+1, len(got), len(g.uuidMap()), len(mans), len(ids))
		}
	}
	if compactions == 0 {
		t.Fatal("no table was compacted")
	}
	if used, room := len(g.mans.keys), cap(g.mans.keys); room > used+used/8+1<<12 {
		t.Fatalf("a table of %d has room for %d", used, room)
	}
}

// TestDF189Tables: a set over keys it shares, and a table that is told two lengths for one digest.
func TestDF189Tables(t *testing.T) {
	keys := make([][32]byte, 500)
	for i := range keys {
		keys[i] = sha256.Sum256(fmt.Append(nil, i))
	}
	d, ok := indexDigests(keys)
	if !ok {
		t.Fatal("equal digests reported")
	}
	for i := range keys {
		if d.find(keys[i]) != i {
			t.Fatal("position", i)
		}
	}
	if d.has(sha256.Sum256([]byte("no"))) {
		t.Fatal("found an absent digest")
	}
	if _, ok := indexDigests(append(slices.Clone(keys), keys[77])); ok {
		t.Fatal("two equal digests went unnoticed")
	}
	tbl := newDigestTable(0)
	tbl.put(keys[0], 5)
	tbl.put(keys[0], 5)
	if tbl.add(keys[0], 9); tbl.clash || tbl.lens[0] != 5 {
		t.Fatal("add changed a length")
	}
	if tbl.put(keys[0], 6); !tbl.clash || tbl.lens[0] != 6 || tbl.len() != 1 {
		t.Fatal("a second length went unnoticed")
	}
}

// TestDF189RebuildDuringWrites: what is written while a mark builds the graph is live in that mark, though the graph does not
// count it: objects, their manifests by digest and by UUID, and parts of an upload. The next mark counts it.
func TestDF189RebuildDuringWrites(t *testing.T) {
	df49Verify(t)
	for _, loose := range []bool{false, true} {
		t.Run(fmt.Sprintf("loose=%v", loose), func(t *testing.T) {
			var s *Store
			if loose {
				s, _ = df49LooseStore(t)
			} else {
				s, _ = df48Store(t)
			}
			defer s.Close()
			put := func(key string, seed, n int) {
				_, err := s.PutObject("b", key, b4Body(seed, n), "x/y", nil)
				mustOK(t, err)
			}
			for i := range 20 {
				put(fmt.Sprintf("k%02d", i), i, 400+i)
			}
			upload, err := s.CreateMultipartUpload("c", "mp", "x/y", nil)
			mustOK(t, err)
			part := b4Body(77, 200<<10)
			rr, rep := df49MarkDuring(t, s, true, func() {
				for i := range 5 {
					put(fmt.Sprintf("n%02d", i), 500+i, 600+i)
				}
				put("k00", 900, 450)
				_, err := s.UploadPart("c", "mp", upload, 1, part)
				mustOK(t, err)
			})
			if !rr.OK() || !strings.HasPrefix(rep.GraphMark, "rebuild") || rr.JournalRootCount != 6 || rr.MultipartRootCount != 1 || s.graph == nil {
				t.Fatalf("mark %q, %d journal roots, %d parts, %v", rep.GraphMark, rr.JournalRootCount, rr.MultipartRootCount, rr.Issues)
			}
			want, err := s.reachabilityScan(false, nil)
			mustOK(t, err)
			live := rr.liveSet()
			for i, sum := range want.tbl.keys {
				p := live.chunks.find(sum)
				if n, l := s.graph.chunks.count(sum); !live.has(sum) || n > 0 && l != want.tbl.lens[i] || n == 0 && live.chunks.lens[p] != want.tbl.lens[i] {
					t.Fatalf("chunk %x is not live as in a full scan", sum[:4])
				}
			}
			during := 0
			for id, sha := range want.mans.all {
				if !live.hasManifest(sha) || !live.has(sha) || !rr.refManifest(id) {
					t.Fatalf("manifest %s is not live", id)
				}
				if s.graph.uuidCount(id) == 0 {
					during++
				}
			}
			if during != 6 || rr.refManifest(newUUIDv7()) || live.has(sha256.Sum256(nil)) {
				t.Fatalf("%d manifests beside the graph's", during)
			}
			// The scan's own tables stay what they were when the graph goes on.
			chunks, mans := len(rr.tbl.keys), rr.manTbl.len()
			put("later", 901, 700)
			next, rep := df49Mark(t, s, true)
			if rep.GraphMark != "delta" || rr.tbl.len() != chunks || rr.manTbl.len() != mans || rr.mans.len() != mans {
				t.Fatalf("mark %q; the first result grew", rep.GraphMark)
			}
			df82Check(t, s, "after", next)
		})
	}
}

// TestDF189ScanJudges: roots that contradict each other or what is stored get the verdicts they always got, whatever their order,
// and no graph.
func TestDF189ScanJudges(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	type kit struct {
		s    *Store
		m    manifestV1
		id   string
		sha  [32]byte
		root func(key, id string, sha [32]byte, m manifestV1)
	}
	check := func(name string, loose bool, issues []string, do func(k kit)) {
		t.Run(name, func(t *testing.T) {
			var s *Store
			if loose {
				s, _ = df49LooseStore(t)
			} else {
				s, _ = df48Store(t)
			}
			defer s.Close()
			_, err := s.PutObject("b", "m", b4Body(1, 300), "x/y", nil)
			mustOK(t, err)
			e, err := s.lookupObject("b", "m")
			mustOK(t, err)
			m, _, err := s.readManifestSHA(e.manifestUUID, e.manifestSHA256)
			mustOK(t, err)
			k := kit{s, m, e.manifestUUID, e.manifestSHA256, func(key, id string, sha [32]byte, m manifestV1) {
				_, err := s.commitObjectRoot("b", key, id, sha, m)
				mustOK(t, err)
			}}
			do(k)
			for i := range issues {
				issues[i] = strings.ReplaceAll(issues[i], "CHUNK", m.Chunks[0].SHA256)
			}
			full, err := s.reachabilityScan(false, nil)
			mustOK(t, err)
			rr, rep := df49Mark(t, s, true)
			for _, r := range []reachabilityResult{full, rr} {
				if got := normIssues(r); !slices.Equal(got, issues) {
					t.Fatalf("issues %q, want %q", got, issues)
				}
				if r.manifestMap()[k.id] != k.sha {
					t.Fatal("the sound manifest is not live by its digest")
				}
			}
			if s.graph != nil || !strings.HasPrefix(rep.GraphMark, "none") {
				t.Fatalf("mark %q", rep.GraphMark)
			}
		})
	}
	other := sha256.Sum256([]byte("another manifest"))
	for _, key := range []string{"a", "z"} { // before the sound root and after it
		check("digest "+key, true, []string{"corrupt|b/" + key + "|manifest file sha256 does not match this root's recorded reference"}, func(k kit) { k.root(key, k.id, other, k.m) })
	}
	wrong := func(k kit, key string) { // a manifest that says the chunk is one byte shorter
		m := k.m
		m.ManifestUUID, m.Chunks, m.TotalLength = newUUIDv7(), slices.Clone(m.Chunks), m.TotalLength-1
		m.Chunks[0].Length--
		id, sha, err := k.s.publishManifest(m)
		mustOK(t, err)
		k.root(key, id, sha, m)
	}
	check("length a", false, nil, func(k kit) { wrong(k, "a") }) // the last length is right: no issue, but no counts either
	check("length z", false, []string{"missing|chunk CHUNK|chunk file does not exist"}, func(k kit) { wrong(k, "z") })
}

// TestDF189ObserverOrder: an observer hears current objects by bucket and key, then retained versions, the newest of each key first.
func TestDF189ObserverOrder(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	s, dir := df48Store(t)
	defer func() { s.Close() }()
	var current, history []string
	for i, at := range []string{"b/a", "b/a!", "b/b", "c/a"} {
		for v := range 4 {
			_, err := s.PutObject(at[:1], at[2:], b4Body(100*i+v, 100*i+v+1), "x/y", nil)
			mustOK(t, err)
		}
		current = append(current, fmt.Sprintf("current %s %d", at, 100*i+4))
		for v := range 3 {
			history = append(history, fmt.Sprintf("history %s %d", at, 100*i+3-v))
		}
	}
	for range 2 { // from the overlay, then from a generation
		var got []string
		_, err := s.reachabilityScan(false, func(scope rootScope, bucket, key string, _ rootAge, chunks []chunkRef) {
			got = append(got, fmt.Sprintf("%v %s/%s %d", scope, bucket, key, chunks[0].Length))
		})
		mustOK(t, err)
		if want := slices.Concat(current, history); !slices.Equal(got, want) {
			t.Fatalf("heard %q, want %q", got, want)
		}
		mustOK(t, s.nsConsolidate(true))
		mustOK(t, s.Close())
		s = b4OpenMaint(t, dir)
	}
}
