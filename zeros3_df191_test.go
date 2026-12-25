package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df191Dest is a serving store with something of its own, among it content that the archives have too.
func df191Dest(t *testing.T, maint bool) (*df181Pair, rootTransferConfig, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "dest")
	var s *Store
	var err error
	if maint {
		s = b4OpenMaint(t, dir)
	} else {
		s, err = OpenStore(dir)
		mustOK(t, err)
	}
	mustOK(t, s.CreateBucket("mine"))
	_, err = s.PutObject("mine", "k", []byte("the server's own"), "", nil)
	mustOK(t, err)
	p := df181Servers(t, s, s)
	return p, rootTransferConfig{Dest: p.cb, Workers: 4}, dir
}

func df191Files(t *testing.T, names ...string) *Store {
	t.Helper()
	from, err := openBundles(names, false)
	mustOK(t, err)
	t.Cleanup(func() { closeBundles(from) })
	return from
}

// df191Mixed is a store with a scope that has every kind of history, snapshots, a volume and a tree of two generations each.
func df191Mixed(t *testing.T) (*df187Set, *df163Set, string) {
	x := df187New(t)
	x.put("team/early", "for the snapshot", "")
	_, err := df187Snap(x.s, "own", "team")
	mustOK(t, err)
	x.fill()
	_, err = df187Snap(x.s, "own", "team/many")
	mustOK(t, err)
	y := df163Make(t, x.s, x.rng)
	roots, err := x.s.archiveSelect(true, nil, []string{"s3://own/team"})
	mustOK(t, err)
	var b bytes.Buffer
	_, err = writeArchive(x.s, nil, roots, &b, archiveOptions{codec: archLZMA})
	mustOK(t, err)
	name := filepath.Join(x.dir, "all.tar")
	mustOK(t, os.WriteFile(name, b.Bytes(), 0o644))
	return x, y, name
}

// TestDF191Restore: what a serving store has after a restore is what an import with the server stopped makes of the
// same file, bit by bit where it can be compared: IDs, versions, times, descriptors, commitments, and the archive of
// it. The source is gone. A second restore sends nothing; content that the server has for another reason is not sent.
func TestDF191Restore(t *testing.T) {
	x, y, name := df191Mixed(t)
	want := df187State1(t, x.s, "team")
	mustOK(t, x.s.Close())
	mustOK(t, os.RemoveAll(filepath.Join(x.dir, "store")))

	p, cfg, dir := df191Dest(t, false)
	big := x.x.cur["team/big"]
	_, err := p.b.PutObject("mine", "copy", []byte(big), "", nil)
	mustOK(t, err)
	from := df191Files(t, name)
	res, err := restoreRoots(cfg, from, nil)
	mustOK(t, err)
	if len(res.Scopes) != 1 || !res.Scopes[0].Exact || res.Scopes[0].State != want || len(res.Present) != 0 || res.Chunks == 0 {
		t.Fatalf("%+v", res)
	}
	x.same("restored", p.b)
	y.s = p.b
	offline := filepath.Join(x.dir, "offline")
	off, err := importArchiveFiles(offline, []string{name}, nil)
	mustOK(t, err)
	if len(off.Imported) != len(res.Imported) || off.Scopes[0] != res.Scopes[0] {
		t.Fatalf("stopped %+v\nserving %+v", off, res)
	}
	if off.LogicalBytes-res.Bytes < int64(len(big))*9/10 {
		t.Fatalf("%d of %d bytes sent: content the server had was sent again", res.Bytes, off.LogicalBytes)
	}
	o, err := OpenStore(offline)
	mustOK(t, err)
	var both [2]bytes.Buffer
	for i, s := range []*Store{o, p.b} {
		roots, err := s.archiveSelect(true, nil, nil)
		mustOK(t, err)
		_, err = writeArchive(s, nil, roots, &both[i], archiveOptions{codec: archRaw})
		mustOK(t, err)
	}
	mustOK(t, o.Close())
	if !bytes.Equal(both[0].Bytes(), both[1].Bytes()) {
		t.Fatal("the two imports do not hold the same roots")
	}
	again, err := restoreRoots(cfg, from, nil)
	mustOK(t, err)
	if len(again.Imported) != 0 || again.Bytes != 0 || again.Manifests != 0 || len(again.Present) != len(res.Imported) || !again.Scopes[0].Exact {
		t.Fatalf("%+v", again)
	}
	if n := p.b.scopeHolds.Load(); n != 0 {
		t.Fatalf("%d holds are left", n)
	}
	if got, err := df191Read(p.b, "mine", "k"); err != nil || got != "the server's own" {
		t.Fatalf("%q %v", got, err)
	}
	mustOK(t, p.b.Close())
	df158Verify(t, dir)
	s, err := OpenStore(dir)
	mustOK(t, err)
	x.same("opened again", s)
	mustOK(t, s.Close())
}

