package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func df184Do(t testing.TB, s *Store, q OwnerRequest) *OwnerReport {
	t.Helper()
	q.Version = ownerVersion
	r, err := s.OwnerDo(q)
	if err != nil {
		t.Fatalf("%s %s: %v", q.Op, q.Owner, err)
	}
	return r
}

func df184Refused(t testing.TB, s *Store, q OwnerRequest, want string) {
	t.Helper()
	q.Version = ownerVersion
	if _, err := s.OwnerDo(q); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%s %s: %v, want %q", q.Op, q.Owner, err, want)
	}
}

// df184State is what the store holds of some roots, by name: objects with bytes, version, time and metadata; generations by
// commitment; snapshots by descriptor. rename maps a bucket's name to the one it is compared under.
func df184State(t testing.TB, s *Store, roots []string, rename map[string]string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, x := range roots {
		k, err := parseOwnKey(x)
		mustOKTB(t, err)
		switch k.kind {
		case "bucket":
			name := k.id
			if n := rename[name]; n != "" {
				name = n
			}
			s.mu.Lock()
			b := s.buckets[k.id]
			s.mu.Unlock()
			if b == nil {
				continue
			}
			out["bucket "+name] = b.createdAt.String()
			d, err := s.captureSnapshotEntries(k.id, "")
			mustOKTB(t, err)
			for _, e := range d {
				_, man, err := s.HeadObject(k.id, e.Key)
				mustOKTB(t, err)
				_, body, err := s.GetObject(k.id, e.Key)
				mustOKTB(t, err)
				out[name+"/"+e.Key] = fmt.Sprintf("%x %v %v %v", sha256.Sum256(body), e, man.CreatedAt, man.Metadata)
			}
		case "snapshot":
			if _, f, err := s.readSnapshotFrame(k.id); err == nil {
				out[x] = fmt.Sprintf("%x", sha256.Sum256(f))
			}
		default:
			gens, err := s.rootGenerations(ownRootKind(k.kind), k.id)
			if err != nil {
				continue
			}
			for _, g := range gens {
				r, err := s.typedRoot(ownRootKind(k.kind), k.id, g)
				mustOKTB(t, err)
				out[fmt.Sprintf("%s@%d", x, g)] = hex.EncodeToString(r.commit[:])
			}
		}
	}
	return out
}

func df184Same(t testing.TB, what string, got, want map[string]string) {
	t.Helper()
	if !maps.Equal(got, want) {
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s: %s is %q, want %q", what, k, got[k], v)
			}
		}
		for k := range got {
			if _, ok := want[k]; !ok {
				t.Errorf("%s: %s should not be there", what, k)
			}
		}
		t.FailNow()
	}
}

// df184Owner makes an owner of mixed roots: two buckets (one large enough for a catalog), a volume and a tree of several
// generations, a snapshot. shared is content that others have too.
func df184Owner(t *testing.T, s *Store, rng *rand.Rand, name string, shared []byte) (id string, roots []string) {
	t.Helper()
	docs, small := name+"-docs", name+".small"
	mustOK(t, s.CreateBucket(docs))
	mustOK(t, s.CreateBucket(small))
	for i := range 70 {
		_, err := s.PutObject(docs, fmt.Sprintf("a/%02d", i), df150Bytes(rng, 5+i*300), "text/x", map[string]string{"n": fmt.Sprint(i)})
		mustOK(t, err)
	}
	_, err := s.PutObject(docs, "shared", shared, "", nil)
	mustOK(t, err)
	_, err = s.PutObject(small, "k", []byte(name), "", nil)
	mustOK(t, err)
	vol := df179Volume(t, s, 1<<20)
	w, err := s.VolumeOpenWriter(vol, 0)
	mustOK(t, err)
	for range 2 {
		_, err = w.WriteAt(df150Bytes(rng, 9000), 4096)
		mustOK(t, err)
		_, err = w.Commit()
		mustOK(t, err)
	}
	mustOK(t, w.Close())
	ft := df150New(t, s)
	df150Put(t, ft, "f", df150Bytes(rng, 40_000))
	df150Commit(t, ft)
	df150Put(t, ft, "g", shared)
	tree := df150Commit(t, ft).Tree
	mustOK(t, ft.Close())
	id = df184Do(t, s, OwnerRequest{Op: "create", Name: name}).ID
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: name, Roots: []string{"bucket:" + docs, "bucket:" + small, "volume:" + vol + "=disk", "tree:" + tree}})
	return id, []string{"bucket:" + docs, "bucket:" + small, "volume:" + vol, "tree:" + tree, "snapshot:" + df184Snap(t, s, docs)}
}

func df184Snap(t testing.TB, s *Store, bucket string) string {
	t.Helper()
	d, err := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: bucket}, s.publishSnapshotData)
	mustOKTB(t, err)
	return d.SnapshotID
}

func df184Roots(t testing.TB, s *Store, owner string, state bool) (out []string) {
	t.Helper()
	r, err := s.OwnerShow(owner)
	mustOKTB(t, err)
	for _, x := range r.Roots {
		if !x.Missing && (state || !x.Checkpoint) {
			out = append(out, x.Root)
		}
	}
	slices.Sort(out)
	return out
}

func df184GC(t *testing.T, s *Store) *Store {
	t.Helper()
	dir := s.root
	mustOK(t, s.Close())
	_, err := gcCollect(dir, true)
	mustOK(t, err)
	return OpenStoreT(t, dir)
}

