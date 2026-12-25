package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// DF185: storage accounting. The oracle takes the roots one by one: what a manifest's root needs from the observer that tiering
// uses, what a volume, tree or catalog needs from the plans of bundles and transfers, and counts in maps.

// df185Reach is digest -> owner -> the first class that applies.
func df185Reach(t testing.TB, s *Store, owner func(kind, id, key string) string) map[[32]byte]map[string]int {
	t.Helper()
	out := map[[32]byte]map[string]int{}
	add := func(o string, class int, sum [32]byte) {
		m := out[sum]
		if m == nil {
			m = map[string]int{}
			out[sum] = m
		}
		if c, ok := m[o]; !ok || class < c {
			m[o] = class
		}
	}
	_, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {
		if bucket == volTierBucket {
			return // without the root's name
		}
		class := map[rootScope]int{scopeCurrent: usageCurrent, scopeHistory: usageRetained, scopeSnapshot: usageRetained, scopeMultipart: usagePending}[scope]
		for _, c := range chunks {
			sum, err := decodeHexSHA256(c.SHA256)
			mustOKTB(t, err)
			add(owner("bucket", bucket, key), class, sum)
		}
	})
	mustOKTB(t, err)
	for kind, k := range map[string]*rootKind{"volume": volumeKind, "tree": fileTreeKind} {
		ids, err := s.rootIDs(k)
		mustOKTB(t, err)
		for _, id := range ids {
			gens, err := s.rootGenerations(k, id)
			mustOKTB(t, err)
			for i, g := range gens {
				class := usageRetained
				if i == len(gens)-1 {
					class = usageCurrent
				}
				need, err := s.poolNeeds(&PoolPart{Kind: kind, ID: id, Generation: g}, nil)
				mustOKTB(t, err)
				for _, c := range need {
					add(owner(kind, id, ""), class, c.sha)
				}
			}
		}
	}
	sums, err := s.listSnapshotSummaries()
	mustOKTB(t, err)
	for _, sn := range sums {
		df182Closure(t, s, sn.SnapshotID, map[[32]byte]bool{}, func(string, [32]byte) {}, func(sum [32]byte, n int64) {
			add(owner("bucket", sn.SourceBucket, sn.SourcePrefix), usageRetained, sum)
		})
	}
	return out
}

// df185Allocated is what stat says of every name below dir, each inode once.
func df185Allocated(t testing.TB, dir string) (n int64) {
	t.Helper()
	seen := map[uint64]bool{}
	mustOKTB(t, filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		var st syscall.Stat_t
		mustOKTB(t, cmp.Or(err, syscall.Lstat(p, &st)))
		if !seen[st.Ino] {
			n += st.Blocks * 512
		}
		seen[st.Ino] = true
		return nil
	}))
	return n
}

func df185Line(r *UsageReport, name string) int64 {
	for _, l := range r.Lines {
		if l.Name == name {
			return l.Bytes
		}
	}
	return 0
}

func df185Owner(t testing.TB, r *UsageReport, name string) *UsageOwner {
	t.Helper()
	for i := range r.Owners {
		if r.Owners[i].Owner == name {
			return &r.Owners[i]
		}
	}
	t.Fatalf("no owner %s", name)
	return nil
}

