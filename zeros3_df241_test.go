package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Tests of DF241: transitions of S3 lifecycle rules as tiers, and lifecycle rules for generations of volumes, trees and record
// collections, with plans that name what stays and why.

// df241Observed is what a full scan with the observer gives each live chunk under the policy of day now.
func df241Observed(t *testing.T, s *Store, now time.Time) map[[32]byte]chunkWant {
	t.Helper()
	pol, err := s.tierPolicyAt(now)
	mustOK(t, err)
	tg := &tierTargets{want: map[string]chunkWant{}}
	_, err = s.computeReachabilityObserved(false, tg.observer(pol.resolver()))
	mustOK(t, err)
	out := make(map[[32]byte]chunkWant, len(tg.want))
	for hx, w := range tg.want {
		sum, err := decodeHexSHA256(hx)
		mustOK(t, err)
		out[sum] = w
	}
	return out
}

// df241Root is one root of the model: its chunks, and the tier the rules give it, told without the engine's resolver.
type df241Root struct {
	key    string
	chunks [][32]byte
	tier   func(now time.Time) tier
}

// Objects and retained versions under rules with transitions: the tier of every chunk, by a delta mark, by a rebuilt graph and by the
// observer of a full scan, is that of the model on each day; S3 clients see the classes; a store with such rules is marked.
func TestDF241Transitions(t *testing.T) {
	s, dir := df48Store(t)
	defer s.Close()
	rng := rand.New(rand.NewPCG(241, 1))
	body := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		return b
	}
	// Retained versions stay hot by the policy file, so that a transition of them is seen.
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "history", Bucket: "b", Tier: "hot"}}}))
	l := newDF203Lab(t, s)
	l.rules("b",
		df203Rule("<Prefix>a/</Prefix>", "<Transition><Days>0</Days><StorageClass>STANDARD_IA</StorageClass></Transition>"+
			"<Transition><Days>3</Days><StorageClass>GLACIER_IR</StorageClass></Transition>"+
			"<NoncurrentVersionTransition><NoncurrentDays>1</NoncurrentDays><StorageClass>STANDARD_IA</StorageClass></NoncurrentVersionTransition>"),
		df203Rule("<And><Prefix>s/</Prefix><ObjectSizeGreaterThan>60000</ObjectSizeGreaterThan></And>", "<Transition><Days>1</Days><StorageClass>GLACIER_IR</StorageClass></Transition>"))
	if !s.hasFeature(lifecycleShiftFeature) {
		t.Fatal("a store with transitions is not marked")
	}
	day := func(t time.Time) time.Time { return t.UTC().Truncate(24 * time.Hour) }
	t0 := time.Now()
	var roots []df241Root
	chunksOf := func(bucket, key string) [][32]byte {
		e, err := s.lookupObject(bucket, key)
		mustOK(t, err)
		var out [][32]byte
		man, _, err := s.readManifestSHA(e.manifestUUID, e.manifestSHA256)
		mustOK(t, err)
		add := func(refs []chunkRef) {
			for _, c := range refs {
				out = append(out, must2(decodeHexSHA256(c.SHA256)))
			}
		}
		// An object kept as a body of the authority (every one in the retire-all lane) is live by the body's chunks and its bases'.
		var body func(sha [32]byte) bool
		body = func(sha [32]byte) bool {
			rec, err := s.authLoad(sha)
			mustOK(t, err)
			if rec == nil {
				return false
			}
			add(must2(s.authOwnChunks(rec)))
			for _, b := range rec.Bases {
				body(b.SHA)
			}
			return true
		}
		if !body(must2(decodeHexSHA256(man.ObjectSHA256))) {
			add(man.Chunks)
		}
		return out
	}
	current := func(key string, size int) {
		must2(s.PutObject("b", key, body(size), "", nil))
		made := t0
		roots = append(roots, df241Root{key: key, chunks: chunksOf("b", key), tier: func(now time.Time) tier {
			age := int(day(now).Sub(day(made)) / (24 * time.Hour)) // days since the midnight before it was made
			switch {
			case strings.HasPrefix(key, "a/") && age >= 4:
				return tierCold
			case strings.HasPrefix(key, "a/") && age >= 1:
				return tierWarm
			case strings.HasPrefix(key, "s/") && size > 60000 && age >= 2:
				return tierCold
			}
			return tierHot
		}})
	}
	for i := range 6 {
		current(fmt.Sprintf("a/%d", i), 20_000+i)
		current(fmt.Sprintf("s/%d", i), 40_000+i*10_000)
		current(fmt.Sprintf("z/%d", i), 30_000)
	}
	// Overwritten keys leave retained versions, which turn by the time they were replaced.
	for i := range 3 {
		for _, k := range []string{fmt.Sprintf("a/%d", i), fmt.Sprintf("z/%d", i)} {
			old := chunksOf("b", k)
			roots = slicesDeleteKey(roots, k)
			replaced, prefix := time.Now(), k[:2]
			roots = append(roots, df241Root{key: k + "@old", chunks: old, tier: func(now time.Time) tier {
				if prefix == "a/" && day(now).Sub(day(replaced)) >= 2*24*time.Hour {
					return tierWarm
				}
				return tierHot
			}})
			current(k, 25_000)
		}
	}
	// A chunk that a young object shares with an old one stays at the hotter tier.
	shared := body(70_000)
	must2(s.PutObject("b", "a/shared", shared, "", nil))
	must2(s.PutObject("b", "z/shared", shared, "", nil))
	roots = append(roots, df241Root{key: "z/shared", chunks: chunksOf("b", "z/shared"), tier: func(time.Time) tier { return tierHot }})

	seen, marks := map[tier]int{}, map[string]int{}
	for _, offset := range []int{0, 1, 2, 3, 4, 5} {
		now := t0.Add(time.Duration(offset) * 24 * time.Hour)
		tierClock = func() time.Time { return now }
		want := map[[32]byte]tier{}
		for _, r := range roots {
			for _, c := range r.chunks {
				if w, ok := want[c]; !ok || r.tier(now) < w {
					want[c] = r.tier(now)
				}
			}
		}
		for _, reuse := range []bool{true, false, true} {
			s.maintMu.Lock()
			ep, err := s.maintBegin()
			mustOK(t, err)
			opt := defaultMaintOptions()
			opt.reuse = reuse
			var rep MaintReport
			tg, _ := s.maintPlacementTargets(&PlacementReport{})
			jEnd, _ := s.journalEnd()
			rr, err := s.markLive(ep, &maintMark{ep: ep, jEnd: jEnd}, opt, tg, &rep)
			s.maintEnd(ep)
			s.maintMu.Unlock()
			if err != nil || !rr.OK() {
				t.Fatalf("day %d: %v %+v", offset, err, rr.Issues)
			}
			marks[strings.TrimSuffix(strings.Fields(rep.GraphMark + " -")[0], ":")]++
			for c, w := range want {
				seen[w]++
				if got, live := tg.of(c); !live || got.t != w {
					t.Fatalf("day %d reuse %v (%s): chunk %x at %v, want %v", offset, reuse, rep.GraphMark, c[:4], got.t, w)
				}
			}
		}
		obs := df241Observed(t, s, now)
		for c, w := range want {
			if obs[c].t != w {
				t.Fatalf("day %d: the scan has chunk %x at %v, want %v", offset, c[:4], obs[c].t, w)
			}
		}
	}
	tierClock = time.Now
	if seen[tierHot] == 0 || seen[tierWarm] == 0 || seen[tierCold] == 0 || marks["delta"] == 0 || marks["rebuild"] < 6 {
		t.Fatalf("tiers %v, marks %v", seen, marks)
	}

	// The classes that clients see now, and in a plan of a later day.
	var list struct {
		Contents []struct{ Key, StorageClass string }
	}
	mustOK(t, xml.Unmarshal(l.want(200, "GET", "/b?list-type=2", "").Body.Bytes(), &list))
	for _, c := range list.Contents {
		if c.StorageClass != "STANDARD" {
			t.Fatalf("%s is %s on the day it was made", c.Key, c.StorageClass)
		}
	}
	later := time.Now().Add(5 * 24 * time.Hour)
	plan := must2(s.planLifecycle(t.Context(), lifecycleRequest{Bucket: "b", At: &later}))
	if c := plan.Classes["GLACIER_IR"]; c == nil || c.Objects != 6+4 || c.Tier != "cold" || plan.Classes["STANDARD_IA"].Versions != 3 {
		t.Fatalf("%+v %+v", plan.Classes["GLACIER_IR"], plan.Classes["STANDARD_IA"])
	}
	if h := l.want(200, "HEAD", "/b/a/3", "").Header().Get("x-amz-storage-class"); h != "" {
		t.Fatalf("class %q on the first day", h)
	}

	// The resolver takes a retained version's time from when it was retained, a current object's from its manifest's ID.
	uuidAt := func(at time.Time) string {
		ms := at.UnixMilli()
		return fmt.Sprintf("%08x-%04x-7000-8000-000000000000", ms>>16, ms&0xffff)
	}
	for _, c := range []struct {
		days  int
		scope rootScope
		age   rootAge
		want  tier
	}{
		{0, scopeHistory, rootAge{id: uuidAt(t0.AddDate(0, 0, -10)), archived: t0.UnixMilli(), size: 1000}, tierHot},
		{2, scopeHistory, rootAge{id: uuidAt(t0.AddDate(0, 0, -10)), archived: t0.UnixMilli(), size: 1000}, tierWarm},
		{0, scopeCurrent, rootAge{id: uuidAt(t0.AddDate(0, 0, -10)), size: 1000}, tierCold},
		{0, scopeCurrent, rootAge{id: uuidAt(t0), size: 1000}, tierHot},
	} {
		pol, err := s.tierPolicyAt(t0.AddDate(0, 0, c.days))
		mustOK(t, err)
		if got := pol.resolver().resolveAge(c.scope, "b", "a/x", c.age); got != c.want {
			t.Fatalf("day %d scope %v: %v, want %v", c.days, c.scope, got, c.want)
		}
	}

	// What S3 has and the store cannot keep readable is refused, and the rules stay.
	for _, bad := range []struct{ code, rule string }{
		{"NotImplemented", "<Transition><Days>1</Days><StorageClass>DEEP_ARCHIVE</StorageClass></Transition>"},
		{"NotImplemented", "<NoncurrentVersionTransition><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>2</NewerNoncurrentVersions><StorageClass>STANDARD_IA</StorageClass></NoncurrentVersionTransition>"},
		{"InvalidStorageClass", "<Transition><Days>1</Days><StorageClass>COLD</StorageClass></Transition>"},
		{"MalformedXML", "<Transition><Days>1</Days><Date>2031-01-01T00:00:00Z</Date><StorageClass>GLACIER_IR</StorageClass></Transition>"},
		{"InvalidArgument", "<Transition><Days>1</Days><StorageClass>GLACIER_IR</StorageClass></Transition><Transition><Days>2</Days><StorageClass>GLACIER_IR</StorageClass></Transition>"},
	} {
		if w := l.do("PUT", "/b?lifecycle", df203XML(df203Rule("", bad.rule))); w.Code < 400 || !strings.Contains(w.Body.String(), "<Code>"+bad.code+"<") {
			t.Fatalf("%s: %d %s", bad.rule, w.Code, w.Body)
		}
	}
	got := l.want(200, "GET", "/b?lifecycle", "").Body.String()
	if !strings.Contains(got, "<Transition><Days>3</Days><StorageClass>GLACIER_IR</StorageClass></Transition>") || !strings.Contains(got, "<NoncurrentVersionTransition><NoncurrentDays>1</NoncurrentDays>") {
		t.Fatal(got)
	}
}