// What belongs to whom: one owner or none, buckets by name and creation, derived roots, moves, and nothing by name alone.
func TestDF184Membership(t *testing.T) {
	rng := rand.New(rand.NewPCG(184, 1))
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	mustOK(t, s.CreateBucket("alpha-other")) // looks like alpha's
	alpha, roots := df184Owner(t, s, rng, "alpha", []byte("x"))
	mustOK(t, s.CreateBucket("beta"))
	beta := df184Do(t, s, OwnerRequest{Op: "create", Name: "beta", Note: "n"}).ID
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "beta", Roots: []string{"bucket:beta"}})
	slices.Sort(roots) // the snapshot came by itself
	if got := df184Roots(t, s, alpha, true); !slices.Equal(got, roots) {
		t.Fatalf("%v, want %v", got, roots)
	}
	if !isOwnerID(alpha) || s.ownerOf("bucket", "alpha-other") != nil {
		t.Fatal("a bucket got an owner by its name")
	}

	// Forks and captures.
	key := map[string]string{}
	for _, x := range roots {
		k, v, _ := strings.Cut(x, ":")
		key[k] = v
	}
	v, err := s.VolumeFork(key["volume"], 0)
	mustOK(t, err)
	f, err := s.FileTreeFork(key["tree"], 1)
	mustOK(t, err)
	c := df179Take(t, s, "", CaptureMember{Name: "a", Kind: "snapshot", Bucket: "alpha-docs"}, CaptureMember{Name: "b", Kind: "snapshot", Bucket: "beta"}, CaptureMember{Name: "o", Kind: "snapshot", Bucket: "alpha-other"})
	for _, x := range []struct{ kind, id, want string }{{"volume", v.Volume, alpha}, {"tree", f.Tree, alpha}, {"snapshot", c.Members[0].ID, alpha}, {"snapshot", c.Members[1].ID, beta}, {"snapshot", c.Members[2].ID, ""}, {"tree", c.Series, ""}} {
		if o := s.ownerOf(x.kind, x.id); (o == nil) != (x.want == "") || o != nil && o.id != x.want {
			t.Fatalf("%s %s: %v, want %q", x.kind, x.id, o, x.want)
		}
	}
	df184Refused(t, s, OwnerRequest{Op: "adopt", Owner: "beta", Roots: []string{"volume:" + v.Volume}}, "belongs to alpha")
	df184Refused(t, s, OwnerRequest{Op: "adopt", Owner: "beta", Roots: []string{"volume:" + newUUIDv7()}}, "the store has no")
	df184Refused(t, s, OwnerRequest{Op: "adopt", Owner: "beta", Roots: []string{"tree:" + alpha}}, "is not bucket")
	df184Refused(t, s, OwnerRequest{Op: "create", Name: "beta"}, "is the name of")
	df184Refused(t, s, OwnerRequest{Op: "rename", Owner: "alpha", Name: "beta"}, "is the name of")
	df184Refused(t, s, OwnerRequest{Op: "release", Owner: "beta", Roots: []string{"bucket:alpha-docs"}}, "does not have")

	// The disk's label moves with it.
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "beta", From: "alpha", Roots: []string{"volume:" + key["volume"], "bucket:alpha-docs"}, Snapshots: true})
	r, err := s.OwnerShow("beta")
	mustOK(t, err)
	if r.Counts["snapshot"] != 3 || r.Counts["volume"] != 1 || !slices.ContainsFunc(r.Roots, func(x OwnerRoot) bool { return x.Label == "disk" && x.Count == 3 }) {
		t.Fatalf("%+v", r)
	}
	df184Do(t, s, OwnerRequest{Op: "release", Owner: "beta", Roots: []string{"volume:" + key["volume"]}})
	if s.ownerOf("volume", key["volume"]) != nil {
		t.Fatal("released, and still owned")
	}

	// A bucket made again under the name is another one, also for its snapshots.
	mustOK(t, s.DeleteBucket("beta"))
	mustOK(t, s.CreateBucket("beta"))
	if s.ownerOf("bucket", "beta") != nil || s.ownerOf("snapshot", df184Snap(t, s, "beta")) != nil {
		t.Fatal("a new bucket has the old one's owner")
	}

	// The record is changed by owner operations only; files that this build does not know stay.
	if _, err := s.FileTreeOpen(alpha, 0); !errors.Is(err, errOwner) {
		t.Fatal(err)
	}
	if err := s.FileTreeDelete(alpha); !errors.Is(err, errOwner) {
		t.Fatal(err)
	}
	w, err := s.ftWriter(&FileTreeRoot{Tree: alpha}, 0)
	mustOK(t, err)
	df150Put(t, w, "quota.json", []byte("{}"))
	df150Commit(t, w)
	mustOK(t, w.Close())
	df184Do(t, s, OwnerRequest{Op: "rename", Owner: alpha, Name: "gamma"})
	rd, err := s.FileTreeOpenReader(alpha, 0)
	mustOK(t, err)
	_, err = rd.Stat("quota.json")
	mustOK(t, err)
	mustOK(t, rd.Close())

	// Removed roots leave the record with its next change; a reopened store says the same.
	mustOK(t, s.FileTreeDelete(f.Tree))
	df184Do(t, s, OwnerRequest{Op: "rename", Owner: "gamma", Name: "alpha"})
	if r, _ := s.OwnerShow("alpha"); slices.ContainsFunc(r.Roots, func(x OwnerRoot) bool { return x.Missing }) {
		t.Fatalf("%+v", r)
	}
	want, err := s.Owners(true)
	mustOK(t, err)
	mustOK(t, s.Close())
	s = OpenStoreT(t, dir)
	got, err := s.Owners(true)
	mustOK(t, err)
	a, _ := json.Marshal(want)
	b, _ := json.Marshal(got)
	if string(a) != string(b) || want.Count["bucket"] != 2 {
		t.Fatalf("%s\n%s", a, b)
	}
	df145Verify(t, s)
}

