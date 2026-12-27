package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type generationPlanReceipt2482 struct {
	Set           string `json:"set"`
	Generation    uint64 `json:"generation"`
	GenerationSHA string `json:"generation_sha256"`
	JournalSeq    uint64 `json:"journal_seq"`
	PlanSHA       string `json:"plan_sha256"`
}

func TestBacklogProtectedSegmentOwner2482(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "source")
	s, e := OpenStore(root)
	must(e)
	for i, b := range []string{"alpha", "beta"} {
		must(s.CreateBucket(b))
		must(s.KeepVersions(b))
		for j := range 8 {
			for k := range 2 {
				at := (i*50 + j*2 + k) * 65536
				_, e = s.PutObject(b, fmt.Sprintf("body/%d", j), raw[at:at+65536], "application/octet-stream", nil)
				must(e)
			}
		}
	}
	lifecycle := func(s *Store, msg string, days int) {
		prefix := ""
		l := &lifecycleConfig{Rules: []lifecycleSpec{{ID: msg, Status: "Enabled", Prefix: &prefix, Expiration: &lifecycleExpiration{Days: &days}}}}
		b, e := json.Marshal(l)
		must(e)
		rules, e := parseLifecycleJSON(b)
		must(e)
		must(s.SetLifecycle("alpha", rules))
	}
	lifecycle(s, "original", 30)
	snapshot := func(s *Store, b string) string {
		id := newUUIDv7()
		_, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: b}, s.publishSnapshotData)
		must(e)
		return id
	}
	oldSnap := snapshot(s, "alpha")
	_ = oldSnap
	tr, e := s.FileTreeCreate()
	must(e)
	vr, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	writeTyped := func(s *Store, at int) {
		w, e := s.FileTreeOpen(tr.Tree, tr.Gen)
		must(e)
		f, e := w.OpenFile("/data", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		body := raw[at : at+65536]
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("tree")
		}
		must(f.Close())
		tr, e = w.Commit()
		must(e)
		must(w.Close())
		v, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
		must(e)
		n, e = v.WriteAt(body, 8192)
		must(e)
		if n != len(body) {
			t.Fatal("volume")
		}
		vr, e = v.Commit()
		must(e)
		must(v.Close())
	}
	writeTyped(s, 3<<20)
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		if !r.OK() {
			return nil, fmt.Errorf("closure")
		}
		return r.liveSet(), nil
	}
	syncGen := func() (*RecoveryPlan, string) {
		before, e := s.recoveryState()
		must(e)
		_, e = before.seal()
		must(e)
		r, e := s.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published || r.Uncovered != 0 {
			t.Fatal("native generation", r)
		}
		return before, fmt.Sprint(r.Meta.Seq)
	}
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "actual-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:alpha"}})
	must(e)
	addPack := func(label string, start int) {
		b, e := s.newPackBuilder(tierHot, nil, 8)
		must(e)
		var payloads [][]byte
		for i := 0; i < 8; i++ {
			at := start + i*(64<<10)
			p := raw[at : at+(64<<10)]
			sum := sha256.Sum256(p)
			b.Add(sum, p)
			payloads = append(payloads, p)
		}
		path, es, e := b.Finish()
		must(e)
		info, e := s.publishPack(tierHot, path, es)
		must(e)
		t.Logf("actual native data pack %s records=%d", info.id, len(es))
		for i, p := range payloads {
			sum := sha256.Sum256(p)
			md := md5.Sum(p)
			m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(p))}}, int64(len(p)), sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
			_, _, e = s.publish(publicationIntent{bucket: "alpha", key: fmt.Sprintf("packed/%s/%d", label, i), man: m})
			must(e)
		}
	}
	addPack("old", 5<<20)
	old, oldGen := syncGen()
	// Advance the live state before deriving any recovery plan from the old protection generation.
	_, e = s.PutObject("alpha", "body/0", raw[7<<20:7<<20+65536], "application/octet-stream", nil)
	must(e)
	must(s.CreateBucket("gamma"))
	_, e = s.PutObject("gamma", "new", raw[8<<20:8<<20+65536], "application/octet-stream", nil)
	must(e)
	lifecycle(s, "changed", 90)
	newSnap := snapshot(s, "beta")
	_ = newSnap
	writeTyped(s, 9<<20)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:gamma"}})
	must(e)
	addPack("new", 6<<20)
	live, e := s.recoveryState()
	must(e)
	_, e = live.seal()
	must(e)
	if old.compare(live).Same {
		t.Fatal("real live changes not detected")
	}
	extract := func(label string, expected *RecoveryPlan, expectedGen string, ds []string) (generationPlanReceipt2482, []byte) {
		pl, set, e := protRestorePlaces(ds, "")
		must(e)
		m, e := openMendSource(pl)
		must(e)
		g := m.g
		if fmt.Sprint(g.Seq) != expectedGen || g.JournalSeq != expected.JournalSeq || g.StoreID != expected.Store {
			t.Fatal("actual pinned generation", g.Seq, g.JournalSeq)
		}
		r := generationPlanReceipt2482{Set: set, Generation: g.Seq, GenerationSHA: g.Sum, JournalSeq: g.JournalSeq}
		m.r.close()
		pl.close()
		path := filepath.Join(dir, "restored-"+label)
		rep, vr, e := protectRestore(context.Background(), ds, set, path)
		must(e)
		if !vr.OK() || rep.Seq != r.Generation || rep.JournalSeq != r.JournalSeq {
			t.Fatal("restored actual captured cut", rep, vr.Issues)
		}
		x, e := OpenStoreShared(path)
		must(e)
		p, e := x.recoveryState()
		must(e)
		must(x.Close())
		if p.Store != expected.Store || p.JournalSeq != expected.JournalSeq {
			t.Fatal("source cut identity")
		}
		cmp := expected.compare(p)
		if !cmp.Same || len(cmp.Extra) != 0 {
			t.Fatal("exact captured complete plan", cmp)
		}
		// Protection is an original configuration declaration, not proof of a newly protected destination.
		p.Taken = expected.Taken
		doc, e := p.seal()
		must(e)
		ref, e := expected.seal()
		must(e)
		if !bytes.Equal(doc, ref) {
			t.Fatal("full canonical generation plan differs despite ordinary compare")
		}
		r.PlanSHA = p.Sum
		scratchPlan2482(t, label, ds, set, r, p, doc, rep.Bytes, rep.HelperBytes, true)
		t.Logf("stage=%s generation=%d journal=%d roots=%d buckets=%d source_domains=%d restored_bytes=%d helper_bytes=%d plan_bytes=%d", label, r.Generation, r.JournalSeq, len(p.Roots), len(p.Settings.Buckets), len(ds), rep.Bytes, rep.HelperBytes, len(doc))
		return r, doc
	}
	a, oldDoc := extract("old-degraded", old, oldGen, domains[:2])
	// A later sync supersedes the generation; old proof bytes remain a durable historical declaration.
	fresh, freshGen := syncGen()
	b, freshDoc := extract("fresh", fresh, freshGen, domains)
	if a.Generation >= b.Generation || a.GenerationSHA == b.GenerationSHA || a.PlanSHA == b.PlanSHA || bytes.Equal(oldDoc, freshDoc) {
		t.Fatal("generation identity not bound")
	}
	t.Logf("old_generation=%d old_roots=%d fresh_generation=%d fresh_roots=%d live_changes=%v", a.Generation, len(old.Roots), b.Generation, len(fresh.Roots), old.compare(live).Different)
}

