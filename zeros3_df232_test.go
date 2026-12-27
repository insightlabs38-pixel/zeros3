package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// df232Lab is a store with three buckets, a volume and a file tree in sealed packs of about 100 KiB, sets beside the store
// (or in domains) with small columns, and an oracle of every root's bytes that reads nothing the classes decide.
type df232Lab struct {
	*df141Lab
	vol, tree string
	want      map[string][32]byte // root -> digest of what it reads (see df232Read)
}

// newDF232Lab: gold and bulk share three objects byte for byte, scratch has its own, written last so that packs of it alone exist.
func newDF232Lab(t *testing.T, domains, k, m int) *df232Lab {
	t.Helper()
	old := segTargetBytes
	segTargetBytes = 96 << 10
	defer func() { segTargetBytes = old }()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	rng := rand.New(rand.NewPCG(232, 1))
	for _, b := range []string{"gold", "bulk", "scratch"} {
		mustOK(t, s.CreateBucket(b))
	}
	put := func(b, key string, body []byte) {
		t.Helper()
		_, err := s.PutObject(b, key, body, "application/octet-stream", nil)
		mustOK(t, err)
	}
	for i := range 6 {
		body := df150Bytes(rng, 20_000+i*5_000)
		put("gold", fmt.Sprintf("g%d", i), body)
		if i%2 == 0 {
			put("bulk", fmt.Sprintf("shared%d", i), body)
		}
	}
	for i := range 8 {
		put("bulk", fmt.Sprintf("b%d", i), df150Bytes(rng, 30_000+i*3_000))
	}
	vol := df179Volume(t, s, 2<<20)
	df179WriteVolume(t, s, vol, rng)
	df179WriteVolume(t, s, vol, rng)
	w := df150New(t, s)
	df150Put(t, w, "a", df150Bytes(rng, 40_000))
	df150Put(t, w, "b", df150Bytes(rng, 25_000))
	tree := df150Commit(t, w).Tree
	for i := range 8 {
		put("scratch", fmt.Sprintf("s%d", i), df150Bytes(rng, 30_000+i*2_000))
	}
	s.sealSegments()
	l := &df232Lab{df141Lab: &df141Lab{df120Lab: &df120Lab{dir: dir, creds: df120Creds}}, vol: vol, tree: tree}
	l.want = map[string][32]byte{}
	for _, r := range []string{"bucket:gold", "bucket:bulk", "bucket:scratch", "volume:" + vol, "tree:" + tree} {
		b, err := df232Read(s, r)
		mustOK(t, err)
		l.want[r] = sha256.Sum256(b)
	}
	mustOK(t, s.Close())
	base := t.TempDir()
	for i := range domains {
		l.doms = append(l.doms, filepath.Join(base, fmt.Sprintf("d%d", i)))
	}
	l.init(t, protInitOptions{K: k, M: m, Domains: l.doms, SharedDevice: true})
	return l
}

// df232Read is every byte a root reads, in a fixed order: each object and version of a bucket by key, every generation of a
// volume and a tree.
func df232Read(s *Store, root string) ([]byte, error) {
	kind, id, _ := strings.Cut(root, ":")
	var out bytes.Buffer
	switch kind {
	case "bucket":
		page, err := s.ListObjectsV2(id, "", "", "", 10000)
		if err != nil {
			return nil, err
		}
		for _, o := range page.contents {
			_, b, err := s.GetObject(id, o.key)
			if err != nil {
				return nil, fmt.Errorf("%s/%s: %w", id, o.key, err)
			}
			out.WriteString(o.key)
			out.Write(b)
		}
	case "volume":
		gens, err := s.volGenerations(id)
		if err != nil {
			return nil, err
		}
		for _, g := range gens {
			r, err := s.VolumeOpenReader(id, g)
			if err != nil {
				return nil, err
			}
			b := make([]byte, r.Size())
			_, err = r.ReadAt(b, 0)
			r.Close()
			if err != nil {
				return nil, fmt.Errorf("volume %s@%d: %w", id, g, err)
			}
			out.Write(b)
		}
	case "tree":
		gens, err := s.rootGenerations(fileTreeKind, id)
		if err != nil {
			return nil, err
		}
		for _, g := range gens {
			for _, p := range []string{"a", "b"} {
				b, err := df232TreeFile(s, id, g, p)
				if err != nil {
					return nil, fmt.Errorf("tree %s@%d/%s: %w", id, g, p, err)
				}
				out.Write(b)
			}
		}
	}
	return out.Bytes(), nil
}

func df232TreeFile(s *Store, id string, gen uint64, path string) ([]byte, error) {
	r, err := s.FileTreeOpenReader(id, gen)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	f, err := r.Open(path)
	if err != nil {
		return nil, err
	}
	b := make([]byte, f.Info.Size)
	if _, err := f.ReadAt(b, 0); err != nil && err != io.EOF {
		return nil, err
	}
	return b, nil
}

