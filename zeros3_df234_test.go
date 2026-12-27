package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df234Media writes an archive of x's roots and its K+M media; the store is then removed, so the media alone remain.
func df234Media(t *testing.T, x *df158Set, k, m int) (archive string, media []string, st MediaStats) {
	t.Helper()
	archive, _ = x.write(t, "a.tar", x.s, nil, nil, archLZMA)
	var dirs []string
	for i := range k + m {
		d := filepath.Join(x.dir, fmt.Sprintf("medium%d", i))
		mustOK(t, os.Mkdir(d, 0o755))
		dirs = append(dirs, d)
	}
	st, err := writeMedia(archive, k, m, dirs, "test set")
	if err != nil || len(st.Media) != k+m || st.Bootstrap == 0 || st.Bootstrap >= st.ArchiveBytes {
		t.Fatalf("%+v: %v", st, err)
	}
	return archive, st.Media, st
}

// df234Big adds a bucket of incompressible objects and its snapshot, whose content fills blocks of its own.
func df234Big(t *testing.T, x *df158Set) string {
	t.Helper()
	mustOK(t, x.s.CreateBucket("big"))
	objs := map[string]string{}
	for i := range 3 {
		b := df156Noise(uint64(234+i), 6<<20)
		_, err := x.s.PutObject("big", fmt.Sprintf("o%d", i), b, "", nil)
		mustOK(t, err)
		objs[fmt.Sprintf("o%d", i)] = string(b)
	}
	id := df140Snap(t, x.s, "big")
	x.snaps, x.objs[id] = append(x.snaps, id), objs
	var err error
	_, x.frame[id], err = x.s.readSnapshotFrame(id)
	mustOK(t, err)
	return id
}

// df234Root is the root of x that a test recalls, with the media its content is on.
func df234Root(t *testing.T, st MediaStats, kind string) (archiveRoot, []int) {
	t.Helper()
	for _, r := range st.Roots {
		if r.Kind == kind && len(r.Media) > 0 && len(r.Media) < st.K {
			return archiveRoot{Kind: r.Kind, ID: r.ID, Generation: r.Generation}, r.Media
		}
	}
	for _, r := range st.Roots {
		if r.Kind == kind && len(r.Media) > 0 {
			return archiveRoot{Kind: r.Kind, ID: r.ID, Generation: r.Generation}, r.Media
		}
	}
	t.Fatalf("no %s root with content: %+v", kind, st.Roots)
	return archiveRoot{}, nil
}