func scratchPlan2482(t *testing.T, label string, domains []string, set string, receipt generationPlanReceipt2482, expected *RecoveryPlan, doc []byte, fullBytes, fullHelper int64, minimal bool) {
	t.Helper()
	pl, actualSet, e := protRestorePlaces(domains, set)
	if e != nil {
		t.Fatal(e)
	}
	defer pl.close()
	m, e := openMendSource(pl)
	if e != nil {
		t.Fatal(e)
	}
	defer m.r.close()
	if actualSet != receipt.Set || m.g.Seq != receipt.Generation || m.g.Sum != receipt.GenerationSHA || m.g.JournalSeq != receipt.JournalSeq {
		t.Fatal("source generation drift")
	}
	scratch := t.TempDir()
	var written, skippedPack, skippedFile int64
	var files, packs, omitted int
	for _, ent := range m.ents {
		path := filepath.Join(scratch, ent.path)
		if ent.kind == protEntDir {
			if e = os.MkdirAll(path, 0700); e != nil {
				t.Fatal(e)
			}
			continue
		}
		if ent.kind == protEntPack {
			skippedPack += ent.size
			packs++
			continue
		}
		top, _, _ := strings.Cut(ent.path, "/")
		if minimal && (top == "chunks" || top == "bodies" || top == "representations" || top == "segments" || top == "packs" || top == "tiers" && filepath.Base(ent.path) != "TIER.json") {
			skippedFile += ent.size
			omitted++
			continue
		}
		if ent.kind != protEntFile || ent.covered() != ent.size {
			t.Fatal("invalid captured metadata extent")
		}
		if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal(e)
		}
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Truncate(ent.size); e != nil {
			f.Close()
			t.Fatal(e)
		}
		var pos int64
		for _, row := range ent.rows {
			if row.pack != 0 {
				b, e := m.r.piece(row.pack, row.sum)
				if e != nil {
					f.Close()
					t.Fatal(e)
				}
				if int64(len(b)) != row.n {
					f.Close()
					t.Fatal("captured row size")
				}
				n, e := f.WriteAt(b, pos)
				if e != nil || n != len(b) {
					f.Close()
					t.Fatal("write metadata row", e)
				}
				written += int64(n)
			}
			pos += row.n
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		files++
	}
	// A private lock is the only precreated local control, not a captured root.
	if _, e := os.Stat(filepath.Join(scratch, "LOCK")); os.IsNotExist(e) {
		if e = os.WriteFile(filepath.Join(scratch, "LOCK"), nil, 0600); e != nil {
			t.Fatal(e)
		}
	}
	if packs == 0 || skippedPack == 0 {
		t.Fatal("actual source pack omission not exercised")
	}
	var helper int64
	for _, r := range m.r.open {
		helper += r.read
	}
	x, e := OpenStoreShared(scratch)
	if e != nil {
		t.Logf("stage=%s minimal=%v verifiedFiles=%d omittedPack=%d/%d omittedFile=%d/%d materializedBytes=%d helperBytes=%d fullBytes=%d fullHelper=%d openError=%v", label, minimal, files, packs, skippedPack, omitted, skippedFile, written, helper, fullBytes, fullHelper, e)
		return
	}
	// Obtain owner head descriptors only from captured metadata. First
	// check the incomplete plan is not being mistaken for a complete plan.
	bare, e := x.recoveryState()
	if e != nil {
		t.Fatal(e)
	}
	if len(bare.Settings.Owners) != 0 {
		t.Fatal("metadata-only negative did not exercise missing owner payload")
	}
	mustClose := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	ids, e := x.rootIDs(fileTreeKind)
	mustClose(e)
	var roots []*FileTreeRoot
	for _, id := range ids {
		if isOwnerID(id) {
			r, e := x.FileTreeRootAt(id, 0)
			mustClose(e)
			roots = append(roots, r)
		}
	}
	if len(roots) != 1 {
		t.Fatal("captured owner head", len(roots))
	}
	mustClose(x.Close())
	n, body, packHelper := ownerClosure2482(t, pl, m, roots, scratch)
	var after int64
	for _, r := range m.r.open {
		after += r.read
	}
	t.Logf("segment owner additional actual metadata helper bytes=%d", after-helper)
	x, e = OpenStoreShared(scratch)
	mustClose(e)
	got, e := x.recoveryState()
	if e == nil && len(got.Settings.Owners) != 1 {
		t.Fatal("selected closure did not restore actual owner")
	}
	t.Logf("ownerClosure selected=%d exactBodyBytes=%d protectedPackHelperBytes=%d metadataHelperBytes=%d fullRestoreHelperBytes=%d", n, body, packHelper, helper, fullHelper)
	closeErr := x.Close()
	if e = errors.Join(e, closeErr); e != nil {
		t.Logf("stage=%s minimal=%v metadata plan error=%v", label, minimal, e)
		return
	}
	got.Taken = expected.Taken
	wire, e := got.seal()
	if e != nil {
		t.Fatal(e)
	}
	same := bytes.Equal(wire, doc)
	t.Logf("stage=%s minimal=%v exactPlan=%v roots=%d files=%d omittedPack=%d/%d omittedFile=%d/%d materializedBytes=%d helperBytes=%d fullBytes=%d fullHelper=%d", label, minimal, same, len(got.Roots), files, packs, skippedPack, omitted, skippedFile, written, helper, fullBytes, fullHelper)
	if !same {
		t.Fatalf("independent exact owner plan mismatch=%+v", expected.compare(got))
	}
	// No deep body proof is claimed. Removing actual format metadata must not
	// accidentally return the same sealed plan from this private incomplete stage.
	if e = os.Remove(filepath.Join(scratch, "FORMAT.json")); e != nil {
		t.Fatal(e)
	}
	if bad, e := OpenStoreShared(scratch); e == nil {
		badPlan, e := bad.recoveryState()
		bad.Close()
		if e == nil {
			badPlan.Taken = expected.Taken
			if b, e := badPlan.seal(); e == nil && bytes.Equal(b, doc) {
				t.Fatal("missing format reproduced exact plan")
			}
		}
	}
}

