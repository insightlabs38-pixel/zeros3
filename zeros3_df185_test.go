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

// df185Object is every record an object needs, by the chunk list a client is given or the body that stands for it.
func df185Object(t testing.TB, s *Store, id, sha string) (out [][32]byte) {
	t.Helper()
	sum, err := decodeHexSHA256(sha)
	mustOKTB(t, err)
	v := s.analyzeManifest(id, sum, &packHandles{}, true)
	if !v.ok {
		t.Fatalf("manifest %s: %+v", id, v.issues)
	}
	for _, n := range v.nodes {
		out = append(out, n.sum)
	}
	obj, err := decodeHexSHA256(v.objSHA)
	mustOKTB(t, err)
	var body func(sha [32]byte) bool
	body = func(sha [32]byte) bool {
		rec, err := s.authLoad(sha)
		mustOKTB(t, err)
		if rec == nil {
			return false
		}
		own, err := s.authOwnChunks(rec)
		mustOKTB(t, err)
		for _, c := range own {
			sum, _ := decodeHexSHA256(c.SHA256)
			out = append(out, sum)
		}
		for _, b := range rec.Bases {
			body(b.SHA)
		}
		return true
	}
	if !body(obj) {
		for i := range v.ends {
			out = append(out, [32]byte(v.sums[32*i:]))
		}
	}
	return out
}