// TestDF234Media: an archive's K+M media, its store gone: all of them, any K, and every one alone (catalog, plan and what
// is on it), with an explicit refusal naming the media for what is not; the file again from any K; pieces for older readers.
func TestDF234Media(t *testing.T) {
	x := df158Make(t, 0)
	archive, media, st := df234Media(t, x, 4, 2)
	mustOK(t, x.s.Close())
	mustOK(t, os.RemoveAll(filepath.Join(x.dir, "store")))
	want, err := os.ReadFile(archive)
	mustOK(t, err)
	id := sha256.Sum256(want)

	x.same(t, "all media", df158Open(t, media...))
	for a := range 6 {
		for b := range a {
			left := slices.Clone(media)
			left = slices.Delete(left, a, a+1)
			left = slices.Delete(left, b, b+1)
			x.same(t, fmt.Sprintf("without media %d and %d", a, b), df158Open(t, left...))
		}
	}
	vst, err := verifyArchives(media[1:5])
	if err != nil || len(vst) != 1 || vst[0].ID != st.Archive {
		t.Fatalf("verify from media 1 to 4: %+v %v", vst, err)
	}

	// One medium alone: every root is listed, every plan made; content on it is read, other content refused by name.
	for j, mname := range media {
		s := df158Open(t, mname)
		roots, err := s.archiveRoots()
		if err != nil || len(roots) != len(st.Roots) {
			t.Fatalf("medium %d alone: %d roots: %v", j, len(roots), err)
		}
		for _, r := range st.Roots {
			root := archiveRoot{Kind: r.Kind, ID: r.ID, Generation: r.Generation}
			if _, err := mediaNeed(s, []archiveRoot{root}); err != nil {
				t.Fatalf("medium %d alone: plan of %s %s: %v", j, r.Kind, r.ID, err)
			}
			if r.Kind != "volume" || len(r.Media) == 0 {
				continue
			}
			_, _, err := s.VolumeDigest(r.ID, r.Generation)
			on := slices.Equal(r.Media, []int{j})
			if on && err != nil || !on && (err == nil || !errors.Is(err, errMediaMissing) && !strings.Contains(err.Error(), "is not among the files")) {
				t.Fatalf("medium %d alone: volume generation %d on media %v: %v", j, r.Generation, r.Media, err)
			}
		}
	}

	out := filepath.Join(x.dir, "again.tar")
	rst, err := repairFromMedia([]string{media[0], media[2], media[4], media[5]}, out)
	if err != nil || rst.Rebuilt == 0 || !bytes.Equal(df141Read(t, out), want) {
		t.Fatalf("repair from media 0, 2, 4, 5: %+v %v", rst, err)
	}
	if _, err := repairFromMedia(media[:3], filepath.Join(x.dir, "short.tar")); err == nil || protExists(filepath.Join(x.dir, "short.tar")) {
		t.Fatalf("three of four needed media: %v", err)
	}

	// Older readers: the piece inside a medium is a recovery piece, and K of them are the file.
	var pieces []string
	for _, mname := range media[2:] {
		f, err := os.Open(mname)
		mustOK(t, err)
		tr := tar.NewReader(f)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			mustOK(t, err)
			if strings.HasSuffix(h.Name, protFileExt) {
				p := filepath.Join(x.dir, filepath.Base(h.Name))
				b, err := io.ReadAll(tr)
				mustOK(t, err)
				mustOK(t, os.WriteFile(p, b, 0o644))
				pieces = append(pieces, p)
			}
		}
		f.Close()
	}
	old := filepath.Join(x.dir, "old.tar")
	if _, err := recoverFile(nil, pieces, old); err != nil || sha256.Sum256(df141Read(t, old)) != id {
		t.Fatalf("pieces taken out of four media: %v", err)
	}

	// Two sets are two archives; refused: a medium given twice, one that needs a feature this build does not know.
	y := df158Make(t, 0)
	_, other, _ := df234Media(t, y, 4, 2)
	s, err := openBundles([]string{media[0], other[1]}, false)
	if err != nil || len(s.bundles.archives) != 2 {
		t.Fatalf("media of two sets: %v", err)
	}
	closeBundles(s)
	if _, err := openBundles([]string{media[0], media[0]}, false); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Fatalf("a medium twice: %v", err)
	}
	b := df141Read(t, media[1])
	at := bytes.Index(b, []byte(`"features": []`))
	if at < 0 {
		t.Fatal("no features in medium.json")
	}
	copy(b[at:], `"features": [1]`)
	bad := filepath.Join(x.dir, "bad.tar")
	mustOK(t, os.WriteFile(bad, b, 0o644))
	if _, err := openBundles([]string{bad}, false); err == nil {
		t.Fatal("a medium with an unknown feature was read")
	}
}