// df232Packs is the oracle of which packs hold a root's records: manifests and chunks of a bucket's objects, the chunks of every
// generation of a volume or tree, by the copy reads use.
func df232Packs(t *testing.T, s *Store, root string) map[string]bool {
	t.Helper()
	kind, id, _ := strings.Cut(root, ":")
	st := s.packSnap()
	out := map[string]bool{}
	add := func(sum [32]byte) {
		if loc, ok := st.lookup(sum); ok && !st.packs[loc.pack].open {
			out[st.packs[loc.pack].id] = true
		}
	}
	switch kind {
	case "bucket":
		cur, err := s.snapshotNamespace()
		mustOK(t, err)
		for _, o := range cur {
			if o.bucket != id {
				continue
			}
			vs, _, err := s.ListVersions(o.bucket, o.key)
			mustOK(t, err)
			type ref struct {
				uuid string
				sha  [32]byte
			}
			refs := []ref{{o.entry.manifestUUID, o.entry.manifestSHA256}}
			for _, v := range vs {
				refs = append(refs, ref{v.manifestUUID, v.manifestSHA256})
			}
			for _, p := range refs {
				man, err := s.readVerifiedManifest(p.uuid, p.sha)
				mustOK(t, err)
				add(p.sha)
				for _, c := range man.Chunks {
					d, err := hex.DecodeString(c.SHA256)
					mustOK(t, err)
					add([32]byte(d))
				}
			}
		}
	default:
		k := volumeKind
		if kind == "tree" {
			k = fileTreeKind
		}
		gens, err := s.rootGenerations(k, id)
		mustOK(t, err)
		for _, g := range gens {
			l, err := s.poolNeeds(&PoolPart{Kind: kind, ID: id, Generation: g}, nil)
			mustOK(t, err)
			for _, c := range l {
				add(c.sha)
			}
		}
	}
	return out
}

func (l *df232Lab) open(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(l.dir)
	mustOK(t, err)
	return s
}

func (l *df232Lab) class(t *testing.T, root string, m int, whole, remove bool) {
	t.Helper()
	if _, err := protectSetClass(l.dir, protClass{Root: root, M: m, Whole: whole}, remove); err != nil {
		t.Fatal(err)
	}
}

func (l *df232Lab) receipt(t *testing.T, deep bool) *ProtectReceipt {
	t.Helper()
	s := l.open(t)
	defer s.Close()
	r, err := s.protectCommitments(context.Background(), deep)
	mustOK(t, err)
	return r
}

// exactRoots reports which roots read their oracle's bytes.
func (l *df232Lab) exactRoots(t *testing.T) map[string]bool {
	t.Helper()
	s := l.open(t)
	defer s.Close()
	s.purgeReadCaches()
	out := map[string]bool{}
	for r, want := range l.want {
		b, err := df232Read(s, r)
		out[r] = err == nil && sha256.Sum256(b) == want
	}
	return out
}

// shapes lists the complete sets of every present pack.
func (l *df232Lab) shapes(t *testing.T) map[string][]protGeom {
	t.Helper()
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	p, err := openProtPlaces(l.dir, cfg, false)
	mustOK(t, err)
	defer p.close()
	sets, err := scanProtSets(p)
	mustOK(t, err)
	out := map[string][]protGeom{}
	for _, path := range l.packs(t) {
		id := strings.TrimSuffix(filepath.Base(path), packFileSuffix)
		size := allocatedSize(path)
		out[id] = []protGeom{}
		for _, ps := range sets[id] {
			g := protGeom{k: ps.k, m: ps.m, slice: ps.slice, size: size}
			if ps.complete(g, p, cfg.local()) {
				out[id] = append(out[id], g)
			}
		}
	}
	return out
}

// expected is the need of every pack by the oracle: the strongest class of the roots that reach it, the base for the others.
func (l *df232Lab) expected(t *testing.T, cfg *protectConfig) (map[string]protNeed, map[string]map[string]bool) {
	t.Helper()
	s := l.open(t)
	defer s.Close()
	reach := map[string]map[string]bool{}
	need := map[string]protNeed{}
	for r := range l.want {
		reach[r] = df232Packs(t, s, r)
		c, _ := cfg.classOf(r)
		for id := range reach[r] {
			if n, ok := need[id]; ok {
				need[id] = n.join(protNeed{c.M, c.Whole})
			} else {
				need[id] = protNeed{c.M, c.Whole}
			}
		}
	}
	return need, reach
}

// checkShapes: every pack has exactly the set its need asks for (none for m = 0 beside the store).
func (l *df232Lab) checkShapes(t *testing.T) map[string]protNeed {
	t.Helper()
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	need, _ := l.expected(t, cfg)
	for id, have := range l.shapes(t) {
		n, ok := need[id]
		if !ok {
			n = cfg.base()
		}
		want := cfg.geomFor(have0(have).size, n)
		switch {
		case cfg.local() && n.m == 0:
			if len(have) != 0 {
				t.Fatalf("pack %s needs no set and has %+v", id, have)
			}
		case len(have) != 1 || have[0].k != want.k || have[0].m != want.m:
			t.Fatalf("pack %s needs %+v: sets %+v, want %d+%d", id, n, have, want.k, want.m)
		case !n.meets(have[0], cfg.local()):
			t.Fatalf("pack %s: %+v does not keep %+v", id, have[0], n)
		}
	}
	return need
}

func have0(g []protGeom) protGeom {
	if len(g) == 0 {
		return protGeom{}
	}
	return g[0]
}

func df232Sync(t *testing.T, l *df232Lab) protSyncReport {
	t.Helper()
	rep := l.sync(t)
	if len(rep.Bad) != 0 || rep.Uncovered != 0 {
		t.Fatalf("sync: %+v", rep)
	}
	return rep
}

