package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df211Keys are names that no directory could hold side by side.
var df211Keys = []string{"n", "a", "a/", "a//b", "a/b", ".", "..", "x/../y", "Ä", "A\u0308", "sp ace", "q?#%2F", "/lead", "COM1", "nl\nx"}

// df211App is an application of objects with such names, a tree and a volume, and the number of what was written last.
type df211App struct {
	t      *testing.T
	s      *Store
	rng    *rand.Rand
	n      int
	series string
}

func newDF211App(t *testing.T, s *Store, seed uint64) *df211App {
	a := &df211App{t: t, s: s, rng: rand.New(rand.NewPCG(211, seed))}
	mustOK(t, s.CreateBucket("shop"))
	w := df150New(t, s)
	for i := range 40 {
		df150Put(t, w, fmt.Sprintf("f%02d", i), a.bytes(20_000))
	}
	tree := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	vol := df179Volume(t, s, 8<<20)
	for _, k := range df211Keys {
		must2(s.PutObject("shop", "docs/"+k, a.bytes(9000), "text/x", map[string]string{"k": k[:1]}))
	}
	must2(s.PutObject("shop", "docs/long", a.bytes(1<<20), "", nil))
	must2(s.PutObject("shop", "other", []byte("not a member"), "", nil))
	vw := must2(s.VolumeOpenWriter(vol, 0))
	must2(vw.WriteAt(a.bytes(3<<20), 0))
	must2(vw.Commit())
	mustOK(t, vw.Close())
	a.series = df179Take(t, s, "", CaptureMember{Name: "docs", Kind: "snapshot", Bucket: "shop", Prefix: "docs"}, CaptureMember{Name: "conf", Kind: "tree", ID: tree}, CaptureMember{Name: "disk", Kind: "volume", ID: vol}).Series
	return a
}

func (a *df211App) bytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(a.rng.Uint32())
	}
	return b
}

func df211Members(t *testing.T, s *Store, series string) map[string]*CaptureMember {
	t.Helper()
	out := map[string]*CaptureMember{}
	c := must2(s.CaptureAt(series, 0, false))
	for i := range c.Members {
		out[c.Members[i].Name] = &c.Members[i]
	}
	return out
}

// edit changes parts of a series' members as they are in s.
func (a *df211App) edit(s *Store, series, what string, name string, data []byte) {
	a.t.Helper()
	m := df211Members(a.t, s, series)[what]
	switch {
	case m.Kind == "snapshot" && data == nil:
		mustOK(a.t, s.DeleteObject(m.Bucket, m.listPrefix()+name))
	case m.Kind == "snapshot":
		must2(s.PutObject(m.Bucket, m.listPrefix()+name, data, "", nil))
	case m.Kind == "tree":
		w := must2(s.FileTreeOpen(m.ID, 0))
		if data == nil {
			mustOK(a.t, w.Remove(name))
		} else {
			df150Put(a.t, w, name, data)
		}
		df150Commit(a.t, w)
		mustOK(a.t, w.Close())
	default:
		vw := must2(s.VolumeOpenWriter(m.ID, 0))
		var off int64
		fmt.Sscan(name, &off)
		must2(vw.WriteAt(data, off))
		must2(vw.Commit())
		mustOK(a.t, vw.Close())
	}
}

// df211State is all that the members of a series have now, or in capture gen, by member and name.
func df211State(t *testing.T, s *Store, series string, gen uint64) map[string]string {
	t.Helper()
	c := must2(s.CaptureAt(series, gen, false))
	x, err := (*captureSide)(nil), error(nil)
	if gen == 0 {
		x, err = s.captureSideNow(c.Members)
	} else {
		x, err = s.captureSideAt(series, gen)
	}
	mustOK(t, err)
	defer x.hold.close()
	out := map[string]string{}
	for i := range x.members {
		m := &x.members[i]
		switch m.Kind {
		case "volume":
			r := x.hold.vols[volKey(m.ID, m.Generation)]
			b := make([]byte, r.root.Size)
			if _, err := r.ReadAt(b, 0); err != nil && err != io.EOF {
				t.Fatal(err)
			}
			out[m.Name] = string(b)
		case "tree":
			for p, v := range df207State(t, s, m.ID, m.Generation) {
				out[m.Name+"|"+p] = v
			}
		default:
			for _, e := range x.entries[i] {
				sha, err := decodeHexSHA256(e.ManifestSHA256)
				mustOK(t, err)
				_, man, err := s.readBundleManifest(bundleManifestRef{e.ManifestUUID, sha})
				mustOK(t, err)
				b, err := s.manifestBytes(man)
				mustOK(t, err)
				out[m.Name+"|"+strings.TrimPrefix(e.Key, m.listPrefix())] = fmt.Sprint(e.ContentType, man.Metadata, string(b))
			}
		}
	}
	return out
}

func df211Same(t *testing.T, what string, got, want map[string]string) {
	t.Helper()
	for k := range want {
		if v, ok := got[k]; !ok || v != want[k] {
			t.Fatalf("%s: %q: there %v, %d bytes, want %d", what, k, ok, len(v), len(want[k]))
		}
	}
	if len(got) != len(want) {
		t.Fatalf("%s: %d parts, want %d", what, len(got), len(want))
	}
}