// df191Read is an object of the store as clients read it.
func df191Read(s *Store, bucket, key string) (string, error) {
	_, b, err := s.GetObject(bucket, key)
	return string(b), err
}

// df191Set changes a package variable for one test.
func df191Set[T any](t *testing.T, at *T, v T) {
	old := *at
	*at = v
	t.Cleanup(func() { *at = old })
}

// TestDF191Bundles: bundles go the same way, a delta with its base, also in pieces of a few bytes; volumes and trees
// continue the server's head and nothing else.
func TestDF191Bundles(t *testing.T) {
	df191Set(t, &snapManifestBatch, 700)
	df191Set(t, &rootMissingMax, 3)
	src, err := OpenStore(filepath.Join(t.TempDir(), "src"))
	mustOK(t, err)
	defer src.Close()
	rng := rand.New(rand.NewPCG(191, 2))
	x := df163Make(t, src, rng)
	one := x.src[slices.IndexFunc(x.src, func(s ComposeSource) bool { return s.Snapshot != "" })].Snapshot
	two := df140Snap(t, src, "b")
	dir := t.TempDir()
	full, delta := filepath.Join(dir, "one.zs3b"), filepath.Join(dir, "two.zs3d")
	write := func(name string, fn func(io.Writer) error) {
		f, err := os.Create(name)
		mustOK(t, err)
		mustOK(t, fn(f))
		mustOK(t, f.Close())
	}
	write(full, func(w io.Writer) error { _, err := src.exportBundle(one, w, true); return err })
	write(delta, func(w io.Writer) error { _, err := src.exportDelta(one, two, w, true); return err })
	p, cfg, dest := df191Dest(t, false)
	res, err := restoreFiles(cfg, []string{delta, full})
	mustOK(t, err)
	if len(res.Imported) != 2 {
		t.Fatalf("%+v", res)
	}
	df181Same(t, src, p.b, one)
	df181Same(t, src, p.b, two)

	var vol, tree string
	for _, s := range x.src {
		vol, tree = vol+s.Volume, s.Tree
	}
	if tree == "" {
		t.Fatal("no tree in the fixture")
	}
	arch := func(name string, roots ...archiveRoot) string {
		name = filepath.Join(dir, name)
		write(name, func(w io.Writer) error {
			_, err := writeArchive(src, nil, roots, w, archiveOptions{codec: archGzip})
			return err
		})
		return name
	}
	gens, err := src.VolumeGenerations(vol)
	mustOK(t, err)
	slices.Sort(gens)
	first := arch("first.tar", archiveRoot{Kind: "volume", ID: vol, Generation: gens[0]}, archiveRoot{Kind: "tree", ID: tree, Generation: 1})
	last := arch("last.tar", archiveRoot{Kind: "volume", ID: vol, Generation: gens[len(gens)-1]})
	both := arch("both.tar", archiveRoot{Kind: "volume", ID: vol, Generation: gens[0]}, archiveRoot{Kind: "volume", ID: vol, Generation: gens[len(gens)-1]})
	_, err = restoreFiles(cfg, []string{first})
	mustOK(t, err)
	if _, err = restoreFiles(cfg, []string{last}); err == nil { // the head there is not among the files
		t.Fatal("a gap was filled")
	}
	w, err := p.b.VolumeOpenWriter(vol, 0)
	mustOK(t, err)
	if _, err = restoreFiles(cfg, []string{both}); err == nil || !strings.Contains(err.Error(), "VolumeBusy") {
		t.Fatalf("a volume in use: %v", err)
	}
	mustOK(t, w.Close())
	res, err = restoreFiles(cfg, []string{both})
	mustOK(t, err)
	if len(res.Imported) != 1 || len(res.Present) != 1 {
		t.Fatalf("%+v", res)
	}
	a, err := src.VolumeRootAt(vol, 0)
	mustOK(t, err)
	b, err := p.b.VolumeRootAt(vol, 0)
	mustOK(t, err)
	if a.commit != b.commit {
		t.Fatal("another volume")
	}
	for i, s := range []*Store{src, p.b} { // both go on from there
		w, err := s.VolumeOpenWriter(vol, 0)
		mustOK(t, err)
		_, err = w.WriteAt([]byte{byte(i + 1)}, 0)
		mustOK(t, err)
		a, err = w.Commit()
		mustOK(t, err)
		mustOK(t, w.Close())
	}
	if _, err := restoreFiles(cfg, []string{arch("parted.tar", archiveRoot{Kind: "volume", ID: vol, Generation: a.Gen})}); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("another generation of the same number: %v", err)
	}
	mustOK(t, p.b.Close())
	df158Verify(t, dest)
}