// TestDF232LocalClasses: a root asks for more than the store's m, one for nothing, one for its packs whole. Each pack gets the strongest
// class of the roots that reach it by an independent oracle, shared packs included; eligible losses come back exact, and the same losses
// of a root without the class do not; lowering a class reshapes only after the new set is there, and an incomplete scan lowers nothing.
func TestDF232LocalClasses(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF232Lab(t, 0, 8, 1)
	df232Sync(t, l)
	before := l.shapes(t)
	l.class(t, "bucket:gold", 3, false, false)
	l.class(t, "volume:"+l.vol, 2, true, false)
	l.class(t, "bucket:scratch", 0, false, false)
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	if cfg.FormatVersion != protClassVersion || cfg.Base != 3 || len(cfg.Classes) != 3 {
		t.Fatalf("configuration: %+v", cfg)
	}
	rep := df232Sync(t, l)
	if rep.Classes == nil || !rep.Classes.Complete || rep.Classes.Above == 0 || rep.Classes.Below == 0 || rep.Classes.Unneeded == 0 || rep.Classes.Shared == 0 {
		t.Fatalf("classes: %+v", rep.Classes)
	}
	need := l.checkShapes(t)
	_, reach := l.expected(t, cfg)
	shared := 0
	for id := range reach["bucket:gold"] {
		if reach["bucket:bulk"][id] {
			shared++
			if need[id].m != 3 {
				t.Fatalf("a pack of gold and bulk needs %+v", need[id])
			}
		}
	}
	if shared == 0 || len(before) != len(l.shapes(t)) {
		t.Fatalf("%d shared packs; %d packs before, %d after", shared, len(before), len(l.shapes(t)))
	}
	r := l.receipt(t, true)
	for _, rs := range r.Roots {
		if !rs.Met || !rs.Present || rs.Packs != len(reach[rs.Root]) || rs.Verified != rs.Packs && rs.M > 0 {
			t.Fatalf("receipt of %s: %+v (oracle %d packs)", rs.Root, rs, len(reach[rs.Root]))
		}
	}
	if st := l.status(t); st.Covered != st.Packs || st.Unneeded == 0 || st.AssignedAt == "" {
		t.Fatalf("status: %+v", st)
	}

	// Eligible: every pack file of the volume gone, three columns of each gold pack damaged.
	for id := range reach["volume:"+l.vol] {
		os.Remove(filepath.Join(l.dir, "packs", id+packFileSuffix))
	}
	damaged := 0
	for _, path := range l.packs(t) {
		id := strings.TrimSuffix(filepath.Base(path), packFileSuffix)
		if !reach["bucket:gold"][id] || reach["volume:"+l.vol][id] {
			continue
		}
		g := cfg.geomFor(allocatedSize(path), need[id])
		if g.k <= 3 {
			continue
		}
		df141Overwrite(t, path, g.colLen(), bytes.Repeat([]byte{0xa5}, int(3*g.colLen()-g.slice)))
		damaged++
	}
	if damaged == 0 {
		t.Fatal("no gold pack with more than three data columns")
	}
	if rep, ok := l.repair(t); !ok || len(rep.RebuiltPacks) == 0 || len(rep.Unrecoverable) != 0 {
		t.Fatalf("eligible losses: %+v", rep)
	}
	if ex := l.exactRoots(t); !ex["bucket:gold"] || !ex["volume:"+l.vol] || !ex["bucket:bulk"] {
		t.Fatalf("after eligible losses: %v", ex)
	}

	// Ineligible for bulk, eligible for gold: the same two-column damage to a pack of each.
	var bulkOnly, goldOnly string
	for _, path := range l.packs(t) {
		id := strings.TrimSuffix(filepath.Base(path), packFileSuffix)
		g := cfg.geomFor(allocatedSize(path), need[id])
		switch {
		case g.k < 3:
		case bulkOnly == "" && need[id] == cfg.base() && reach["bucket:bulk"][id] && !reach["bucket:gold"][id]:
			bulkOnly = path
		case goldOnly == "" && reach["bucket:gold"][id] && !reach["volume:"+l.vol][id] && need[id].m == 3: // bulk's records in it too
			goldOnly = path
		}
	}
	if bulkOnly == "" || goldOnly == "" {
		t.Fatalf("packs for the comparison: %q %q", bulkOnly, goldOnly)
	}
	for _, path := range []string{bulkOnly, goldOnly} {
		id := strings.TrimSuffix(filepath.Base(path), packFileSuffix)
		g := cfg.geomFor(allocatedSize(path), need[id])
		df141Overwrite(t, path, 0, bytes.Repeat([]byte{0x5a}, int(2*g.colLen()-g.slice)))
	}
	if rep, _ := l.repair(t); rep.RepairedPacks != 1 || len(rep.Unrecoverable) == 0 {
		t.Fatalf("one of two damaged packs is within its class: %+v", rep)
	}
	if ex := l.exactRoots(t); !ex["bucket:gold"] || ex["bucket:bulk"] {
		t.Fatalf("after the same damage to both: %v", ex)
	}
}

