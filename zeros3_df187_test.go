package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df187State is what a test knows of a scope by itself: every body it wrote, in order, and what the store said of the
// versions through its ordinary interface.
type df187State struct {
	body map[string][]string // key to the bodies of its versions, oldest first
	cur  map[string]string
	rows map[string][]string // key to its versions as ListVersions gives them, without the sequence
}

func df187Row(e *historyVersionEntry) string {
	return fmt.Sprintf("%s %s %x %d %s %s %s %s", e.versionID, e.manifestUUID, e.manifestSHA256, e.size, e.etag, e.contentType,
		e.archivedAt.UTC().Format(time.RFC3339Nano), e.reason)
}

type df187Set struct {
	t   *testing.T
	s   *Store
	dir string
	x   df187State
	rng *rand.Rand
}

func df187New(t *testing.T) *df187Set {
	x := &df187Set{t: t, dir: t.TempDir(), rng: rand.New(rand.NewPCG(187, 1)), x: df187State{map[string][]string{}, map[string]string{}, map[string][]string{}}}
	var err error
	x.s, err = OpenStore(filepath.Join(x.dir, "store"))
	mustOK(t, err)
	mustOK(t, x.s.CreateBucket("own"))
	mustOK(t, x.s.CreateBucket("other"))
	return x
}

func (x *df187Set) put(k, body, ctype string) {
	x.t.Helper()
	_, err := x.s.PutObject("own", k, []byte(body), ctype, map[string]string{"n": k})
	mustOK(x.t, err)
	x.wrote(k, body)
}

func (x *df187Set) wrote(k, body string) {
	if old, ok := x.x.cur[k]; ok {
		x.x.body[k] = append(x.x.body[k], old)
	}
	x.x.cur[k] = body
}

func (x *df187Set) del(k string) {
	x.t.Helper()
	mustOK(x.t, x.s.DeleteObject("own", k))
	x.x.body[k] = append(x.x.body[k], x.x.cur[k])
	delete(x.x.cur, k)
}

// note records the versions of every key.
func (x *df187Set) note() {
	x.t.Helper()
	for k, bodies := range x.x.body {
		l, _, err := x.s.ListVersions("own", k)
		mustOK(x.t, err)
		if len(l) != len(bodies) {
			x.t.Fatalf("%s: %d versions, wrote %d", k, len(l), len(bodies))
		}
		x.x.rows[k] = nil
		for _, e := range l {
			x.x.rows[k] = append(x.x.rows[k], df187Row(e))
		}
	}
}

// fill gives keys below team/ every kind of history, and others that no archive of it may hold.
func (x *df187Set) fill() {
	big := string(df158Text(x.rng, 700_000))
	x.put("team/a", "one", "text/plain")
	x.put("team/a", "two", "text/html")
	x.put("team/a", "three", "text/plain; x=\"<&>\"")
	x.put("team/big", big, "")
	x.put("team/big", big[:300_000]+"an edit"+big[300_000:], "")
	x.put("team/gone", string(df158Noise(x.rng, 90_000)), "")
	x.del("team/gone")
	x.put("team/back", "first", "")
	x.del("team/back")
	x.put("team/back", "second", "")
	x.del("team/back")
	x.put("team/back", "third", "")
	x.put("team/\u00fc \"q\"<&>", "", "")
	x.put("team/one", "never replaced", "")
	x.put("team/same", "same", "")
	x.put("team/same", "same", "")
	l, _, err := x.s.ListVersions("own", "team/a") // a restore: two versions share a manifest
	mustOK(x.t, err)
	_, _, err = x.s.RestoreObjectVersion("own", "team/a", l[0].versionID)
	mustOK(x.t, err)
	x.wrote("team/a", "one")
	for i := range 30 {
		k := fmt.Sprintf("team/many/%02d", i)
		for v := range 1 + i%4 {
			x.put(k, fmt.Sprintf("%d of %s", v, k), "")
		}
		if i%5 == 0 {
			x.del(k)
		}
	}
	for _, k := range []string{"team", "teams/x", "tea/m", "zz"} { // beside the scope
		for v := range 2 {
			_, err := x.s.PutObject("own", k, []byte(fmt.Sprintf("SECRET of others %s %d", k, v)), "", nil)
			mustOK(x.t, err)
		}
	}
	_, err = x.s.PutObject("other", "team/a", []byte("SECRET of others"), "", nil)
	mustOK(x.t, err)
	x.note()
}

