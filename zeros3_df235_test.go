package main

// DF235: recovery plans. A store with every kind of root and every setting is archived; a plain import of the archive into a
// fresh store gives the content back and silently differs (the pin's behavior); a restore driven by the plan does not. Adverse:
// an edited plan, a root that no copy holds, a run cut after the sources, another plan's staging, a source that brings another
// value than the plan; the same from the store's domains.

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type df235Source struct {
	root, vol, tree string
	state           map[string]string
	versions        []string
}

// df235Make: bucket own with every kind of history, versions shown and rules; bucket other, empty; an owner of own; a volume with
// two generations, a file tree with two, a snapshot; a warm tier and a tier policy; protection (domains, or beside the store).
func df235Make(t *testing.T, domains []string) (*df235Source, []string) {
	t.Helper()
	x := df187New(t)
	root := x.s.root
	mustOK(t, x.s.Close())
	var err error
	x.s, err = openStoreWith(root, true, true, true)
	mustOK(t, err)
	x.fill()
	s := x.s
	mustOK(t, s.KeepVersions("own"))
	mustOK(t, s.SetLifecycle("own", df203Must(t, df203Rule("<Prefix>team/many/</Prefix>",
		"<NoncurrentVersionExpiration><NoncurrentDays>30</NoncurrentDays><NewerNoncurrentVersions>2</NewerNoncurrentVersions></NoncurrentVersionExpiration>"))))
	mustOK(t, s.ownReady())
	df231Owner(t, s, "team")
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "team", Roots: []string{"bucket:own"}})
	img := df156Noise(235, 1<<20)
	r, err := s.VolumeImport(bytes.NewReader(img), int64(len(img)), VolumeGeometry{})
	mustOK(t, err)
	sess, err := s.VolumeOpenSession(r.Volume, 0, [16]byte{2})
	mustOK(t, err)
	_, err = sess.WriteAt(df156Noise(236, 8192), 4096)
	mustOK(t, err)
	_, _, err = sess.Publish()
	mustOK(t, err)
	sess.Close()
	w := df150New(t, s)
	df150Put(t, w, "a", []byte("tree a"))
	df150Commit(t, w)
	df150Put(t, w, "c", df156Noise(237, 70_000))
	tr := df150Commit(t, w)
	mustOK(t, w.Close())
	_, err = df187Snap(s, "own", "team")
	mustOK(t, err)
	src := &df235Source{root: root, vol: r.Volume, tree: tr.Tree, state: df235State(t, s), versions: df187Versions(t, s, "own")}
	mustOK(t, s.Close())
	mustOK(t, saveTierPolicy(root, tierPolicy{rules: []tierPolicyRule{{Scope: "history", Bucket: "own", Tier: "warm"}}}))
	var doms []string
	if domains == nil {
		mustOK(t, protectInit(root, protInitOptions{K: 4, M: 1}))
		_, err = protectSetClass(root, protClass{Root: "bucket:own", M: 3}, false) // DF232: the bucket asks for more
		mustOK(t, err)
		s := b4OpenMaint(t, root)
		s.sealSegments()
		mustOK(t, s.Close())
		df156Sync(t, root)
	} else {
		doms = df156Init(t, root, 4, 2, 1)
		df156Sync(t, root)
	}
	return src, doms
}

// df235State is what a client reads: objects and versions, snapshots, every generation of volumes and trees, by digests.
func df235State(t *testing.T, s *Store) map[string]string {
	t.Helper()
	m := map[string]string{}
	put := func(k string, b []byte) { m[k] = fmt.Sprintf("%d %x", len(b), sha256.Sum256(b)) }
	for _, r := range df120Roots(t, s) {
		m["object "+r.key+"@"+r.version] = fmt.Sprintf("%x", r.want)
	}
	snaps, err := s.listSnapshots()
	mustOK(t, err)
	for _, d := range snaps {
		v, err := s.SnapshotOpenView(d.SnapshotID)
		mustOK(t, err)
		for i := range v.d.Entries {
			f, err := v.open(&v.d.Entries[i])
			mustOK(t, err)
			b, err := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
			mustOK(t, err)
			put("snapshot "+d.SnapshotID+" "+f.Key, b)
		}
		v.Close()
	}
	for _, k := range []*rootKind{volumeKind, fileTreeKind} {
		ids, err := s.rootIDs(k)
		mustOK(t, err)
		for _, id := range ids {
			gens, err := s.rootGenerations(k, id)
			mustOK(t, err)
			for _, g := range gens {
				if k == volumeKind {
					r, err := s.VolumeOpenReader(id, g)
					mustOK(t, err)
					b, err := io.ReadAll(io.NewSectionReader(r, 0, r.Size()))
					mustOK(t, err)
					put(fmt.Sprintf("volume %s@%d", id, g), b)
					r.Close()
					continue
				}
				r, err := s.FileTreeOpenReader(id, g)
				mustOK(t, err)
				for p, b := range df151TreeModel(t, r) {
					put(fmt.Sprintf("tree %s@%d %s", id, g, p), []byte(b))
				}
				r.Close()
			}
		}
	}
	return m
}