func slicesDeleteKey(roots []df241Root, key string) []df241Root {
	out := roots[:0]
	for _, r := range roots {
		if r.key != key {
			out = append(out, r)
		}
	}
	return out
}

// df241Store is a store of typed roots with six generations each and the holds that retention knows: a capture, a view, a branch, an
// owner's tree, a record collection.
type df241Store struct {
	s                         *Store
	dir                       string
	trees                     []string // plain, captured, owned, forked from (the branch base)
	branch                    string
	vols                      []string // plain, viewed
	recs                      string
	series                    string
	captured, viewed, baseGen uint64
	view                      string
}

func newDF241Store(t *testing.T) *df241Store {
	t.Helper()
	x := &df241Store{dir: t.TempDir()}
	x.s = df163Open(t, x.dir)
	s := x.s
	rng := rand.New(rand.NewPCG(241, 2))
	shared := df150Bytes(rng, 50_000) // in every generation of every tree: never released
	for i := range 4 {
		ft := df150New(t, s)
		for g := range 6 {
			df150Put(t, ft, "shared", shared)
			df150Put(t, ft, fmt.Sprintf("g%d", g), df150Bytes(rng, 30_000+i*1000+g)) // stays in later generations
			df150Put(t, ft, "edit", df150Bytes(rng, 20_000+g))                       // replaced by every generation
			df150Commit(t, ft)
			if i == 1 && g == 1 { // generation 2 of tree 1 is captured
				c := df179Take(t, s, "", CaptureMember{Name: "t", Kind: "tree", ID: ft.id})
				if x.series, x.captured = c.Series, c.Members[0].Generation; x.captured != 2 {
					t.Fatalf("captured %+v", c.Members[0])
				}
			}
		}
		x.trees = append(x.trees, ft.id)
		mustOK(t, ft.Close())
	}
	x.baseGen = 3
	fork := must2(s.FileTreeFork(x.trees[3], x.baseGen))
	x.branch = fork.Tree
	bw := must2(s.FileTreeOpen(x.branch, 0))
	df150Put(t, bw, "edit", df150Bytes(rng, 7000))
	df150Commit(t, bw)
	mustOK(t, bw.Close())
	for range 2 {
		vol := df179Volume(t, s, 4<<20)
		w := must2(s.VolumeOpenWriter(vol, 0))
		for g := range 6 {
			must2(w.WriteAt(df150Bytes(rng, 40_000), int64(g)*65536))
			must2(w.Commit())
		}
		mustOK(t, w.Close())
		x.vols = append(x.vols, vol)
	}
	r := must2(s.RecordsCreate(""))
	x.recs = r.ID
	for g := range 5 { // and the first, empty, generation
		must2(s.RecordsCommit(x.recs, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: fmt.Sprintf("k%d", g), Value: df150Bytes(rng, 10_000)}, {Op: "put", Key: "same", Value: df150Bytes(rng, 9000)}}}))
	}
	// Generation 3 of volume 1 is read by a view, tree 2 is the owner ci's, a branch was made of generation 3 of tree 3.
	x.viewed = 3
	v := must2(s.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), TTL: 3600, Members: []ViewMember{{Name: "d", Kind: "volume", ID: x.vols[1], Generation: x.viewed}}}, nil))
	x.view = v.View
	df184Do(t, s, OwnerRequest{Op: "create", Name: "ci"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "ci", Roots: []string{"tree:" + x.trees[2]}})
	return x
}