func df211Fork(t *testing.T, s *Store, of string) *CaptureResult {
	t.Helper()
	return must2(s.captureFork(context.Background(), &CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "work", Fork: &CaptureForkRequest{Of: of}}))
}

func df211Apply(s *Store, to, of string, take ...string) (*CaptureApplied, error) {
	q := &CaptureApply{Of: of, Take: map[string]string{}}
	for i := 0; i+1 < len(take); i += 2 {
		q.Take[take[i]] = take[i+1]
	}
	return s.CaptureApply(context.Background(), CaptureRequest{Version: 1, Series: to, Operation: newUUIDv7(), Apply: q}, 100)
}

func df211Export(t *testing.T, s *Store, series string, gen, since uint64, full bool) (string, ChangesStats) {
	t.Helper()
	var b bytes.Buffer
	st := must2(s.ExportChanges(series, gen, since, full, []uint8{archGzip, archLZMA}[gen%2], 2, &b, nil))
	name := filepath.Join(t.TempDir(), "changes.tar")
	mustOK(t, os.WriteFile(name, b.Bytes(), 0o600))
	if x := must2(inspectChanges(name, true)); x.ID != st.ID || x.Chunks != st.Chunks || x.Content != st.Content || x.Metadata != st.Metadata || x.FileBytes != st.FileBytes || x.FileBytes != int64(b.Len()) {
		t.Fatalf("written %+v, read %+v", st, x)
	}
	return name, st
}

func df211Import(s *Store, name string) (ChangesImported, error) {
	return importChanges(rootTransferConfig{Dest: s.viewClient(), Workers: 2, WireMbit: 100}, name)
}

func df211Send(t *testing.T, from, to *Store, series string, gen uint64) {
	t.Helper()
	must2(sendCapture(rootTransferConfig{Source: from.viewClient(), Dest: to.viewClient(), ID: series, Generation: gen, Workers: 2}))
}