func df235Archive(t *testing.T, root string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "all.zs3a")
	_, err := createArchive(root, nil, nil, true, nil, []string{"s3://own", "s3://other"}, out, archLZMA)
	mustOK(t, err)
	return out
}

func df235Plan(t *testing.T, root string, archives, domains []string) (string, *RecoveryPlan) {
	t.Helper()
	p, err := makeRecoveryPlan(root, archives, domains)
	mustOK(t, err)
	b, err := p.seal()
	mustOK(t, err)
	name := filepath.Join(t.TempDir(), "plan.json")
	mustOK(t, os.WriteFile(name, b, 0o644))
	return name, p
}

// df235Same compares what clients read and the settings of a recovered store with the source's.
func df235Same(t *testing.T, src *df235Source, dir string) {
	t.Helper()
	s, err := openStoreWith(dir, true, true, false)
	mustOK(t, err)
	defer s.Close()
	got := df235State(t, s)
	for k := range got { // re-homing an owner writes a generation of its record
		if id, rest, ok := strings.Cut(strings.TrimPrefix(k, "tree "), "@"); ok && isOwnerID(id) && strings.HasPrefix(k, "tree ") {
			g, _, _ := strings.Cut(rest, " ")
			if !slices.ContainsFunc(slices.Collect(maps.Keys(src.state)), func(x string) bool { return strings.HasPrefix(x, "tree "+id+"@"+g+" ") }) {
				delete(got, k)
			}
		}
	}
	df156Same(t, "recovered", src.state, got)
	if got := df187Versions(t, s, "own"); !slices.Equal(got, src.versions) {
		t.Fatalf("versions: %d, want %d", len(got), len(src.versions))
	}
	if !s.keepsVersions("own") || s.lifecycles()["own"] == nil || s.HeadBucket("other") != nil {
		t.Fatal("settings are not those of the source")
	}
	o, err := s.ownFind("team")
	mustOK(t, err)
	if s.ownState(o) != ownerAttached || s.ownerOf("bucket", "own") != o {
		t.Fatalf("owner: %s", s.ownState(o))
	}
}

func df235Has(t *testing.T, what string, l []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.ContainsFunc(l, func(x string) bool { return strings.HasPrefix(x, w) }) {
			t.Fatalf("%s: no %q in %q", what, w, l)
		}
	}
}