// TestDF191Refused: whatever else the scope holds, or a server that does not know histories, ends the restore before
// anything is sent or changed.
func TestDF191Refused(t *testing.T) {
	x := df187New(t)
	x.fill()
	name, _ := x.archive("a.tar", x.s, nil, "s3://own/team")
	mustOK(t, x.s.Close())
	p, cfg, _ := df191Dest(t, false)
	mustOK(t, p.b.CreateBucket("own"))
	state := func() string { return df187State1(t, p.b, "") }
	try := func(what, says string) {
		t.Helper()
		was, block := state(), p.block
		p.block = func(r *http.Request) bool {
			if strings.HasPrefix(r.URL.Path, zeros3BulkPathPrefix) || r.URL.Path == zeros3RootSnapPath && r.Method == http.MethodPost {
				t.Errorf("%s: %s was asked for content", what, r.URL.Path)
			}
			return block != nil && block(r)
		}
		_, err := restoreFiles(cfg, []string{name})
		p.block = block
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Fatalf("%s: %v", what, err)
		}
		if state() != was {
			t.Fatalf("%s: the scope changed", what)
		}
	}
	put := func(k string) {
		_, err := p.b.PutObject("own", k, []byte("theirs"), "", nil)
		mustOK(t, err)
	}
	put("team/extra")
	try("a key of others", "ScopeConflict")
	mustOK(t, p.b.DeleteObject("own", "team/extra"))
	try("a version of others", "ScopeConflict")
	zero := 0
	pr, err := p.b.PlanHistoryPrune(historyPruneOptions{Bucket: "own", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, p.b.ApplyHistoryPrune(&pr))
	up, err := p.b.CreateMultipartUpload("own", "team/up", "", nil)
	mustOK(t, err)
	try("an upload", "multipart upload in progress")
	mustOK(t, p.b.AbortMultipartUpload("own", "team/up", up))
	p.block = func(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, zeros3RootHistoryPath) }
	try("no answer", "destination")
	p.block = nil
	put("teams/beside")
	res, err := restoreFiles(cfg, []string{name}, "s3://own/team")
	mustOK(t, err)
	if !res.Scopes[0].Exact {
		t.Fatalf("%+v", res)
	}

	// Whoever offers a history has its manifests, of the size the rows say, in the order and form of a store.
	good, err := p.b.scopeNow("own", "team")
	mustOK(t, err)
	good.id = newUUIDv7()
	body, err := encodeHistory(good)
	mustOK(t, err)
	if y, err := decodeHistory(body); err != nil || y.state != good.state {
		t.Fatalf("%v", err)
	}
	for what, change := range map[string]func(*scopeState){
		"order":     func(y *scopeState) { slices.Reverse(y.d.Entries) },
		"twice":     func(y *scopeState) { y.d.Entries = append(y.d.Entries, y.d.Entries[len(y.d.Entries)-1]) },
		"outside":   func(y *scopeState) { y.d.Entries[0].Key = "elsewhere/a" },
		"size":      func(y *scopeState) { y.rows[0].Size = -1 },
		"digest":    func(y *scopeState) { y.rows[0].ManifestSHA256 = "x" },
		"reason":    func(y *scopeState) { y.rows[0].Reason = "lost" },
		"version":   func(y *scopeState) { y.rows[1].Key, y.rows[1].VersionID = y.rows[0].Key, y.rows[0].VersionID },
		"bucket":    func(y *scopeState) { y.bucket = "" },
		"prefix":    func(y *scopeState) { y.prefix = "team/" },
		"id":        func(y *scopeState) { y.id = "../x" },
		"wrong sum": nil,
	} {
		y := *good
		y.rows, y.d.Entries = slices.Clone(good.rows), slices.Clone(good.d.Entries)
		if change != nil {
			change(&y)
			y.state = y.digest()
		} else {
			y.state = strings.Repeat("0", 64)
		}
		b, err := encodeHistory(&y)
		mustOK(t, err)
		if _, err := decodeHistory(b); !errors.Is(err, errVolumeArgument) {
			t.Errorf("%s: %v", what, err)
		}
	}
	// A manifest that is there without its content is asked for, and nothing is published.
	bare, err := OpenStore(filepath.Join(t.TempDir(), "bare"))
	mustOK(t, err)
	defer bare.Close()
	im := bare.newBundleImporter()
	defer im.close()
	refs, err := bundleManifestRefs(good.d)
	mustOK(t, err)
	for _, r := range refs {
		data, _, err := p.b.readBundleManifest(r)
		mustOK(t, err)
		mustOK(t, im.manifest(r.uuid, data))
	}
	mustOK(t, im.settle())
	only := *good
	only.rows = nil
	only.state = only.digest()
	if o, err := bare.HistoryImport(t.Context(), &only, false); err != nil || o.Status != "manifests" || len(o.Manifests) < len(refs)-1 || bare.HeadBucket("own") == nil {
		t.Fatalf("%v %s, %d of %d manifests", err, o.Status, len(o.Manifests), len(refs))
	}

	y := *good
	y.bucket, y.d.Entries = "new", slices.Clone(good.d.Entries)
	y.d.Entries[0].Size++
	y.rows = nil
	y.state = y.digest()
	if _, err := p.b.HistoryImport(t.Context(), &y, false); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a size that is not the manifest's: %v", err)
	}
	if p.b.HeadBucket("new") == nil {
		t.Fatal("a refused history left a bucket")
	}
}