// An application is forked, the fork edited here and in a store that got only its changes, and all of it comes home while the application
// goes on. Every state is compared byte for byte, every name comes back as it was.
func TestDF211Lifecycle(t *testing.T) {
	dir := t.TempDir()
	home, away := df163Open(t, dir+"/home"), df163Open(t, dir+"/away")
	a := newDF211App(t, home, 1)
	base := df211State(t, home, a.series, 1)
	df211Send(t, home, away, a.series, 1)

	w := df211Fork(t, home, a.series)
	if w.Fork == nil || w.Fork.Of != a.series+"@1" || must2(home.CaptureAt(a.series, 0, false)).Generation != 1 {
		t.Fatalf("%+v", w)
	}
	df211Same(t, "the fork", df211State(t, home, w.Series, 0), base)
	df211Same(t, "its capture", df211State(t, home, w.Series, 1), base)
	for i, m := range w.Members {
		if o := w.Fork.Members[i]; m.Kind != "snapshot" && m.ID == o.ID || m.Kind == "snapshot" && m.Bucket == o.Bucket {
			t.Fatalf("member %s has the name of what it was made from", m.Name)
		}
	}

	// Edits of one side are not seen on the other.
	big := a.bytes(100_000)
	a.edit(home, w.Series, "docs", "a//b", big)
	a.edit(home, w.Series, "docs", "a/", nil)
	long := df211State(t, home, w.Series, 0)["docs|long"]
	a.edit(home, w.Series, "docs", "long", append([]byte(long[len(long)-1<<20:][:700_000]), long[len(long)-(1<<20-700_000)+1:]...)) // a byte less
	a.edit(home, w.Series, "docs", "new/", []byte("n"))
	a.edit(home, w.Series, "conf", "f03", big[:30_000])
	a.edit(home, w.Series, "conf", "more", big[30_000:60_000])
	a.edit(home, w.Series, "conf", "f05", nil)
	a.edit(home, w.Series, "disk", "4096", big[:8192])
	df211Same(t, "the application", df211State(t, home, a.series, 0), base)
	work := df211State(t, home, w.Series, 0)
	df179Take(t, home, w.Series)

	// Only what changed travels, and the other store has the very same roots.
	file, st := df211Export(t, home, w.Series, 2, 0, false)
	if st.Content > 100_000+30_000+30_000+8192+1+2*cdcMaxChunkSize || st.Base != a.series+"@1" || len(st.Needs) != 3 || len(st.Needs[0].Any) != 2 || st.Changes.Members[0].Added != 1 || st.Changes.Members[0].Removed != 1 {
		t.Fatalf("%+v", st)
	}
	before := must2(away.FileTrees())
	r := must2(df211Import(away, file))
	if r.Status != "imported" || r.Bytes > st.Content+st.Metadata || r.Objects["docs"] != "s3://"+workBucket+w.Series+"/docs/" || len(before) != 2 {
		t.Fatalf("%+v", r)
	}
	if c := must2(away.CaptureVerify(w.Series, 2)); len(c.Missing) > 0 || c.Commitment != must2(home.CaptureAt(w.Series, 2, false)).Commitment || c.Fork == nil {
		t.Fatalf("%+v", c)
	}
	df211Same(t, "what arrived", df211State(t, away, w.Series, 2), work)
	df211Same(t, "what can be changed there", df211State(t, away, w.Series, 0), work)
	if again := must2(df211Import(away, file)); again.Status != "present" || again.Chunks != 0 {
		t.Fatalf("again: %+v", again)
	}

	// The work goes on there, and only that comes back.
	a.edit(away, w.Series, "docs", "a//b", []byte("short"))
	a.edit(away, w.Series, "docs", "late", big[60_000:])
	a.edit(away, w.Series, "conf", "more", nil)
	a.edit(away, w.Series, "conf", "f07", []byte("two generations more")) // than the store has that gets them
	a.edit(away, w.Series, "disk", "3000000", big[:5000])
	df179Take(t, away, w.Series)
	work = df211State(t, away, w.Series, 0)
	file, st = df211Export(t, away, w.Series, 3, 2, false)
	if st.Content > 40_000+5+3*4096 {
		t.Fatalf("%+v", st)
	}
	must2(df211Import(home, file))
	df211Same(t, "at home again", df211State(t, home, w.Series, 0), work)

	// Meanwhile the application changed other objects.
	a.edit(home, a.series, "docs", "n", []byte("ours"))
	a.edit(home, a.series, "docs", "a", nil)
	want := maps.Clone(work)
	want["docs|n"] = df211State(t, home, a.series, 0)["docs|n"]
	delete(want, "docs|a")
	plan := must2(home.CaptureApply(context.Background(), CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: w.Series, DryRun: true}}, 9))
	if plan.Capture != nil || plan.Members[0].Status != "merged" || plan.Members[1].Status != "taken" || must2(home.CaptureAt(a.series, 0, false)).Generation != 1 {
		t.Fatalf("%+v", plan)
	}
	ours := df211State(t, home, a.series, 0)
	req := CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: w.Series + "@3"}}
	got := must2(home.CaptureApply(context.Background(), req, 9))
	if got.Base != a.series+"@1" || got.Before != a.series+"@2" || got.Capture.Generation != 3 || got.Capture.Applied.Of != w.Series+"@3" || got.Members[0].Own != 2 || got.Members[0].Taken != 5 {
		t.Fatalf("%+v %+v", got, got.Members)
	}
	df211Same(t, "applied", df211State(t, home, a.series, 0), want)
	df211Same(t, "its capture", df211State(t, home, a.series, 3), want)
	df211Same(t, "the workspace afterwards", df211State(t, home, w.Series, 0), work)
	if again := must2(home.CaptureApply(context.Background(), req, 9)); !again.Capture.Present || again.Capture.Commitment != got.Capture.Commitment {
		t.Fatalf("again: %+v", again)
	}
	if none := must2(df211Apply(home, a.series, w.Series)); none.Capture != nil || none.Base != w.Series+"@3" {
		t.Fatalf("nothing is left to apply: %+v", none)
	}
	must2(home.CaptureRevert(context.Background(), CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: 2}}, 0))
	df211Same(t, "taken back", df211State(t, home, a.series, 0), ours)
	if r := must2(df211Apply(home, a.series, w.Series)); r.Base != a.series+"@1" || r.Capture == nil { // what was taken back is not common any more
		t.Fatalf("%+v", r)
	}
	df211Same(t, "applied again", df211State(t, home, a.series, 0), want)

	// Without the workspace, the application is whole.
	d := must2(home.WorkspaceDelete(w.Series))
	if d.Roots != 2 || !d.Bucket || d.Captures != 3 {
		t.Fatalf("%+v", d)
	}
	must2(home.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20}))
	mustOK(t, home.Close())
	home = df163Open(t, dir+"/home")
	a.s = home
	df211Same(t, "after the workspace", df211State(t, home, a.series, 0), want)
	for _, s := range []*Store{home, away} {
		if rep := must2(s.Verify(true)); !rep.OK() {
			t.Fatal(rep.Issues)
		}
	}
	if home.HeadBucket(workBucket+w.Series) == nil || len(must2(home.FileTrees())) != 2 {
		t.Fatal("something of the workspace is left")
	}
}