// onDisk lists the generations of a root from the store's directory, not by the engine.
func (x *df241Store) onDisk(t *testing.T, k *rootKind, id string) (gens []uint64) {
	t.Helper()
	ents, err := os.ReadDir(filepath.Join(x.dir, k.dir, id))
	mustOK(t, err)
	for _, e := range ents {
		var g uint64
		if n, _ := fmt.Sscanf(e.Name(), "%016x"+k.ext, &g); n == 1 && strings.HasSuffix(e.Name(), k.ext) {
			gens = append(gens, g)
		}
	}
	return gens
}

func df241Rules(t *testing.T, rules ...GenRule) *genRules {
	t.Helper()
	b, err := json.Marshal(GenRules{Rules: rules})
	mustOK(t, err)
	g, err := parseGenRules(b)
	mustOK(t, err)
	return g
}

// The model of a plan: by the rules alone, which generations of each root end at now, and which are held. Every generation was
// published on day made (UTC), so each ends at the midnight after days have passed since it.
func df241Expect(x *df241Store, made, now time.Time, rule func(kind, id string) (days, newer int, ok bool)) (ends, held map[string]bool) {
	ends, held = map[string]bool{}, map[string]bool{}
	for kind, ids := range map[string][]string{"tree": append(slices.Clone(x.trees), x.branch), "volume": x.vols, "records": {x.recs}} {
		for _, id := range ids {
			days, newer, ok := rule(kind, id)
			if !ok {
				continue
			}
			gens := []uint64{1, 2, 3, 4, 5, 6}
			switch {
			case id == x.branch:
				gens = []uint64{1, 2}
			case kind == "volume": // VolumeCreate publishes generation 1
				gens = append(gens, 7)
			}
			due := made.UTC().Truncate(24 * time.Hour).Add(time.Duration(days+1) * 24 * time.Hour)
			for i, g := range gens[:len(gens)-1] {
				if nth := len(gens) - 1 - i; nth <= newer || due.After(now) {
					continue
				}
				key := kind + ":" + volKeyOf(id, g)
				switch {
				case kind == "tree" && id == x.trees[1] && g == x.captured, kind == "volume" && id == x.vols[1] && g == x.viewed,
					kind == "tree" && id == x.trees[3] && g == x.baseGen:
					held[key] = true
				default:
					ends[key] = true
				}
			}
		}
	}
	return ends, held
}