// Two records may name one root after an import. Then neither has it, until one lets go.
func TestDF184Contested(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	vol := df179Volume(t, s, 1<<20)
	for _, n := range []string{"a", "b"} {
		df184Do(t, s, OwnerRequest{Op: "create", Name: n})
	}
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "a", Roots: []string{"volume:" + vol}})
	b, err := s.ownFind("b")
	mustOK(t, err)
	w, err := s.ftWriter(&FileTreeRoot{Tree: b.id}, 0)
	mustOK(t, err)
	mustOK(t, w.MkdirAll("volume", 0o755))
	df150Put(t, w, "volume/"+vol, nil)
	df150Commit(t, w)
	mustOK(t, w.Close())
	if s.ownerOf("volume", vol) != nil {
		t.Fatal("one of two claims won")
	}
	df184Refused(t, s, OwnerRequest{Op: "delete", Owner: "a"}, "more than one owner")
	df184Refused(t, s, OwnerRequest{Op: "adopt", Owner: "a", Roots: []string{"volume:" + vol}}, "more than one owner")
	df184Do(t, s, OwnerRequest{Op: "release", Owner: "b", Roots: []string{"volume:" + vol}})
	if o := s.ownerOf("volume", vol); o == nil || o.rec.Name != "a" {
		t.Fatal("the remaining claim does not count")
	}
	// A record that cannot be read does not stop the others.
	id := newOwnerID()
	x, err := s.fileTreeNewAs(id)
	mustOK(t, err)
	df150Put(t, x, ownerFile, []byte(`{"format":"zeros3-owner","version":9}`))
	df150Commit(t, x)
	mustOK(t, x.Close())
	l, err := s.Owners(false)
	if err != nil || len(l.Owners) != 2 || !strings.Contains(l.Damaged[id], "version") {
		t.Fatalf("%v %+v", err, l)
	}
	if o := s.ownerOf("volume", vol); o == nil {
		t.Fatal("lost beside a damaged record")
	}
}