// same compares bucket own of s, below team/, with what was written.
func (x *df187Set) same(what string, s *Store) {
	t := x.t
	t.Helper()
	keys := map[string]bool{}
	for k := range x.x.cur {
		keys[k] = true
	}
	for k := range x.x.body {
		keys[k] = true
	}
	n := 0
	for k := range keys {
		l, cur, err := s.ListVersions("own", k)
		mustOK(t, err)
		if len(l) != len(x.x.body[k]) {
			t.Fatalf("%s: %q has %d versions, want %d", what, k, len(l), len(x.x.body[k]))
		}
		for i, e := range l {
			if df187Row(e) != x.x.rows[k][i] {
				t.Fatalf("%s: %q version %d:\n%s\n%s", what, k, i, df187Row(e), x.x.rows[k][i])
			}
			man, err := s.readVerifiedManifest(e.manifestUUID, e.manifestSHA256)
			mustOK(t, err)
			sm, err := newServedManifest(man, e.manifestSHA256)
			mustOK(t, err)
			b, err := io.ReadAll(io.NewSectionReader(&SnapshotFile{s: s, sm: sm, Size: man.TotalLength}, 0, man.TotalLength))
			if err != nil || string(b) != x.x.body[k][i] {
				t.Fatalf("%s: %q version %d has other bytes", what, k, i)
			}
		}
		want, ok := x.x.cur[k]
		if ok != (cur != nil) {
			t.Fatalf("%s: %q current: %v, want %v", what, k, cur != nil, ok)
		}
		if ok {
			if got := df187Get(t, s, k); got != want {
				t.Fatalf("%s: %q has other bytes", what, k)
			}
			n++
		}
	}
	e, err := s.captureSnapshotEntries("own", "team")
	mustOK(t, err)
	if len(e) != n {
		t.Fatalf("%s: %d objects, want %d", what, len(e), n)
	}
}

func df187Snap(s *Store, bucket, prefix string) (snapshotSummary, error) {
	return s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(),
		SourceBucket: bucket, SourcePrefix: prefix}, s.publishSnapshotData)
}

func df187Get(t *testing.T, s *Store, k string) string {
	t.Helper()
	_, b, err := s.GetObject("own", k)
	mustOK(t, err)
	return string(b)
}

func (x *df187Set) archive(name string, s, bases *Store, scope string) (string, ArchiveStats) {
	x.t.Helper()
	roots, err := s.archiveSelect(false, nil, []string{scope})
	mustOK(x.t, err)
	var b bytes.Buffer
	st, err := writeArchive(s, bases, roots, &b, archiveOptions{codec: archLZMA})
	mustOK(x.t, err)
	name = filepath.Join(x.dir, name)
	mustOK(x.t, os.WriteFile(name, b.Bytes(), 0o644))
	return name, st
}

func df187State1(t *testing.T, s *Store, prefix string) string {
	t.Helper()
	x, err := s.scopeNow("own", prefix)
	mustOK(t, err)
	return x.state
}