func TestDF235RecoveryArchive(t *testing.T) {
	src, _ := df235Make(t, nil)
	arch := df235Archive(t, src.root)
	planFile, p := df235Plan(t, src.root, []string{arch}, nil)
	if len(p.Uncovered) > 0 {
		t.Fatalf("uncovered: %q", p.Uncovered)
	}
	// The store's own protection of the bucket's class (DF232's receipt) is in the plan.
	if len(p.Classes) != 1 || !strings.HasPrefix(p.Classes[0], "bucket:own m=3 met=true") {
		t.Fatalf("classes: %q", p.Classes)
	}
	// The archive carries the bucket's versioning and rules (DF234); the rest only the plan has.
	if !slices.Equal(p.FromPlan, []string{"owners", "protection", "tier_policy"}) {
		t.Fatalf("from the plan: %q", p.FromPlan)
	}
	// The plan is the store's: the source itself checks equal, and changes after it are found.
	c, err := checkRecovery(planFile, src.root)
	if err != nil || !c.Same || len(c.Extra) > 0 {
		t.Fatalf("source against its own plan: %+v %v", c, err)
	}

	// The archive alone, imported into a fresh store. The bytes are there, and the bucket's settings (DF234, qualified here); the
	// store still behaves otherwise. (On the pin the versioning and rules differed too: raw/lab.txt.)
	plain := filepath.Join(t.TempDir(), "plain")
	_, err = importArchiveFiles(plain, []string{arch}, nil)
	mustOK(t, err)
	c, err = checkRecovery(planFile, plain)
	mustOK(t, err)
	if c.Same || len(c.Different) != 3 || len(c.Missing) > 0 {
		t.Fatalf("a plain import: %+v", c)
	}
	df235Has(t, "plain import", c.Different, "owner team", "tier policy", "protection")
	// Settings that a copy lacks come from the plan: here also the rules, taken away after the import.
	ps, err := openStoreWith(plain, true, true, false)
	mustOK(t, err)
	mustOK(t, ps.SetLifecycle("own", nil))
	mustOK(t, ps.Close())
	applied, _, err := p.applySettings(plain, recoveryOptions{})
	mustOK(t, err)
	df235Has(t, "applied to a copy without rules", applied, "lifecycle of own")
	if c, err := checkRecovery(planFile, plain); err != nil || !c.Same { // and the owner, the policy and protection

		t.Fatalf("after applying: %+v %v", c, err)
	}

	// An edited plan is refused.
	b, err := os.ReadFile(planFile)
	mustOK(t, err)
	edited := filepath.Join(t.TempDir(), "edited.json")
	mustOK(t, os.WriteFile(edited, bytes.Replace(b, []byte(`"versioning": true`), []byte(`"versioning": false`), 1), 0o644))
	if _, err := runRecovery(edited, filepath.Join(t.TempDir(), "x"), recoveryOptions{Archives: []string{arch}}); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("edited plan: %v", err)
	}

	// Cut after the sources are in; the rerun goes on and ends with the store.
	dest := filepath.Join(t.TempDir(), "fresh")
	func() {
		cut := true
		withTestHook(t, func(point string) {
			if point == hookRecoveryStage && cut {
				cut = false
				panic("cut")
			}
		})
		defer func() { recover() }()
		runRecovery(planFile, dest, recoveryOptions{Archives: []string{arch}})
	}()
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("a cut recovery left the destination")
	}
	if _, err := runRecovery(edited+"x", dest, recoveryOptions{Archives: []string{arch}}); err == nil {
		t.Fatal("no plan")
	}
	c, err = runRecovery(planFile, dest, recoveryOptions{Archives: []string{arch}})
	if err != nil || !c.Same {
		t.Fatalf("run: %+v %v", c, err)
	}
	if !slices.Equal(c.Applied, []string{"tier policy", "protection"}) {
		t.Fatalf("applied: %q", c.Applied)
	}
	if !slices.Equal(c.Rehomed, []string{"team"}) {
		t.Fatalf("rehomed: %q", c.Rehomed)
	}
	if _, err := os.Stat(dest + recoveryStageExt); !os.IsNotExist(err) {
		t.Fatal("the staging directory stayed")
	}
	df235Same(t, src, dest)
	if cfg, err := readProtectConfig(dest); err != nil || cfg.K != 4 || cfg.M != 1 || len(cfg.Classes) != 1 || cfg.Classes[0] != (protClass{Root: "bucket:own", M: 3}) {
		t.Fatalf("protection: %+v %v", cfg, err)
	}
	// What the plan is checked against now: the recovered store, also later.
	if c, err := checkRecovery(planFile, dest); err != nil || !c.Same {
		t.Fatalf("check: %+v %v", c, err)
	}

	// A root that no copy holds: listed in the plan, and the run stops with the store staged.
	s := b4OpenMaint(t, src.root)
	_, err = df187Snap(s, "own", "")
	mustOK(t, err)
	_, err = s.PutObject("own", "team/later", []byte("after the archive"), "", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	later, p2 := df235Plan(t, src.root, []string{arch}, nil)
	// The snapshot, the bucket's history (another state than the archive's), the owner's record (it got the snapshot).
	df235Has(t, "uncovered", p2.Uncovered, "snapshot:", "bucket:own", "tree:7a336f77")
	if len(p2.Uncovered) != 3 {
		t.Fatalf("uncovered: %q", p2.Uncovered)
	}
	dest2 := filepath.Join(t.TempDir(), "short")
	c, err = runRecovery(later, dest2, recoveryOptions{Archives: []string{arch}})
	if err == nil || c.Same || len(c.Missing) != 1 {
		t.Fatalf("short archive: %+v %v", c, err)
	}
	df235Has(t, "short archive", c.Different, "bucket:own: commitment")
	if _, err := os.Stat(filepath.Join(dest2+recoveryStageExt, "store", "FORMAT.json")); err != nil {
		t.Fatal("the staged store is gone")
	}
	// Another plan does not take that staging directory over.
	if _, err := runRecovery(planFile, dest2, recoveryOptions{Archives: []string{arch}}); err == nil || !strings.Contains(err.Error(), "another recovery") {
		t.Fatalf("another plan's staging: %v", err)
	}
	// A copy without the bucket's history: it is missing, not made empty, and its owner stays where it was.
	snaps := filepath.Join(t.TempDir(), "snaps.zs3a")
	_, err = createArchive(src.root, nil, nil, true, nil, nil, snaps, archLZMA)
	mustOK(t, err)
	c, err = runRecovery(planFile, filepath.Join(t.TempDir(), "nobucket"), recoveryOptions{Archives: []string{snaps}})
	if err == nil || len(c.Rehomed) > 0 {
		t.Fatalf("without the bucket: %+v %v", c, err)
	}
	df235Has(t, "without the bucket", c.Missing, "bucket:own", "bucket own")
	// discard removes it, and only what is one.
	mustOK(t, discardRecovery(dest2))
	if _, err := os.Stat(dest2 + recoveryStageExt); !os.IsNotExist(err) {
		t.Fatal("discard left the staging directory")
	}
	other := filepath.Join(t.TempDir(), "x")
	mustOK(t, os.MkdirAll(filepath.Join(other+recoveryStageExt, "store"), 0o755))
	if err := discardRecovery(other); err == nil {
		t.Fatal("discard of no staging directory")
	}
	if _, err := os.Stat(filepath.Join(other+recoveryStageExt, "store")); err != nil {
		t.Fatal(err)
	}
}