// df241Released is what ending the generations releases, from the closures of every generation of every typed root, read one by one:
// the records that ends reach and no other generation does. Unique bytes, before compression.
func df241Released(t *testing.T, x *df241Store, ends map[string]bool) (n int64) {
	t.Helper()
	gone, stay := map[[32]byte]int64{}, map[[32]byte]bool{}
	for kind, k := range map[string]*rootKind{"tree": fileTreeKind, "volume": volumeKind, "records": recordKind} {
		ents, err := os.ReadDir(filepath.Join(x.dir, k.dir))
		if os.IsNotExist(err) { // a store without roots of the kind
			continue
		}
		mustOK(t, err)
		for _, e := range ents {
			for _, g := range x.onDisk(t, k, e.Name()) {
				add := func(sha [32]byte, n int64) {
					if ends[kind+":"+volKeyOf(e.Name(), g)] {
						gone[sha] = n
					} else {
						stay[sha] = true
					}
				}
				if k == recordKind { // map nodes and the chunks of values
					r := must2(x.s.RecordsRootAt(e.Name(), g))
					mustOK(t, x.s.recNames(r.tree, map[[32]byte]bool{}, true, true, func(_ byte, sum [32]byte, b []byte) { add(sum, int64(len(b))) }))
					continue
				}
				need, err := x.s.poolNeeds(&PoolPart{Kind: kind, ID: e.Name(), Generation: g}, nil)
				mustOK(t, err)
				for _, c := range need {
					add(c.sha, int64(c.length))
				}
			}
		}
	}
	for sha, l := range gone {
		if !stay[sha] {
			n += l
		}
	}
	return n
}