// TestDF187Scope: an archive of a prefix holds its objects, every retained version and its snapshots, nothing of the
// neighbours, and with the store deleted gives them to another store as they were: IDs, times, reasons and bytes. The
// result opens again, folds, restores and prunes like any other history, and gives the same state and archive content.
func TestDF187Scope(t *testing.T) {
	x := df187New(t)
	x.put("team/early", "for the snapshot", "")
	inside, err := df187Snap(x.s, "own", "team")
	mustOK(t, err)
	x.fill()
	part, err := df187Snap(x.s, "own", "team/many")
	mustOK(t, err)
	wide, err := df187Snap(x.s, "own", "")
	mustOK(t, err)
	up, err := x.s.CreateMultipartUpload("own", "team/upload", "", nil)
	mustOK(t, err)
	name, st := x.archive("a.tar", x.s, nil, "s3://own/team")
	h := st.Roots[0]
	if len(st.Roots) != 4 || h.Kind != "history" || h.LeftOut == nil || h.LeftOut.Uploads != 1 || !slices.Equal(h.LeftOut.WiderSnapshots, []string{wide.SnapshotID}) {
		t.Fatalf("%+v", st)
	}
	mustOK(t, x.s.AbortMultipartUpload("own", "team/upload", up))
	roots, err := x.s.archiveSelect(false, nil, []string{"s3://own/team"})
	mustOK(t, err)
	plan, err := writeArchive(x.s, nil, roots, io.Discard, archiveOptions{plan: true})
	mustOK(t, err)
	if plan.ContentBytes != st.ContentBytes || plan.Records != st.Records || plan.Roots[0].State != h.State {
		t.Fatalf("the plan %+v\nis not the archive %+v", plan, st)
	}
	created := x.s.ListBuckets()[1].createdAt
	mustOK(t, x.s.Close())
	mustOK(t, os.RemoveAll(filepath.Join(x.dir, "store")))

	_, err = verifyArchives([]string{name})
	mustOK(t, err)
	raw := filepath.Join(x.dir, "raw.tar")
	_, err = createArchive("", []string{name}, nil, true, nil, nil, raw, archRaw)
	mustOK(t, err)
	b, err := os.ReadFile(raw)
	mustOK(t, err)
	if bytes.Contains(b, []byte("SECRET")) || !bytes.Contains(b, []byte("never replaced")) {
		t.Fatal("content of another scope is in the archive, or its own is not")
	}

	dst := filepath.Join(x.dir, "dst")
	res, err := importArchiveFiles(dst, []string{name}, nil)
	mustOK(t, err)
	if len(res.Scopes) != 1 || !res.Scopes[0].Exact || res.Scopes[0].Versions != h.Versions || len(res.Imported) != 3 {
		t.Fatalf("%+v", res)
	}
	s, err := OpenStore(dst)
	mustOK(t, err)
	x.same("imported", s)
	if got := s.ListBuckets(); len(got) != 1 || !got[0].createdAt.Equal(created) {
		t.Fatalf("%+v", got)
	}
	l, err := s.archiveSnapshotIDs()
	mustOK(t, err)
	if want := []string{inside.SnapshotID, part.SnapshotID}; !slices.Equal(slices.Sorted(slices.Values(l)), slices.Sorted(slices.Values(want))) {
		t.Fatalf("snapshots %v, want %v", l, want)
	}
	if df187State1(t, s, "team") != h.State {
		t.Fatal("another state")
	}
	_, again := x.archive("again.tar", s, nil, "s3://own/team")
	if again.ContentBytes != st.ContentBytes || again.Records != st.Records || again.Roots[0].State != h.State {
		t.Fatalf("%+v\n%+v", again, st)
	}
	mustOK(t, s.nsPublishNow(0))
	mustOK(t, s.Close())
	df158Verify(t, dst)
	if res, err = importArchiveFiles(dst, []string{name}, nil); err != nil || len(res.Imported) != 0 || !res.Scopes[0].Exact {
		t.Fatalf("second import: %+v: %v", res, err)
	}
	s, err = OpenStore(dst)
	mustOK(t, err)
	x.same("opened again", s)
	rows, _, err := s.ListVersions("own", "team/gone")
	mustOK(t, err)
	_, _, err = s.RestoreObjectVersion("own", "team/gone", rows[0].versionID)
	mustOK(t, err)
	if df187Get(t, s, "team/gone") != x.x.body["team/gone"][0] {
		t.Fatal("a restored version has other bytes")
	}
	keep := 1
	p, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "own", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&p))
	if p.VersionsPruned == 0 {
		t.Fatal("nothing pruned")
	}
	mustOK(t, s.Close())
	df158Verify(t, dst)

	x.pythonHistory(name)
}