// Objects of three random states are merged as a reference says, that knows only names and contents.
func TestDF211MergeModel(t *testing.T) {
	seeds := 12
	for seed := range uint64(seeds) {
		s := df163Open(t, t.TempDir())
		rng := rand.New(rand.NewPCG(seed, 2110))
		mustOK(t, s.CreateBucket("b"))
		put := func(m *CaptureMember, k string, v int) {
			if v < 0 {
				if err := s.DeleteObject(m.Bucket, m.listPrefix()+k); err != nil && !errors.Is(err, errNoSuchKey) {
					t.Fatal(err)
				}
				return
			}
			must2(s.PutObject(m.Bucket, m.listPrefix()+k, fmt.Appendf(nil, "%d", v), "", nil))
		}
		app := &CaptureMember{Name: "o", Kind: "snapshot", Bucket: "b", Prefix: "p"}
		names := append([]string{"b/c", "b/", "b", "zz"}, df211Keys...)
		sides := [3]map[string]int{{}, {}, {}} // base, ours, theirs
		for _, k := range names {
			if rng.IntN(3) > 0 {
				sides[0][k] = rng.IntN(3)
				put(app, k, sides[0][k])
			}
		}
		series := df179Take(t, s, "", *app).Series
		w := df211Fork(t, s, series)
		for round := range 3 {
			sides[1], sides[2] = maps.Clone(sides[0]), maps.Clone(sides[0])
			touched := [3]map[string]bool{{}, {}, {}}
			for i, m := range []*CaptureMember{app, &w.Members[0]} {
				for _, k := range names {
					if rng.IntN(5) == 0 {
						v := rng.IntN(5) - 1
						if put(m, k, v); v < 0 {
							delete(sides[i+1], k)
						} else {
							sides[i+1][k] = v
						}
						touched[i+1][k] = true // a new version, even with the old content
					}
				}
			}
			want, conflicts := map[string]int{}, map[string]bool{}
			for _, k := range names {
				_, inB := sides[0][k]
				o, inO := sides[1][k]
				v, inT := sides[2][k]
				ch := [2]bool{touched[1][k] && (inB || inO), touched[2][k] && (inB || inT)}
				switch {
				case ch[0] && ch[1] && (inO != inT || o != v):
					conflicts[k] = true
				case ch[1] && !ch[0]:
					if inT {
						want[k] = v
					}
				default:
					if inO {
						want[k] = o
					}
				}
			}
			before := df211State(t, s, series, 0)
			r := must2(df211Apply(s, series, w.Series))
			got := map[string]bool{}
			for _, c := range r.Members[0].Conflicts {
				got[c.Path] = true
			}
			if !maps.Equal(got, conflicts) {
				t.Fatalf("seed %d round %d: conflicts %v, want %v", seed, round, got, conflicts)
			}
			if len(conflicts) > 0 {
				df211Same(t, "with conflicts", df211State(t, s, series, 0), before)
				side := []string{"ours", "theirs"}[rng.IntN(2)]
				for k := range conflicts {
					if v, ok := sides[map[string]int{"ours": 1, "theirs": 2}[side]][k]; ok {
						want[k] = v
					}
				}
				r = must2(df211Apply(s, series, w.Series, "o", side))
			}
			if r.Refused != "" {
				t.Fatalf("%+v", r)
			}
			now := df211State(t, s, series, 0)
			if len(now) != len(want) {
				t.Fatalf("seed %d round %d: %d objects, want %d", seed, round, len(now), len(want))
			}
			for k, v := range want {
				if x, ok := now["o|"+k]; !ok || !strings.HasSuffix(x, fmt.Sprintf("[]%d", v)) {
					t.Fatalf("seed %d round %d: %q is %q, want %d", seed, round, k, x, v)
				}
			}
			// The other way brings both to one state, which is the next base.
			if u := must2(df211Apply(s, w.Series, series, "o", "theirs")); u.Refused != "" {
				t.Fatalf("%+v", u)
			}
			df211Same(t, "both", df211State(t, s, w.Series, 0), now)
			sides[0] = want
			if r := must2(df211Apply(s, series, w.Series)); r.Capture != nil && r.Written+r.Removed > 0 {
				t.Fatalf("something was left: %+v", r)
			}
		}
		if rep := must2(s.Verify(true)); !rep.OK() {
			t.Fatal(rep.Issues)
		}
		mustOK(t, s.Close())
	}
}