// TestDF232Lowering: a class taken back reshapes its packs only once the new sets are complete; a scan that is not complete lowers nothing.
func TestDF232Lowering(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF232Lab(t, 0, 8, 1)
	l.class(t, "bucket:gold", 3, false, false)
	l.class(t, "bucket:bulk", 1, false, false)
	df232Sync(t, l)
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	_, reach := l.expected(t, cfg)
	strong := func() (n int) {
		for id, gs := range l.shapes(t) {
			if reach["bucket:gold"][id] && slices.ContainsFunc(gs, func(g protGeom) bool { return g.m == 3 }) {
				n++
			}
		}
		return n
	}
	if strong() != len(reach["bucket:gold"]) {
		t.Fatalf("%d of %d gold packs with m=3", strong(), len(reach["bucket:gold"]))
	}
	// A pack of scratch alone is lost without a set: the live closure is not whole.
	var lost string
	for _, path := range l.packs(t) {
		id := strings.TrimSuffix(filepath.Base(path), packFileSuffix)
		if reach["bucket:scratch"][id] && !reach["bucket:gold"][id] && !reach["bucket:bulk"][id] && !reach["volume:"+l.vol][id] && !reach["tree:"+l.tree][id] {
			lost = path
		}
	}
	if lost == "" {
		t.Fatal("no pack of scratch alone")
	}
	saved, err := os.ReadFile(lost)
	mustOK(t, err)
	os.Remove(lost)
	l.class(t, "bucket:gold", 1, false, false)
	rep := l.sync(t)
	if rep.Classes == nil || rep.Classes.Complete || strong() != len(reach["bucket:gold"]) {
		t.Fatalf("an incomplete scan lowered: %+v, %d strong", rep.Classes, strong())
	}
	mustOK(t, os.WriteFile(lost, saved, 0o644))
	// Interrupted after the new sets and before the old ones go: both are there, and the next pass finishes.
	crashed := false
	func() {
		defer func() { crashed = recover() != nil }()
		testHook = func(p string) {
			if p == "protect-synced" {
				panic("crash")
			}
		}
		defer func() { testHook = nil }()
		l.sync(t)
	}()
	both := 0
	for id, gs := range l.shapes(t) {
		if !reach["bucket:gold"][id] {
			continue
		}
		if !slices.ContainsFunc(gs, func(g protGeom) bool { return g.m == 1 }) {
			t.Fatalf("pack %s without its new set after the interruption: %+v", id, gs)
		}
		if slices.ContainsFunc(gs, func(g protGeom) bool { return g.m == 3 }) {
			both++
		}
	}
	if !crashed || both != len(reach["bucket:gold"]) {
		t.Fatalf("interrupted %v; %d of %d gold packs with both sets", crashed, both, len(reach["bucket:gold"]))
	}
	df232Sync(t, l)
	if strong() != 0 {
		t.Fatalf("%d gold packs kept m=3", strong())
	}
	l.checkShapes(t)
	l.class(t, "bucket:gold", 0, false, true)
	l.class(t, "bucket:bulk", 0, false, true)
	if cfg, _ := readProtectConfig(l.dir); cfg.FormatVersion != 3 || cfg.Base != 0 || len(cfg.Classes) != 0 {
		t.Fatalf("without classes: %+v", cfg)
	}
	df232Sync(t, l)
	l.checkShapes(t)
	if ex := l.exactRoots(t); slices.Contains(slicesValues(ex), false) {
		t.Fatalf("roots: %v", ex)
	}
}