// pythonHistory reads every version with the archive's own reader.
func (x *df187Set) pythonHistory(name string) {
	t := x.t
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Log("no python3 here: the archive's own reader was not run")
		return
	}
	f, err := os.Open(name)
	mustOK(t, err)
	defer f.Close()
	reader := filepath.Join(x.dir, "reader.py")
	for r := tar.NewReader(f); ; {
		h, err := r.Next()
		mustOK(t, err)
		if strings.HasSuffix(h.Name, "zs3archive.py") {
			b, err := io.ReadAll(r)
			mustOK(t, err)
			mustOK(t, os.WriteFile(reader, b, 0o644))
			break
		}
	}
	run := func(args ...string) string {
		t.Helper()
		b, err := exec.Command(py, append([]string{"-I", reader}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, b)
		}
		return string(b)
	}
	run("verify", name)
	id := strings.Fields(run("list", name))[1]
	n := 0
	for _, bodies := range x.x.body {
		n += len(bodies)
	}
	if got := strings.Count(run("ls", name, "-r", id), "\n"); got != n {
		t.Fatalf("python lists %d versions, want %d", got, n)
	}
	for _, k := range []string{"team/a", "team/back", "team/gone"} {
		for i, row := range x.x.rows[k] {
			if got := run("cat", name, "-r", id, "-k", k, "-v", strings.Fields(row)[0]); got != x.x.body[k][i] {
				t.Fatalf("python: version %d of %s differs", i, k)
			}
		}
	}
	if got := run("cat", name, "-k", "team/a"); got != "one" { // the last root is the state
		t.Fatalf("python: %q", got)
	}
}