// Rules of every kind and precedence over six days: the plan ends what the model ends, keeps what holds keep and says why, and what it
// says ending releases is what the closures of all generations say. A run by the plan leaves on disk what the model leaves.
func TestDF241Generations(t *testing.T) {
	t0 := time.Now()
	x := newDF241Store(t)
	if t0.UTC().Truncate(24*time.Hour) != time.Now().UTC().Truncate(24*time.Hour) {
		t.Skip("the generations were published on two days")
	}
	s := x.s
	rules := df241Rules(t,
		GenRule{ID: "trees", Kind: "tree", Days: 2, Newer: 1},
		GenRule{ID: "ci", Owner: "ci", Days: 1},
		GenRule{ID: "one", Root: x.vols[0], Days: 3},
		GenRule{ID: "vols", Kind: "volume", Days: 1, Newer: 2},
		GenRule{ID: "recs", Kind: "records", Days: 1},
		GenRule{ID: "off", Root: x.trees[0], Days: 1, Status: "Disabled"})
	rule := func(kind, id string) (int, int, bool) {
		switch {
		case id == x.vols[0]:
			return 3, 0, true
		case id == x.trees[2]:
			return 1, 0, true
		case kind == "tree":
			return 2, 1, true
		case kind == "volume":
			return 1, 2, true
		}
		return 1, 0, true
	}
	for day := range 6 {
		now := t0.Add(time.Duration(day) * 24 * time.Hour)
		p := must2(s.PlanGenLifecycle(rules, now, day == 3))
		ends, held := df241Expect(x, t0, now, rule)
		got, gotHeld := map[string]bool{}, map[string]bool{}
		for _, r := range p.Roots {
			if r.ID == x.series || isOwnerID(r.ID) {
				t.Fatalf("day %d: %s %s is planned", day, r.Kind, r.ID)
			}
			for _, g := range r.End {
				got[r.Kind+":"+volKeyOf(r.ID, g.Gen)] = true
			}
			for _, g := range r.Held {
				key := r.Kind + ":" + volKeyOf(r.ID, g.Gen)
				gotHeld[key] = true
				why := strings.Join(g.Why, ";")
				if r.ID == x.trees[1] && !strings.Contains(why, "capture "+x.series+"@1") || r.ID == x.vols[1] && !strings.Contains(why, "view "+x.view) ||
					r.ID == x.trees[3] && !strings.Contains(why, "branch base") {
					t.Fatalf("day %d: %s held for %q", day, key, why)
				}
			}
		}
		if !maps.Equal(got, ends) || !maps.Equal(gotHeld, held) || p.Ends != len(ends) || p.Held != len(held) {
			t.Fatalf("day %d: ends %v held %v, want %v and %v", day, slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(gotHeld)), slices.Sorted(maps.Keys(ends)), slices.Sorted(maps.Keys(held)))
		}
		if day == 3 {
			if len(ends) < 10 || p.Released == nil || !p.Exact || len(p.Issues) > 0 {
				t.Fatalf("%d ends, %+v %v %v", len(ends), p.Released, p.Exact, p.Issues)
			}
			if want := df241Released(t, x, ends); p.Released.Unique != want || want == 0 {
				t.Fatalf("released %d unique bytes, the closures say %d", p.Released.Unique, want)
			}
			// What the plan says goes, goes, and nothing else.
			mustOK(t, s.SetGenRules(rules))
			b := must2(json.Marshal(p))
			var back GenPlan
			mustOK(t, json.Unmarshal(b, &back))
			run := must2(s.RunGenLifecycle(t.Context(), &back, now, 0))
			if len(run.Removed) != len(ends) || len(run.Kept) != 0 { // a plan names no generation that it saw held
				t.Fatalf("removed %d kept %v, want %d and %d", len(run.Removed), run.Kept, len(ends), len(held))
			}
			for kind, ids := range map[string][]string{"tree": append(slices.Clone(x.trees), x.branch), "volume": x.vols, "records": {x.recs}} {
				for _, id := range ids {
					for _, g := range x.onDisk(t, genKinds[kind], id) {
						if ends[kind+":"+volKeyOf(id, g)] {
							t.Fatalf("%s %s@%d is still there", kind, id, g)
						}
					}
				}
			}
			if after := must2(s.PlanGenLifecycle(rules, now, false)); after.Ends != 0 || after.Held != len(held) {
				t.Fatalf("after the run: %d end, %d held", after.Ends, after.Held)
			}
			return
		}
	}
}