// What cannot be decided is refused with nothing changed and nothing sent.
func TestDF211Refused(t *testing.T) {
	dir := t.TempDir()
	home, away := df163Open(t, dir+"/home"), df163Open(t, dir+"/away")
	a := newDF211App(t, home, 3)
	w := df211Fork(t, home, a.series)
	a.edit(home, w.Series, "conf", "f00", []byte("theirs"))
	a.edit(home, w.Series, "docs", "n", []byte("theirs"))
	df179Take(t, home, w.Series)
	file, _ := df211Export(t, home, w.Series, 0, 0, false)

	refused := func(what, says string, err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	empty := func(what string, trees int) {
		t.Helper()
		if ids := must2(away.FileTrees()); len(ids) != trees || away.HeadBucket(workBucket+w.Series) == nil {
			t.Fatalf("%s left %v", what, ids)
		}
	}
	// No base; one of another history under the same names; a base that lost a member.
	_, err := df211Import(away, file)
	refused("a store without the base", "is not there", err)
	if !errors.Is(err, errWorkspaceBase) {
		t.Fatal(err)
	}
	empty("an import without its base", 0)
	conf := df211Members(t, home, a.series)["conf"]
	x := must2(away.fileTreeNewAs(conf.ID))
	df150Put(t, x, "f00", []byte("somebody else's"))
	df150Commit(t, x)
	mustOK(t, x.Close())
	_, err = df211Import(away, file)
	refused("an unrelated base", "is not there", err) // the objects' come first
	empty("an import on another history", 1)
	one := must2(home.captureFork(context.Background(), &CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: a.series + "@1", Only: []string{"conf"}}}))
	a.edit(home, one.Series, "conf", "f00", []byte("x"))
	df179Take(t, home, one.Series)
	alone, _ := df211Export(t, home, one.Series, 0, 0, false)
	_, err = df211Import(away, alone)
	refused("an unrelated base", "another history", err)
	empty("an import on another history", 1)
	mustOK(t, away.FileTreeDelete(conf.ID))

	// With everything in it, the file needs nothing.
	full, st := df211Export(t, home, w.Series, 0, 0, true)
	if len(st.Needs) != 0 || st.Content < 3<<20 {
		t.Fatalf("%+v", st)
	}
	third := df163Open(t, dir+"/third")
	must2(df211Import(third, full))
	df211Same(t, "a file with everything", df211State(t, third, w.Series, 0), df211State(t, home, w.Series, 0))
	_, err = df211Apply(third, w.Series, a.series)
	refused("a series that is not there", "", err)

	// A copy that was changed on its own does not take the other's next state, nor an older one with other content.
	df211Send(t, home, away, a.series, 1)
	must2(df211Import(away, file))
	a.edit(home, w.Series, "docs", "n", []byte("theirs 2"))
	df179Take(t, home, w.Series)
	next, _ := df211Export(t, home, w.Series, 0, 2, false)
	a.edit(away, w.Series, "conf", "f09", []byte("only away"))
	was := df211State(t, away, w.Series, 0)
	_, err = df211Import(away, next)
	refused("a copy with changes", "was changed here", err)
	df179Take(t, away, w.Series)
	_, err = df211Import(away, next)
	refused("a copy with captures of its own", "another way", err)
	df211Same(t, "the copy", df211State(t, away, w.Series, 0), was)

	// Damage is found before anything is published.
	raw := must2(os.ReadFile(file))
	other := df163Open(t, dir+"/other")
	df211Send(t, home, other, a.series, 1)
	rng := rand.New(rand.NewPCG(211, 77))
	bad := filepath.Join(dir, "bad.tar")
	for i := range 60 {
		b := bytes.Clone(raw)
		if i%6 == 0 {
			b = b[:rng.IntN(len(b))]
		} else {
			b[rng.IntN(len(b))] ^= byte(1 + rng.IntN(255))
		}
		mustOK(t, os.WriteFile(bad, b, 0o600))
		_, ierr := inspectChanges(bad, true)
		_, err := df211Import(other, bad)
		if have, herr := other.CaptureAt(w.Series, 0, true); err == nil {
			if herr != nil || len(have.Missing) > 0 {
				t.Fatal(herr, have)
			}
			df211Same(t, "a file with damage that does not matter", df211State(t, other, w.Series, 0), df211State(t, home, w.Series, 2))
			must2(other.WorkspaceDelete(w.Series))
		} else if herr == nil {
			t.Fatalf("a record was published by a file that is damaged: %v (inspect: %v)", err, ierr)
		}
	}
	forged, doc, err := openChanges(file)
	mustOK(t, err)
	x0 := &doc.Snapshots[0]
	x0.Edits[0].Entry.Size++
	refused("edits that give another snapshot", "do not give", x0.restore(forged.bundles, must2(home.captureSideAt(a.series, 1)).rows(0)))
	mustOK(t, closeBundles(forged))
	_, err = verifyArchives([]string{file})
	refused("read as an archive", "workspace import", err)
	arch := filepath.Join(dir, "arch.tar")
	mustOK(t, writeStream(arch, func(w io.Writer) error {
		_, err := writeArchive(home, nil, []archiveRoot{{Kind: "tree", ID: conf.ID}}, w, archiveOptions{codec: archRaw})
		return err
	}))
	_, err = df211Import(other, arch)
	refused("an archive", "archive import", err)

	// Conflicts, and what is in use.
	a.edit(home, a.series, "conf", "f00", []byte("ours"))
	a.edit(home, a.series, "conf", "f01", []byte("ours"))
	a.edit(home, a.series, "docs", "n", []byte("ours"))
	ours, gen := df211State(t, home, a.series, 0), must2(home.CaptureAt(a.series, 0, false)).Generation
	r := must2(df211Apply(home, a.series, w.Series))
	if r.Refused == "" || r.Conflicts != 2 || r.Members[0].Conflicts[0] != (MergeConflict{Path: "n", Ours: "changed", Theirs: "changed"}) || r.Members[1].Status != "conflict" || r.Members[1].Conflicts[0] != (MergeConflict{"f00", "content", "changed", "changed"}) || r.Members[2].Status != "kept" || r.Capture != nil {
		t.Fatalf("%+v", r)
	}
	r = must2(df211Apply(home, a.series, w.Series, "docs", "ours"))
	if r.Refused == "" || r.Conflicts != 1 || must2(home.CaptureAt(a.series, 0, false)).Generation != gen {
		t.Fatalf("%+v", r)
	}
	df211Same(t, "refused", df211State(t, home, a.series, 0), ours)
	tree := must2(home.FileTreeOpen(conf.ID, 0))
	_, err = df211Apply(home, a.series, w.Series, "docs", "ours", "conf", "theirs")
	if !errors.Is(err, errVolumeBusy) || must2(home.CaptureAt(a.series, 0, false)).Generation != gen {
		t.Fatal(err)
	}
	mustOK(t, tree.Close())
	_, err = df211Apply(home, a.series, w.Series, "docs", "mine")
	refused("a side that is none", "ours or theirs", err)
	r = must2(df211Apply(home, a.series, w.Series, "docs", "ours", "conf", "theirs"))
	now := df211State(t, home, a.series, 0)
	if r.Capture == nil || now["docs|n"] != ours["docs|n"] || !strings.HasSuffix(now["conf|f00"], "theirs") || now["conf|f01"] != ours["conf|f01"] || r.Capture.Members[1].Bytes == 0 {
		t.Fatalf("%+v", r)
	}
	// A volume that both sides wrote is a conflict, wherever they wrote, and is taken whole.
	a.edit(home, w.Series, "disk", "0", []byte("theirs"))
	a.edit(home, a.series, "disk", "5000000", []byte("ours"))
	ours = df211State(t, home, a.series, 0)
	r = must2(df211Apply(home, a.series, w.Series))
	if r.Refused == "" || r.Conflicts != 1 || r.Members[2].Status != "conflict" {
		t.Fatalf("%+v", r)
	}
	df211Same(t, "a volume of both", df211State(t, home, a.series, 0), ours)
	r = must2(df211Apply(home, a.series, w.Series, "disk", "theirs"))
	if now := df211State(t, home, a.series, 0); r.Capture == nil || now["disk"] != df211State(t, home, w.Series, 0)["disk"] || now["conf|f01"] != ours["conf|f01"] {
		t.Fatalf("%+v", r)
	}
	// Two series that never met, and expectations.
	b := df179Take(t, home, "", *conf)
	_, err = df211Apply(home, b.Series, w.Series)
	refused("another application", "no state in common", err)
	a.edit(home, w.Series, "docs", "zz", []byte("theirs 3"))
	_, err = home.CaptureApply(context.Background(), CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: w.Series, Expect: 1}}, 9)
	if !errors.Is(err, errTransactionCond) && !errors.Is(err, errVolumeConflict) {
		t.Fatalf("not as expected: %v", err)
	}
}