// df185Reach is digest -> owner -> the first class that applies.
func df185Reach(t testing.TB, s *Store, owner func(UsageRoot) string) map[[32]byte]map[string]int {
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
	_, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, _ rootAge, chunks []chunkRef) {
		if bucket == volTierBucket || scope == scopeSnapshot {
			return // without the root's name
		}
		class := map[rootScope]int{scopeCurrent: usageCurrent, scopeHistory: usageRetained, scopeMultipart: usagePending}[scope]
		for _, c := range chunks {
			sum, err := decodeHexSHA256(c.SHA256)
			mustOKTB(t, err)
			add(owner(UsageRoot{Kind: "bucket", ID: bucket, Bucket: bucket, Key: key}), class, sum)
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
					add(owner(UsageRoot{Kind: kind, ID: id}), class, c.sha)
				}
			}
		}
	}
	sums, err := s.listSnapshotSummaries()
	mustOKTB(t, err)
	for _, sn := range sums {
		df182Closure(t, s, sn.SnapshotID, map[[32]byte]bool{}, func(string, [32]byte) {}, func(sum [32]byte, n int64) {
			add(owner(UsageRoot{Kind: "snapshot", ID: sn.SnapshotID, Bucket: sn.SourceBucket, Key: sn.SourcePrefix}), usageRetained, sum)
		})
		d, _, err := s.readSnapshotFrame(sn.SnapshotID)
		mustOKTB(t, err)
		for _, e := range d.Entries {
			o := owner(UsageRoot{Kind: "snapshot", ID: sn.SnapshotID, Bucket: sn.SourceBucket, Key: e.Key})
			for _, sum := range df185Object(t, s, e.ManifestUUID, e.ManifestSHA256) {
				add(o, usageRetained, sum)
			}
		}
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

// df185Coding divides each pack's reference: the live records' part of it by length, among those that are programs over it. What
// chunks have is returned by owner, what all manifests have in one sum.
func df185Coding(t testing.TB, s *Store, rr reachabilityResult, reach map[[32]byte]map[string]int) (out map[string]float64, manifests float64) {
	st := s.packSnap()
	live, users := map[int32]float64{}, map[int32]float64{}
	for _, tbl := range []*digestTable{rr.tbl, rr.manTbl} {
		for _, sum := range tbl.keys {
			if loc, ok := st.lookup(sum); ok {
				if live[loc.pack] += float64(loc.logical); loc.codec == packCodecRel2 {
					users[loc.pack] += float64(loc.logical)
				}
			}
		}
	}
	part := map[int32]float64{}
	for i := range users {
		p := &st.packs[i]
		if remoteBodyAt(p.path) != nil {
			continue
		}
		_, es, err := loadPackFile(p.path)
		mustOKTB(t, err)
		for _, e := range es {
			if isRefRecord(e.codec) {
				part[i] += float64(e.stored) + float64(p.recordBytes())
			}
		}
		part[i] *= live[i] / float64(p.logical-p.dictBytes)
	}
	for _, sum := range rr.manTbl.keys {
		if loc, ok := st.lookup(sum); ok && loc.codec == packCodecRel2 {
			manifests += part[loc.pack] * float64(loc.logical) / users[loc.pack]
		}
	}
	out = map[string]float64{}
	for sum, owners := range reach {
		if loc, ok := st.lookup(sum); ok && loc.codec == packCodecRel2 {
			for o := range owners {
				out[o] += part[loc.pack] * float64(loc.logical) / users[loc.pack]
			}
		}
	}
	return out, manifests
}

// df185Users counts the live records of a pack that are coded against its reference.
func df185Users(st *packState, rr reachabilityResult, pack int32) (n int) {
	for _, tbl := range []*digestTable{rr.tbl, rr.manTbl} {
		for _, sum := range tbl.keys {
			if loc, ok := st.lookup(sum); ok && loc.pack == pack && isRelRecord(loc.codec) {
				n++
			}
		}
	}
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
func df185Check(t testing.TB, s *Store, name func(UsageRoot) string) *UsageReport {
	t.Helper()
	r, err := s.Usage(UsageOptions{Owner: name})
	mustOKTB(t, err)
	if !r.Complete || r.Changed != 0 || len(r.Issues) > 0 {
		t.Fatalf("incomplete: %+v", r.Issues)
	}
	owner := name
	if owner == nil {
		owner = func(UsageRoot) string { return "" }
	}
	given := owner
	owner = func(r UsageRoot) string {
		if r.Kind == "snapshot" {
			return cmp.Or(given(r), "bucket:"+r.Bucket)
		}
		return cmp.Or(given(r), r.Kind+":"+r.ID)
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
	coding, manifests := df185Coding(t, s, rr, reach)
	var sum UsageBytes
	for _, o := range r.Owners {
		if d := float64(o.Total.Referenced.Coding) - coding[o.Owner]; d > float64(len(reach))+manifests || d < -float64(len(reach)) {
			t.Fatalf("%s has %d bytes of references, the oracle says %f, and %f for manifests", o.Owner, o.Total.Referenced.Coding, coding[o.Owner], manifests)
		}
		w := want[o.Owner]
		if w == nil {
			w = &part{}
		}
		for class, a := range []UsageAmount{o.Current, o.Retained, o.Pending} {
			if a.Referenced.Unique != w.ref[class].Unique || a.Exclusive.Unique != w.only[class].Unique {
				t.Fatalf("%s, class %d: %+v, the oracle %+v", o.Owner, class, a, w)
			}
			for _, x := range [][2]int64{{a.Exclusive.Local, a.Charged.Local}, {a.Charged.Local, a.Referenced.Local + int64(len(reach))}, {a.Exclusive.Coding, a.Charged.Coding}, {a.Exclusive.Remote, a.Charged.Remote}, {a.Exclusive.Protection, a.Charged.Protection}} {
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
	total := r.Records.Local + r.Records.Coding
	for _, l := range r.Lines {
		if total += l.Bytes; l.Bytes < 0 && l.Name != usageLineFraming || l.Name == usageLineNoOwner || l.Name == usageLineUnindexed {
			t.Fatalf("line %+v", l)
		}
	}
	if dir := df185Allocated(t, s.root); total != r.Allocated || dir != r.Allocated {
		t.Fatalf("the lines add up to %d, the report says %d, the directory has %d", total, r.Allocated, dir)
	}
	// Packs' live and dead records against the walk that repack plans by.
	var live, dead, remote int64
	open := false
	st := s.packSnap()
	us := s.packUsagesLive(rr.liveSet())
	for _, u := range us {
		if st.packs[u.idx].open {
			open = true
			break
		}
		n := u.livePhysical() - packFixedBytes
		if u.LiveRecords == 0 {
			n = 0
		} else if !u.ref || df185Users(st, rr, u.idx) == 0 {
			n = u.LiveBytes + int64(u.LiveRecords)*u.recBytes()
		}
		if remoteBodyAt(st.packs[u.idx].path) == nil {
			live += n
			if dead += u.DeadBytes + int64(u.DeadRecords)*u.recBytes(); u.ref {
				dead += u.LiveBytes + int64(u.LiveRecords)*u.recBytes() + u.overhead - n // the dead records' part of the reference
			}
		} else {
			remote += n
		}
	}
	off := func(a, b int64) bool { return a-b > int64(len(us)) || b-a > int64(len(us)) }
	if !open && (off(remote, r.Records.Remote) || r.Records.Local+r.Records.Coding < live-int64(len(us)) || df185Line(r, usageLineDead) < dead-int64(len(us))) {
		t.Fatalf("records %d, live in packs %d; dead %d, in packs %d; offloaded %d, in packs %d", r.Records.Local+r.Records.Coding, live, df185Line(r, usageLineDead), dead, r.Records.Remote, remote)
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
		left.Coding -= o.Total.Charged.Coding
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
	for _, b := range []string{"twin1", "twin2"} { // the same objects under the same names: equal catalogs
		mustOK(t, s.CreateBucket(b))
	}
	for i := range 40 {
		k := fmt.Sprint("t", i)
		_, err := s.PutObject("twin1", k, df150Bytes(x.rng, 500+i), "", nil)
		mustOK(t, err)
		e, m := repManifestOf(t, s, "twin1", k)
		_, err = s.commitObjectRoot("twin2", k, e.manifestUUID, e.manifestSHA256, m)
		mustOK(t, err)
	}
	if a, b := df182Snap(t, s, "twin1", ""), df182Snap(t, s, "twin2", ""); a.Commitment != "" && df182Raw(t, s, a.SnapshotID) != nil {
		_, c := df182Digests(t, s, a.SnapshotID)
		if _, d := df182Digests(t, s, b.SnapshotID); c != d {
			t.Fatal("the twins' catalogs differ")
		}
	}
	for i := range 10 { // now the leaves are the snapshots' alone
		for _, b := range []string{"twin1", "twin2"} {
			mustOK(t, s.DeleteObject(b, fmt.Sprint("t", 4*i)))
		}
	}
	keep := 0
	for _, b := range []string{"twin1", "twin2"} {
		plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: b, KeepLast: &keep})
		mustOK(t, err)
		mustOK(t, s.ApplyHistoryPrune(&plan))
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
	defer func(n int) { ownerMarksMax = n }(ownerMarksMax)
	ownerMarksMax = 20 // most marks are settled while the scan runs
	df182Small(t)
	dir := t.TempDir()
	s := df163Open(t, dir)
	x := df185Make(t, s, 1)
	rules, err := parseUsageRules([]byte(`{"owners": {"one": ["bucket:alpha", "bucket:beta/d1/"], "two": ["bucket:beta", "tree:` + x.tree + `"], "lists": ["bucket:b/"]}}`))
	mustOK(t, err)
	check := func() *UsageReport {
		df185Check(t, s, rules.owner)
		df185Check(t, s, func(r UsageRoot) string { // snapshots with owners of their own, some by key
			switch {
			case r.Kind != "snapshot":
				return ""
			case r.ID[len(r.ID)-1] < '8':
				return "backup"
			case strings.HasPrefix(r.Key, "d2/"):
				return "split"
			}
			return "archive"
		})
		df185Check(t, s, func(UsageRoot) string { return "all" })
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
	// A record's part of its pack's reference depends on how many use it.
	near := func(a, b UsageBytes) bool {
		a.Coding, b.Coding = 0, 0
		return a == b
	}
	drop := func(name string, remove func()) {
		t.Helper()
		was := check()
		o := df185Owner(t, was, name)
		remove()
		now := check()
		if d := (UsageBytes{Unique: was.Records.Unique - now.Records.Unique, Local: was.Records.Local - now.Records.Local}); !near(d, o.Total.Exclusive) {
			t.Fatalf("%s: %+v went, exclusive were %+v", name, d, o.Total.Exclusive)
		}
		for _, p := range now.Owners {
			if a, b := p.Total.Referenced, df185Owner(t, was, p.Owner).Total.Referenced; !near(a, b) {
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
	for _, b := range []string{"a", "c", "d"} {
		mustOK(t, l.s.CreateBucket(b))
	}
	rng := rand.New(rand.NewPCG(185, 3))
	b := df150Bytes(rng, 900_000)
	for i := range 4 {
		l.put(fmt.Sprint("v", i), b)
		at := 100_000 * (i + 1)
		b = slices.Concat(b[:at], []byte(fmt.Sprint("edit", i)), b[at:])
	}
	for i, k := range []string{"a", "d", "c"} { // whichever is the base, somebody comes to it after another owner did
		_, err := l.s.PutObject(k, "last", slices.Concat(b[:50_000*i], []byte(k), b[50_000*i:]), "", nil)
		mustOK(t, err)
	}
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
	for _, k := range []string{"a", "c", "d"} {
		if o := df185Owner(t, r, "bucket:"+k).Total; o.Referenced.Unique <= o.Exclusive.Unique {
			t.Fatalf("the object of %s shares nothing: %+v", k, o)
		}
	}
	if n := df185Line(r, usageLineBodies); n < 0 {
		t.Fatalf("body groups: %d", n)
	}
}

// What packs keep to decode others of their records with goes to those records, not to raw ones, and to the dead what is theirs.
func TestDF185Coding(t *testing.T) {
	g1CDCSpecific(t, "layout")
	objs := df132Collection(185, 400)
	keys := df132Keys(objs)
	dir := df132Store(t, objs)
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("c"))
	for i, k := range keys {
		if i%4 == 0 {
			_, err := s.PutObject("c", k, objs[k], "", nil)
			mustOK(t, err)
		}
	}
	_, err := s.PutObject("c", "raw", genRandomBytes(185, 3<<20), "", nil)
	mustOK(t, err)
	for i := range 40 { // raw records among the others
		_, err := s.PutObject("c", fmt.Sprint("raw", i), genRandomBytes(int64(i), 9000), "", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	df132Repack(t, dir, "")
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	s = df163Open(t, dir)
	was := df185Check(t, s, nil)
	var context int64
	for _, p := range s.packSnap().packs {
		context += p.usageContext()
	}
	b, c := df185Owner(t, was, "bucket:b").Total, df185Owner(t, was, "bucket:c").Total
	if context == 0 || was.Records.Coding != context || df185Line(was, usageLineDead) != 0 {
		t.Fatalf("references of %d bytes, %+v: %+v", context, was.Records, was.Lines)
	}
	if c.Exclusive.Coding != 0 || c.Exclusive.Local < 3<<20 || c.Charged.Coding == 0 || c.Charged.Coding > context/4 || b.Exclusive.Coding == 0 {
		t.Fatalf("b %+v\nc %+v", b, c)
	}
	for i, k := range keys {
		if i%4 != 0 {
			mustOK(t, s.DeleteObject("b", k))
		}
	}
	keep := 0
	plan, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&plan))
	now := df185Check(t, s, nil)
	if n := now.Records.Coding; n == 0 || n > context/2 || df185Line(now, usageLineDead) < context-n {
		t.Fatalf("a quarter is alive and has %d of %d; dead %d", n, context, df185Line(now, usageLineDead))
	}

	// A file beside the packed record is a second copy, and a file that nothing names is garbage.
	_, m := repManifestOf(t, s, "c", "raw")
	sum, err := decodeHexSHA256(m.Chunks[0].SHA256)
	mustOK(t, err)
	copied, err := s.casRead(sum)
	mustOK(t, err)
	for _, b := range [][]byte{copied, []byte("nobody's")} {
		path := s.chunkPath(sha256Sum(b))
		mustOK(t, os.MkdirAll(filepath.Dir(path), 0o755))
		mustOK(t, os.WriteFile(path, b, 0o644))
		mustOK(t, os.Link(path, filepath.Join(s.root, "tmp", filepath.Base(path)))) // under its first name only
	}
	r := df185Check(t, s, nil)
	if r.Records != now.Records || df185Line(r, usageLineDead)-df185Line(now, usageLineDead) < int64(len(copied)) || df185Line(r, usageLineUnrooted) != 4096 {
		t.Fatalf("second copy: %+v, before %+v", r, now)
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
	defer func(n, m int) { usageMaxSets, ownerMarksMax = n, m }(usageMaxSets, ownerMarksMax)
	ownerMarksMax = 97
	rng := rand.New(rand.NewPCG(185, 2))
	o := newOwnerSets()
	type model = map[uint32]uint8
	const owners, things = 40, 500
	var col ownerColumn
	known, sets := []model{{}}, []uint32{0}
	want, amount := make([]model, things), make([]int64, things)
	for i := range want {
		want[i], amount[i] = model{}, int64(rng.IntN(5000))
	}
	merge := func(to, from model) {
		for w, c := range from {
			if old, ok := to[w]; !ok || c < old {
				to[w] = c
			}
		}
	}
	same := func(x uint32, m model) {
		t.Helper()
		got, last := model{}, uint32(owners)
		for y := x; y != 0; y = o.nodes[y].parent {
			n := o.nodes[y]
			if got[n.owner] = n.class; n.owner >= last || int(n.depth) != len(m)-len(got)+1 {
				t.Fatalf("set %d is not a path of owners in order", x)
			}
			last = n.owner
		}
		if !maps.Equal(got, m) {
			t.Fatalf("%v, want %v", got, m)
		}
	}
	for range 300 {
		m := model{uint32(rng.IntN(owners)): uint8(rng.IntN(usageClasses))}
		var x uint32
		for w, c := range m {
			x = o.push(0, w, c)
		}
		l := []uint32{x}
		for range rng.IntN(5) {
			k := rng.IntN(len(sets))
			l = append(l, sets[k])
			merge(m, known[k])
		}
		x = o.union(l)
		same(x, m)
		known, sets = append(known, m), append(sets, x)
	}
	for range 3000 {
		i, k := rng.IntN(things), rng.IntN(len(sets))
		col.add(o, i, sets[k])
		merge(want[i], known[k])
	}
	col.settle(o)
	vec := make([]usageVec, len(o.nodes))
	var ref, only [owners][usageClasses]int64
	var all int64
	for i, m := range want {
		var x uint32
		if i < len(col.at) {
			x = col.at[i]
		}
		if same(x, m); x == 0 {
			continue
		}
		vec[x][usageLocal] += amount[i]
		all += amount[i]
		for w, c := range m {
			if ref[w][c] += amount[i]; len(m) == 1 {
				only[w][c] += amount[i]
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

	const many = 20_000 // owners of the same 50 things, who come in any order, half of them for two reasons
	ownerMarksMax = 1 << 22
	o, col = newOwnerSets(), ownerColumn{}
	for _, w := range rng.Perm(many) {
		for i := range 50 {
			col.add(o, i, o.push(0, uint32(w), uint8(w%2)))
			if w%3 == 0 {
				col.add(o, i, o.push(0, uint32(w), usagePending))
			}
		}
	}
	col.settle(o)
	if n := o.nodes[col.at[49]]; n.depth != many || len(o.nodes) > 3*many {
		t.Fatalf("%d owners, %d sets", n.depth, len(o.nodes))
	}
	usageMaxSets = 2
	s := df163Open(t, t.TempDir())
	df185Make(t, s, 9)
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
	total := r.Records.Local + r.Records.Coding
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
		total := r.Records.Local + r.Records.Coding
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
	if now := df185Owner(t, df185Usage(t, s), "volume:"+x.vol).Current.Referenced.Unique; now < was+390_000 { // map nodes shrink and grow by a few bytes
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
	for r, want := range map[UsageRoot]string{{"bucket", "x", "x", "k", 0}: "a", {"bucket", "x", "x", "p", 0}: "b", {"bucket", "x", "x", "p/q1", 0}: "a", {"bucket", "y", "y", "p/q", 0}: "c",
		{"snapshot", x.vol, "x", "", 0}: "a", {"snapshot", x.vol, "x", "p", 0}: "b", {"tree", x.tree, "", "", 0}: "b", {"volume", x.vol, "", "", 0}: "c"} {
		if got := u.owner(r); got != want {
			t.Errorf("%v belongs to %s", r, got)
		}
	}
}