func TestDF235RecoveryDomains(t *testing.T) {
	src, doms := df235Make(t, []string{})
	planFile, p := df235Plan(t, src.root, nil, nil) // the domains from PROTECT.json
	if len(p.Sources) != 1 || p.Sources[0].Kind != "domains" || len(p.Uncovered) > 0 || len(p.FromPlan) > 0 {
		t.Fatalf("plan: %+v %q %q", p.Sources, p.Uncovered, p.FromPlan)
	}
	// Without -protect-domain the new store is unprotected: a difference, unless it is accepted.
	dest := filepath.Join(t.TempDir(), "fresh")
	c, err := runRecovery(planFile, dest, recoveryOptions{Domains: doms[1:]})
	if err != nil || !c.Same || len(c.Applied) > 0 || len(c.Rehomed) > 0 {
		t.Fatalf("run: %+v %v", c, err)
	}
	df235Same(t, src, dest)

	// The source goes on: other rules, a new generation. A plan from before is not chosen over what the domains say.
	s := b4OpenMaint(t, src.root)
	mustOK(t, s.SetLifecycle("own", df203Must(t, df203Rule("<Prefix>x/</Prefix>", "<Expiration><Days>1</Days></Expiration>"))))
	mustOK(t, s.Close())
	df156Sync(t, src.root)
	c, err = runRecovery(planFile, filepath.Join(t.TempDir(), "later"), recoveryOptions{Domains: doms})
	if err == nil || c.Same {
		t.Fatalf("other rules: %+v %v", c, err)
	}
	df235Has(t, "other rules", c.Different, "bucket own lifecycle")
	if len(c.Applied) > 0 {
		t.Fatalf("applied over a source: %q", c.Applied)
	}
}

// DF230's settings in state transfer, qualified by a plan: a follower of a bucket with versions and rules, taken as the copy of
// that bucket after its source is gone, has the bucket's history at the plan's commitment, its creation instant and its settings;
// that it is a follower is the plan's to say.
func TestDF235RecoveryFollower(t *testing.T) {
	src, ops := df230Source(t, 235)
	for range 40 {
		ops.step()
	}
	src.l.rules("v", df203Rule("<Prefix>d/</Prefix>", "<Expiration><Days>3</Days></Expiration>"))
	dst := df230Open(t, t.TempDir())
	df230Run(t, src, dst, "v", 0)
	df230Same(t, "followed", src, dst, "v")
	p, err := src.s.recoveryState()
	mustOK(t, err)
	got, err := dst.s.recoveryState()
	mustOK(t, err)
	c := p.compare(got)
	var of []string
	for _, d := range append(c.Missing, c.Different...) {
		if strings.HasPrefix(d, "bucket:v") || strings.HasPrefix(d, "bucket v ") {
			of = append(of, d)
		}
	}
	if len(of) != 0 {
		t.Fatalf("bucket v at the follower against the source's plan: %q", of)
	}
	if !slices.ContainsFunc(got.Settings.Buckets, func(b RecoveryBucket) bool { return b.Name == "v" && b.Follows && b.Versioning && b.Lifecycle != "" }) {
		t.Fatalf("follower's settings: %+v", got.Settings.Buckets)
	}
}