// An owner is detached, collected around, attached, archived, deleted and restored elsewhere, and is the same each time, while
// another owner with shared content rests.
func TestDF184Life(t *testing.T) {
	rng := rand.New(rand.NewPCG(184, 2))
	dir := t.TempDir()
	s := OpenStoreT(t, filepath.Join(dir, "s"))
	shared := df150Bytes(rng, 200_000)
	_, roots := df184Owner(t, s, rng, "alpha", shared)
	_, other := df184Owner(t, s, rng, "beta", shared)
	want, rest := df184State(t, s, roots, nil), df184State(t, s, other, nil)

	_, err := s.PutObject("alpha-docs", "a/00", []byte("newer"), "", nil)
	mustOK(t, err)
	want = df184State(t, s, roots, nil)
	up, err := s.CreateMultipartUpload("alpha-docs", "big", "", nil)
	mustOK(t, err)
	df184Refused(t, s, OwnerRequest{Op: "detach", Owner: "alpha"}, "open uploads")
	mustOK(t, s.AbortMultipartUpload("alpha-docs", "big", up))
	df184Refused(t, s, OwnerRequest{Op: "detach", Owner: "alpha"}, "older versions")
	vol := roots[2][len("volume:"):]
	h := df179Session(t, s, vol)
	df184Refused(t, s, OwnerRequest{Op: "detach", Owner: "alpha", DropHistory: true}, "is open")
	_, _, err = s.volHandles.close(h)
	mustOK(t, err)
	_, err = s.PutObject("alpha-docs", "after", []byte("a refusal opens the bucket again"), "", nil)
	mustOK(t, err)
	mustOK(t, s.DeleteObject("alpha-docs", "after"))

	df184Do(t, s, OwnerRequest{Op: "checkpoint", Owner: "alpha"})
	df184Do(t, s, OwnerRequest{Op: "checkpoint", Owner: "alpha"}) // replaces the first one's snapshots
	if n := len(df184Roots(t, s, "alpha", true)) - len(roots); n != 2 {
		t.Fatalf("%d checkpoint snapshots", n)
	}
	r := df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha", DropHistory: true})
	if r.State != ownerDetached || s.HeadBucket("alpha-docs") == nil || s.HeadBucket("alpha.small") == nil {
		t.Fatalf("%+v", r)
	}
	if h, err := s.historyRows("alpha-docs", "", ""); err != nil || len(h) > 0 {
		t.Fatal(err, h)
	}
	df184Refused(t, s, OwnerRequest{Op: "checkpoint", Owner: "alpha"}, "is detached")
	a, _ := s.ownFind("alpha")
	_, rows := s.ownRows(a, "bucket")
	if err := s.deleteSnapshot(rows[ownKey{"bucket", "alpha-docs"}].Snapshot); !errors.Is(err, errSnapshotBusy) {
		t.Fatal(err)
	}
	mustOK(t, s.CreateBucket("alpha-docs")) // the name is free
	s = df184GC(t, s)
	df145Verify(t, s)
	df184Refused(t, s, OwnerRequest{Op: "attach", Owner: "alpha"}, "another bucket alpha-docs")
	df184Do(t, s, OwnerRequest{Op: "attach", Owner: "alpha", Rename: map[string]string{"alpha-docs": "papers"}})
	moved := append([]string{"bucket:papers"}, roots[1:]...)
	df184Same(t, "attached", df184State(t, s, moved, map[string]string{"papers": "alpha-docs"}), want)
	if o := s.ownerOf("bucket", "papers"); o == nil || s.ownerOf("bucket", "alpha-docs") != nil {
		t.Fatal("the wrong bucket is owned")
	}

	// Archive, prove, delete; the rest of the store is as it was.
	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha"})
	a, _ = s.ownFind("alpha")
	file := filepath.Join(dir, "alpha.tar")
	archive := func(out string) *Store {
		o, err := s.ownFind("alpha")
		mustOK(t, err)
		l, err := s.ownArchive(o)
		mustOK(t, err)
		var roots []archiveRoot
		for _, x := range l {
			kind, id, _ := strings.Cut(x, ":")
			mustOK(t, archiveRootFlag{kind: kind, to: &roots}.Set(id))
		}
		mustOK(t, writeStream(out, func(w io.Writer) error {
			_, err := writeArchive(s, nil, roots, w, archiveOptions{codec: archGzip})
			return err
		}))
		b, err := openBundles([]string{out}, false)
		mustOK(t, err)
		t.Cleanup(func() { closeBundles(b) })
		return b
	}
	from := archive(file)
	mustOK(t, s.ownIn(from, "alpha"))
	_, err = s.VolumeFork(vol, 0)
	mustOK(t, err)
	if err := s.ownIn(from, "alpha"); !errors.Is(err, errOwner) {
		t.Fatalf("a volume more is not noticed: %v", err)
	}
	c := df179Take(t, s, "", CaptureMember{Name: "v", Kind: "volume", ID: vol})
	df184Refused(t, s, OwnerRequest{Op: "delete", Owner: "alpha"}, "capture series "+c.Series)
	mustOK(t, s.FileTreeDelete(c.Series))
	// The volume, its fork, the tree, the snapshot and two of the checkpoint.
	if r := df184Do(t, s, OwnerRequest{Op: "delete", Owner: "alpha", Plan: true}); len(r.Roots) != 6 || len(r.Blockers) > 0 {
		t.Fatalf("%+v", r)
	}
	df184Do(t, s, OwnerRequest{Op: "delete", Owner: "alpha"})
	if _, err := s.ownFind("alpha"); !errors.Is(err, errNoSuchOwner) {
		t.Fatal(err)
	}
	if got := df184State(t, s, roots[2:], nil); len(got) > 0 {
		t.Fatal(got)
	}
	s = df184GC(t, s)
	df184Same(t, "beta", df184State(t, s, other, nil), rest)
	df145Verify(t, s)

	// Into a new store, and back into the one it came from.
	d := OpenStoreT(t, filepath.Join(dir, "d"))
	mustOK(t, d.CreateBucket("alpha.small"))
	if _, err := d.ownRestore(from, "", nil, false, false); err == nil || !strings.Contains(err.Error(), "has a bucket alpha.small") {
		t.Fatal(err)
	}
	mustOK(t, d.DeleteBucket("alpha.small"))
	for _, x := range []*Store{d, s} {
		r, err := x.ownRestore(from, "alpha", map[string]string{"papers": "p"}, false, false)
		mustOK(t, err)
		if r.State != ownerAttached {
			t.Fatalf("%+v", r)
		}
		df184Same(t, "restored", df184State(t, x, append([]string{"bucket:p"}, roots[1:]...), map[string]string{"p": "alpha-docs"}), want)
		df145Verify(t, x)
	}
	// An owner archived while attached rests where it arrives, and also where it came from once it was deleted there.
	df184Do(t, s, OwnerRequest{Op: "checkpoint", Owner: "alpha"})
	live := archive(filepath.Join(dir, "live.tar"))
	if _, err := s.ownRestore(live, "", nil, false, false); err == nil || !strings.Contains(err.Error(), "is attached") {
		t.Fatal(err)
	}
	df184Do(t, s, OwnerRequest{Op: "delete", Owner: "alpha"})
	e := OpenStoreT(t, filepath.Join(dir, "e"))
	for _, x := range []*Store{e, s} {
		r, err := x.ownRestore(live, "", nil, true, false)
		if err != nil || r.State != ownerDetached {
			t.Fatal(err, r)
		}
		df184Do(t, x, OwnerRequest{Op: "attach", Owner: "alpha"})
		df184Same(t, "live", df184State(t, x, append([]string{"bucket:p"}, roots[1:]...), map[string]string{"p": "alpha-docs"}), want)
	}
	df184Same(t, "beta", df184State(t, s, other, nil), rest)
}