// df185Check takes a report and holds it to the oracle, to the directory and to itself.
func df185Check(t testing.TB, s *Store, name func(kind, id, key string) string) *UsageReport {
	t.Helper()
	r, err := s.Usage(UsageOptions{Owner: name})
	mustOKTB(t, err)
	if !r.Complete || r.Changed != 0 || len(r.Issues) > 0 {
		t.Fatalf("incomplete: %+v", r.Issues)
	}
	owner := name
	if owner == nil {
		owner = func(kind, id, _ string) string { return kind + ":" + id }
	}
	type part struct{ ref, only [usageClasses]UsageBytes }
	want, charged := map[string]*part{}, map[string]float64{}
	reach := df185Reach(t, s, owner)
	rr, err := s.reachabilityScan(false, nil)
	mustOKTB(t, err)
	if len(reach) != rr.tbl.len() {
		t.Fatalf("the oracle knows %d records, the scan %d", len(reach), rr.tbl.len())
	}
	var unique int64
	for sum, owners := range reach {
		p := rr.tbl.find(sum)
		if p < 0 {
			t.Fatalf("%x is not live", sum[:4])
		}
		b := UsageBytes{Unique: rr.tbl.lens[p]}
		unique += b.Unique
		for o, class := range owners {
			w := want[o]
			if w == nil {
				w = &part{}
				want[o] = w
			}
			w.ref[class].add(b)
			if len(owners) == 1 {
				w.only[class].add(b)
			}
			charged[o] += float64(b.Unique) / float64(len(owners))
		}
	}
	var sum UsageBytes
	for _, o := range r.Owners {
		w := want[o.Owner]
		if w == nil {
			w = &part{}
		}
		for class, a := range []UsageAmount{o.Current, o.Retained, o.Pending} {
			if a.Referenced.Unique != w.ref[class].Unique || a.Exclusive.Unique != w.only[class].Unique {
				t.Fatalf("%s, class %d: %+v, the oracle %+v", o.Owner, class, a, w)
			}
			for _, x := range [][2]int64{{a.Exclusive.Local, a.Charged.Local}, {a.Charged.Local, a.Referenced.Local + int64(len(reach))}, {a.Exclusive.Remote, a.Charged.Remote}, {a.Exclusive.Protection, a.Charged.Protection}} {
				if x[0] > x[1] {
					t.Fatalf("%s, class %d: exclusive, charged and referenced are out of order: %+v", o.Owner, class, a)
				}
			}
		}
		if d := float64(o.Total.Charged.Unique) - charged[o.Owner]; d > float64(len(reach)) || d < -float64(len(reach)) {
			t.Fatalf("%s is charged %d, the oracle says %f", o.Owner, o.Total.Charged.Unique, charged[o.Owner])
		}
		delete(want, o.Owner)
		sum.add(o.Total.Charged)
	}
	if len(want) > 0 || sum != r.Records || sum.Unique != unique {
		t.Fatalf("charges %+v, records %+v, unique %d, owners left out %v", sum, r.Records, unique, slices.Collect(maps.Keys(want)))
	}
	total := r.Records.Local
	for _, l := range r.Lines {
		if total += l.Bytes; l.Bytes < 0 && l.Name != usageLineFraming || l.Name == usageLineNoOwner || l.Name == usageLineUnindexed {
			t.Fatalf("line %+v", l)
		}
	}
	if dir := df185Allocated(t, s.root); total != r.Allocated || dir != r.Allocated {
		t.Fatalf("the lines add up to %d, the report says %d, the directory has %d", total, r.Allocated, dir)
	}
	// Packs' live and dead records against the walk that repack plans by.
	var live, dead, got int64
	st := s.packSnap()
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if remoteBodyAt(st.packs[u.idx].path) == nil {
			live += u.LiveBytes + int64(u.LiveRecords)*u.recBytes()
			dead += u.DeadBytes + int64(u.DeadRecords)*u.recBytes()
		} else {
			got -= u.LiveBytes + int64(u.LiveRecords)*u.recBytes()
		}
	}
	if got += r.Records.Remote; got != 0 {
		t.Fatalf("offloaded records differ by %d", got)
	}
	if !slices.ContainsFunc(st.packs, func(p packInfo) bool { return p.open }) && df185Line(r, usageLineDead) < dead || r.Records.Local < live {
		t.Fatalf("records %d, live in packs %d; dead %d of %d", r.Records.Local, live, df185Line(r, usageLineDead), dead)
	}
	sep, err := s.Usage(UsageOptions{Owner: name, Separate: true})
	mustOKTB(t, err)
	left := sep.Records
	for i, o := range sep.Owners {
		if o.Total.Charged != o.Total.Exclusive || o.Total.Exclusive != r.Owners[i].Total.Exclusive {
			t.Fatalf("separate: %+v", o)
		}
		left.Unique -= o.Total.Charged.Unique
		left.Local -= o.Total.Charged.Local
		left.Remote -= o.Total.Charged.Remote
		left.Protection -= o.Total.Charged.Protection
	}
	if left != sep.Shared || sep.Records != r.Records {
		t.Fatalf("separate: %+v left, %+v said", left, sep.Shared)
	}
	return r
}