// TestDF187Continue: an import cut at any group goes on from what is there, a later archive on a base brings only what
// is new, also when the source has pruned, and what is not a beginning of the archive's history is refused unchanged.
func TestDF187Continue(t *testing.T) {
	x := df187New(t)
	x.fill()
	first, st := x.archive("first.tar", x.s, nil, "s3://own/team")
	old := scopeBatch
	scopeBatch = 7
	defer func() { scopeBatch = old }()
	dst := filepath.Join(x.dir, "dst")
	cuts := 0
	for {
		n := 0
		testHook = func(p string) {
			if p == hookScopeBatch {
				if n++; n == 2 {
					testHook = nil
					panic("cut")
				}
			}
		}
		done := func() (done bool) {
			defer func() { done = recover() == nil }()
			_, err := importArchiveFiles(dst, []string{first}, nil)
			mustOK(t, err)
			return
		}()
		testHook = nil
		if done {
			break
		}
		if cuts++; cuts > 40 {
			t.Fatal("the import does not get on")
		}
	}
	if cuts < 3 {
		t.Fatalf("%d cuts", cuts)
	}
	s, err := OpenStore(dst)
	mustOK(t, err)
	x.same("after cuts", s)
	mustOK(t, s.Close())

	// The source goes on; what it prunes the other store keeps.
	x.put("team/a", "four", "")
	x.put("team/new", "new", "")
	x.del("team/big")
	x.put("team/gone", "again", "")
	x.note()
	zero := 0
	p, err := x.s.PlanHistoryPrune(historyPruneOptions{Bucket: "own", Key: "team/a", KeepLast: &[]int{2}[0]})
	mustOK(t, err)
	mustOK(t, x.s.ApplyHistoryPrune(&p))
	bases := df158Open(t, first)
	second, st2 := x.archive("second.tar", x.s, bases, "s3://own/team")
	if st2.ContentBytes > 1000 || st2.Roots[0].Versions != st.Roots[0].Versions+2-p.VersionsPruned {
		t.Fatalf("%+v", st2)
	}
	_, err = verifyArchives([]string{second, first})
	mustOK(t, err)
	res, err := importArchiveFiles(dst, []string{second, first}, nil)
	mustOK(t, err)
	if o := res.Scopes; len(o) != 1 || o[0].Exact || o[0].Versions != 2 || o[0].Objects != 4 {
		t.Fatalf("%+v", o)
	}
	s, err = OpenStore(dst)
	mustOK(t, err)
	x.same("continued", s)
	mustOK(t, s.Close())
	if _, err := importArchiveFiles(dst, []string{first}, nil); !errors.Is(err, errScopeConflict) {
		t.Fatalf("an older archive: %v", err)
	}

	// Everything pruned there: nothing says that the object here is an earlier one.
	x.put("team/one", "now replaced", "")
	p, err = x.s.PlanHistoryPrune(historyPruneOptions{Bucket: "own", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, x.s.ApplyHistoryPrune(&p))
	third, _ := x.archive("third.tar", x.s, nil, "s3://own/team")
	fresh, _ := x.archive("whole.tar", x.s, nil, "s3://own")
	conflict := func(what, dir, name string, change func(s *Store)) {
		t.Helper()
		s, err := OpenStore(dir)
		mustOK(t, err)
		change(s)
		before := df187State1(t, s, "")
		mustOK(t, s.Close())
		if _, err := importArchiveFiles(dir, []string{name}, nil); !errors.Is(err, errScopeConflict) {
			t.Fatalf("%s: %v", what, err)
		}
		s, err = OpenStore(dir)
		mustOK(t, err)
		if df187State1(t, s, "") != before {
			t.Fatalf("%s: a refused import changed the store", what)
		}
		mustOK(t, s.Close())
	}
	conflict("pruned at the source", dst, third, func(*Store) {})
	at := func(name string) string { return filepath.Join(x.dir, name) }
	mine := func(k string) func(s *Store) {
		return func(s *Store) {
			mustOK(t, s.CreateBucket("own"))
			_, err := s.PutObject("own", k, []byte("mine"), "", nil)
			mustOK(t, err)
		}
	}
	conflict("a key of the store's own", at("c1"), first, mine("team/mine"))
	conflict("another object", at("c2"), first, mine("team/a"))
	conflict("an upload", at("c3"), first, func(s *Store) {
		mustOK(t, s.CreateBucket("own"))
		_, err := s.CreateMultipartUpload("own", "team/x", "", nil)
		mustOK(t, err)
	})
	conflict("a wider scope", at("c1"), fresh, func(*Store) {})
	s, err = OpenStore(at("c4")) // beside the scope anything may be
	mustOK(t, err)
	mine("teams")(s)
	mustOK(t, s.Close())
	res, err = importArchiveFiles(at("c4"), []string{first}, nil)
	if err != nil || !res.Scopes[0].Exact {
		t.Fatalf("%+v: %v", res, err)
	}
	s, err = OpenStore(at("c4"))
	mustOK(t, err)
	if df187Get(t, s, "teams") != "mine" {
		t.Fatal("a neighbour was changed")
	}
	mustOK(t, s.Close())
	mustOK(t, x.s.Close())
}

// TestDF187Odd: histories that only pruning, receipts or a deleted bucket leave behind.
func TestDF187Odd(t *testing.T) {
	x := df187New(t)
	s := x.s
	x.put("k", "1", "")
	x.put("k", "2", "")
	x.put("k", "3", "")
	x.del("k")
	x.note()
	l, _, err := s.ListVersions("own", "k")
	mustOK(t, err)
	b, err := json.Marshal(journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{{"own", "k", []string{l[1].versionID, l[2].versionID}}}})
	mustOK(t, err)
	var p journalPruneHistoryPayload
	mustOK(t, json.Unmarshal(b, &p))
	mustOK(t, s.applyPruneFrame(&HistoryPruneResult{}, p, b)) // "overwritten" is the last version, and nothing is current
	mustOK(t, s.DeleteBucket("own"))
	name, st := x.archive("odd.tar", s, nil, "s3://own")
	if st.Roots[0].Versions != 1 {
		t.Fatalf("%+v", st)
	}
	if _, err := s.archiveSelect(false, nil, []string{"s3://none"}); !errors.Is(err, errNoSuchBucket) {
		t.Fatalf("no bucket: %v", err)
	}
	_, empty := x.archive("empty.tar", s, nil, "s3://other")
	if empty.Records != 0 || empty.Roots[0].State == "" {
		t.Fatalf("%+v", empty)
	}
	mustOK(t, s.Close())
	dst := filepath.Join(x.dir, "dst")
	for _, n := range []string{name, filepath.Join(x.dir, "empty.tar")} {
		_, err = verifyArchives([]string{n})
		mustOK(t, err)
		res, err := importArchiveFiles(dst, []string{n}, nil)
		if err != nil || !res.Scopes[0].Exact {
			t.Fatalf("%+v: %v", res, err)
		}
	}
	d, err := OpenStore(dst)
	mustOK(t, err)
	got, cur, err := d.ListVersions("own", "k")
	mustOK(t, err)
	if len(got) != 1 || cur != nil || df187Row(got[0]) != x.x.rows["k"][0] || len(d.ListBuckets()) != 2 {
		t.Fatalf("%v %v", got, cur)
	}
	mustOK(t, d.Close())
	df158Verify(t, dst)
}