// TestDF234Recall: a delayed recall of one root, medium by medium, in any order, cut off and run again; a lost medium
// rebuilt for the rows the root needs; the job alone then gives the root, imports it, and nothing else.
func TestDF234Recall(t *testing.T) {
	x := df158Make(t, 0)
	big := df234Big(t, x)
	_, media, st := df234Media(t, x, 4, 2)
	mustOK(t, x.s.Close())
	mustOK(t, os.RemoveAll(filepath.Join(x.dir, "store")))
	old := recallBatch
	recallBatch = 1 << 14
	t.Cleanup(func() { recallBatch = old })

	root, on := df234Root(t, st, "volume")
	geo := mediaGeometries["tape"]
	plan, err := runRecall("", []archiveRoot{root}, nil, nil, media[:1], geo, true)
	if err != nil || plan.Status != "planned" || plan.Staged != 0 || plan.Needed == 0 {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	for _, m := range plan.Media {
		if (m.Want > 0) != slices.Contains(on, m.Medium) || m.Want > 0 && (m.Extents == 0 || m.Seconds < geo.mount) {
			t.Fatalf("plan: medium %+v, content on %v", m, on)
		}
	}

	job := filepath.Join(x.dir, "job")
	// The first run is cut off after a durable batch: what it staged counts, the rest is taken by the next run.
	first := media[on[0]]
	n := 0
	withTestHook(t, func(point string) {
		if point == hookRecallBatch {
			if n++; n == 2 {
				panic(simulatedCrash{point: point})
			}
		}
	})
	runExpectingSimulatedCrash(t, func() { runRecall(job, []archiveRoot{root}, nil, nil, []string{first}, geo, false) })
	withTestHook(t, func(string) {})
	rs, err := runRecall(job, nil, nil, nil, []string{first}, geo, false)
	if err != nil || rs.Media[on[0]].Staged != rs.Media[on[0]].Want || rs.Media[on[0]].NewBytes == 0 || rs.Media[on[0]].NewBytes >= rs.Media[on[0]].Bytes {
		t.Fatalf("after the cut: %+v %v", rs, err)
	}
	for _, j := range slices.Backward(on[1:]) { // in any order
		if rs.Status != "waiting" || !slices.Contains(rs.Waiting, j) {
			t.Fatalf("waiting: %+v", rs)
		}
		if rs, err = runRecall(job, nil, nil, nil, []string{media[j]}, geo, false); err != nil {
			t.Fatal(err)
		}
	}
	if rs.Status != "complete" || len(rs.Waiting) != 0 || rs.Staged >= st.ArchiveBytes {
		t.Fatalf("complete: %+v", rs)
	}
	if _, err := runRecall(job, []archiveRoot{root}, nil, nil, media[:1], geo, false); err == nil {
		t.Fatal("a second plan in the same job")
	}

	// The job alone: the root, an import of it, and nothing that was not recalled.
	s := df158Open(t, job)
	sum, r, err := s.VolumeDigest(root.ID, root.Generation)
	if err != nil || sum != sha256.Sum256(x.gens[root.Generation]) || r.Size != int64(len(x.gens[root.Generation])) {
		t.Fatalf("the recalled generation: %v", err)
	}
	var refused bool
	for g := range x.gens {
		if _, _, err := s.VolumeDigest(root.ID, g); err != nil {
			refused = refused || errors.Is(err, errMediaMissing) || strings.Contains(err.Error(), "is not among the files")
		}
	}
	if v, err := s.SnapshotOpenView(big); err == nil {
		for i := range v.d.Entries {
			f, err := v.open(&v.d.Entries[i])
			if err == nil {
				_, err = io.ReadAll(io.NewSectionReader(f, 0, f.Size))
			}
			refused = refused || err != nil
		}
		v.Close()
	}
	if !refused {
		t.Fatal("the job gave content it did not recall")
	}
	dst := filepath.Join(x.dir, "dst")
	res, err := importArchiveFiles(dst, []string{job}, []archiveRoot{root})
	if err != nil || len(res.Imported) == 0 {
		t.Fatalf("import from the job: %+v %v", res, err)
	}
	df158Verify(t, dst)
	is, err := OpenStore(dst)
	mustOK(t, err)
	if sum, _, err := is.VolumeDigest(root.ID, root.Generation); err != nil || sum != sha256.Sum256(x.gens[root.Generation]) {
		t.Fatalf("imported: %v", err)
	}
	mustOK(t, is.Close())

	// A snapshot whose content is on a data medium that never comes back: declared lost, rebuilt from the others.
	snap := archiveRoot{Kind: "snapshot", ID: big}
	var son []int
	for _, r := range st.Roots {
		if r.ID == big {
			son = r.Media
		}
	}
	gone := son[len(son)-1]
	lost := filepath.Join(x.dir, "lost")
	var rest []string
	for j, m := range media {
		if j != gone {
			rest = append(rest, m)
		}
	}
	rs, err = runRecall(lost, []archiveRoot{snap}, nil, nil, rest[:1], geo, false)
	if err != nil || rs.Status != "waiting" || !slices.Contains(rs.Waiting, gone) {
		t.Fatalf("before -lost: %+v %v", rs, err)
	}
	rs, err = runRecall(lost, nil, nil, []int{gone}, rest[1:], geo, false)
	if err != nil || rs.Status != "complete" || rs.Rebuilt == 0 || !rs.Media[gone].Lost {
		t.Fatalf("lost medium %d: %+v %v", gone, rs, err)
	}
	s = df158Open(t, lost)
	v, err := s.SnapshotOpenView(snap.ID)
	mustOK(t, err)
	for i := range v.d.Entries {
		f, err := v.open(&v.d.Entries[i])
		mustOK(t, err)
		b, err := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
		if w := x.objs[snap.ID][f.Key]; err != nil || string(b) != w {
			t.Fatalf("%q of the rebuilt snapshot: %v", f.Key, err)
		}
	}
	mustOK(t, v.Close())

	// A damaged staged slice is not taken: the job reads as missing there.
	js, err := os.ReadFile(filepath.Join(job, recallFile))
	mustOK(t, err)
	var rj RecallJob
	mustOK(t, json.Unmarshal(js, &rj))
	g := recoveryGeom(st.ArchiveBytes, 4, 2)
	sl := rj.Need[on[0]][0]
	lo, _ := g.span(on[0], sl)
	df141Overwrite(t, recallPath(job, "col", on[0]), lo, []byte("damage"))
	s = df158Open(t, job)
	if _, _, err := s.VolumeDigest(root.ID, root.Generation); err == nil {
		t.Fatal("a damaged staged slice was read")
	}
	_ = hex.EncodeToString
}

// TestDF234Settings: a bucket's versioning and rules travel with its history in an archive, through a merge (-from), an
// offline import and the history a running server takes; a bucket without them is archived as before older readers read it,
// and a prefix carries none.
func TestDF234Settings(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(filepath.Join(dir, "src"))
	mustOK(t, err)
	mustOK(t, s.CreateBucket("v"))
	mustOK(t, s.CreateBucket("p"))
	mustOK(t, s.KeepVersions("v"))
	for i := range 3 {
		for _, b := range []string{"v", "p"} {
			_, err := s.PutObject(b, "sub/k", []byte(fmt.Sprint("version ", i)), "", nil)
			mustOK(t, err)
		}
	}
	rules, err := parseLifecycleJSON([]byte(`{"Rules":[{"ID":"old","Status":"Enabled","Prefix":"sub/","NoncurrentVersionExpiration":{"NoncurrentDays":30}}]}`))
	mustOK(t, err)
	mustOK(t, s.SetLifecycle("v", rules))
	write := func(name, scope string) (string, archiveHeader) {
		t.Helper()
		roots, err := s.scopeRoots(scope, nil)
		mustOK(t, err)
		var b bytes.Buffer
		_, err = writeArchive(s, nil, roots, &b, archiveOptions{codec: archRaw})
		mustOK(t, err)
		name = filepath.Join(dir, name)
		mustOK(t, os.WriteFile(name, b.Bytes(), 0o644))
		v, err := openBundles([]string{name}, false)
		mustOK(t, err)
		defer closeBundles(v)
		return name, v.bundles.archives[0].hdr
	}
	history := func(h archiveHeader) archiveRoot {
		for _, r := range h.Roots {
			if r.Kind == "history" {
				return r
			}
		}
		t.Fatal("no history")
		return archiveRoot{}
	}
	va, vh := write("v.tar", "s3://v")
	if r := history(vh); !slices.Contains(vh.Features, archiveSettings) || r.Versioning == nil || *r.Versioning != versioningEnabled || r.Lifecycle == nil || *r.Lifecycle != rules.record() {
		t.Fatalf("archive of v: %v %+v", vh.Features, r)
	}
	pa, ph := write("p.tar", "s3://p")
	if r := history(ph); slices.Contains(ph.Features, archiveSettings) || r.Versioning == nil || *r.Versioning != "" || *r.Lifecycle != "" {
		t.Fatalf("archive of p: %v %+v", ph.Features, r)
	}
	_, sh := write("sub.tar", "s3://v/sub")
	if r := history(sh); slices.Contains(sh.Features, archiveSettings) || r.Versioning != nil || r.Lifecycle != nil {
		t.Fatalf("archive of a prefix: %v %+v", sh.Features, r)
	}
	mustOK(t, s.Close())

	merged := filepath.Join(dir, "merged.tar")
	_, err = createArchive("", []string{va}, nil, true, nil, nil, merged, archRaw)
	mustOK(t, err)
	df158SameFile(t, "an archive of the archive", va, merged)

	dst := filepath.Join(dir, "dst")
	res, err := importArchiveFiles(dst, []string{merged, pa}, nil)
	if err != nil || len(res.Scopes) != 2 || !res.Scopes[0].Exact || !res.Scopes[1].Exact {
		t.Fatalf("import: %+v %v", res, err)
	}
	d, err := OpenStore(dst)
	mustOK(t, err)
	if !d.keepsVersions("v") || d.keepsVersions("p") || d.lifecycles()["v"].record() != rules.record() || d.lifecycles()["p"] != nil {
		t.Fatal("the settings did not come with the archive")
	}
	mustOK(t, d.Close())

	// The history as a running server takes it (DF191's import -endpoint sends it so).
	v := df158Open(t, va)
	x, err := v.bundles.scope(history(vh).ID)
	mustOK(t, err)
	body, err := encodeHistory(x)
	mustOK(t, err)
	y, err := decodeHistory(body)
	if err != nil || y.versioning != versioningEnabled || y.lifecycle == nil || *y.lifecycle != rules.record() {
		t.Fatalf("the history sent: %v", err)
	}
	// An archive whose history says settings of another form is refused.
	b := df141Read(t, va)
	at := bytes.Index(b, []byte(`"versioning": "Enabled"`))
	if at < 0 {
		t.Fatal("no versioning in archive.json")
	}
	copy(b[at:], `"versioning": "Suspend"`)
	if _, err := os.Stat(va); err == nil {
		bad := filepath.Join(dir, "bad.tar")
		mustOK(t, os.WriteFile(bad, b, 0o644))
		if bv, err := openBundles([]string{bad}, false); err == nil {
			_, err = bv.bundles.scope(history(vh).ID)
			closeBundles(bv)
			if err == nil {
				t.Fatal("a history with Suspend was read")
			}
		}
	}
}

// TestDF234OwnerSettings: an owner's bucket keeps its versioning and rules through checkpoint, detach and attach, and
// through an archive of the owner restored into another store.
func TestDF234OwnerSettings(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, filepath.Join(dir, "s"))
	rng := rand.New(rand.NewPCG(234, 3))
	df184Owner(t, s, rng, "alpha", df150Bytes(rng, 50_000))
	mustOK(t, s.KeepVersions("alpha-docs"))
	_, err := s.PutObject("alpha-docs", "a/00", []byte("newer"), "", nil)
	mustOK(t, err)
	rules, err := parseLifecycleJSON([]byte(`{"Rules":[{"ID":"a","Status":"Enabled","Prefix":"a/","NoncurrentVersionExpiration":{"NoncurrentDays":7}}]}`))
	mustOK(t, err)
	mustOK(t, s.SetLifecycle("alpha-docs", rules))
	same := func(what string, x *Store, bucket string) {
		t.Helper()
		if !x.keepsVersions(bucket) || x.lifecycles()[bucket].record() != rules.record() || x.keepsVersions("alpha.small") || x.lifecycles()["alpha.small"] != nil {
			t.Fatalf("%s: the settings of %s are not those of alpha-docs", what, bucket)
		}
	}
	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha", DropHistory: true})
	if s.HeadBucket("alpha-docs") == nil {
		t.Fatal("still there")
	}
	df184Do(t, s, OwnerRequest{Op: "attach", Owner: "alpha", Rename: map[string]string{"alpha-docs": "papers"}})
	same("attached", s, "papers")

	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha", DropHistory: true})
	o, err := s.ownFind("alpha")
	mustOK(t, err)
	l, err := s.ownArchive(o)
	mustOK(t, err)
	var roots []archiveRoot
	for _, x := range l {
		kind, id, _ := strings.Cut(x, ":")
		mustOK(t, archiveRootFlag{kind: kind, to: &roots}.Set(id))
	}
	file := filepath.Join(dir, "alpha.tar")
	mustOK(t, writeStream(file, func(w io.Writer) error {
		_, err := writeArchive(s, nil, roots, w, archiveOptions{codec: archGzip})
		return err
	}))
	d := OpenStoreT(t, filepath.Join(dir, "d"))
	r, err := d.ownRestore(df158Open(t, file), "alpha", nil, false, false)
	if err != nil || r.State != ownerAttached {
		t.Fatalf("%+v %v", r, err)
	}
	same("restored elsewhere", d, "papers")
}