// df185App is a store whose buckets, volumes and trees share content in every way.
type df185App struct {
	s         *Store
	rng       *rand.Rand
	common    []byte
	vol, tree string
	bodies    map[string][]byte
}

func df185Make(t *testing.T, s *Store, seed uint64) *df185App {
	t.Helper()
	x := &df185App{s: s, rng: rand.New(rand.NewPCG(185, seed)), bodies: map[string][]byte{}}
	x.common = df150Bytes(x.rng, 700_000)
	for _, b := range []string{"b", "alpha", "beta", "gamma"} {
		mustOK(t, s.CreateBucket(b))
	}
	w, err := s.VolumeCreate(3<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	x.vol = w.Volume
	f := df150New(t, s)
	df150Put(t, f, "common", x.common)
	df150Put(t, f, "small", []byte("inline"))
	x.tree = df150Commit(t, f).Tree
	mustOK(t, f.Close())
	return x
}

func (x *df185App) step(t *testing.T) {
	t.Helper()
	s, rng := x.s, x.rng
	put := func(bucket, key string, b []byte) {
		_, err := s.PutObject(bucket, key, b, "", nil)
		mustOK(t, err)
	}
	for range 12 {
		b := df150Bytes(rng, 1+rng.IntN(90_000))
		if rng.IntN(3) == 0 {
			b = slices.Concat(x.common[:300_000+rng.IntN(400_000)], b)
		}
		bucket := []string{"alpha", "beta"}[rng.IntN(2)]
		key := fmt.Sprintf("d%d/%d", rng.IntN(3), rng.IntN(20))
		put(bucket, key, b)
		if rng.IntN(3) == 0 {
			put([]string{"alpha", "beta", "gamma"}[rng.IntN(3)], key, b)
		}
		if rng.IntN(6) == 0 {
			mustOK(t, s.DeleteObject(bucket, key))
		}
	}
	rows := df170Rows(t, s, rng, 700, x.bodies) // two objects share most of a paged list
	df170Object(t, s, fmt.Sprintf("list%d", rng.IntN(3)), rows, x.bodies)
	df170Object(t, s, fmt.Sprintf("list%d", rng.IntN(3)), rows[:650], x.bodies)
	for _, b := range []string{"alpha", "beta"} {
		df182Snap(t, s, b, []string{"", "d1/"}[rng.IntN(2)])
	}
	df140Snap(t, s, "gamma")
	w, err := s.VolumeOpenWriter(x.vol, 0)
	mustOK(t, err)
	_, err = w.WriteAt(df150Bytes(rng, 200_000), int64(rng.IntN(2<<20)))
	mustOK(t, err)
	_, err = w.WriteAt(x.common[:100_000], int64(rng.IntN(500))*4096) // as an object's chunks
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	_, err = s.VolumeFork(x.vol, 0)
	mustOK(t, err)
	f, err := s.FileTreeOpen(x.tree, 0)
	mustOK(t, err)
	df150Put(t, f, fmt.Sprintf("n%d", rng.IntN(9)), df150Bytes(rng, 90_000))
	df150Commit(t, f)
	mustOK(t, f.Close())
	_, err = s.FileTreeFork(x.tree, 0)
	mustOK(t, err)
	up, err := s.CreateMultipartUpload("gamma", fmt.Sprint("up", rng.IntN(1e9)), "", nil)
	mustOK(t, err)
	_, err = s.UploadPart("gamma", s.uploads[up].key, up, 1, slices.Concat(x.common, df150Bytes(rng, 9000)))
	mustOK(t, err)
}

// Reports of a store with every kind of root, by any naming of owners, before and after a restart and each kind of maintenance,
// say what the oracle and the directory say.
func TestDF185Oracle(t *testing.T) {
	df182Small(t)
	dir := t.TempDir()
	s := df163Open(t, dir)
	x := df185Make(t, s, 1)
	rules, err := parseUsageRules([]byte(`{"owners": {"one": ["bucket:alpha", "bucket:beta/d1/"], "two": ["bucket:beta", "tree:` + x.tree + `"], "lists": ["bucket:b/"]}}`))
	mustOK(t, err)
	check := func() *UsageReport {
		df185Check(t, s, rules.owner)
		df185Check(t, s, func(kind, id, key string) string { return "all" })
		return df185Check(t, s, nil)
	}
	for range 4 {
		x.step(t)
		check()
	}
	before := check()
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	after := check()
	for i := range before.Owners { // a restart may seal segments, which adds an index entry to each record
		a, b := before.Owners[i], after.Owners[i]
		if a.Owner != b.Owner || a.Total.Logical != b.Total.Logical || a.Total.Charged.Unique != b.Total.Charged.Unique {
			t.Fatalf("after a restart %+v, before %+v", b, a)
		}
	}
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	_, err = repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true})
	mustOK(t, err)
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	s = df163Open(t, dir)
	x.s = s
	r := check()
	if d := df185Line(r, usageLineDead) + df185Line(r, usageLineUnrooted); d != 0 {
		t.Fatalf("%d bytes are disposable after everything was collected", d)
	}

	// What is exclusive is what goes with the owner: others keep what they reach.
	drop := func(name string, remove func()) {
		t.Helper()
		was := check()
		o := df185Owner(t, was, name)
		remove()
		now := check()
		if d := was.Records.Local - now.Records.Local; d != o.Total.Exclusive.Local || was.Records.Unique-now.Records.Unique != o.Total.Exclusive.Unique {
			t.Fatalf("%s: %d bytes went, exclusive were %+v", name, d, o.Total.Exclusive)
		}
		for _, p := range now.Owners {
			if a, b := p.Total.Referenced, df185Owner(t, was, p.Owner).Total.Referenced; a != b {
				t.Fatalf("%s referenced %+v, without %s %+v", p.Owner, b, name, a)
			}
		}
	}
	drop("volume:"+x.vol, func() { mustOK(t, s.VolumeDelete(x.vol)) })
	drop("tree:"+x.tree, func() { mustOK(t, s.FileTreeDelete(x.tree)) })
	was := df185Owner(t, check(), "bucket:beta").Retained.Exclusive
	sums, err := s.listSnapshotSummaries()
	mustOK(t, err)
	for _, sn := range sums {
		if sn.SourceBucket == "beta" {
			mustOK(t, s.deleteSnapshot(sn.SnapshotID))
		}
	}
	keep := 0
	total := check().Records.Local
	plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "beta", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&plan))
	now := check()
	if o := df185Owner(t, now, "bucket:beta"); o.Retained != (UsageAmount{}) || now.Records.Local >= total || was.Local == 0 {
		t.Fatalf("without versions and snapshots beta still retains %+v", o.Retained)
	}
	df145Verify(t, s)
}