// TestDF187Damage: a catalog whose lines were changed and sealed again is refused, before a store is touched.
func TestDF187Damage(t *testing.T) {
	x := df187New(t)
	x.fill()
	roots, err := x.s.archiveSelect(false, nil, []string{"s3://own/team"})
	mustOK(t, err)
	var good bytes.Buffer
	_, err = writeArchive(x.s, nil, roots, &good, archiveOptions{codec: archRaw})
	mustOK(t, err)
	mustOK(t, x.s.Close())
	edit := func(where, from, to string) func(name string, b []byte) []byte {
		done := false
		return func(name string, b []byte) []byte {
			if !done && strings.Contains(name, where) && bytes.Contains(b, []byte(from)) {
				done = true
				return bytes.Replace(b, []byte(from), []byte(to), 1)
			}
			return b
		}
	}
	id := strings.Fields(x.x.rows["team/a"][0])[0]
	for what, f := range map[string]func(string, []byte) []byte{
		"nothing":      nil,
		"an ID":        edit("catalog/", `"id":"`+id, `"id":"`+newUUIDv7()),
		"a reason":     edit("catalog/", `"why":"overwritten"`, `"why":"0verwritten"`),
		"a key":        edit("catalog/", `"t":"version","k":"team/a"`, `"t":"version","k":"teaz/a"`),
		"a state":      edit("archive.json", `"state_sha256": "`, `"state_sha256": "0`),
		"a count":      edit("archive.json", `"versions": `, `"versions": 1`),
		"a bucket":     edit("archive.json", `"bucket": "own"`, `"bucket": "0wn"`),
		"its snapshot": edit("archive.json", `"snapshot": "`, `"snapshot": "`+newUUIDv7()[:0]+"f"),
	} {
		b := good.Bytes()
		if f != nil {
			b = df158Reseal(t, b, f)
		}
		name := filepath.Join(x.dir, "x.tar")
		mustOK(t, os.WriteFile(name, b, 0o644))
		dst := filepath.Join(x.dir, "dst "+what)
		_, verr := verifyArchives([]string{name})
		_, ierr := importArchiveFiles(dst, []string{name}, nil)
		if (verr == nil) != (f == nil) || (ierr == nil) != (f == nil) {
			t.Fatalf("%s changed: verify: %v, import: %v", what, verr, ierr)
		}
		if f != nil {
			if s, err := OpenStoreShared(dst); err == nil {
				if len(s.ListBuckets()) != 0 {
					t.Fatalf("%s changed: the store was written", what)
				}
				s.Close()
			}
		}
	}
}

// df187Slow calls start before the first byte.
type df187Slow struct {
	w     io.Writer
	start func()
}

func (s *df187Slow) Write(p []byte) (int, error) {
	if s.start != nil {
		s.start()
		s.start = nil
	}
	return s.w.Write(p)
}