// FuzzDF234Medium: a medium with any bytes changed, cut or extended is refused, or read as no more than it proves.
func FuzzDF234Medium(f *testing.F) {
	dir := f.TempDir()
	s, err := OpenStore(filepath.Join(dir, "s"))
	if err != nil {
		f.Fatal(err)
	}
	s.CreateBucket("b")
	want := map[string]string{}
	for i := range 20 {
		b := df156Noise(uint64(i), 3000+i*997)
		s.PutObject("b", fmt.Sprint("k", i), b, "", nil)
		want[fmt.Sprint("k", i)] = string(b)
	}
	entries, err := s.captureSnapshotEntries("b", "")
	if err != nil {
		f.Fatal(err)
	}
	snapID := newUUIDv7()
	if err := s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); err != nil {
		f.Fatal(err)
	}
	roots, _ := s.archiveRoots()
	var ab bytes.Buffer
	if _, err := writeArchive(s, nil, roots, &ab, archiveOptions{codec: archRaw}); err != nil {
		f.Fatal(err)
	}
	s.Close()
	name := filepath.Join(dir, "a.tar")
	os.WriteFile(name, ab.Bytes(), 0o644)
	var dirs []string
	for i := range 3 {
		dirs = append(dirs, filepath.Join(dir, fmt.Sprint("d", i)))
		os.Mkdir(dirs[i], 0o755)
	}
	st, err := writeMedia(name, 2, 1, dirs, "")
	if err != nil {
		f.Fatal(err)
	}
	orig, _ := os.ReadFile(st.Media[0])
	f.Add(uint32(0), []byte("x"), false)
	f.Add(uint32(700), []byte(`{"format":"zeros3-medium"}`), false)
	f.Add(uint32(len(orig)-1024), []byte{1, 2, 3}, true)
	f.Fuzz(func(t *testing.T, at uint32, b []byte, cut bool) {
		m := slices.Clone(orig)
		at %= uint32(len(m))
		if cut {
			m = m[:at]
		} else {
			copy(m[at:], b)
		}
		p := filepath.Join(t.TempDir(), "m.tar")
		os.WriteFile(p, m, 0o644)
		v, err := openBundles([]string{p, st.Media[1]}, false)
		if err != nil {
			return
		}
		defer closeBundles(v)
		sv, err := v.SnapshotOpenView(snapID)
		if err != nil {
			return
		}
		defer sv.Close()
		for i := range sv.d.Entries {
			o, err := sv.open(&sv.d.Entries[i])
			if err != nil {
				continue
			}
			got, err := io.ReadAll(io.NewSectionReader(o, 0, o.Size))
			if err == nil && string(got) != want[o.Key] {
				t.Fatalf("%q read as other bytes", o.Key)
			}
		}
	})
}