// Bodies: objects kept as edits of others need their bases, whoever has those.
func TestDF185Bodies(t *testing.T) {
	l := newAuthLab(t)
	mustOK(t, l.s.CreateBucket("c"))
	rng := rand.New(rand.NewPCG(185, 3))
	b := df150Bytes(rng, 900_000)
	for i := range 4 {
		l.put(fmt.Sprint("v", i), b)
		at := 100_000 * (i + 1)
		b = slices.Concat(b[:at], []byte(fmt.Sprint("edit", i)), b[at:])
	}
	_, err := l.s.PutObject("c", "last", b, "", nil)
	mustOK(t, err)
	if rep := b8Optimize(t, l, OptimizePolicy{Profile: "archive"}); rep.Failed != 0 {
		t.Fatalf("%+v", rep.Changes)
	}
	l.reclaim()
	rr, err := l.s.computeReachability(false)
	mustOK(t, err)
	if rr.AuthDeltas == 0 {
		t.Fatal("no object is an edit of another")
	}
	r := df185Check(t, l.s, nil)
	if o := df185Owner(t, r, "bucket:c").Total; o.Referenced.Unique <= o.Exclusive.Unique {
		t.Fatalf("the object of c shares nothing: %+v", o)
	}
	if n := df185Line(r, usageLineBodies); n < 0 {
		t.Fatalf("body groups: %d", n)
	}
}