// Private exact protected source router; anchor is only candidate selection, never identity proof.
func ownerClosure2482(t *testing.T, pl *protPlaces, m *mendSource, roots []*FileTreeRoot, scratch string) (int, int64, int64) {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sets, e := scanProtSets(pl)
	must(e)
	type reader struct {
		r     *protReader
		es    []packEntry
		index map[[32]byte]packEntry
	}
	var opened []reader
	defer func() {
		for _, p := range opened {
			p.r.close()
		}
	}()
	for _, ent := range m.ents {
		if ent.kind != protEntPack {
			continue
		}
		id := handoffPackID(ent.path)
		r, _, es, e := protSetReadAny(id, sets, pl)
		must(e)
		ix := make(map[[32]byte]packEntry, len(es))
		for _, row := range es {
			ix[row.sha] = row
		}
		opened = append(opened, reader{r, es, ix})
	}
	if len(opened) == 0 {
		t.Fatal("no actual protected pack source")
	}
	type segmentRoute struct {
		path string
		view *mendView
		off  int64
		n    uint32
		v2   bool
		hdr  []byte
	}
	routes := map[[8]byte][]segmentRoute{}
	var segmentBytes, headerBytes int64
	var count int
	for i := range m.ents {
		ent := &m.ents[i]
		_, v2, ok := parseSegName(filepath.Base(ent.path))
		if !ok || ent.kind != protEntFile || !strings.HasPrefix(ent.path, segDirName+"/") {
			continue
		}
		if ent.covered() != ent.size {
			t.Fatal("not an exact captured segment prefix")
		}
		v := &mendView{size: ent.size, src: m}
		var pos int64
		for _, row := range ent.rows {
			v.patch = append(v.patch, mendPatch{off: pos, n: row.n, row: row})
			pos += row.n
		}
		var hdr [packHeaderSize]byte
		_, e := v.ReadAt(hdr[:], 0)
		must(e)
		expected := canonicalPackHeader
		if v2 {
			expected = canonicalPackHeaderV2
		}
		if hdr != expected {
			t.Fatal("captured segment header")
		}
		rh := packRecHdr(v2)
		for pos := int64(packHeaderSize); pos < ent.size; {
			if ent.size-pos < rh {
				t.Fatal("incomplete captured header")
			}
			h := make([]byte, int(rh))
			_, e := v.ReadAt(h, pos)
			must(e)
			var stored, logical uint32
			var codec byte
			if v2 {
				logical = getU24(h[8:11])
				stored = getU24(h[11:14])
				codec = h[14]
				if h[15] != 0 {
					t.Fatal("reserved bytes")
				}
			} else {
				logical = binary.LittleEndian.Uint32(h[32:36])
				stored = binary.LittleEndian.Uint32(h[36:40])
				codec = h[40]
				if h[41]|h[42]|h[43] != 0 {
					t.Fatal("reserved bytes")
				}
			}
			if codec != packCodecRaw || logical != stored || logical > maxPackedChunkBytes || int64(stored) > ent.size-pos-rh {
				t.Fatal("captured raw record geometry")
			}
			var anchor [8]byte
			copy(anchor[:], h[:8])
			routes[anchor] = append(routes[anchor], segmentRoute{ent.path, v, pos + rh, stored, v2, h})
			count++
			headerBytes += rh
			pos += rh + int64(stored)
		}
		segmentBytes += ent.size
	}
	if count == 0 {
		t.Fatal("actual captured segments not exercised")
	}
	// An independently fresh generation reader scans every segment byte using
	// the unchanged native verified prefix reader: compare route headers and
	// offsets to the real full digest dictionary, not just desired positives.
	oracle, e := openMendSource(pl)
	must(e)
	defer oracle.r.close()
	var scanned int
	for i := range oracle.ents {
		ent := &oracle.ents[i]
		_, v2, ok := parseSegName(filepath.Base(ent.path))
		if !ok || ent.kind != protEntFile || !strings.HasPrefix(ent.path, segDirName+"/") {
			continue
		}
		v := &mendView{size: ent.size, src: oracle}
		var pos int64
		for _, row := range ent.rows {
			v.patch = append(v.patch, mendPatch{off: pos, n: row.n, row: row})
			pos += row.n
		}
		sc := segScan{size: ent.size}
		must(scanSegmentRecords(v, v2, &sc))
		if sc.badHdr || sc.valid != ent.size {
			t.Fatal("full native captured segment proof")
		}
		for _, row := range sc.entries {
			var anchor [8]byte
			copy(anchor[:], row.sha[:8])
			found := false
			for _, route := range routes[anchor] {
				if route.path == ent.path && route.off == int64(row.off) && route.n == row.logical && route.v2 == v2 && packRecordHeaderOK(route.hdr, row) {
					found = true
					break
				}
			}
			if !found {
				t.Fatal("header route omitted verified native record")
			}
			scanned++
		}
	}
	if scanned != count {
		t.Fatal("native record count mismatch")
	}
	var oracleHelper int64
	for _, r := range oracle.r.open {
		oracleHelper += r.read
	}
	t.Logf("segmentRoutes records=%d logicalSegmentBytes=%d headerBytes=%d fullNativeIndependentHelper=%d", count, segmentBytes, headerBytes, oracleHelper)
	seen := map[[32]byte]int64{}
	var body int64
	var segmentGets, looseGets, packGets int
	put := func(sum [32]byte, n int64, b []byte) []byte {
		if int64(len(b)) != n || sha256.Sum256(b) != sum {
			t.Fatal("actual selected native content proof")
		}
		hexsum := hex.EncodeToString(sum[:])
		path := filepath.Join(scratch, "chunks", hexsum[:2], hexsum[2:4], hexsum)
		must(os.MkdirAll(filepath.Dir(path), 0700))
		must(os.WriteFile(path, b, 0600))
		if old, ok := seen[sum]; ok && old != n {
			t.Fatal("contradictory length")
		}
		if _, ok := seen[sum]; !ok {
			seen[sum] = n
			body += n
		}
		return b
	}
	get := func(sum [32]byte, n int64) []byte {
		hexsum := hex.EncodeToString(sum[:])
		rel := "chunks/" + hexsum[:2] + "/" + hexsum[2:4] + "/" + hexsum
		if ent := m.at(rel); ent != nil && ent.size == n {
			b, e := m.bytes(ent)
			if e == nil && sha256.Sum256(b) == sum {
				looseGets++
				return put(sum, n, b)
			}
		}
		for _, p := range opened {
			row, ok := p.index[sum]
			if !ok {
				continue
			}
			wire := make([]byte, row.stored)
			_, e := p.r.ReadAt(wire, int64(row.off))
			if e != nil {
				continue
			}
			b, e := decodePackPayloadD(row.codec, wire, row.logical, row.sha, nil, fileDictFunc(p.r, p.es), true)
			if e != nil || int64(len(b)) != n || sha256.Sum256(b) != sum {
				continue
			}
			packGets++
			return put(sum, n, b)
		}
		var anchor [8]byte
		copy(anchor[:], sum[:8])
		for _, route := range routes[anchor] {
			if int64(route.n) != n {
				continue
			}
			b := make([]byte, route.n)
			_, e := route.view.ReadAt(b, route.off)
			if e != nil || sha256.Sum256(b) != sum {
				continue
			}
			entry := packEntry{sha: sum, logical: route.n, stored: route.n, codec: packCodecRaw, v2: route.v2}
			if !packRecordHeaderOK(route.hdr, entry) {
				continue
			}
			segmentGets++
			return put(sum, n, b)
		}
		t.Fatalf("actual protected owner closure missing %x (%d bytes)", sum, n)
		return nil
	}
	visited := map[[32]byte]bool{}
	var node func(volRef)
	node = func(ref volRef) {
		if visited[ref.sum] {
			if seen[ref.sum] != int64(ref.n) {
				t.Fatal("node length differs")
			}
			return
		}
		visited[ref.sum] = true
		b := get(ref.sum, int64(ref.n))
		x, e := ftTreeMap.parse(b, ref.level)
		must(e)
		if ref.level != 0 && ref.level != volRunLevel {
			for _, child := range x.kids {
				node(child)
			}
			return
		}
		for i, v := range x.vals {
			k := x.keys[i]
			if len(v) == 0 || k[8] != ftKindExtent || v[0] == ftInline {
				continue
			}
			ext, e := ftDecodeExtent(k, v)
			must(e)
			ext.chunks(func(sum [32]byte, n int64) {
				if old, ok := seen[sum]; ok {
					if old != n {
						t.Fatal("extent length differs")
					}
					return
				}
				get(sum, n)
			})
		}
	}
	for _, r := range roots {
		for _, ref := range r.refs() {
			node(ref)
		}
	}
	var helper int64
	for _, p := range opened {
		helper += p.r.read
	}
	if segmentGets == 0 {
		t.Fatal("actual ordinary owner segment source not exercised")
	}
	t.Logf("selectedOwnerSources segment=%d loose=%d pack=%d", segmentGets, looseGets, packGets)
	return len(seen), body, helper
}