func slicesValues(m map[string]bool) (out []bool) {
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

// TestDF232Config: names, ranges, domains and versions of classes.
func TestDF232Config(t *testing.T) {
	local := protectConfig{FormatVersion: 1, K: 8, M: 2, Slice: 16384, Column: 4096}
	doms := local
	doms.FormatVersion, doms.Set, doms.Owner = 2, strings.Repeat("a", 32), strings.Repeat("b", 32)
	for i := range 4 {
		doms.Domains = append(doms.Domains, protDomainConf{Path: fmt.Sprintf("/d%d", i), ID: strings.Repeat(fmt.Sprint(i), 32)})
	}
	doms.K = 2
	ok := func(c protectConfig, cls ...protClass) error {
		c.Base, c.FormatVersion, c.Classes = c.FormatVersion, protClassVersion, cls
		return c.validate()
	}
	uuid := newUUIDv7()
	for _, bad := range []struct {
		c  protectConfig
		cl protClass
	}{
		{local, protClass{Root: "gold", M: 1}}, {local, protClass{Root: "bucket:", M: 1}}, {local, protClass{Root: "volume:x", M: 1}},
		{local, protClass{Root: "bucket:a/b", M: 1}}, {local, protClass{Root: "bucket:g", M: 5}}, {local, protClass{Root: "bucket:g", M: -1}},
		{local, protClass{Root: "bucket:g", M: 0, Whole: true}}, {doms, protClass{Root: "bucket:g", M: 2, Whole: true}},
		{doms, protClass{Root: "volume:" + uuid, M: 4}},
	} {
		if ok(bad.c, bad.cl) == nil {
			t.Fatalf("accepted %+v in %d domains", bad.cl, len(bad.c.Domains))
		}
	}
	if ok(local, protClass{Root: "bucket:g", M: 1}, protClass{Root: "bucket:g", M: 2}) == nil {
		t.Fatal("two classes of one root")
	}
	if err := ok(doms, protClass{Root: "volume:" + uuid, M: 3}, protClass{Root: "tree:" + uuid, M: 0}, protClass{Root: "bucket:g", M: 2}); err != nil {
		t.Fatal(err)
	}
	c := doms
	c.Base, c.FormatVersion = 2, protClassVersion
	if c.validate() == nil {
		t.Fatal("version 4 without classes")
	}
	c = doms
	c.Classes = []protClass{{Root: "bucket:g", M: 2}}
	if c.validate() == nil {
		t.Fatal("classes in version 2")
	}
	c.Base, c.FormatVersion = 2, protClassVersion
	if g := c.geomFor(1<<20, c.strongest()); g.m != 2 || g.k != 2 || c.metaGeom(1<<20).m != 2 {
		t.Fatalf("shapes: %+v %+v", g, c.metaGeom(1<<20))
	}
	if g := c.geomFor(1<<20, protNeed{m: 3}); g.k != 1 {
		t.Fatalf("three parity columns in four domains: %+v", g)
	}
	w := local
	w.Column = 8192
	for _, size := range []int64{50_000, 300_000, 3 << 20} {
		if g := w.geomFor(size, protNeed{m: 2, whole: true}); g.k > 2 || !g.valid() {
			t.Fatalf("whole at %d: %+v", size, g)
		}
	}
	var j protectConfig
	data, _ := json.Marshal(protectConfig{FormatVersion: protClassVersion, Base: 3, Classes: []protClass{{Root: "bucket:g", M: 1}}})
	mustOK(t, json.Unmarshal(data, &j))
	if j.mode() != 3 || !j.generations() {
		t.Fatalf("mode of %s", data)
	}
}

// TestDF232Domains: in five domains with m=1, a volume asks for 3 and gold for 2. Their packs (and the generation, which every root's files are
// in) get sets of that many parity columns; with every pack file and three domains gone, the volume comes back exact and the
// packs of the base do not.
func TestDF232Domains(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF232Lab(t, 5, 4, 1)
	l.class(t, "volume:"+l.vol, 3, false, false)
	l.class(t, "bucket:gold", 2, false, false)
	rep := df232Sync(t, l)
	if rep.Meta == nil || rep.Meta.Deferred != "" || !rep.Classes.Complete {
		t.Fatalf("generation: %+v %+v", rep.Meta, rep.Classes)
	}
	need := l.checkShapes(t)
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	p, err := openProtPlaces(l.dir, cfg, false)
	mustOK(t, err)
	mp, err := protMetaPlaces(p, false)
	mustOK(t, err)
	msets, err := scanProtSets(mp)
	mustOK(t, err)
	p.close()
	if len(msets) == 0 {
		t.Fatal("no metadata sets")
	}
	for id, all := range msets {
		for _, ps := range all {
			if ps.m != 3 {
				t.Fatalf("metadata pack %s has m=%d", id, ps.m)
			}
		}
	}
	r := l.receipt(t, true)
	for _, rs := range r.Roots {
		if !rs.Met || rs.Verified != rs.Packs || !strings.Contains(rs.Metadata, "3 parity columns") {
			t.Fatalf("receipt: %+v", rs)
		}
	}
	base := 0
	for _, n := range need {
		if n.m == 1 {
			base++
		}
	}
	if base == 0 {
		t.Fatal("no pack at the base")
	}
	for _, path := range l.packs(t) {
		os.Remove(path)
	}
	away := t.TempDir()
	for _, d := range []int{0, 2, 3} {
		mustOK(t, os.Rename(l.doms[d], filepath.Join(away, fmt.Sprint(d))))
	}
	if rep, ok := l.repair(t); ok || len(rep.RebuiltPacks) == 0 { // the packs of the base have no decodable set, so verify fails
		t.Fatalf("three domains lost: %+v", rep)
	}
	if ex := l.exactRoots(t); !ex["volume:"+l.vol] || ex["bucket:scratch"] {
		t.Fatalf("after three domains: %v", ex)
	}
}

// TestDF232Receipt: content of a committed root that is still in an open segment counts as covered only once a generation holds it;
// -deep finds a damaged set and the receipt says so; the receipt is sealed; the server gives it and sets classes.
func TestDF232Receipt(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF232Lab(t, 0, 8, 1)
	l.class(t, "bucket:gold", 2, false, false)
	df232Sync(t, l)
	s := l.open(t)
	rng := rand.New(rand.NewPCG(232, 2))
	for i := range 3 {
		_, err := s.PutObject("gold", fmt.Sprintf("late%d", i), df150Bytes(rng, 9_000), "", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	gold := func(r *ProtectReceipt) ProtectRootState {
		i := slices.IndexFunc(r.Roots, func(rs ProtectRootState) bool { return rs.Root == "bucket:gold" })
		if i < 0 {
			t.Fatalf("receipt without gold: %+v", r)
		}
		return r.Roots[i]
	}
	if rs := gold(l.receipt(t, false)); rs.Met || rs.Loose == 0 || rs.LooseCovered != 0 {
		t.Fatalf("records after the generation: %+v", rs)
	}
	df232Sync(t, l)
	r := l.receipt(t, false)
	if rs := gold(r); !rs.Met || rs.Loose == 0 || rs.LooseCovered != rs.Loose {
		t.Fatalf("records in the generation: %+v", rs)
	}
	sum := r.SHA256
	if _, err := sealJSON(r, &r.SHA256); err != nil || r.SHA256 != sum {
		t.Fatalf("seal: %v %s %s", err, sum, r.SHA256)
	}
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	_, reach := l.expected(t, cfg)
	var victim string
	for id := range reach["bucket:gold"] {
		victim = id
		break
	}
	set := l.setFiles(t, filepath.Join(l.dir, "packs", victim+packFileSuffix))
	if len(set) == 0 {
		t.Fatal("no set of a gold pack")
	}
	df141Overwrite(t, set[0], allocatedSize(set[0])/2, []byte("damaged parity"))
	if rs := gold(l.receipt(t, false)); !rs.Met {
		t.Fatalf("a shallow receipt reads no slices: %+v", rs)
	}
	if rs := gold(l.receipt(t, true)); rs.Met || len(rs.Damaged) != 1 || !strings.HasPrefix(rs.Damaged[0], victim) {
		t.Fatalf("deep receipt of a damaged set: %+v", rs)
	}

	// The server: GET gives the receipt, POST changes a class.
	st, err := openStoreWith(l.dir, true, true, false)
	mustOK(t, err)
	defer st.Close()
	srv := httptest.NewServer(NewServer(st, df120Creds, "us-east-1"))
	defer srv.Close()
	signer := testSigner{accessKey: df120Creds.AccessKeyID, secretKey: df120Creds.SecretAccessKey, region: "us-east-1"}
	call := func(method, path, body string, want int) []byte {
		t.Helper()
		resp := doSignedRequest(t, srv.Client(), srv.URL, signer, method, path, []byte(body), nil)
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want {
			t.Fatalf("%s %s %q: %d %s", method, path, body, resp.StatusCode, b)
		}
		return b
	}
	var got ProtectReceipt
	mustOK(t, json.Unmarshal(call(http.MethodGet, zeros3ProtectPath, "", 200), &got))
	if len(got.Roots) != 1 || got.Roots[0].Root != "bucket:gold" {
		t.Fatalf("receipt over HTTP: %+v", got)
	}
	call(http.MethodPost, zeros3ProtectPath, `{"root":"bucket:bulk","m":9}`, http.StatusBadRequest)
	call(http.MethodPost, zeros3ProtectPath, `{"root":"bucket:bulk","m":2,"extra":1}`, http.StatusBadRequest)
	call(http.MethodPost, zeros3ProtectPath, `{"root":"bucket:bulk","m":2}`, 200)
	call(http.MethodPost, zeros3ProtectPath, `{"root":"bucket:gold","remove":true}`, 200)
	if cfg, err := readProtectConfig(l.dir); err != nil || len(cfg.Classes) != 1 || cfg.Classes[0].Root != "bucket:bulk" {
		t.Fatalf("classes after the server: %+v %v", cfg, err)
	}
	if resp, err := srv.Client().Get(srv.URL + zeros3ProtectPath); err != nil || resp.StatusCode/100 == 2 {
		t.Fatalf("an unsigned request was answered: %v", err)
	}
}

// TestDF232Placement: packs where gold's records are a few among bulk's take gold's class for all of them. Maintenance puts the records
// apart by what they ask for, after which the sets cost less, every pack's set is the one its own records ask for, nothing is left to
// split, the passes settle and every root reads its oracle's bytes.
func TestDF232Placement(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF232Lab(t, 0, 8, 1)
	l.class(t, "bucket:gold", 3, false, false)
	set := func() (n int64) {
		return l.status(t).SetAllocated
	}
	s := b4OpenMaint(t, l.dir)
	rep := df155Pass(t, s)
	if rep.Protect == nil || rep.Protect.Classes == nil || !rep.Protect.Classes.Complete {
		t.Fatalf("first pass: %+v", rep.Protect)
	}
	rec := readProtClassRecord(l.dir)
	if rec == nil || len(rec.Split) == 0 {
		t.Fatalf("nothing to split: %+v", rec)
	}
	before := set()
	split := 0
	for i := range 6 {
		rep = df155Pass(t, s)
		if r := readProtClassRecord(l.dir); r != nil && os.Getenv("DF232_DEBUG") != "" {
			var ks []string
			for k, v := range r.Split {
				ks = append(ks, fmt.Sprintf("%s:%d", k[:8], len(v)))
			}
			var ps []string
			for _, p := range l.packs(t) {
				ps = append(ps, filepath.Base(p)[:8])
			}
			t.Logf("pass %d: split %d written %d retired %d; to split %v; packs %v; needs %v", i, rep.ClassSplit, rep.PacksWritten, rep.PacksRetired, ks, ps, r.Packs)
		}
		split += rep.ClassSplit
		if i > 2 && rep.PacksWritten > 0 {
			t.Fatalf("pass %d does not settle: %+v", i, rep)
		}
	}
	mustOK(t, s.Close())
	after := set()
	if rec = readProtClassRecord(l.dir); split == 0 || len(rec.Split) != 0 || after >= before {
		t.Fatalf("%d packs split, %d left to split; sets %d bytes before, %d after", split, len(rec.Split), before, after)
	}
	l.checkShapes(t)
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	need, reach := l.expected(t, cfg)
	strong, weak := 0, 0
	for id := range l.shapes(t) {
		if need[id].m == 3 {
			strong++
		} else if reach["bucket:bulk"][id] {
			weak++
		}
	}
	if strong == 0 || weak == 0 {
		t.Fatalf("%d packs of gold's class, %d of bulk's", strong, weak)
	}
	for _, rs := range l.receipt(t, true).Roots {
		if !rs.Met {
			t.Fatalf("receipt: %+v", rs)
		}
	}
	if ex := l.exactRoots(t); slices.Contains(slicesValues(ex), false) {
		t.Fatalf("roots: %v", ex)
	}
	t.Logf("sets %d -> %d bytes, %d packs split", before, after, split)
}

// df232Segment is a store whose small objects are all in one open segment of rows+ pieces, with sets beside it (parity rows by default).
func df232Segment(t *testing.T, objects int, copies bool) (dir, seg string, want map[string][32]byte) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), "S")
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(232, 3))
	want = map[string][32]byte{}
	for i := range objects {
		body := df150Bytes(rng, 40_000+rng.IntN(30_000))
		key := fmt.Sprintf("o%04d", i)
		_, err := s.PutObject("b", key, body, "", nil)
		mustOK(t, err)
		want[key] = sha256.Sum256(body)
	}
	mustOK(t, s.Close())
	mustOK(t, protectInit(dir, protInitOptions{M: 2, SegmentCopies: copies}))
	ents, err := os.ReadDir(filepath.Join(dir, segDirName))
	mustOK(t, err)
	for _, e := range ents {
		if _, _, ok := parseSegName(e.Name()); ok {
			seg = filepath.Join(segDirName, e.Name())
		}
	}
	if seg == "" {
		t.Fatal("no open segment")
	}
	return dir, seg, want
}