// Which state counts as common, over histories that cross.
func TestDF211Base(t *testing.T) {
	s := df163Open(t, t.TempDir())
	a := newDF211App(t, s, 4)
	w := df211Fork(t, s, a.series)
	is := func(what string, r *CaptureApplied, base string) {
		t.Helper()
		if r.Base != base {
			t.Fatalf("%s: base %s, want %s", what, r.Base, base)
		}
	}
	a.edit(s, w.Series, "docs", "w", []byte("1"))
	is("the first", must2(df211Apply(s, a.series, w.Series)), a.series+"@1") // w@2 into a@2
	a.edit(s, a.series, "docs", "a", []byte("1"))
	is("an update", must2(df211Apply(s, w.Series, a.series)), w.Series+"@2")                     // a@3 into w@3
	if r := must2(df211Apply(s, w.Series, a.series+"@1")); r.Capture != nil || r.Refused != "" { // what it was forked from
		t.Fatalf("%+v", r)
	}
	a.edit(s, w.Series, "docs", "w", []byte("2"))
	is("after the update", must2(df211Apply(s, a.series, w.Series)), a.series+"@3")                                         // w@4 into a@4
	if r := must2(df211Apply(s, a.series, w.Series+"@2")); r.Capture != nil || r.Refused != "" || r.Base != w.Series+"@4" { // a state before what is there already
		t.Fatalf("%+v", r)
	}
	if file, st := df211Export(t, s, w.Series, 0, 0, false); st.Base != a.series+"@3" || file == "" {
		t.Fatalf("%+v", st)
	}
	d := must2(s.CaptureDiff(w.Series, 0, captureOrigin, 9))
	if d.From != a.series+"@3" || d.Equal || d.Members[0].Changed != 1 || d.Members[0].Changes[0].Path != "docs/w" || d.Members[1].Status != "equal" || d.Members[2].Status != "equal" {
		t.Fatalf("%+v", d)
	}
	// Both sides take an older state of the other: neither is newer in all.
	a.edit(s, a.series, "docs", "a", []byte("3"))
	df179Take(t, s, a.series) // a@5
	a.edit(s, w.Series, "docs", "w", []byte("3"))
	df179Take(t, s, w.Series)                     // w@5
	must2(df211Apply(s, a.series, w.Series+"@5")) // a@6 has w@5
	must2(df211Apply(s, w.Series, a.series+"@5")) // w@6 has a@5
	r, err := df211Apply(s, a.series, w.Series)   // a@6/w@5 or a@5/w@6?
	if !errors.Is(err, errWorkspaceBase) || !strings.Contains(err.Error(), "not clear") {
		t.Fatalf("%+v, %v", r, err)
	}
	// One capture kept elsewhere is no workspace. Pruned, a workspace still knows what it was made from.
	k := must2(s.CaptureTake(CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "kept", Of: w.Series + "@4"}, nil))
	if k.Fork != nil || k.Applied != nil {
		t.Fatalf("%+v", k)
	}
	x := df211Fork(t, s, w.Series+"@4") // of a workspace
	a.edit(s, x.Series, "disk", "0", []byte("x"))
	for range 3 {
		df179Take(t, s, x.Series)
	}
	must2(s.CapturePrune(x.Series, 1))
	is("a pruned one", must2(df211Apply(s, w.Series, x.Series)), w.Series+"@4")
	if x := must2(s.WorkspaceDelete(w.Series)); len(x.Kept) != 2 { // the kept capture's
		t.Fatalf("%+v", x)
	}
	if c := must2(s.CaptureVerify(k.Series, 1)); len(c.Missing) > 0 {
		t.Fatalf("%v", c.Missing)
	}
	if _, err := s.WorkspaceDelete(a.series); err == nil {
		t.Fatal("the application went")
	}
}