// Protection and offloaded packs are measures of their own, given to records exactly.
func TestDF185ProtectionAndRemote(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "df185", 6, 0)
	dom := filepath.Join(t.TempDir(), "d")
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("other"))
	body := genRandomBytes(185, 3<<20)
	for _, b := range []string{"b", "other"} {
		_, err = s.PutObject(b, "here", body, "", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	mustOK(t, protectInit(dir, protInitOptions{M: -1, Domains: []string{dom}, SharedDevice: true}))
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	_, err = s.protectSync(t.Context(), 0, nil, nil)
	mustOK(t, err)
	u := df185Check(t, s, nil)
	if u.Remote == 0 || u.Records.Remote == 0 || u.Records.Remote > u.Remote || u.Remote != dirObjects(t, r) {
		t.Fatalf("remote: %d recorded, %d of records, %d there", u.Remote, u.Records.Remote, dirObjects(t, r))
	}
	st, err := protectStatus(dir)
	mustOK(t, err)
	if u.Records.Protection == 0 || u.Records.Protection > st.SetAllocated || u.Domains < st.SetAllocated {
		t.Fatalf("protection: %d of records, %d in domains, %d in sets", u.Records.Protection, u.Domains, st.SetAllocated)
	}
	if a, b := df185Owner(t, u, "bucket:other").Total, df185Owner(t, u, "bucket:b").Total; a.Charged.Protection == 0 || a.Exclusive.Local > 10_000 || a.Exclusive.Protection > 10_000 || b.Charged.Remote == 0 || a.Charged.Remote != 0 {
		t.Fatalf("%+v\n%+v", a, b)
	}
	mustOK(t, os.RemoveAll(dom))
	if u, err = s.Usage(UsageOptions{}); err != nil || len(u.MissingDomains) != 1 || u.Domains != 0 || u.Records.Protection != 0 {
		t.Fatalf("a domain is gone: %v %+v", err, u)
	}
}

// dirObjects is the length of all pack objects at the remote.
func dirObjects(t *testing.T, r *df22Remote) (n int64) {
	t.Helper()
	objs, err := r.store.snapshotNamespace()
	mustOK(t, err)
	for _, o := range objs {
		if strings.Contains(o.key, "packs/") || strings.Contains(o.key, "bundles/") {
			n += o.entry.size
		}
	}
	return n
}

// Sets of owners against maps, in any order of arrival; many owners of everything stay cheap; the bound holds.
func TestDF185Sets(t *testing.T) {
	rng := rand.New(rand.NewPCG(185, 2))
	o := newOwnerSets()
	type model = map[uint32]uint8
	sets, want := []uint32{0}, []model{{}}
	amounts := map[uint32]usageVec{}
	const owners = 40
	for range 20_000 {
		i := rng.IntN(len(sets))
		m := maps.Clone(want[i])
		var x uint32
		if rng.IntN(2) == 0 {
			w, c := uint32(rng.IntN(owners)), uint8(rng.IntN(usageClasses))
			x = o.with(sets[i], w, c)
			if old, ok := m[w]; !ok || c < old {
				m[w] = c
			}
		} else {
			j := rng.IntN(len(sets))
			x = o.union(sets[i], sets[j])
			for w, c := range want[j] {
				if old, ok := m[w]; !ok || c < old {
					m[w] = c
				}
			}
		}
		got := model{}
		for y, last := x, uint32(owners); y != 0; y = o.nodes[y].parent {
			n := o.nodes[y]
			if got[n.owner] = n.class; n.owner >= last || int(n.depth) != len(m)-len(got)+1 {
				t.Fatalf("set %d is not a path of owners in order", x)
			}
			last = n.owner
		}
		if !maps.Equal(got, m) {
			t.Fatalf("%v, want %v", got, m)
		}
		a := amounts[x]
		a[usageLocal] += int64(rng.IntN(1000))
		amounts[x] = a
		if len(sets) < 300 {
			sets, want = append(sets, x), append(want, m)
		} else {
			k := 1 + rng.IntN(299)
			sets[k], want[k] = x, m
		}
	}
	vec := make([]usageVec, len(o.nodes))
	var ref, only [owners][usageClasses]int64
	var all int64
	for x, a := range amounts {
		n := a[usageLocal]
		if vec[x] = a; x == 0 {
			continue
		}
		all += n
		for y := x; y != 0; y = o.nodes[y].parent {
			ref[o.nodes[y].owner][o.nodes[y].class] += n
			if o.nodes[x].depth == 1 {
				only[o.nodes[y].owner][o.nodes[y].class] += n
			}
		}
	}
	for w, tot := range o.totals(vec, owners) {
		for c := range usageClasses {
			all -= tot.share[c][usageLocal]
			if tot.ref[c][usageLocal] != ref[w][c] || tot.only[c][usageLocal] != only[w][c] {
				t.Fatalf("owner %d, class %d: %+v", w, c, tot)
			}
		}
	}
	if all != 0 {
		t.Fatalf("%d bytes were not charged", all)
	}

	const many = 20_000 // each has the record, as current and later as retained, and then in another order
	o = newOwnerSets()
	x := uint32(0)
	for w := range uint32(many) {
		x = o.with(x, w, usageCurrent)
	}
	for w := range uint32(many) {
		if x != o.with(x, w, usageRetained) {
			t.Fatal("another set")
		}
	}
	if len(o.nodes) != many+1 {
		t.Fatalf("%d sets", len(o.nodes))
	}
	defer func(n int) { usageMaxSets = n }(usageMaxSets)
	usageMaxSets = len(o.nodes) + 2
	for w := range uint32(9) {
		o.with(0, w+1, usagePending)
	}
	if !o.over || len(o.nodes) > usageMaxSets {
		t.Fatalf("%d sets, bound %d", len(o.nodes), usageMaxSets)
	}
	s := df163Open(t, t.TempDir())
	df185Make(t, s, 9)
	usageMaxSets = 2
	if _, err := s.Usage(UsageOptions{}); !errors.Is(err, errUsageSets) {
		t.Fatalf("%v", err)
	}
}

// Damage makes a report incomplete, also of a store whose lists must then be read whole, and never a wrong total.
func TestDF185Damage(t *testing.T) {
	s := df163Open(t, t.TempDir())
	x := df185Make(t, s, 4)
	x.step(t)
	var root listRef
	ns, err := s.snapshotNamespace()
	mustOK(t, err)
	for _, o := range ns {
		if v := s.analyzeManifest(o.entry.manifestUUID, o.entry.manifestSHA256, &packHandles{}, false); v.tree.n > 0 {
			root = v.tree
		}
	}
	if root.n == 0 {
		t.Fatal("no paged list")
	}
	df181Damage(t, s, root.sum)
	r, err := s.Usage(UsageOptions{})
	mustOK(t, err)
	if r.Complete || len(r.Issues) == 0 {
		t.Fatal("the damage was not reported")
	}
	total := r.Records.Local
	for _, l := range r.Lines {
		total += l.Bytes
	}
	if total != r.Allocated {
		t.Fatalf("the lines add up to %d of %d", total, r.Allocated)
	}
	var out bytes.Buffer
	if r.print(&out); !strings.Contains(out.String(), "INCOMPLETE") {
		t.Fatalf("%s", out.String())
	}
}

// Beside writers and maintenance every report adds up, uncommitted blocks have an owner, and nothing is removed under it.
func TestDF185Online(t *testing.T) {
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	x := df185Make(t, s, 5)
	x.step(t)
	w, err := s.VolumeOpenWriter(x.vol, 0)
	mustOK(t, err)
	_, err = w.WriteAt(df150Bytes(x.rng, 400_000), 0)
	mustOK(t, err)
	mustOK(t, w.flush())
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for g := range 2 {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(185, uint64(g)))
			for {
				select {
				case <-stop:
					return
				default:
				}
				key := fmt.Sprint("k", rng.IntN(9))
				if _, err := s.PutObject("alpha", key, df150Bytes(rng, 30_000), "", nil); err != nil {
					t.Error(err)
				}
				if rng.IntN(4) == 0 {
					s.DeleteObject("alpha", key)
				}
			}
		})
	}
	var passes atomic.Int64
	wg.Go(func() {
		opt := defaultMaintOptions()
		opt.Wait = time.Minute
		for {
			select {
			case <-stop:
				return
			default:
			}
			if _, err := s.maintainOnline(t.Context(), opt); err != nil {
				t.Error(err)
				return
			}
			passes.Add(1)
		}
	})
	for i := 0; i < 25 || passes.Load() < 5 && !t.Failed(); i++ {
		r, err := s.Usage(UsageOptions{})
		mustOK(t, err)
		if !r.Complete || df185Line(r, usageLineNoOwner) != 0 {
			t.Fatalf("%+v %+v", r.Issues, r.Lines)
		}
		total := r.Records.Local
		for _, l := range r.Lines {
			total += l.Bytes
		}
		if total != r.Allocated {
			t.Fatalf("the lines add up to %d of %d", total, r.Allocated)
		}
	}
	close(stop)
	wg.Wait()
	was := df185Owner(t, df185Usage(t, s), "volume:"+x.vol).Current.Referenced.Unique
	_, err = w.WriteAt(df150Bytes(x.rng, 400_000), 1<<20)
	mustOK(t, err)
	mustOK(t, w.flush())
	if now := df185Owner(t, df185Usage(t, s), "volume:"+x.vol).Current.Referenced.Unique; now < was+400_000 {
		t.Fatalf("uncommitted blocks: %d, before %d", now, was)
	}
	mustOK(t, w.Close())
}