// A plan is a bound, never an authority: rules changed since, a view opened since, a run cut after any generation and a run bounded by
// -max end exactly what both the plan and the rules in force end, and nothing that something holds. The server does the same by itself.
func TestDF241GenerationRuns(t *testing.T) {
	x := newDF241Store(t)
	s := x.s
	all := df241Rules(t, GenRule{ID: "all", Days: 1})
	mustOK(t, s.SetGenRules(all))
	now := time.Now().Add(72 * time.Hour)
	plan := must2(s.PlanGenLifecycle(nil, now, false))
	var pinned GenPlanGen
	ends := map[string]bool{}
	for _, r := range plan.Roots {
		for _, g := range r.End {
			ends[r.Kind+":"+volKeyOf(r.ID, g.Gen)] = true
			if r.ID == x.vols[0] && g.Gen == 2 {
				pinned = g
			}
		}
	}
	if pinned.Gen == 0 || len(ends) < 20 {
		t.Fatalf("%d ends", len(ends))
	}
	// A plan file that names a generation by another commitment keeps it; one that leaves a generation out does not remove it.
	var tampered, dropped string
	for i := range plan.Roots {
		if r := &plan.Roots[i]; r.ID == x.vols[1] {
			var named []GenPlanGen
			for _, g := range r.End {
				switch key := "volume:" + volKeyOf(r.ID, g.Gen); {
				case tampered == "":
					tampered, g.Commitment = key, strings.Repeat("0", 64)
					named = append(named, g)
				case dropped == "":
					dropped = key
				default:
					named = append(named, g)
				}
			}
			r.End = named
		}
	}
	if dropped == "" {
		t.Fatal("volume 1 has fewer than two generations to end")
	}
	// Since the plan: trees are kept ten days, and a view reads generation 2 of volume 0.
	mustOK(t, s.SetGenRules(df241Rules(t, GenRule{ID: "all", Days: 1}, GenRule{ID: "trees", Kind: "tree", Days: 10})))
	v := must2(s.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), TTL: 3600, Members: []ViewMember{{Name: "d", Kind: "volume", ID: x.vols[0], Generation: pinned.Gen}}}, nil))
	want := map[string]bool{}
	for k := range ends {
		if !strings.HasPrefix(k, "tree:") && k != "volume:"+volKeyOf(x.vols[0], pinned.Gen) && k != tampered && k != dropped {
			want[k] = true
		}
	}
	// A run cut after its second removal, as by a crash: the copy of the store then is run again by the same plan.
	var copied string
	n := 0
	withTestHook(t, func(point string) {
		if point == hookGenerationRemove {
			if n++; n == 3 {
				copied = df122Copy(t, x.dir)
			}
		}
	})
	first := must2(s.RunGenLifecycle(t.Context(), plan, now, 4))
	if len(first.Removed) != 4 || first.Left != len(want)-4 {
		t.Fatalf("bounded: %d removed, %d left of %d", len(first.Removed), first.Left, len(want))
	}
	why := map[string]string{}
	for _, k := range first.Kept {
		why[k.Kind+":"+volKeyOf(k.ID, k.Gen)] = k.Why
	}
	if why[tampered] != "not the generation the plan saw" || why[dropped] != "" {
		t.Fatalf("tampered %q, left out %q", why[tampered], why[dropped])
	}
	if !strings.Contains(why["volume:"+volKeyOf(x.vols[0], pinned.Gen)], "view "+v.View) {
		t.Fatalf("the viewed generation: %q", why["volume:"+volKeyOf(x.vols[0], pinned.Gen)])
	}
	for k := range ends {
		if strings.HasPrefix(k, "tree:") && why[k] != "the rules in force do not end it now" {
			t.Fatalf("%s: %q", k, why[k])
		}
	}
	second := must2(s.RunGenLifecycle(t.Context(), plan, now, 0))
	if len(second.Removed) != len(want)-4 || second.Left != 0 {
		t.Fatalf("second: %d removed, %d left", len(second.Removed), second.Left)
	}
	left := func(dir string) map[string]bool {
		out := map[string]bool{}
		for kind, k := range genKinds {
			ents, err := os.ReadDir(filepath.Join(dir, k.dir))
			mustOK(t, err)
			for _, e := range ents {
				for _, g := range (&df241Store{dir: dir}).onDisk(t, k, e.Name()) {
					out[kind+":"+volKeyOf(e.Name(), g)] = true
				}
			}
		}
		return out
	}
	here := left(x.dir)
	for k := range ends {
		if here[k] == want[k] {
			t.Fatalf("%s: there %v", k, here[k])
		}
	}
	withTestHook(t, func(string) {})
	c := df163Open(t, copied)
	again := must2(c.RunGenLifecycle(t.Context(), plan, now, 0)) // its view is in views/, so it holds there too
	if len(again.Removed) != len(want)-2 || !maps.Equal(left(copied), here) {
		t.Fatalf("the copy: %d removed of %d, %v", len(again.Removed), len(want)-2, again.Kept)
	}
	mustOK(t, s.ViewEnd(v.View, nil))

	// The server, by itself, on a later day: what the rules end goes, the capture's generation and the branch base stay.
	mustOK(t, s.SetGenRules(all))
	later := time.Now().Add(96 * time.Hour)
	s.startLifecycle(func() time.Time { return later })
	defer s.lifecycleRun.Load().stop()
	deadline := time.Now().Add(20 * time.Second)
	for {
		s.genSeen.mu.Lock()
		last := s.genSeen.last
		s.genSeen.mu.Unlock()
		if last != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no pass")
		}
		time.Sleep(10 * time.Millisecond)
	}
	p := must2(s.PlanGenLifecycle(nil, later, false))
	if p.Ends != 0 || p.Held != 3 {
		t.Fatalf("after the server's pass: %d end, %d held %+v", p.Ends, p.Held, p.Roots)
	}
	for _, k := range []string{"tree:" + volKeyOf(x.trees[1], x.captured), "tree:" + volKeyOf(x.trees[3], x.baseGen), "volume:" + volKeyOf(x.vols[1], x.viewed)} {
		if !left(x.dir)[k] {
			t.Fatalf("%s is gone", k)
		}
	}
}