// TestDF187Online: a server gives the scope's plan and archive while it is written; what is pruned after the instant is
// still in the archive, although maintenance runs. The command line does the whole move.
func TestDF187Online(t *testing.T) {
	x := df187New(t)
	x.fill()
	mustOK(t, x.s.Close())
	x.s = b4OpenMaint(t, filepath.Join(x.dir, "store"))
	x.s.sealSegments() // what lies in a segment is not reclaimed
	creds := Credentials{AccessKeyID: "a", SecretAccessKey: "s"}
	ts := httptest.NewServer(NewServer(x.s, creds, defaultRegion))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: defaultRegion, HTTPClient: ts.Client()}
	q := func() url.Values { return url.Values{"scope": {"s3://own/team/"}} }
	plan, err := fetchArchivePlan(cfg, q())
	mustOK(t, err)
	out := filepath.Join(x.dir, "online.tar")
	st, err := fetchArchive(cfg, q(), out)
	mustOK(t, err)
	if plan.Status != "planned" || plan.Roots[0].State != st.Roots[0].State || plan.ContentBytes != st.ContentBytes || plan.Roots[0].State != df187State1(t, x.s, "team") {
		t.Fatalf("%+v\n%+v", plan, st)
	}
	for v, says := range map[string]string{"s3://nobody": "NoSuchBucket", "own/team": "InvalidArgument"} {
		if _, err := fetchArchivePlan(cfg, url.Values{"scope": {v}}); err == nil || !strings.Contains(err.Error(), says) {
			t.Fatalf("%s: %v", v, err)
		}
	}

	// Between the instant and the first byte everything is deleted, pruned and collected as far as it goes.
	roots, err := x.s.archiveSelect(false, nil, []string{"s3://own/team"})
	mustOK(t, err)
	var b bytes.Buffer
	mustOK(t, x.s.exportArchive(q(), &df187Slow{w: &b, start: func() {
		for k := range x.x.cur {
			mustOK(t, x.s.DeleteObject("own", k))
		}
		zero := 0
		p, err := x.s.PlanHistoryPrune(historyPruneOptions{Bucket: "own", KeepLast: &zero})
		mustOK(t, err)
		mustOK(t, x.s.ApplyHistoryPrune(&p))
		time.Sleep(10 * time.Millisecond)
		rep, err := x.s.maintainOnline(context.Background(), b4Opts())
		if err != nil || rep.Deferred == "" {
			t.Fatalf("maintenance did not wait for the export: %v %+v", err, rep)
		}
	}}, func() {}))
	for range 2 {
		rep, err := x.s.maintainOnline(context.Background(), b4Opts())
		if err != nil || rep.Deferred != "" {
			t.Fatalf("%v %+v", err, rep)
		}
	}
	if _, err := writeArchive(x.s, nil, roots, io.Discard, archiveOptions{codec: archRaw}); err == nil {
		t.Fatal("the content is still there without the export: the test shows nothing")
	}
	held := filepath.Join(x.dir, "held.tar")
	mustOK(t, os.WriteFile(held, b.Bytes(), 0o644))
	ts.Close()
	mustOK(t, x.s.Close())

	bin := buildZeros3Binary(t)
	run := func(ok bool, args ...string) string {
		t.Helper()
		b, err := exec.Command(bin, append([]string{"archive"}, args...)...).CombinedOutput()
		if (err == nil) != ok {
			t.Fatalf("%v: %v\n%s", args, err, b)
		}
		return string(b)
	}
	dst := filepath.Join(x.dir, "dst")
	run(true, "verify", held)
	if got := run(true, "import", "-store", dst, "-scope", "s3://own/team", held); !strings.Contains(got, `"exact": true`) {
		t.Fatal(got)
	}
	run(false, "import", "-store", dst, "-scope", "s3://own/tea", held)
	s, err := OpenStore(dst)
	mustOK(t, err)
	x.same("held", s)
	mustOK(t, s.Close())
	if got := run(true, "create", "-store", dst, "-scope", "s3://own/team", "-plan"); !strings.Contains(got, plan.Roots[0].State) {
		t.Fatalf("%s\nwants %s", got, plan.Roots[0].State)
	}
	id := strings.Fields(x.x.rows["team/a"][1])[0]
	if got := run(true, "cat", "-key", "team/a", "-version", id, out); got != "two" {
		t.Fatalf("cat: %q", got)
	}
	if got := run(true, "list", "-versions", out); !strings.Contains(got, id) {
		t.Fatal(got)
	}
	run(false, "create", "-store", dst, "-scope", "s3://own/team")
	run(false, "create", "-store", dst, "-scope", "s3://", "-plan")
}