// A crash leaves nothing or all of a fork, of an application and of a deletion that is run again; of an import the same file completes it.
func TestDF211Crash(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir+"/a")
	a := newDF211App(t, s, 5)
	other := df163Open(t, dir+"/b")
	df211Send(t, s, other, a.series, 1)
	cuts := func(d string, limit int, fn func()) (out []string) {
		n := 0
		withTestHook(t, func(p string) {
			if n++; len(out) < limit {
				out = append(out, df191Copy(t, d))
			}
		})
		fn()
		testHook = nil
		return out
	}
	open := func(d string) *Store {
		c, err := OpenStore(d)
		mustOK(t, err)
		if rep := must2(c.Verify(false)); !rep.OK() {
			t.Fatal(rep.Issues)
		}
		return c
	}
	base := df211State(t, s, a.series, 0)
	var w *CaptureResult
	none, all := 0, 0
	for _, d := range cuts(dir+"/a", 60, func() { w = df211Fork(t, s, a.series) }) {
		c := open(d)
		if _, err := c.CaptureAt(w.Series, 0, true); err == nil {
			all++
			df211Same(t, "a fork", df211State(t, c, w.Series, 0), base)
		} else if none++; df211Roots(c) != 3 {
			t.Fatal("parts of a fork")
		}
		mustOK(t, c.Close())
	}
	if none < 3 || all < 2 {
		t.Fatalf("%d cuts before, %d after", none, all)
	}
	a.edit(s, w.Series, "docs", "w", []byte("theirs"))
	a.edit(s, w.Series, "conf", "w", []byte("theirs"))
	a.edit(s, w.Series, "disk", "0", []byte("theirs"))
	a.edit(s, a.series, "docs", "n", []byte("ours"))
	df179Take(t, s, w.Series)
	file, _ := df211Export(t, s, w.Series, 2, 0, false)
	work := df211State(t, s, w.Series, 2)
	was, none, all := df211State(t, s, a.series, 0), 0, 0
	var is map[string]string
	list := cuts(dir+"/a", 80, func() { must2(df211Apply(s, a.series, w.Series+"@2")); is = df211State(t, s, a.series, 0) })
	for _, d := range list {
		c := open(d)
		h := must2(c.CaptureVerify(a.series, 0))
		if h.Applied != nil {
			all++
			df211Same(t, "applied", df211State(t, c, a.series, 0), is)
		} else {
			none++
			df211Same(t, "not applied", df211State(t, c, a.series, 0), was)
		}
		mustOK(t, c.Close())
	}
	if none < 3 || all < 2 {
		t.Fatalf("%d cuts before, %d after", none, all)
	}
	parts := 0
	for _, d := range cuts(dir+"/b", 60, func() { must2(df211Import(other, file)) }) {
		c := open(d)
		if h, err := c.CaptureAt(w.Series, 0, true); err == nil && len(h.Missing) > 0 {
			t.Fatalf("a record without its members: %v", h.Missing)
		} else if err != nil {
			parts++
		}
		must2(df211Import(c, file))
		df211Same(t, "imported after a cut", df211State(t, c, w.Series, 0), work)
		mustOK(t, c.Close())
	}
	if parts < 3 {
		t.Fatalf("%d cuts before the record", parts)
	}
	for _, d := range cuts(dir+"/a", 40, func() { must2(s.WorkspaceDelete(w.Series)) }) {
		c := open(d)
		if _, err := c.WorkspaceDelete(w.Series); err != nil && !errors.Is(err, errNoSuchFileTree) {
			t.Fatal(err)
		}
		if df211Roots(c) != 3 || c.HeadBucket(workBucket+w.Series) == nil {
			t.Fatal("something of the workspace is left")
		}
		df211Same(t, "the application", df211State(t, c, a.series, 0), is)
		mustOK(t, c.Close())
	}
}

// A client goes on writing objects while a workspace is applied again and again: nothing that it wrote is lost, and what it changed itself is
// either kept or a conflict.
func TestDF211Race(t *testing.T) {
	s := df163Open(t, t.TempDir())
	a := newDF211App(t, s, 6)
	w := df211Fork(t, s, a.series)
	a.edit(s, w.Series, "docs", "w", []byte("first"))
	between := 0
	withTestHook(t, func(p string) { // a write after it was decided what to do, and before it is done
		if p == hookWorkspaceApplied && between == 0 {
			between++
			must2(s.PutObject("shop", "docs/client", []byte("between"), "", nil))
		}
	})
	must2(df211Apply(s, a.series, w.Series))
	testHook = nil
	if st := df211State(t, s, a.series, 0); between != 1 || !strings.HasSuffix(st["docs|client"], "between") || !strings.HasSuffix(st["docs|w"], "first") {
		t.Fatalf("%d: %q, %q", between, st["docs|client"], st["docs|w"])
	}
	var stop atomic.Bool
	var wg sync.WaitGroup
	last := 0
	wg.Go(func() {
		for i := 1; !stop.Load(); i++ {
			if _, err := s.PutObject("shop", "docs/client", fmt.Append(nil, i), "", nil); err != nil {
				t.Error(err)
				return
			}
			last = i
			time.Sleep(time.Duration(i%30) * time.Millisecond)
		}
	})
	done := 0
	for i := 0; done < 8 && i < 400; i++ {
		a.edit(s, w.Series, "docs", "w", fmt.Append(nil, i))
		a.edit(s, w.Series, "conf", "w", fmt.Append(nil, i))
		r, err := df211Apply(s, a.series, w.Series)
		if errors.Is(err, errVolumeConflict) || errors.Is(err, errTransactionCond) {
			continue
		}
		mustOK(t, err)
		if r.Refused != "" || r.Capture == nil {
			t.Fatalf("%+v", r)
		}
		done++
		st := df211State(t, s, a.series, r.Capture.Generation)
		if !strings.HasSuffix(st["docs|w"], fmt.Sprint(i)) || !strings.HasSuffix(st["conf|w"], fmt.Sprint(i)) {
			t.Fatalf("round %d: %q, %q", i, st["docs|w"], st["conf|w"])
		}
	}
	stop.Store(true)
	wg.Wait()
	if st := df211State(t, s, a.series, 0); done == 0 || !strings.HasSuffix(st["docs|client"], fmt.Sprintf("]%d", last)) {
		t.Fatalf("%d applied, the client's last write was %d: %q", done, last, st["docs|client"])
	}
}