// What is not a rule is refused, and the file keeps what it had.
func TestDF241GenerationRulesRefused(t *testing.T) {
	for _, bad := range []string{`{"rules":[]}`, `{"rules":[{"noncurrent_days":0}]}`, `{"rules":[{"kind":"bucket","noncurrent_days":1}]}`,
		`{"rules":[{"root":"x","noncurrent_days":1}]}`, `{"rules":[{"id":"a","noncurrent_days":1},{"id":"a","noncurrent_days":2}]}`,
		`{"rules":[{"kind":"tree","noncurrent_days":1},{"kind":"tree","noncurrent_days":2}]}`, `{"rules":[{"noncurrent_days":1,"newer_noncurrent":-1}]}`,
		`{"rules":[{"noncurrent_days":1,"status":"On"}]}`, `{"rules":[{"noncurrent_days":1,"keep":3}]}`, `{"format":"x","version":1,"rules":[{"noncurrent_days":1}]}`,
		`{"rules":[{"root":"01a2ce4b-dd0f-7f34-b2ee-8de924a2fec1","owner":"ci","noncurrent_days":1}]}`, `{"rules":[{"noncurrent_days":1}]} {}`} {
		if _, err := parseGenRules([]byte(bad)); !errors.Is(err, errGenRules) {
			t.Fatalf("%s: %v", bad, err)
		}
	}
}