// TestDF187LargeGroup: one request that deletes a thousand objects with long keys is one group of journal frames, larger
// than one publication unit.
func TestDF187LargeGroup(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "s")
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	var x strings.Builder
	x.WriteString("<Delete><Quiet>true</Quiet>")
	key := func(i int) string { return fmt.Sprintf("%s%04d", strings.Repeat("long/", 100), i) }
	for i := range 1000 {
		_, err := s.PutObject("b", key(i), []byte("x"), "", nil)
		mustOK(t, err)
		fmt.Fprintf(&x, "<Object><Key>%s</Key></Object>", key(i))
	}
	x.WriteString("</Delete>")
	creds := Credentials{AccessKeyID: "a", SecretAccessKey: "s"}
	ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: defaultRegion, HTTPClient: ts.Client()}
	resp, body, err := cfg.signAndDo(t.Context(), "POST", "/b?delete=", []byte(x.String()), map[string]string{"Content-MD5": df187MD5(x.String())})
	mustOK(t, err)
	if resp.StatusCode != 200 || strings.Contains(string(body), "<Error>") {
		t.Fatalf("%d: %.300s", resp.StatusCode, body)
	}
	_, err = s.PutObject("b", "after", []byte("y"), "", nil) // the journal still takes writes
	mustOK(t, err)
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	e, err := s.captureSnapshotEntries("b", "")
	if err != nil || len(e) != 1 {
		t.Fatalf("%d objects left: %v", len(e), err)
	}
	mustOK(t, s.Close())
}

func df187MD5(s string) string {
	h := md5.Sum([]byte(s))
	return base64.StdEncoding.EncodeToString(h[:])
}

// TestDF187Align: where a key stands in an archive's history, and what it does not continue from.
func TestDF187Align(t *testing.T) {
	row := func(v string) scopeRow {
		return scopeRow{snapshotEntryV1: snapshotEntryV1{Key: "k", ManifestUUID: "m" + v}, VersionID: v}
	}
	key := func(cur string, rows ...string) (k scopeKey) {
		for _, v := range rows {
			k.rows = append(k.rows, row(v))
		}
		if cur != "" {
			k.cur = &snapshotEntryV1{Key: "k", ManifestUUID: "m" + cur}
		}
		return k
	}
	for _, c := range []struct {
		what       string
		have, want scopeKey
		from       int
		live, ok   bool
	}{
		{"same", key("3", "1", "2"), key("3", "1", "2"), 2, true, true},
		{"a beginning", key("2", "1"), key("4", "1", "2", "3"), 1, true, true},
		{"between a delete and a put", key("", "1"), key("3", "1", "2"), 1, false, true},
		{"only the first object", key("1"), key("3", "1", "2"), 0, true, true},
		{"older ones pruned there", key("3", "1", "2"), key("4", "2", "3"), 1, true, true},
		{"older ones pruned here", key("3", "2"), key("4", "1", "2", "3"), 0, false, false},
		{"one between pruned there", key("4", "1", "2", "3"), key("4", "1", "3"), 0, false, false},
		{"ahead", key("4", "1", "2", "3"), key("3", "1", "2"), 0, false, false},
		{"another object", key("9", "1"), key("3", "1", "2"), 0, false, false},
		{"an object where it ended deleted", key("9", "1", "2"), key("", "1", "2"), 0, false, false},
	} {
		from, live, why := scopeAlign(c.have, c.want)
		if (why == "") != c.ok || c.ok && (from != c.from || live != c.live) {
			t.Errorf("%s: %d %v %q", c.what, from, live, why)
		}
	}
}