// Over a socket, with maintenance beside it; not below an owner's address, and not on a server that does not know workspaces.
func TestDF211Server(t *testing.T) {
	home, away := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	a := newDF211App(t, home, 7)
	from, to := df145Serve(t, home), df145Serve(t, away)
	must2(sendCapture(rootTransferConfig{Source: from, Dest: to, ID: a.series, Workers: 2}))
	post := func(cfg syncClientConfig, req CaptureRequest, out any) error {
		req.Version, req.Operation = 1, newUUIDv7()
		return captureCall(cfg, http.MethodPost, url.Values{"limit": {"5"}}, req, out)
	}
	w := &CaptureResult{}
	mustOK(t, post(from, CaptureRequest{Series: newUUIDv7(), New: true, Fork: &CaptureForkRequest{Of: a.series}}, w))
	a.edit(home, w.Series, "docs", "w", a.bytes(200_000))
	a.edit(home, w.Series, "disk", "100", a.bytes(100_000))
	var stop atomic.Bool
	var wg sync.WaitGroup
	for _, s := range []*Store{home, away} {
		wg.Go(func() {
			for !stop.Load() {
				if _, err := s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 95, TargetBytes: 1 << 20}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	c := must2(captureSaved(from, w.Series, "saved"))
	if again := must2(captureSaved(from, w.Series, "")); c.Generation != 2 || again.Commitment != c.Commitment {
		t.Fatalf("%+v, %+v", c, again)
	}
	file := filepath.Join(t.TempDir(), "x.tar")
	must2(fetchArchiveAs(from, url.Values{"format": {"changes"}, "changes": {w.Series}}, file))
	must2(importChanges(rootTransferConfig{Dest: to, Workers: 2}, file))
	// There the application is a copy so far; now it takes over.
	mustOK(t, away.CreateBucket("shop"))
	must2(postTransaction(to, &TransactionRequest{Do: []TransactionChange{{RestorePrefix: "s3://shop/docs/", Snapshot: w.Fork.Members[0].ID}}}, ""))
	r := &CaptureApplied{}
	err := post(to, CaptureRequest{Series: a.series, Apply: &CaptureApply{Of: w.Series}}, r)
	stop.Store(true)
	wg.Wait()
	mustOK(t, err)
	df211Same(t, "applied there", df211State(t, away, a.series, 0), df211State(t, home, w.Series, 0))
	if rep := must2(away.Verify(true)); !rep.OK() || r.Capture == nil {
		t.Fatal(rep.Issues, r)
	}
	if err := post(from, CaptureRequest{Series: newUUIDv7(), New: true, Fork: &CaptureForkRequest{Of: a.series, Only: []string{"none"}}}, w); err == nil || !strings.Contains(err.Error(), "none") {
		t.Fatal(err)
	}

	_, _ = df184Owner(t, home, a.rng, "alpha", []byte("x"))
	own := from
	own.Endpoint, own.found = own.Endpoint+zeros3OwnerPrefix+"alpha", nil
	resp, _, err := own.signAndDo(context.Background(), http.MethodGet, zeros3ExportPath+"?format=changes&changes="+w.Series, nil, nil)
	if err != nil || resp.StatusCode != http.StatusNotFound { // asked for although it is not announced
		t.Fatalf("%v, %v", resp, err)
	}
	for what, err := range map[string]error{
		"fork":   post(own, CaptureRequest{Series: newUUIDv7(), New: true, Fork: &CaptureForkRequest{Of: a.series}}, w),
		"apply":  post(own, CaptureRequest{Series: a.series, Apply: &CaptureApply{Of: w.Series}}, r),
		"export": df211Err(fetchArchiveAs(own, url.Values{"format": {"changes"}, "changes": {w.Series}}, file+"2")),
	} {
		if err == nil {
			t.Fatalf("%s below an owner's address", what)
		}
	}
}

// df211Roots counts the trees and volumes that have a generation; a crash can leave an empty directory.
func df211Roots(s *Store) (n int) {
	for _, r := range must2(s.archiveRoots()) {
		if r.Kind != "snapshot" && r.Generation == 1 {
			n++
		}
	}
	return n
}

func df211Err[T any](_ T, err error) error { return err }