// TestDF191Closed: while a scope is committed other writers of it are told to come back, all others go on, and readers
// see each key as it was or as it will be, with a chain of versions longer than a group of commits.
func TestDF191Closed(t *testing.T) {
	df191Set(t, &scopeBatch, 3)
	x := df187New(t)
	x.fill()
	for i := range 9 {
		x.put("team/chain", fmt.Sprint("state ", i), "")
	}
	x.note()
	name, _ := x.archive("a.tar", x.s, nil, "s3://own/team")
	mustOK(t, x.s.Close())
	p, cfg, dir := df191Dest(t, false)
	s := p.b
	put := func(k string) error { _, err := s.PutObject("own", k, []byte("new"), "", nil); return err }
	look := func() {
		for k, want := range map[string]string{"team/chain": "state 8", "team/back": "third", "team/a": "one"} {
			b, err := df191Read(s, "own", k)
			if err == nil && b != want || err != nil && !errors.Is(err, errNoSuchKey) && !errors.Is(err, errNoSuchBucket) {
				t.Errorf("%s was seen as %q: %v", k, b, err)
			}
		}
	}
	fenced, groups := 0, 0
	withTestHook(t, func(point string) {
		switch point {
		case hookScopeBatch:
			groups++
			for k, refused := range map[string]bool{"team/a": true, "team/new": true, "teams": false, "a": false} {
				if err := put(k); errors.Is(err, errSlowDown) != refused || !refused && err != nil {
					t.Errorf("a write of %s: %v", k, err)
				}
			}
			if err := s.DeleteObject("own", "team/a"); !errors.Is(err, errSlowDown) {
				t.Errorf("a delete: %v", err)
			}
			if _, err := s.CreateMultipartUpload("own", "team/up", "", nil); !errors.Is(err, errSlowDown) {
				t.Errorf("an upload: %v", err)
			}
			if _, err := s.closeScope("own", ""); !errors.Is(err, errSlowDown) {
				t.Errorf("a restore of the whole bucket: %v", err)
			}
			look()
		case hookRestoreFenced:
			fenced++
		}
	})
	res, err := restoreFiles(cfg, []string{name})
	mustOK(t, err)
	testHook = nil
	if !res.Scopes[0].Exact || fenced != 1 || groups < 5 {
		t.Fatalf("%+v, closed %d times, %d groups", res, fenced, groups)
	}
	x.same("restored", s)
	mustOK(t, put("team/a"))
	mustOK(t, s.Close())
	df158Verify(t, dir)
}