// Every step of every operation is cut once. After a reopen writes to half moved buckets are refused, and the same command
// ends where an uncut one does.
func TestDF184Crash(t *testing.T) {
	defer func(n int) { ownerBatch = n }(ownerBatch)
	ownerBatch = 20
	rng := rand.New(rand.NewPCG(184, 3))
	base := t.TempDir()
	s := OpenStoreT(t, filepath.Join(base, "0"))
	shared := df150Bytes(rng, 100_000)
	_, roots := df184Owner(t, s, rng, "alpha", shared)
	_, other := df184Owner(t, s, rng, "beta", shared)
	want, rest := df184State(t, s, roots, nil), df184State(t, s, other, nil)
	mustOK(t, s.Close())
	s = OpenStoreT(t, filepath.Join(base, "0"))
	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha"})
	mustOK(t, s.Close())
	mustOK(t, os.Rename(filepath.Join(base, "0"), filepath.Join(base, "detached")))
	s = OpenStoreT(t, filepath.Join(base, "detached"))
	df184Do(t, s, OwnerRequest{Op: "attach", Owner: "alpha"})
	mustOK(t, s.Close())
	mustOK(t, os.CopyFS(filepath.Join(base, "attached"), os.DirFS(filepath.Join(base, "detached"))))
	s = OpenStoreT(t, filepath.Join(base, "detached"))
	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha"})
	mustOK(t, s.Close())
	crash := errors.New("crash")
	do := func(q OwnerRequest) func(s *Store) error {
		q.Version = ownerVersion
		return func(s *Store) error { _, err := s.OwnerDo(q); return err }
	}
	cuts := 0
	for _, op := range []struct {
		from string
		run  func(s *Store) error
		end  func(s *Store) map[string]string
		want map[string]string
	}{
		{"attached", do(OwnerRequest{Op: "detach", Owner: "alpha"}), func(s *Store) map[string]string {
			df184Do(t, s, OwnerRequest{Op: "attach", Owner: "alpha"})
			return df184State(t, s, roots, nil)
		}, want},
		{"detached", do(OwnerRequest{Op: "attach", Owner: "alpha"}), func(s *Store) map[string]string { return df184State(t, s, roots, nil) }, want},
		{"attached", do(OwnerRequest{Op: "delete", Owner: "alpha"}), func(s *Store) map[string]string { return df184State(t, s, roots, nil) }, map[string]string{}},
		{"attached", do(OwnerRequest{Op: "adopt", Owner: "beta", From: "alpha", Roots: roots[1:4]}), func(s *Store) map[string]string {
			if got := df184Roots(t, s, "beta", false); len(got) != len(other)+3 {
				t.Fatal(got)
			}
			return df184State(t, s, roots, nil)
		}, want},
	} {
		for nth := 1; ; nth++ {
			at := filepath.Join(base, fmt.Sprint("cut", cuts))
			mustOK(t, os.CopyFS(at, os.DirFS(filepath.Join(base, op.from))))
			s := OpenStoreT(t, at)
			cut := func() (cut bool) {
				n := nth
				defer func() {
					if testHook = nil; cut {
						if r := recover(); r != crash {
							t.Fatal(r)
						}
					}
				}()
				testHook = func(p string) {
					if p == hookOwnerStep {
						if n--; n == 0 {
							cut = true
							panic(crash)
						}
					}
				}
				mustOK(t, op.run(s))
				return false
			}()
			if cut {
				cuts++
				s = OpenStoreT(t, at)
				NewServer(s, Credentials{}, defaultRegion)
				o, err := s.ownFind("alpha")
				if err == nil && s.ownState(o) != ownerAttached && s.ownState(o) != ownerDetached {
					for _, x := range roots[:2] {
						b := x[len("bucket:"):]
						if s.HeadBucket(b) != nil {
							continue
						}
						if _, err := s.PutObject(b, "meanwhile", []byte("x"), "", nil); !errors.Is(err, errSlowDown) {
							t.Fatalf("%s: a write to a half moved bucket: %v", s.ownState(o), err)
						}
						if _, err := s.CreateMultipartUpload(b, "meanwhile", "", nil); !errors.Is(err, errSlowDown) {
							t.Fatal(err)
						}
					}
				}
				mustOK(t, op.run(s))
			}
			df184Same(t, fmt.Sprintf("%s cut %d", op.from, nth), op.end(s), op.want)
			df184Same(t, "beta", df184State(t, s, other, nil), rest)
			df145Verify(t, s)
			mustOK(t, s.Close())
			mustOK(t, os.RemoveAll(at))
			if !cut {
				if nth < 2 {
					t.Fatal("nothing was cut")
				}
				break
			}
		}
	}
	t.Logf("%d cuts", cuts)
}

// A build before owners writes to a bucket that a crash left half detached. Detaching goes no further, and attach keeps what was
// written beside what had gone.
func TestDF184OlderWriter(t *testing.T) {
	defer func(n int) { ownerBatch, testHook = n, nil }(ownerBatch)
	ownerBatch = 3
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	mustOK(t, s.CreateBucket("b"))
	for i := range 9 {
		_, err := s.PutObject("b", fmt.Sprint(i), []byte("old"), "", nil)
		mustOK(t, err)
	}
	df184Do(t, s, OwnerRequest{Op: "create", Name: "o"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "o", Roots: []string{"bucket:b"}})
	crash := errors.New("crash")
	func() {
		defer func() {
			if r := recover(); r != crash {
				t.Fatal(r)
			}
		}()
		testHook = func(p string) {
			if s.buckets["b"].count == 6 && p == hookOwnerStep {
				panic(crash)
			}
		}
		df184Do(t, s, OwnerRequest{Op: "detach", Owner: "o"})
	}()
	testHook = nil
	s = OpenStoreT(t, dir) // nobody has asked for owners, as in an older build
	for _, k := range []string{"0", "7", "more"} {
		_, err := s.PutObject("b", k, []byte("new "+k), "", nil)
		mustOK(t, err)
	}
	df184Refused(t, s, OwnerRequest{Op: "detach", Owner: "o"}, errOwnerChanged.Error())
	df184Do(t, s, OwnerRequest{Op: "attach", Owner: "o"})
	for range 2 {
		for _, k := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "more"} {
			want := "old"
			if k == "0" || k == "7" || k == "more" {
				want = "new " + k
			}
			_, b, err := s.GetObject("b", k)
			if err != nil || string(b) != want {
				t.Fatalf("%s: %v %q, want %q", k, err, b, want)
			}
		}
		df184Do(t, s, OwnerRequest{Op: "detach", Owner: "o", DropHistory: true})
		df184Do(t, s, OwnerRequest{Op: "attach", Owner: "o"})
	}
	df145Verify(t, s)
}