func df185Usage(t *testing.T, s *Store) *UsageReport {
	t.Helper()
	r, err := s.Usage(UsageOptions{})
	mustOK(t, err)
	return r
}

// An owner's own view does not change with what others store, and rules that are not exact are refused.
func TestDF185OwnViewAndRules(t *testing.T) {
	s := df163Open(t, t.TempDir())
	x := df185Make(t, s, 6)
	put := func(bucket, key string, b []byte) {
		_, err := s.PutObject(bucket, key, b, "", nil)
		mustOK(t, err)
	}
	put("alpha", "secret", x.common)
	view := func(charges bool) string {
		t.Helper()
		v, err := df185Usage(t, s).ownView("bucket:alpha", charges)
		mustOK(t, err)
		v.At = time.Time{}
		b, err := json.Marshal(v)
		mustOK(t, err)
		return string(b)
	}
	own, full := view(false), view(true)
	put("beta", "guess", x.common)
	put("beta", "more", df150Bytes(x.rng, 90_000))
	if view(false) != own {
		t.Fatalf("the view tells of beta:\n%s\n%s", own, view(false))
	}
	if view(true) == full || strings.Contains(full, "beta") {
		t.Fatalf("with charges: %s", full)
	}
	if _, err := df185Usage(t, s).ownView("bucket:none", false); err == nil {
		t.Fatal("an owner of nothing")
	}
	for _, bad := range []string{``, `{}{}`, `{"owner": {}}`, `{"owners": {"": ["*"]}}`, `{"owners": {"a": ["alpha"]}}`, `{"owners": {"a": ["bucket:"]}}`, `{"owners": {"a": ["volume:x"]}}`,
		`{"owners": {"a": ["*"], "b": ["*"]}}`, `{"owners": {"a": ["bucket:x"], "b": ["bucket:x/"]}}`, `{"owners": {"a": ["bucket:x/p", "bucket:x/p"]}}`, `{"owners": {"a": ["bucket:/p"]}}`} {
		if _, err := parseUsageRules([]byte(bad)); err == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
	u, err := parseUsageRules([]byte(`{"owners": {"a": ["bucket:x", "bucket:x/p/q"], "b": ["bucket:x/p", "tree:` + x.tree + `"], "c": ["*"]}}`))
	mustOK(t, err)
	for _, c := range [][4]string{{"bucket", "x", "k", "a"}, {"bucket", "x", "p", "b"}, {"bucket", "x", "p/q1", "a"}, {"bucket", "y", "p/q", "c"}, {"tree", x.tree, "", "b"}, {"volume", x.vol, "", "c"}} {
		if got := u.owner(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("%v belongs to %s", c, got)
		}
	}
}