// TestDF191Cut: a client that goes away at any request, or a server that dies between two groups of commits, leaves
// whole keys with all their versions; the same command adds the rest and sends no content twice.
func TestDF191Cut(t *testing.T) {
	df191Set(t, &scopeBatch, 5)
	df191Set(t, &snapManifestBatch, 4000)
	x, _, name := df191Mixed(t)
	mustOK(t, x.s.Close())
	p, cfg, _ := df191Dest(t, false)
	var bytes int64
	for n := 1; ; n++ {
		if n > 400 {
			t.Fatal("it does not end")
		}
		var mu sync.Mutex
		left := 3 * n
		p.block = func(r *http.Request) bool {
			mu.Lock()
			defer mu.Unlock()
			left--
			return left < 0 && r.Method != http.MethodDelete
		}
		res, err := restoreFiles(cfg, []string{name})
		bytes += res.Bytes
		if err == nil {
			if n < 4 || !res.Scopes[0].Exact {
				t.Fatalf("after %d: %+v", n, res)
			}
			break
		}
		if p.b.HeadBucket("own") == nil {
			t.Fatal("a part of the scope is there") // its commits are one request
		}
	}
	x.same("after cuts", p.b)
	p, cfg, _ = df191Dest(t, false)
	whole, err := restoreFiles(cfg, []string{name})
	mustOK(t, err)
	if bytes > whole.Bytes*11/10 {
		t.Fatalf("%d bytes sent in all, %d at once", bytes, whole.Bytes)
	}

	for stop := 1; stop <= 3; stop += 2 {
		p, cfg, dir := df191Dest(t, false)
		n := 0
		withTestHook(t, func(point string) {
			if point == hookScopeBatch {
				if n++; n >= stop { // the client asks again, and is cut again
					panic("cut")
				}
			}
		})
		if _, err := restoreFiles(cfg, []string{name}); err == nil {
			t.Fatal("it went through")
		}
		testHook = nil
		s, err := OpenStore(df191Copy(t, dir))
		mustOK(t, err)
		l, err := s.captureSnapshotEntries("own", "")
		mustOK(t, err)
		for _, e := range l {
			b, err := df191Read(s, "own", e.Key)
			mustOK(t, err)
			v, _, err := s.ListVersions("own", e.Key)
			mustOK(t, err)
			if b != x.x.cur[e.Key] || len(v) != len(x.x.rows[e.Key]) {
				t.Fatalf("%s is half there", e.Key)
			}
		}
		q := df181Servers(t, s, s)
		if len(l) == 0 || len(l) == len(x.x.cur) {
			t.Fatalf("%d objects at the cut", len(l))
		}
		res, err := restoreFiles(rootTransferConfig{Dest: q.cb, Workers: 2}, []string{name})
		mustOK(t, err)
		if res.Bytes != 0 || !res.Scopes[0].Exact {
			t.Fatalf("%+v", res)
		}
		x.same("after a crash", s)
		mustOK(t, s.Close())
		mustOK(t, p.b.Close())
	}
}