func df232Objects(t *testing.T, dir string, want map[string][32]byte) bool {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		return false
	}
	defer s.Close()
	for k, w := range want {
		if _, b, err := s.GetObject("b", k); err != nil || sha256.Sum256(b) != w {
			return false
		}
	}
	return true
}

// TestDF232SegmentRows: beside the store, an open segment is in the generation as the parity of its pieces in rows of 16. It takes a
// fraction of a copy, written again only where a row changed; damage to any two pieces of a row comes back byte for byte, also at the
// start and in the last row, at the next open too; a third piece in one row, or the whole file, does not, and nothing is written then.
func TestDF232SegmentRows(t *testing.T) {
	g1CDCSpecific(t, "layout") // it damages the segment that holds the objects' chunks
	dir, seg, want := df232Segment(t, 70, false)
	rep := df156Sync(t, dir)
	if rep.Meta == nil || !rep.Meta.Published || len(rep.Bad) > 0 {
		t.Fatalf("generation: %+v", rep)
	}
	p, err := openMendPlaces(dir, nil)
	mustOK(t, err)
	src, err := openMendSource(p)
	mustOK(t, err)
	p.close()
	e := src.at(seg)
	segBytes := e.size
	if src.g.Version != protGenVersionParity || len(src.g.Parity) != 1 || src.g.Parity[0].Path != seg || e == nil || e.rows[0].pack != protPackLive {
		t.Fatalf("generation %d, parity %+v", src.g.Version, src.g.Parity)
	}
	rows := int(e.size / (protRowK * protMetaPiece)) // whole ones; the last is a copy
	tail := slices.IndexFunc(e.rows, func(r protMetaRow) bool { return r.pack != protPackLive && r.pack != 0 })
	src.r.close()
	if rows < 3 || len(src.g.Parity[0].Groups) != rows || tail != rows*protRowK || e.size%(protRowK*protMetaPiece) == 0 {
		t.Fatalf("%d whole rows, %d groups, the copy from row %d", rows, len(src.g.Parity[0].Groups), tail)
	}
	meta := allocatedBytes(filepath.Join(dir, protLocalDir, protMetaDir))
	walk := func(d string) (n int64) {
		filepath.WalkDir(d, func(p string, de os.DirEntry, err error) error {
			if err == nil && !de.IsDir() {
				n += allocatedBytes(p)
			}
			return nil
		})
		return n
	}
	meta = walk(filepath.Join(dir, protLocalDir, protMetaDir))
	// Random bytes: the copied last row does not compress. Parity is 2 of 16 for the rest.
	if meta > int64(rows)*2*protMetaPiece+(segBytes-int64(rows)*protRowK*protMetaPiece)+256<<10 || meta*2 > segBytes {
		t.Fatalf("the generation takes %d bytes for a segment of %d", meta, segBytes)
	}
	orig := df141Read(t, filepath.Join(dir, seg))
	if int64(len(orig)) != segBytes {
		t.Fatalf("segment %d bytes, generation says %d", len(orig), segBytes)
	}
	piece := func(i int) int64 { return int64(i) * protMetaPiece }
	type damage struct {
		name string
		at   []int64 // offsets of 4 KiB blocks
		ok   bool
	}
	last := segBytes - 4096
	cases := []damage{
		{"one block", []int64{piece(5) + 1000}, true},
		{"the header", []int64{0}, true},
		{"two pieces of one row", []int64{piece(17), piece(20) + 60_000}, true},
		{"the last row", []int64{last, piece(int(last/protMetaPiece) - 1)}, true},
		{"one piece in each row", []int64{piece(3), piece(19), piece(35)}, true},
		{"three pieces of one row", []int64{piece(16), piece(18), piece(30)}, false},
		{"three pieces of the copied row", []int64{piece(rows * protRowK), piece(rows*protRowK + 1), last}, true},
	}
	for _, c := range cases {
		d := df201Copy(t, dir)
		path := filepath.Join(d, seg)
		for _, at := range c.at {
			df141Overwrite(t, path, min(at, segBytes-4096), bytes.Repeat([]byte{0x6b}, 4096))
		}
		damaged := df141Read(t, path)
		mrep, err := mendStore(d, nil, mendOptions{apply: true})
		mustOK(t, err)
		got := df141Read(t, path)
		switch {
		case c.ok && (!bytes.Equal(got, orig) || len(mrep.Mended) != 1 || len(mrep.Unrepaired) != 0):
			t.Fatalf("%s: not mended: %+v", c.name, mrep)
		case !c.ok && (!bytes.Equal(got, damaged) || len(mrep.Unrepaired) == 0):
			t.Fatalf("%s: beyond the rows' parity, yet: %+v", c.name, mrep)
		}
		if c.ok && !df232Objects(t, d, want) {
			t.Fatalf("%s: objects", c.name)
		}
	}
	// Cut within the copied row: it comes back.
	d0 := df201Copy(t, dir)
	mustOK(t, os.Truncate(filepath.Join(d0, seg), piece(rows*protRowK)+100))
	if mrep, err := mendStore(d0, nil, mendOptions{apply: true}); err != nil || !bytes.Equal(df141Read(t, filepath.Join(d0, seg)), orig) {
		t.Fatalf("a cut in the last row: %v %+v", err, mrep)
	}
	// The next open mends a damaged start before it would cut the segment.
	d := df201Copy(t, dir)
	df141Overwrite(t, filepath.Join(d, seg), 0, make([]byte, 600))
	if !df232Objects(t, d, want) || !bytes.Equal(df141Read(t, filepath.Join(d, seg)), orig) {
		t.Fatal("an open did not mend the segment")
	}
	// Random blocks, one at a time.
	rng := rand.New(rand.NewPCG(232, 4))
	d = df201Copy(t, dir)
	for range 25 {
		at := rng.Int64N(segBytes - 4096)
		df141Overwrite(t, filepath.Join(d, seg), at, bytes.Repeat([]byte{byte(rng.IntN(256))}, 4096))
		if _, err := mendStore(d, nil, mendOptions{apply: true}); err != nil || !bytes.Equal(df141Read(t, filepath.Join(d, seg)), orig) {
			t.Fatalf("a block at %d: %v", at, err)
		}
	}
	// The file gone: the generation has its parity, not its bytes.
	d = df201Copy(t, dir)
	mustOK(t, os.Remove(filepath.Join(d, seg)))
	if _, vr, err := protectRepair(context.Background(), d, nil); err != nil || vr.OK() || protExists(filepath.Join(d, seg)) {
		t.Fatalf("a segment that is gone came back: %v %v", err, vr.OK())
	}
	// Growth: the rows that did not change keep their parity.
	s, err := OpenStore(dir)
	mustOK(t, err)
	rng = rand.New(rand.NewPCG(232, 5))
	added := int64(0)
	for i := range 20 {
		body := df150Bytes(rng, 50_000)
		key := fmt.Sprintf("late%02d", i)
		_, err := s.PutObject("b", key, body, "", nil)
		mustOK(t, err)
		want[key], added = sha256.Sum256(body), added+int64(len(body))
	}
	mustOK(t, s.Close())
	rep = df156Sync(t, dir)
	if !rep.Meta.Published || rep.Meta.NewBytes-rep.Meta.TableBytes > added+4*protMetaPiece { // the new rows: copied where not whole
		t.Fatalf("after %d bytes more: %+v", added, rep.Meta)
	}
	d = df201Copy(t, dir)
	grown := df141Read(t, filepath.Join(dir, seg))
	df141Overwrite(t, filepath.Join(d, seg), piece(2), bytes.Repeat([]byte{1}, 4096))
	df141Overwrite(t, filepath.Join(d, seg), int64(len(grown))-5000, bytes.Repeat([]byte{1}, 4096))
	if _, err := mendStore(d, nil, mendOptions{apply: true}); err != nil || !bytes.Equal(df141Read(t, filepath.Join(d, seg)), grown) || !df232Objects(t, d, want) {
		t.Fatalf("after growth: %v", err)
	}
	// With -segment-copies the copy is kept, and with it the file whole.
	dir2, seg2, want2 := df232Segment(t, 40, true)
	if rep := df156Sync(t, dir2); !rep.Meta.Published {
		t.Fatalf("copies: %+v", rep.Meta)
	}
	mustOK(t, os.Remove(filepath.Join(dir2, seg2)))
	if _, vr, err := protectRepair(context.Background(), dir2, nil); err != nil || !vr.OK() || !df232Objects(t, dir2, want2) {
		t.Fatalf("a copied segment did not come back: %v %v", err, vr.OK())
	}
}