// A group of commits that is larger than one publication unit is still committed: deletions of long keys in one request, those
// beside it, and an owner's bucket as it goes and comes.
func TestDF184LargeGroups(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	long := strings.Repeat("x", 900)
	fill := func(n int) (reqs []*rootCommitReq) {
		man := manifestV1{}
		e, err := s.PutObject("b", "first", []byte("v"), "", nil)
		mustOK(t, err)
		_, man, err = s.HeadObject("b", "first")
		mustOK(t, err)
		for i := range n {
			reqs = append(reqs, &rootCommitReq{bucket: "b", key: fmt.Sprintf("%05d%s", i, long), manUUID: e.manifestUUID, manSHA: e.manifestSHA256, man: man})
		}
		return reqs
	}
	puts := fill(1000)
	s.submitRootCommits(puts)
	dels := make([]*rootCommitReq, 0, len(puts))
	for i, r := range puts {
		if r.err != nil || r.entry == nil {
			t.Fatalf("put %d: %v", i, r.err)
		}
		dels = append(dels, &rootCommitReq{bucket: "b", key: r.key, deleteRoot: true})
	}
	dels = append(dels, &rootCommitReq{bucket: "none", key: "k"}, &rootCommitReq{bucket: "b", key: "absent", deleteRoot: true})
	s.submitRootCommits(dels)
	for i, r := range dels {
		if want := i < 1000; r.applied != want || (r.err != nil) != (i == 1000) {
			t.Fatalf("delete %d: %v, applied %v", i, r.err, r.applied)
		}
	}
	for n := 600; n < 2400; n += 45 { // sizes around the limit
		reqs := fill(n)
		for i, r := range reqs {
			r.key = fmt.Sprintf("s%d", i)
			r.deleteRoot = n%2 == 1
		}
		s.submitRootCommits(reqs)
		for _, r := range reqs {
			mustOK(t, r.err)
		}
	}
	for i := range 2400 {
		mustOK(t, s.DeleteObject("b", fmt.Sprintf("s%d", i)))
	}
	s.submitRootCommits(fill(5000))
	df184Do(t, s, OwnerRequest{Op: "create", Name: "o"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "o", Roots: []string{"bucket:b"}})
	want := df184Keys(t, s, "b")
	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "o", DropHistory: true})
	df184Do(t, s, OwnerRequest{Op: "attach", Owner: "o"})
	dir := s.root
	mustOK(t, s.Close())
	s = OpenStoreT(t, dir)
	if got := df184Keys(t, s, "b"); len(want) != 5001 || !slices.Equal(got, want) {
		t.Fatalf("%d keys, want %d", len(got), len(want))
	}
	df145Verify(t, s)
}

func df184Keys(t *testing.T, s *Store, bucket string) (out []string) {
	t.Helper()
	l, err := s.captureSnapshotEntries(bucket, "")
	mustOK(t, err)
	for _, e := range l {
		out = append(out, e.Key+e.ManifestUUID)
	}
	return out
}

// While clients write, an owner is detached and attached again and again. Every acknowledged write is there at the end, in
// the bucket it was made in, and nobody else's writes wait or fail.
func TestDF184Concurrent(t *testing.T) {
	s := df163Open(t, t.TempDir())
	for _, b := range []string{"mine", "yours"} {
		mustOK(t, s.CreateBucket(b))
		df184Do(t, s, OwnerRequest{Op: "create", Name: b})
		df184Do(t, s, OwnerRequest{Op: "adopt", Owner: b, Roots: []string{"bucket:" + b}})
	}
	var stop atomic.Bool
	var wg sync.WaitGroup
	acked := make([]int, 4)
	for w := range acked {
		wg.Go(func() {
			b := []string{"mine", "yours"}[w%2]
			for i := 0; !stop.Load(); i++ {
				_, err := s.PutObject(b, fmt.Sprintf("%d/%d", w, acked[w]), fmt.Append(nil, w, i), "", nil)
				switch {
				case err == nil:
					acked[w]++
				case b == "yours" || !errors.Is(err, errNoSuchBucket) && !errors.Is(err, errSlowDown):
					t.Errorf("%s: %v", b, err)
					return
				}
			}
		})
	}
	wg.Go(func() { // snapshots of both, each with its owner
		for !stop.Load() {
			for _, b := range []string{"mine", "yours"} {
				d, err := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: b}, s.publishSnapshotData)
				if err != nil && !(b == "mine" && errors.Is(err, errNoSuchBucket)) {
					t.Error(err)
				} else if err == nil {
					if o := s.ownerOf("snapshot", d.SnapshotID); o == nil && b == "yours" || o != nil && o.id != df184ID(s, b) {
						t.Errorf("a snapshot of %s has the owner %v", b, o)
					}
				}
			}
		}
	})
	for range 12 {
		time.Sleep(10 * time.Millisecond)
		df184Do(t, s, OwnerRequest{Op: "detach", Owner: "mine"})
		df184Do(t, s, OwnerRequest{Op: "attach", Owner: "mine"})
	}
	stop.Store(true)
	wg.Wait()
	for w, n := range acked {
		if n == 0 {
			t.Fatalf("writer %d never got through", w)
		}
		for i := range n {
			if _, err := s.lookupObject([]string{"mine", "yours"}[w%2], fmt.Sprintf("%d/%d", w, i)); err != nil {
				t.Fatalf("writer %d, %d of %d: %v", w, i, n, err)
			}
		}
	}
	df145Verify(t, s)
}

func df184ID(s *Store, name string) string {
	if o, err := s.ownFind(name); err == nil {
		return o.id
	}
	return ""
}