func df191Copy(t *testing.T, dir string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), "copy")
	mustOK(t, os.CopyFS(to, os.DirFS(dir)))
	return to
}

// TestDF191Collected: passes run all the time, deleting whatever nothing names. They wait for a restore that lives; what
// one that died had sent is collected, and sent again.
func TestDF191Collected(t *testing.T) {
	x, _, name := df191Mixed(t)
	mustOK(t, x.s.Close())
	p, cfg, dir := df191Dest(t, true)
	pass := func() MaintReport {
		t.Helper()
		p.b.sealSegments()
		time.Sleep(5 * time.Millisecond)
		rep, err := p.b.maintainOnline(context.Background(), b4Opts())
		mustOK(t, err)
		return rep
	}
	var whole int64
	withTestHook(t, func(point string) {
		if point == hookRestoreSent {
			if rep := pass(); rep.Deferred == "" {
				t.Errorf("a pass ran while roots were being restored: %+v", rep)
			}
			panic("client dies")
		}
	})
	func() {
		defer func() { recover() }()
		restoreFiles(cfg, []string{name})
		t.Error("it went on")
	}()
	testHook = nil
	for range 3 {
		pass() // the panic gave the hold back
	}
	res, err := restoreFiles(cfg, []string{name})
	mustOK(t, err)
	whole = res.Bytes
	x.same("restored", p.b)

	// Without a hold every pass takes away what no root names yet. The restore is slower, not wrong.
	q, cfg, dir2 := df191Dest(t, true)
	p.b, q = q.b, p
	withTestHook(t, func(point string) {
		if point == hookRestoreSent {
			testHook = nil
			p.b.scopeHolds.Store(0)
			for range 3 {
				pass()
			}
		}
	})
	res, err = restoreFiles(cfg, []string{name})
	mustOK(t, err)
	if res.Bytes <= whole {
		t.Fatalf("%d bytes sent, %d without passes: nothing was collected, the test shows nothing", res.Bytes, whole)
	}
	x.same("restored among passes", p.b)
	mustOK(t, p.b.Close())
	df158Verify(t, dir2)
	_ = dir
}

// TestDF191Budgets: a restore that does not fit is refused before the first commit, by every limit; one that fits by
// its unique bytes is not refused for the sum of its versions, and the account afterwards is what a new count gives.
func TestDF191Budgets(t *testing.T) {
	x := df187New(t)
	big := string(df158Noise(x.rng, 500_000))
	for i := range 6 {
		x.put("team/doc", big+fmt.Sprint("version ", i), "")
	}
	x.put("team/small", "s", "")
	x.put("team/gone", "g", "")
	x.del("team/gone")
	x.note()
	name, _ := x.archive("a.tar", x.s, nil, "s3://own/team")
	mustOK(t, x.s.Close())
	for limit, fits := range map[string]bool{
		`"max_objects": 1`: false, `"max_objects": 2`: true,
		`"max_bytes": 500009`: false, `"max_bytes": 500010`: true,
		`"max_retained_bytes": 3000000`: false, `"max_retained_bytes": 3000056`: true,
		`"max_unique_bytes": 400000`: false, `"max_unique_bytes": 1500000`: true,
	} {
		s, srv, signer := df186Store(t, `{"name": "team", "members": ["own/team"], `+limit+`}, {"name": "rest", "members": ["*"], "max_bytes": 0}`)
		_ = srv
		p := df181Servers(t, s, s)
		_ = signer
		res, err := restoreFiles(rootTransferConfig{Dest: p.cb, Workers: 2}, []string{name})
		if (err == nil) != fits {
			t.Fatalf("%s: %v", limit, err)
		}
		if !fits {
			if !strings.Contains(err.Error(), "QuotaExceeded") || s.HeadBucket("own") == nil {
				t.Fatalf("%s: %v; the bucket is there: %v", limit, err, s.HeadBucket("own") == nil)
			}
		} else if !res.Scopes[0].Exact {
			t.Fatalf("%s: %+v", limit, res)
		}
		used, held := df186Use(s, "team")
		want := df186Count(t, s, func(bucket, key string) bool { return bucket == "own" && strings.HasPrefix(key, "team") })
		used[budUnique], want[budUnique] = 0, 0
		if held != (budgetVec{}) || used != want {
			t.Fatalf("%s: held %v, account %v, namespace %v", limit, held, used, want)
		}
	}
}