// FuzzDF232Config: a PROTECT.json with classes and segment rows is accepted only whole, and an accepted one gives every class a valid shape;
// a generation root with parity is accepted only with sound groups.
func FuzzDF232Config(f *testing.F) {
	f.Add([]byte(`{"format_version":4,"base_version":3,"k":16,"m":2,"slice_bytes":16384,"column_bytes":524288,"set":"00000000000000000000000000000000","segment_rows":"parity","classes":[{"root":"bucket:g","m":3},{"root":"bucket:s","m":0},{"root":"volume:01a2b7d8-70e0-70b0-912b-ab137db71f46","m":2,"whole":true}]}`))
	f.Add([]byte(`{"format_version":4,"base_version":2,"k":3,"m":1,"slice_bytes":16384,"column_bytes":524288,"set":"00000000000000000000000000000000","owner":"11111111111111111111111111111111","domains":[{"path":"/a","id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},{"path":"/b","id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},{"path":"/c","id":"cccccccccccccccccccccccccccccccc"},{"path":"/d","id":"dddddddddddddddddddddddddddddddd"}],"classes":[{"root":"tree:01a2b7d8-70e0-70b0-912b-ab137db71f46","m":3}]}`))
	f.Add([]byte(`{"version":2,"store_id":"x","set":"00000000000000000000000000000000","seq":1,"journal_end":0,"metadata_packs":[{"n":1,"id":"` + strings.Repeat("a", 64) + `","size":64}],"next_pack":2,"table":[{"sum":"` + strings.Repeat("b", 64) + `","bytes":1,"pack":1}],"parity":[{"path":"segments/0000000000000001.sg2","k":16,"m":2,"groups":[{"g":0,"pieces":[{"sum":"` + strings.Repeat("c", 64) + `","bytes":65536,"pack":1},{"sum":"` + strings.Repeat("d", 64) + `","bytes":65536,"pack":1}]}]}]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		var c protectConfig
		if json.Unmarshal(b, &c) == nil && c.validate() == nil {
			for _, cl := range c.Classes {
				for _, size := range []int64{packFixedBytes, 100_000, 5 << 20} {
					if g := c.geomFor(size, protNeed{cl.M, cl.Whole}); !g.valid() && !(c.local() && cl.M == 0) || !protNeed(protNeed{cl.M, cl.Whole}).meets(g, c.local()) {
						t.Fatalf("class %+v: shape %+v", cl, g)
					}
				}
			}
			if g := c.metaGeom(1 << 20); !g.valid() {
				t.Fatalf("metadata shape %+v", g)
			}
		}
		var g protGeneration
		if json.Unmarshal(b, &g) == nil && g.validate() == nil {
			for _, p := range g.Parity {
				for _, gr := range p.Groups {
					if len(gr.Pieces) != p.M || p.K < 1 {
						t.Fatalf("parity %+v", p)
					}
				}
			}
		}
	})
}