// The rules, plans and runs through the server's route, as the CLI sends them; nothing of it below an owner's path.
func TestDF241GenerationServer(t *testing.T) {
	x := newDF241Store(t)
	l := newDF203Lab(t, x.s)
	path := zeros3GenRulesPath
	l.want(404, "POST", path+"?plan=", "{}")
	rules := `{"rules":[{"id":"all","noncurrent_days":1},{"id":"ci","owner":"ci","noncurrent_days":5,"newer_noncurrent":1}]}`
	l.want(400, "PUT", path, `{"rules":[{"noncurrent_days":0}]}`)
	l.want(200, "PUT", path, rules)
	var st GenStatus
	mustOK(t, json.Unmarshal(l.want(200, "GET", path, "").Body.Bytes(), &st))
	if st.Rules == nil || len(st.Rules.Rules) != 2 || st.Rules.Format != genRulesFormat {
		t.Fatalf("%+v %+v", st, st.Rules)
	}
	at := time.Now().Add(72 * time.Hour)
	q, _ := json.Marshal(genRequest{At: &at})
	var p GenPlan
	mustOK(t, json.Unmarshal(l.want(200, "POST", path+"?plan=", string(q)).Body.Bytes(), &p))
	if p.Ends < 20 || p.Released == nil || p.Released.Unique == 0 {
		t.Fatalf("plan: %d ends, %+v", p.Ends, p.Released)
	}
	for _, r := range p.Roots {
		if r.ID == x.trees[2] && (r.Rule != "ci" || len(r.End) != 0) { // five days for the owner's tree
			t.Fatalf("%+v", r)
		}
	}
	q, _ = json.Marshal(genRequest{Plan: &p, Max: 5, At: &at})
	var run GenRun
	mustOK(t, json.Unmarshal(l.want(200, "POST", path+"?run=", string(q)).Body.Bytes(), &run))
	if len(run.Removed) != 5 || run.Left != p.Ends-5 || !run.Plan {
		t.Fatalf("%+v", run)
	}
	other := p
	other.Store = newUUIDv7()
	q, _ = json.Marshal(genRequest{Plan: &other})
	l.want(400, "POST", path+"?run=", string(q))
	l.want(404, "GET", zeros3OwnerPrefix+"ci"+strings.TrimPrefix(path, "/_zeros3"), "")
	l.want(204, "DELETE", path, "")
	st = GenStatus{}
	mustOK(t, json.Unmarshal(l.want(200, "GET", path, "").Body.Bytes(), &st))
	if st.Rules != nil {
		t.Fatalf("%+v", st)
	}
	if _, err := os.Stat(filepath.Join(x.dir, genRulesFile)); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

// A branch made of a generation while a run is removing that tree's generations keeps its base: the run's retention snapshot is older
// than the branch, and a removal goes only while nothing was published since.
func TestDF241GenerationRunForked(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	ft := df150New(t, s)
	for g := range 5 {
		df150Put(t, ft, fmt.Sprintf("f%d", g), []byte(fmt.Sprintf("generation %d", g)))
		df150Commit(t, ft)
	}
	mustOK(t, ft.Close())
	mustOK(t, s.SetGenRules(df241Rules(t, GenRule{ID: "all", Days: 1})))
	now := time.Now().Add(72 * time.Hour)
	plan := must2(s.PlanGenLifecycle(nil, now, false))
	if plan.Ends != 4 {
		t.Fatalf("%d ends", plan.Ends)
	}
	var branch string
	n := 0
	withTestHook(t, func(point string) {
		if point == hookGenerationRemove {
			if n++; n == 2 { // after generation 1 went, before 2
				branch = must2(s.FileTreeFork(ft.id, 3)).Tree
			}
		}
	})
	run := must2(s.RunGenLifecycle(t.Context(), plan, now, 0))
	gens := (&df241Store{dir: dir}).onDisk(t, fileTreeKind, ft.id)
	if branch == "" || !slices.Contains(gens, 3) || len(run.Removed) != 3 {
		t.Fatalf("branch %q, left %v, removed %+v", branch, gens, run.Removed)
	}
	var why string
	for _, k := range run.Kept {
		if k.ID == ft.id && k.Gen == 3 {
			why = k.Why
		}
	}
	if !strings.Contains(why, "branch base") {
		t.Fatalf("generation 3 kept because %q", why)
	}
}