// One owner's view over HTTP: what each operation shows and makes, and that whatever is not listed is refused.
func TestDF184View(t *testing.T) {
	rng := rand.New(rand.NewPCG(184, 4))
	_, srv, creds, region := newSyncTestServer(t)
	s := srv.store
	ts := httptest.NewServer(srv)
	defer ts.Close()
	_, mine := df184Owner(t, s, rng, "alpha", []byte("same"))
	_, theirs := df184Owner(t, s, rng, "beta", []byte("same"))
	mustOK(t, s.CreateBucket("nobody"))
	c := df179Take(t, s, "", CaptureMember{Name: "x", Kind: "snapshot", Bucket: "beta-docs"})
	id := func(l []string, i int) string { _, x, _ := strings.Cut(l[i], ":"); return x }
	cfg := baseDirSyncCfg(ts, creds, region)
	cfg.Endpoint += zeros3OwnerPrefix + "alpha"
	do := func(method, path, body string, h ...string) (int, string) {
		t.Helper()
		var hd map[string]string
		if len(h) > 0 {
			hd = map[string]string{h[0]: h[1]}
		}
		resp, b, err := cfg.signAndDo(t.Context(), method, path, []byte(body), hd)
		mustOK(t, err)
		return resp.StatusCode, string(b)
	}

	// Lists.
	if code, b := do("GET", "/", ""); code != 200 || strings.Count(b, "<Name>") != 2 || strings.Contains(b, "beta") {
		t.Fatal(code, b)
	}
	for _, x := range []struct {
		path string
		i    int
	}{{zeros3SnapshotListPath, 4}, {zeros3VolumePrefix + "list", 2}} {
		if code, b := do("GET", x.path, ""); code != 200 || !strings.Contains(b, id(mine, x.i)) || strings.Contains(b, id(theirs, x.i)) {
			t.Fatal(x.path, code, b)
		}
	}
	if code, b := do("GET", zeros3CapturePath, ""); code != 200 || strings.TrimSpace(b) != "[]" {
		t.Fatal(code, b)
	}
	if code, b := do("GET", zeros3OwnerPath, ""); code != 200 || !strings.Contains(b, `"name":"alpha"`) || strings.Contains(b, "beta") {
		t.Fatal(code, b)
	}

	// The same requests on this owner's roots and on the other's, which look as if there were none.
	js := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	for _, x := range []struct {
		name string
		call func(l []string, b string) (method, path, body string)
		none int
	}{
		{"get", func(l []string, b string) (string, string, string) { return "GET", "/" + b + "/a/01", "" }, 404},
		{"range", func(l []string, b string) (string, string, string) {
			return "GET", zeros3RangesPath + "?bucket=" + b + "&key=a/01&r=0-1", ""
		}, 404},
		{"head", func(l []string, b string) (string, string, string) { return "HEAD", "/" + b, "" }, 404},
		{"list", func(l []string, b string) (string, string, string) { return "GET", "/" + b + "?list-type=2", "" }, 404},
		{"put", func(l []string, b string) (string, string, string) { return "PUT", "/" + b + "/new", "x" }, 404},
		{"delete objects", func(l []string, b string) (string, string, string) {
			return "POST", "/" + b + "?delete", "<Delete><Object><Key>new</Key></Object></Delete>"
		}, 404},
		{"describe", func(l []string, b string) (string, string, string) {
			return "GET", zeros3SyncObjectPath + "?bucket=" + b + "&key=a/01", ""
		}, 404},
		{"tree file", func(l []string, b string) (string, string, string) { return "GET", "/tree-" + id(l, 3) + "/f", "" }, 404},
		{"snapshot", func(l []string, b string) (string, string, string) {
			return "GET", zeros3SnapshotShowPath + "?id=" + id(l, 4), ""
		}, 404},
		{"snapshot create", func(l []string, b string) (string, string, string) {
			return "POST", zeros3SnapshotCreatePath, js(map[string]string{"bucket": b})
		}, 404},
		{"volume", func(l []string, b string) (string, string, string) {
			return "GET", zeros3VolumePrefix + "show?volume=" + id(l, 2), ""
		}, 404},
		{"volume read", func(l []string, b string) (string, string, string) {
			return "GET", zeros3VolumePrefix + "read?volume=" + id(l, 2) + "&offset=0&length=10", ""
		}, 404},
		{"volume fork", func(l []string, b string) (string, string, string) {
			return "POST", zeros3VolumePrefix + "fork", js(map[string]string{"volume": id(l, 2)})
		}, 404},
		{"volume to object", func(l []string, b string) (string, string, string) {
			return "POST", zeros3VolumePrefix + "export-object", js(map[string]any{"volume": id(mine, 2), "generation": 1, "bucket": b, "key": "img"})
		}, 404},
		{"export", func(l []string, b string) (string, string, string) {
			return "GET", zeros3ExportPath + "?format=tar&snapshot=" + id(l, 4), ""
		}, 404},
		{"archive", func(l []string, b string) (string, string, string) {
			return "GET", zeros3ExportPath + "?format=archive&compression=off&tree=" + id(mine, 3) + "&volume=" + id(l, 2) + "@all", ""
		}, 404},
		{"compose", func(l []string, b string) (string, string, string) {
			return "POST", zeros3ComposePath, js(ComposeRequest{Version: 1, Bucket: "alpha-docs", Key: "c", Sources: []ComposeSource{{Bucket: "alpha-docs", Key: "a/01"}, {Bucket: b, Key: "a/02"}, {Tree: id(l, 3), Path: "f"}}})
		}, 404},
		{"compose into", func(l []string, b string) (string, string, string) {
			return "POST", zeros3ComposePath, js(ComposeRequest{Version: 1, Bucket: b, Key: "c2", Sources: []ComposeSource{{Volume: id(mine, 2)}}})
		}, 404},
		{"capture", func(l []string, b string) (string, string, string) {
			return "POST", zeros3CapturePath, js(CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "n", Members: []CaptureMember{{Name: "b", Kind: "snapshot", Bucket: b}, {Name: "v", Kind: "volume", ID: id(l, 2)}}})
		}, 404},
		{"snapshot delete", func(l []string, b string) (string, string, string) {
			return "DELETE", zeros3SnapshotDeletePath + "?id=" + id(l, 4), ""
		}, 404},
	} {
		m, p, b := x.call(mine, "alpha-docs")
		if code, res := do(m, p, b); code != 200 {
			t.Fatalf("%s: %d %.300s", x.name, code, res)
		}
		before := df184State(t, s, theirs, nil)
		m, p, b = x.call(theirs, "beta-docs")
		if code, res := do(m, p, b); code != x.none {
			t.Fatalf("%s of the other owner: %d %.300s", x.name, code, res)
		}
		df184Same(t, x.name, df184State(t, s, theirs, nil), before)
	}
	for _, src := range []string{"alpha-docs", "beta-docs"} {
		if code, b := do("PUT", "/alpha.small/copy", "", "x-amz-copy-source", "/"+src+"/a/01"); (code == 200) != (src == "alpha-docs") {
			t.Fatal(src, code, b)
		}
	}
	if code, _ := do("GET", zeros3CapturePath+"?series="+c.Series, ""); code != 404 {
		t.Fatal(code)
	}
	if code, _ := do("GET", "/nobody?list-type=2", ""); code != 404 {
		t.Fatal(code)
	}

	// Handles are the owner's too.
	h := df179Session(t, s, id(theirs, 2))
	if code, b := do("PUT", zeros3VolumePrefix+"write?offset=0&handle="+h.id, "data"); code != 404 {
		t.Fatal(code, b)
	}

	// What is made here is the owner's.
	for name, code := range map[string]int{"fresh": 200, "alpha-docs": 200, "beta-docs": 409, "nobody": 409} {
		if got, b := do("PUT", "/"+name, ""); got != code {
			t.Fatal(name, got, b)
		}
	}
	code, b := do("POST", zeros3VolumePrefix+"create", `{"size":4096}`)
	var v struct{ Volume string }
	if json.Unmarshal([]byte(b), &v); code != 200 || s.ownerOf("volume", v.Volume) == nil || s.ownerOf("bucket", "fresh") == nil {
		t.Fatal(code, b)
	}
	if r, _ := s.OwnerShow("alpha"); r.Counts["tree"] != 2 || r.Counts["volume"] != 3 || r.Counts["bucket"] != 3 { // a capture; a fork, a new one
		t.Fatalf("%+v", r.Counts)
	}
	if code, b := do("GET", zeros3ExportPath+"?format=archive&compression=off&all=1", ""); code != 200 || !strings.Contains(b, id(mine, 2)) || strings.Contains(b, id(theirs, 2)) {
		t.Fatal(code, len(b))
	}

	// Every other native path of the engine is refused, and discovery does not announce it.
	src, err := os.ReadFile("zeros3.go")
	mustOK(t, err)
	paths := map[string]bool{}
	for _, m := range regexp.MustCompile(`"(/_zeros3/v[0-9][^" ]*)"`).FindAllStringSubmatch(string(src), -1) {
		paths[m[1]] = true
	}
	refused := 0
	for p := range paths {
		for _, m := range []string{"GET", "POST", "PUT", "DELETE"} {
			if ownerOps[m+" "+p] || strings.HasPrefix(p, zeros3VolumePrefix) {
				continue
			}
			if code, b := do(m, p, "{}"); code != 501 {
				t.Fatalf("%s %s: %d %.200s", m, p, code, b)
			}
			refused++
		}
	}
	if refused < 100 {
		t.Fatalf("only %d operations were tried", refused)
	}
	if _, err := discoverZeroS3Sync(cfg); err == nil {
		t.Fatal("delta sync is not served for one owner")
	}
	d, err := discoverZeroS3(cfg)
	if err != nil || d.Owner == "" || d.DeltaSync || d.Pool > 0 || !slices.Equal(d.RootTransfer, []string{"volume", "tree"}) || d.Capture == 0 || d.Volumes == nil {
		t.Fatalf("%v %+v", err, d)
	}

	// The prefix is signed. A detached or unknown owner has no view; the store itself has all.
	bad := cfg
	bad.HTTPClient = &http.Client{Transport: df184Swap{}}
	resp, _, err := bad.signAndDo(t.Context(), "GET", "/alpha-docs/a/01", nil, nil)
	if err != nil || resp.StatusCode != 403 {
		t.Fatal(err, resp)
	}
	df184Do(t, s, OwnerRequest{Op: "detach", Owner: "alpha", DropHistory: true})
	if code, b := do("GET", "/alpha-docs/a/01", ""); code != 403 || !strings.Contains(b, "is detached") {
		t.Fatal(code, b)
	}
	if code, _ := do("GET", zeros3OwnerPath, ""); code != 200 {
		t.Fatal(code)
	}
	cfg.Endpoint = ts.URL + zeros3OwnerPrefix + "nobody"
	if code, b := do("GET", "/", ""); code != 403 || !strings.Contains(b, "no such owner") {
		t.Fatal(code, b)
	}
	cfg.Endpoint = ts.URL
	if code, _ := do("GET", "/beta-docs/a/01", ""); code != 200 {
		t.Fatal(code)
	}
	if code, b := do("GET", zeros3OwnerPath+"?"+url.Values{"owner": {"alpha"}, "archive": {"1"}}.Encode(), ""); code != 200 || !strings.Contains(b, `"archive"`) {
		t.Fatal(code, b)
	}
	if code, b := do("POST", zeros3OwnerPath, `{"version":1,"op":"attach","owner":"alpha"}`); code != 200 || !strings.Contains(b, ownerAttached) {
		t.Fatal(code, b)
	}
}

// df184Swap sends a request to another owner than it was signed for.
type df184Swap struct{}

func (df184Swap) RoundTrip(r *http.Request) (*http.Response, error) {
	r.URL.Path = strings.Replace(r.URL.Path, "/alpha/", "/beta/", 1)
	r.URL.RawPath = ""
	return http.DefaultTransport.RoundTrip(r)
}