// FuzzDF191History: any body is refused or gives a history that is written back with the same state.
func FuzzDF191History(f *testing.F) {
	id := "0198c0de-0000-7000-8000-000000000001"
	x := &scopeState{id: id, bucket: "b", prefix: "p"}
	e := snapshotEntryV1{"p/k", id, strings.Repeat("ab", 32), 3, "e", "text/plain"}
	x.rows = []scopeRow{{e, id, time.Unix(1, 0).UTC(), historyReasonOverwritten}}
	x.d.Entries = []snapshotEntryV1{e}
	x.state = x.digest()
	b, err := encodeHistory(x)
	if err != nil {
		f.Fatal(err)
	}
	z, _ := gzip.NewReader(bytes.NewReader(b))
	text, _ := io.ReadAll(z)
	f.Add(text)
	f.Fuzz(func(t *testing.T, text []byte) {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		w.Write(text)
		w.Close()
		x, err := decodeHistory(b.Bytes())
		if err != nil {
			return
		}
		again, err := encodeHistory(x)
		mustOK(t, err)
		if y, err := decodeHistory(again); err != nil || y.state != x.state {
			t.Fatalf("%v", err)
		}
	})
}

// TestDF191Owner: an owner that was deleted comes back whole into the store it came from while a neighbour goes on, and
// goes to another serving store under other bucket names, also after a cut between its buckets.
func TestDF191Owner(t *testing.T) {
	rng := rand.New(rand.NewPCG(191, 5))
	dir := filepath.Join(t.TempDir(), "s")
	s := OpenStoreT(t, dir)
	shared := df150Bytes(rng, 100_000)
	_, roots := df184Owner(t, s, rng, "alpha", shared)
	_, other := df184Owner(t, s, rng, "beta", shared)
	docs, small := "alpha-docs", "alpha.small"
	for i := range 5 {
		_, err := s.PutObject(docs, "a/03", []byte(fmt.Sprint("version ", i)), "", nil)
		mustOK(t, err)
		_, err = s.PutObject(small, "k", []byte(fmt.Sprint("version ", i)), "", nil)
		mustOK(t, err)
	}
	bin := buildZeros3Binary(t)
	run := func(p *df181Pair, ok bool, args ...string) string {
		t.Helper()
		args = append([]string{"owner", args[0], "-endpoint", p.cb.Endpoint, "-access-key", p.cb.Creds.AccessKeyID, "-secret-key", p.cb.Creds.SecretAccessKey, "-region", p.cb.Region}, args[1:]...)
		b, err := exec.Command(bin, args...).CombinedOutput()
		if (err == nil) != ok {
			t.Fatalf("%v: %v\n%s", args, err, b)
		}
		return string(b)
	}
	var cutting atomic.Bool // set by the test, read by the server for another process
	var histories atomic.Int32
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cutting.Load() {
			if r.URL.Path == zeros3RootHistoryPath && r.URL.RawQuery == "" {
				histories.Add(1)
			}
			if histories.Load() > 1 {
				w.WriteHeader(http.StatusForbidden)
				return
			}
		}
		srv.ServeHTTP(w, r)
	}))
	defer ts.Close()
	p := &df181Pair{cb: syncClientConfig{Endpoint: ts.URL, Creds: Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}, Region: signer.region}}
	name := filepath.Join(t.TempDir(), "alpha.tar")
	run(p, true, "archive", "-compression", "gzip", "-out", name, "alpha")
	want, rest := df184State(t, s, roots, nil), df184State(t, s, other, nil)
	rows := map[string][]string{docs: df187Versions(t, s, docs), small: df187Versions(t, s, small)}
	if got := run(p, false, "restore", name); !strings.Contains(got, "is attached") {
		t.Fatal(got)
	}
	run(p, true, "delete", "alpha")
	zero := 0
	pr, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: docs, KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&pr))

	cutting.Store(true) // the client is cut after the first bucket
	run(p, false, "restore", name)
	cutting.Store(false)
	if n := b2i(s.HeadBucket(docs) == nil) + b2i(s.HeadBucket(small) == nil); n != 1 {
		t.Fatalf("%d buckets after the cut", n)
	}
	if got := run(p, true, "restore", name); !strings.Contains(got, `"state": "attached"`) {
		t.Fatal(got)
	}
	same := func(s *Store, rename map[string]string) {
		t.Helper()
		there, back := slices.Clone(roots), map[string]string{}
		for old, n := range rename {
			there[slices.Index(there, "bucket:"+old)], back[n] = "bucket:"+n, old
		}
		df184Same(t, "alpha", df184State(t, s, there, back), want)
		for b, l := range rows {
			if got := df187Versions(t, s, cmp.Or(rename[b], b)); !slices.Equal(got, l) {
				t.Fatalf("%s: %d versions, want %d", b, len(got), len(l))
			}
		}
	}
	same(s, nil)
	df184Same(t, "beta", df184State(t, s, other, nil), rest)

	q, _, _ := df191Dest(t, false)
	mustOK(t, q.b.CreateBucket(small)) // somebody else's
	if got := run(q, false, "restore", name); !strings.Contains(got, "has a bucket "+small) {
		t.Fatal(got)
	}
	if got := run(q, false, "restore", "-detached", name); !strings.Contains(got, "older versions") {
		t.Fatal(got)
	}
	run(q, true, "restore", "-rename", small+"=renamed", name)
	same(q.b, map[string]string{small: "renamed"})
	q, _, _ = df191Dest(t, false)
	run(q, true, "restore", "-detached", "-drop-history", name)
	if q.b.HeadBucket(docs) == nil {
		t.Fatal("a detached owner has a bucket")
	}
	df184Do(t, q.b, OwnerRequest{Op: "attach", Owner: "alpha"})
	df184Same(t, "attached later", df184State(t, q.b, roots, nil), want)

	// The same cut with the server stopped.
	df184Do(t, s, OwnerRequest{Op: "delete", Owner: "alpha"})
	from := df191Files(t, name)
	for try := range 2 {
		mustOK(t, s.Close())
		s, err = OpenStore(dir)
		mustOK(t, err)
		if try == 0 {
			withTestHook(t, func(point string) {
				if point == hookArchiveRoot && (s.HeadBucket(docs) == nil || s.HeadBucket(small) == nil) {
					testHook = nil
					panic("cut")
				}
			})
			func() {
				defer func() { recover() }()
				s.ownRestore(from, "", nil, false, false)
				t.Error("no cut")
			}()
			continue
		}
		_, err = s.ownRestore(from, "", nil, false, false)
		mustOK(t, err)
	}
	same(s, nil)
	mustOK(t, s.Close())
}

// TestDF191Damage: from a file with a damaged block nothing is published that needs it.
func TestDF191Damage(t *testing.T) {
	x := df187New(t)
	x.fill()
	name, _ := x.archive("a.tar", x.s, nil, "s3://own/team")
	mustOK(t, x.s.Close())
	from := df191Files(t, name)
	b, err := os.ReadFile(name)
	mustOK(t, err)
	b[from.bundles.archives[0].blocks[0].off+100] ^= 1
	bad := filepath.Join(x.dir, "bad.tar")
	mustOK(t, os.WriteFile(bad, b, 0o644))
	p, cfg, _ := df191Dest(t, false)
	if res, err := restoreFiles(cfg, []string{bad}); err == nil || len(res.Imported) > 0 || p.b.HeadBucket("own") == nil {
		t.Fatalf("%v %+v", err, res)
	}
	_, err = restoreFiles(cfg, []string{name})
	mustOK(t, err)
	x.same("restored from the good copy", p.b)
}
