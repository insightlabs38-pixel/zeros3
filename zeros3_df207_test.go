package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df207State is a tree by path: what it is, and its bytes. Link counts and times are left out.
func df207State(t testing.TB, s *Store, id string, gen uint64) map[string]string {
	t.Helper()
	r, err := s.FileTreeOpenReader(id, gen)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	out := map[string]string{}
	for p, e := range df150Through(t, r) {
		if p != "" {
			out[p] = fmt.Sprintf("%v %o %s %s", e.typ, e.mode, e.target, e.data)
		}
	}
	return out
}

// df207Apply is what a listing of changes says about paths: a, renamed and with what is listed as removed or changed
// left out, must be b without what is listed as added or changed.
func df207Apply(t testing.TB, a, b map[string]string, x *CaptureMemberDiff) {
	t.Helper()
	was, listed, removed := map[string]CaptureChange{}, map[string]CaptureChange{}, map[string]CaptureChange{}
	for _, c := range x.Changes {
		in := listed
		if c.Change == "removed" {
			in = removed
		}
		if _, twice := in[c.Path]; twice {
			t.Fatalf("%q is listed twice", c.Path)
		}
		in[c.Path] = c
		if c.Change == "renamed" {
			was[c.Was] = c
		}
	}
	left := maps.Clone(b)
	for p, v := range a {
		to := p
		for q := p; q != "."; q = path.Dir(q) {
			if c, ok := was[q]; ok {
				to = c.Path + p[len(q):]
				break
			}
		}
		c := listed[to]
		if _, ok := removed[p]; ok {
			continue // whatever is there now has to be accounted for below
		}
		if c.Change == "renamed" && c.Was != p {
			continue // another file took the name
		}
		now, ok := left[to]
		if delete(left, to); !ok {
			t.Fatalf("%q (now %q) is gone, which is not listed", p, to)
		}
		how := c.Change
		if how == "renamed" {
			how = c.And
		}
		if (now != v) != (how == "content" || how == "type" || how == "attributes" && now != v) {
			t.Fatalf("%q (was %q): differs %v, listed %+v", to, p, now != v, c)
		}
	}
	for p := range left {
		if c := listed[p]; c.Change != "added" && c.Change != "renamed" {
			t.Fatalf("%q is new, listed %+v", p, c)
		}
	}
	for p, c := range listed {
		if _, ok := b[p]; !ok && p != "." {
			t.Fatalf("%q: %+v is not there", p, c)
		}
	}
	for p := range removed {
		if _, ok := a[p]; !ok {
			t.Fatalf("%q is listed as removed and was not there", p)
		}
	}
}

// Every pair of generations of a tree that is edited at random is compared both ways, against a reading of all of both.
func TestDF207TreeDiff(t *testing.T) {
	for _, overlay := range []int64{0, 6 << 10} { // folded at once; runs
		df150Small(t, overlay, 1<<20, 1<<20)
		s := df163Open(t, t.TempDir())
		w := df150New(t, s)
		rng := rand.New(rand.NewPCG(207, uint64(overlay)))
		var files, dirs []string
		refresh := func() {
			files, dirs = nil, []string{""}
			mustOK(t, w.Walk("", func(i FileTreeInfo) error {
				if i.IsDir() && i.Path != "" {
					dirs = append(dirs, i.Path+"/")
				} else if i.Type == 0 {
					files = append(files, i.Path)
				}
				return nil
			}))
		}
		for i := range 120 {
			mustOK(t, w.MkdirAll(fmt.Sprintf("d%d/e%d", i%5, i%3), 0o755))
			df150Put(t, w, fmt.Sprintf("d%d/e%d/f%d", i%5, i%3, i), df150Bytes(rng, 10+rng.IntN(5000)))
		}
		c := df179Take(t, s, "", CaptureMember{Name: "x", Kind: "tree", ID: df150Commit(t, w).Tree})
		states := []map[string]string{nil, df207State(t, s, w.id, c.Members[0].Generation)}
		for g := range 7 {
			for op := range 1 + g*3 {
				refresh()
				pick := func(l []string) string { return l[rng.IntN(len(l))] }
				name := fmt.Sprintf("%sn%d-%d", pick(dirs), g, op)
				switch rng.IntN(9) {
				case 0, 1:
					df150Put(t, w, name, df150Bytes(rng, rng.IntN(40_000)))
				case 2, 3:
					h := df150Open(t, w, pick(files))
					_, err := h.WriteAt(df150Bytes(rng, 1+rng.IntN(300)), int64(rng.IntN(3000)))
					mustOK(t, err)
					mustOK(t, h.Close())
				case 4: // as programs replace files
					df150Put(t, w, "tmp", df150Bytes(rng, 3000))
					mustOK(t, w.Rename("tmp", pick(files)))
				case 5:
					mustOK(t, w.Remove(pick(files)))
				case 6:
					if d := strings.TrimSuffix(pick(dirs), "/"); d != "" && !strings.HasPrefix(name, d+"/") {
						mustOK(t, w.Rename(d, name))
						if rng.IntN(2) == 0 { // and another one has its name, with some of the files
							mustOK(t, w.Mkdir(d, 0o755))
							for _, f := range files {
								if path.Dir(f) == d && rng.IntN(2) == 0 {
									df150Put(t, w, f, df150Bytes(rng, 100))
								}
							}
						}
					}
				case 7: // a directory made anew with some of the same files
					d := strings.TrimSuffix(dirs[len(dirs)-1], "/")
					var keep []string
					for _, f := range files {
						if path.Dir(f) == d {
							keep = append(keep, f)
						}
					}
					if len(keep) > 1 {
						data := make([]byte, 8)
						h := df150Open(t, w, keep[0])
						h.ReadAt(data, 0)
						mustOK(t, h.Close())
						mustOK(t, w.RemoveAll(d))
						mustOK(t, w.Mkdir(d, 0o755))
						df150Put(t, w, keep[0], data)
					}
				case 8:
					mustOK(t, w.Clone(pick(files), name))
				}
			}
			df150Commit(t, w)
			c = df179Take(t, s, c.Series)
			states = append(states, df207State(t, s, w.id, c.Members[0].Generation))
		}
		for i := 1; i < len(states); i++ {
			for j := 1; j < len(states); j++ {
				d, err := s.CaptureDiff(c.Series, uint64(i), fmt.Sprint(j), captureMaxListed)
				mustOK(t, err)
				if d.Equal != (i == j) && !maps.Equal(states[i], states[j]) || d.Equal && !maps.Equal(states[i], states[j]) {
					t.Fatalf("%d to %d: equal %v", i, j, d.Equal)
				}
				df207Apply(t, states[i], states[j], &d.Members[0])
				if x := d.Members[0]; i != j && x.Added+x.Removed+x.Changed+x.Renamed != int64(len(x.Changes)) {
					t.Fatalf("%d to %d: %+v", i, j, x)
				}
			}
		}
	}
}

// The cases where the same path is on both sides of a rename: everything is listed, by the old names where it was removed.
func TestDF207TreeRenames(t *testing.T) {
	s := df163Open(t, t.TempDir())
	big := strings.Repeat("content of some length ", 500)
	put := func(w *FileTree, p, text string) { df150Put(t, w, p, []byte(text)) }
	for name, x := range map[string]struct {
		edit func(w *FileTree)
		want string
	}{
		"the old directory's name again": {func(w *FileTree) {
			mustOK(t, w.Rename("d", "x"))
			mustOK(t, w.Remove("x/f"))
			mustOK(t, w.Mkdir("d", 0o755))
			put(w, "d/f", "new")
		}, "added d, added d/f, removed d/f, renamed x < d"},
		"a file over another": {func(w *FileTree) { mustOK(t, w.Rename("a", "b")) }, "renamed b < a"},
		"a trade": {func(w *FileTree) {
			mustOK(t, w.Rename("a", "tmp"))
			mustOK(t, w.Rename("b", "a"))
			mustOK(t, w.Rename("tmp", "b"))
		}, "renamed a < b, renamed b < a"},
		"made anew, one the same": {func(w *FileTree) {
			mustOK(t, w.RemoveAll("d"))
			mustOK(t, w.Mkdir("d", 0o755))
			put(w, "d/g", "gg")
			at := time.Unix(1, 0)
			mustOK(t, w.SetAttr("d/g", FileTreeAttr{Mtime: &at}))
		}, "removed d/f"},
		"renamed and changed": {func(w *FileTree) {
			mustOK(t, w.Rename("big", "big2"))
			h := df150Open(t, w, "big2")
			must2(h.WriteAt([]byte("X"), 100_000))
			mustOK(t, h.Close())
		}, "renamed big2 < big +content"},
		"a file becomes a directory": {func(w *FileTree) {
			mustOK(t, w.Remove("a"))
			mustOK(t, w.MkdirAll("a", 0o755))
		}, "type a"},
		"mode and attribute": {func(w *FileTree) {
			mode := uint32(0o600)
			mustOK(t, w.SetAttr("a", FileTreeAttr{Mode: &mode}))
			mustOK(t, w.SetXattr("d/f", "user.x", []byte("1")))
		}, "attributes a, attributes d/f"},
		"another link": {func(w *FileTree) { mustOK(t, w.Link("a", "d/a")) }, "added d/a"},
	} {
		w := df150New(t, s)
		mustOK(t, w.Mkdir("d", 0o755))
		for p, text := range map[string]string{"a": "aa", "b": "bb", "d/f": "ff", "d/g": "gg", "big": strings.Repeat(big, 100)} {
			put(w, p, text)
		}
		at := time.Unix(1, 0)
		mustOK(t, w.SetAttr("d/g", FileTreeAttr{Mtime: &at}))
		c := df179Take(t, s, "", CaptureMember{Name: "x", Kind: "tree", ID: df150Commit(t, w).Tree})
		x.edit(w)
		df150Commit(t, w)
		var got []string
		for _, c := range must2(s.CaptureDiff(c.Series, 1, "now", 100)).Members[0].Changes {
			l := c.Change + " " + c.Path
			if c.Was != "" {
				l += " < " + c.Was
			}
			if c.And != "" {
				l += " +" + c.And
			}
			got = append(got, l)
		}
		if slices.Sort(got); strings.Join(got, ", ") != x.want {
			t.Errorf("%s: %q, want %q", name, strings.Join(got, ", "), x.want)
		}
	}
}

// All kinds of members, between captures and against now; bytes and ranges against what was written.
func TestDF207Diff(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(207, 9))
	mustOK(t, s.CreateBucket("b"))
	put := func(k string, b []byte) {
		_, err := s.PutObject("b", k, b, "", nil)
		mustOK(t, err)
	}
	big := df150Bytes(rng, 2<<20)
	put("app/big", big)
	put("app/same", []byte("same"))
	put("app/go", []byte("go"))
	put("other", []byte("not of the application"))
	vol := df179Volume(t, s, 8<<20)
	sess := df179Session(t, s, vol).sess
	_, err := sess.WriteAt(df150Bytes(rng, 1<<20), 0)
	mustOK(t, err)
	w := df150New(t, s)
	df150Put(t, w, "conf", []byte("a=1"))
	tree := df150Commit(t, w).Tree
	c := df179Take(t, s, "", CaptureMember{Name: "docs", Kind: "snapshot", Bucket: "b", Prefix: "app"}, CaptureMember{Name: "disk", Kind: "volume", ID: vol},
		CaptureMember{Name: "conf", Kind: "tree", ID: tree})
	diff := func(from uint64, with string) *CaptureDiff {
		t.Helper()
		d, err := s.CaptureDiff(c.Series, from, with, 100)
		mustOK(t, err)
		return d
	}
	if d := diff(1, "now"); !d.Equal || d.NeedsBytes != 0 || !d.Members[1].Open {
		t.Fatalf("nothing changed: %+v", d)
	}
	next := slices.Clone(big)
	copy(next[1<<20:], "changed")
	put("app/big", next)
	put("app/new", []byte("new"))
	put("other", []byte("still not"))
	mustOK(t, s.DeleteObject("b", "app/go"))
	_, err = sess.WriteAt(bytes.Repeat([]byte{7}, 4096), 5<<20)
	mustOK(t, err)
	df150Put(t, w, "conf", []byte("a=2"))
	df150Commit(t, w)
	if d := diff(1, "now"); d.Members[1].Status != "equal" || d.Members[0].Changed != 1 { // the volume's edits are not a generation yet
		t.Fatalf("now: %+v", d)
	}
	df179Take(t, s, c.Series)
	d := diff(1, "2")
	docs, disk, conf := &d.Members[0], &d.Members[1], &d.Members[2]
	want := []CaptureChange{{Path: "app/big", Change: "content", Size: 2 << 20, OldSize: 2 << 20}, {Path: "app/go", Change: "removed", OldSize: 2}, {Path: "app/new", Change: "added", Size: 3}}
	if !slices.Equal(docs.Changes, want) || docs.Added != 1 || docs.Removed != 1 || docs.Changed != 1 {
		t.Fatalf("objects: %+v", docs)
	}
	if !slices.Equal(disk.Ranges, []VolumeRange{{5 << 20, 4096}}) || disk.Differ != 4096 || disk.Resized {
		t.Fatalf("volume: %+v", disk)
	}
	if len(conf.Changes) != 1 || conf.Changes[0].Change != "content" || conf.Changes[0].Path != "conf" {
		t.Fatalf("tree: %+v", conf)
	}
	if d.NeedsBytes < 4096+16<<10 || d.NeedsBytes > 600<<10 {
		t.Fatalf("one chunk of the object, a block and some nodes: %d bytes", d.NeedsBytes)
	}
	if back := diff(2, "1"); back.Members[0].Changes[1].Change != "added" || back.Members[0].Changes[2].Change != "removed" {
		t.Fatalf("back: %+v", back.Members[0])
	}
	if d, err := s.CaptureDiff(c.Series, 1, "2", 1); err != nil || len(d.Members[0].Changes) != 1 || !d.Members[0].More || d.Members[0].Removed != 1 {
		t.Fatalf("one listed: %+v, %v", d, err)
	}
	// Another series with other members under the same names.
	o := df179Take(t, s, "", CaptureMember{Name: "docs", Kind: "tree", ID: tree}, CaptureMember{Name: "more", Kind: "tree", ID: tree})
	x := diff(2, o.Series+"@1")
	got := map[string]string{}
	for _, m := range x.Members {
		got[m.Name] = m.Status
	}
	if !maps.Equal(got, map[string]string{"docs": "replaced", "disk": "removed", "conf": "removed", "more": "added"}) || x.Equal {
		t.Fatalf("other members: %v", got)
	}
	if _, err := s.CaptureDiff(c.Series, 1, "9", 1); err == nil {
		t.Fatal("no such capture")
	}
}

// A prefix goes back to a snapshot in one transaction, with nothing written but rows; conditions see every difference.
func TestDF207RestorePrefix(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	put := func(k, v string) {
		_, err := s.PutObject("b", k, []byte(v), "text/x", map[string]string{"k": v})
		mustOK(t, err)
	}
	state := func(s *Store) map[string]string {
		l, err := s.captureSnapshotEntries("b", "")
		mustOK(t, err)
		out := map[string]string{}
		for _, e := range l {
			out[e.Key] = fmt.Sprint(e)
		}
		return out
	}
	for i := range 40 {
		put(fmt.Sprintf("app/%02d", i), fmt.Sprint("one ", i))
	}
	put("app", "beside")
	put("app0", "beside")
	was := state(s)
	snap := func(prefix string) string {
		l, err := s.captureSnapshotEntries("b", prefix)
		mustOK(t, err)
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: prefix, Entries: l}
		mustOK(t, s.publishSnapshot(d))
		return d.SnapshotID
	}
	id, all := newUUIDv7(), snap("")
	must2(s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "app"}, s.publishSnapshotData))
	if c, err := s.snapCatalogAt(id); err != nil || c == nil {
		t.Fatalf("not a catalog: %v, %v", c, err)
	}
	do := func(q TransactionRequest) (TransactionResult, error) {
		return s.Transact(context.Background(), q)
	}
	same := []TransactionCondition{{Prefix: "s3://b/app/", Snapshot: id}}
	back := []TransactionChange{{RestorePrefix: "s3://b/app/", Snapshot: id}}
	if r, err := do(TransactionRequest{If: same, Do: back}); err != nil || r.Transaction != "" || r.Unchanged != 40 {
		t.Fatalf("nothing to do: %+v, %v", r, err)
	}
	for name, change := range map[string]func(){
		"added first":  func() { put("app/", "x") },
		"added last":   func() { put("app/99", "x") },
		"changed":      func() { put("app/07", "two") },
		"same content": func() { put("app/07", "one 7") },
		"first gone":   func() { mustOK(t, s.DeleteObject("b", "app/00")) },
		"last gone":    func() { mustOK(t, s.DeleteObject("b", "app/39")) },
		"all gone": func() {
			_, err := do(TransactionRequest{Do: []TransactionChange{{DeletePrefix: "s3://b/app/"}}})
			mustOK(t, err)
		},
	} {
		change()
		now := state(s)
		if _, err := do(TransactionRequest{If: same, Do: back}); !errors.Is(err, errPreconditionFailed) {
			t.Fatalf("%s: %v", name, err)
		}
		if !maps.Equal(state(s), now) {
			t.Fatalf("%s: a refused transaction changed something", name)
		}
		r, err := do(TransactionRequest{Do: back})
		if err != nil || r.Transaction == "" || !maps.Equal(state(s), was) {
			t.Fatalf("%s: %+v, %v", name, r, err)
		}
	}
	put("app/07", "two")
	put("app/77", "new")
	put("app0", "later")
	r, err := do(TransactionRequest{Do: append(back, TransactionChange{Put: "s3://b/app0", Text: new(string)})})
	if err != nil || r.Written != 2 || r.Removed != 1 {
		t.Fatalf("%+v, %v", r, err)
	}
	h, err := s.historyRows("b", "app/77", "")
	if err != nil || len(h) == 0 {
		t.Fatalf("what was removed is not retained: %v, %v", h, err)
	}
	for _, q := range []TransactionRequest{
		{Do: []TransactionChange{{RestorePrefix: "s3://b/", Snapshot: id}}}, // more than it covers
		{Do: []TransactionChange{{RestorePrefix: "s3://b/app", Snapshot: id}}},
		{Do: []TransactionChange{{RestorePrefix: "s3://b/app/"}}},
		{Do: []TransactionChange{{Delete: "s3://b/app", Snapshot: id}}},
		{Do: append(back, TransactionChange{Put: "s3://b/app/07", Text: new(string)})}, // twice
		{If: []TransactionCondition{{Prefix: "s3://b/app/"}}, Do: back},
		{If: []TransactionCondition{{Snapshot: id, Empty: "s3://b/app/"}}, Do: back},
	} {
		if _, err := do(q); !errors.Is(err, errTransaction) {
			t.Fatalf("%+v: %v", q, err)
		}
	}
	if _, err := do(TransactionRequest{Do: []TransactionChange{{RestorePrefix: "s3://b/app/", Snapshot: newUUIDv7()}}}); !errors.Is(err, errNoSuchSnapshot) {
		t.Fatal(err)
	}
	// A part of what a larger snapshot has, and the same after a restart, without the snapshots.
	put("app/07", "three")
	_, err = do(TransactionRequest{Do: []TransactionChange{{RestorePrefix: "s3://b/app/0", Snapshot: all}}})
	mustOK(t, err)
	mustOK(t, s.deleteSnapshot(id))
	mustOK(t, s.deleteSnapshot(all))
	delete(was, "app0")
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	now := state(s)
	delete(now, "app0")
	if !maps.Equal(now, was) {
		t.Fatal("after a restart")
	}
	got, err := s.Verify(true)
	if err != nil || !got.OK() {
		t.Fatalf("verify: %v, %v", got, err)
	}
}

// Any generation of a tree and of a volume comes back as the next one: the same state, nothing stored but a root, numbers
// and inodes not used again, and the others may go afterwards.
func TestDF207Revert(t *testing.T) {
	wait := composeWriterWait
	composeWriterWait = 50 * time.Millisecond
	defer func() { composeWriterWait = wait }()
	for _, overlay := range []int64{0, 6 << 10} {
		df150Small(t, overlay, 1<<20, 1<<20)
		dir := t.TempDir()
		s := df163Open(t, dir)
		rng := rand.New(rand.NewPCG(2071, uint64(overlay)))
		w := df150New(t, s)
		id, vol := w.id, df179Volume(t, s, 4<<20)
		vw := must2(s.VolumeOpenWriter(vol, 0))
		digest := func(gen uint64) [32]byte {
			d, _, err := s.VolumeDigest(vol, gen)
			mustOK(t, err)
			return d
		}
		trees, disks := map[uint64]map[string]string{}, map[uint64][32]byte{1: digest(1)}
		for g := range 6 {
			for i := range 25 {
				df150Put(t, w, fmt.Sprintf("f%d", (g*17+i)%80), df150Bytes(rng, 10+rng.IntN(3000)))
			}
			if g == 3 {
				mustOK(t, w.Remove("f60"))
			}
			r := df150Commit(t, w)
			trees[r.Gen] = df207State(t, s, id, r.Gen)
			if g == 2 || g == 4 {
				mustOK(t, vw.Resize(int64(3+g)<<20))
			}
			for range 20 {
				must2(vw.WriteAt(df150Bytes(rng, 5000), rng.Int64N(2<<20)))
			}
			v := must2(vw.CommitNote(fmt.Appendf(nil, `{"g":%d}`, g)))
			disks[v.Gen] = digest(v.Gen)
		}
		ino := w.nextIno
		revert := func(g uint64) error {
			for _, r := range []TransactionRoot{{Tree: id, Expect: uint64(len(trees))}, {Volume: vol, Expect: uint64(len(disks))}} {
				q, err := revertRequest(r, g)
				if err == nil {
					_, err = s.Transact(context.Background(), q)
				}
				if err != nil {
					return err
				}
			}
			trees[uint64(len(trees)+1)], disks[uint64(len(disks)+1)] = trees[g], disks[g]
			return nil
		}
		if err := func() error {
			q, _ := revertRequest(TransactionRoot{Tree: id, Expect: 6}, 2)
			q.Roots[0].Expect = 5
			_, err := s.Transact(context.Background(), q)
			return err
		}(); err == nil {
			t.Fatal("a tree with a writer went back")
		}
		mustOK(t, w.Close())
		mustOK(t, vw.Close())
		for _, g := range []uint64{1, 5, 2, 6, 3} {
			before := must2(s.VolumeRootAt(vol, g))
			mustOK(t, revert(g))
			r, v := must2(s.FileTreeRootAt(id, 0)), must2(s.VolumeRootAt(vol, 0))
			if r.Gen != uint64(len(trees)) || r.nextIno < ino || !slices.Equal(r.refs(), must2(s.FileTreeRootAt(id, g)).refs()) {
				t.Fatalf("tree to %d: %+v, next inode %d, was %d", g, r, r.nextIno, ino)
			}
			if v.Gen != uint64(len(disks)) || v.Size != before.Size || !bytes.Equal(v.Note, before.Note) || !slices.Equal(v.refs(), before.refs()) {
				t.Fatalf("volume to %d: %+v", g, v)
			}
			if !maps.Equal(df207State(t, s, id, 0), trees[g]) || digest(0) != disks[g] {
				t.Fatalf("to %d: another state", g)
			}
			// What is made afterwards gets a number that no generation had.
			w := must2(s.FileTreeOpen(id, 0))
			df150Put(t, w, "after", []byte(fmt.Sprint(g)))
			next := df150Commit(t, w)
			if i := must2(w.Stat("after")); i.Ino < ino {
				t.Fatalf("inode %d was used before", i.Ino)
			}
			ino = next.nextIno
			trees[next.Gen] = df207State(t, s, id, next.Gen)
			mustOK(t, w.Close())
		}
		for _, g := range []uint64{0, uint64(len(trees)), 99} {
			if _, err := revertRequest(TransactionRoot{Tree: id, Expect: uint64(len(trees))}, g); !errors.Is(err, errTransaction) {
				t.Fatalf("back to %d: %v", g, err)
			}
		}
		// The old ones go, and the store after them.
		mustOK(t, revert(3))
		must2(s.FileTreeRetain(id, 1))
		must2(s.VolumeRetain(vol, 1))
		must2(s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20}))
		mustOK(t, s.Close())
		s = df163Open(t, dir)
		if !maps.Equal(df207State(t, s, id, 0), trees[3]) || digest(0) != disks[3] {
			t.Fatal("after collection and a restart")
		}
		if rep := must2(s.Verify(true)); !rep.OK() {
			t.Fatal(rep)
		}
	}
}

func must2[T any](x T, err error) T {
	if err != nil {
		panic(err)
	}
	return x
}

// What a capture names outlives the members' own retention rules and the pruning of its series, for as long as a record names it.
func TestDF207Keep(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	mustOK(t, s.CreateBucket("b"))
	w := df150New(t, s)
	vol := df179Volume(t, s, 1<<20)
	next := func(i int) {
		_, err := s.PutObject("b", "k", fmt.Appendf(nil, "%d", i), "", nil)
		mustOK(t, err)
		df150Put(t, w, "f", fmt.Appendf(nil, "%d", i))
		df150Commit(t, w)
		vw := must2(s.VolumeOpenWriter(vol, 0))
		must2(vw.WriteAt(fmt.Appendf(nil, "%d", i), 0))
		must2(vw.Commit())
		mustOK(t, vw.Close())
	}
	members := []CaptureMember{{Name: "docs", Kind: "snapshot", Bucket: "b"}, {Name: "conf", Kind: "tree", ID: w.id}, {Name: "disk", Kind: "volume", ID: vol}}
	next(1)
	c := df179Take(t, s, "", members...)
	for i := 2; i < 6; i++ {
		next(i)
		df179Take(t, s, c.Series)
		next(10 * i)
	}
	complete := func(series string, gens ...uint64) {
		t.Helper()
		for _, g := range gens {
			r, err := s.CaptureVerify(series, g)
			if err != nil || len(r.Missing) > 0 {
				t.Fatalf("capture %d: %v, %v", g, r, err)
			}
		}
	}
	// 10 generations of each, 5 of them captured, and the newest stays.
	if n := must2(s.FileTreeRetain(w.id, 1)); n != 3 {
		t.Fatalf("%d generations of the tree went", n)
	}
	if n := must2(s.VolumeRetain(vol, 1)); n != 4 { // generation 1 is the empty volume
		t.Fatalf("%d generations of the volume went", n)
	}
	complete(c.Series, 1, 2, 3, 4, 5)
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "before-upgrade", Of: c.Series + "@2"}
	k := must2(s.CaptureTake(req, nil))
	if k.Generation != 1 || k.Of != req.Of || !k.Created.Equal(must2(s.CaptureAt(c.Series, 2, false)).Created) {
		t.Fatalf("%+v", k)
	}
	if again := must2(s.CaptureTake(req, nil)); !again.Present || again.Commitment != k.Commitment {
		t.Fatalf("the same request again: %+v", again)
	}
	for _, bad := range []CaptureRequest{{Of: c.Series}, {Of: c.Series + "@99"}, {Of: c.Series + "@2", Members: members}, {Of: newUUIDv7() + "@1"}} {
		bad.Version, bad.Series, bad.New, bad.Operation, bad.Name = 1, newUUIDv7(), true, newUUIDv7(), "x"
		if _, err := s.CaptureTake(bad, nil); err == nil {
			t.Fatalf("%+v was taken", bad)
		}
	}
	p := must2(s.CapturePrune(c.Series, 1))
	if p.Captures != 4 || p.Snapshots != 3 {
		t.Fatalf("%+v", p)
	}
	complete(k.Series, 1)
	complete(c.Series, 5)
	must2(s.FileTreeRetain(w.id, 1))
	must2(s.VolumeRetain(vol, 1))
	must2(s.maintainOnline(context.Background(), MaintOptions{GC: true}))
	mustOK(t, w.Close())
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	complete(k.Series, 1)
	if _, err := s.CaptureRestore(k.Series, 1, dir+"-out", nil, false); err != nil {
		t.Fatal(err)
	}
	if g := must2(s.FileTreeGenerations(w.id)); !slices.Equal(g, []uint64{2, 8, 9}) {
		t.Fatalf("generations of the tree: %d", g)
	}
	// Deleted, a series takes along what only it names.
	if _, err := s.CaptureDelete(k.Series); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CaptureAt(k.Series, 0, false); !errors.Is(err, errNoSuchFileTree) {
		t.Fatal(err)
	}
	if _, err := s.readSnapshot(k.Members[0].ID); !errors.Is(err, errNoSuchSnapshot) {
		t.Fatal(err)
	}
	complete(c.Series, 5)
	if n := must2(s.FileTreeRetain(w.id, 1)); n != 1 {
		t.Fatalf("%d went", n)
	}
	if g := must2(s.FileTreeGenerations(w.id)); !slices.Equal(g, []uint64{8, 9}) {
		t.Fatalf("generations of the tree: %d", g)
	}
}

// df207App is an application of a prefix, a tree and a volume whose whole state is one number, and the store's model of it.
type df207App struct {
	t         *testing.T
	s         *Store
	tree, vol string
	series    string
}

func newDF207App(t *testing.T, s *Store) *df207App {
	a := &df207App{t: t, s: s}
	mustOK(t, s.CreateBucket("shop"))
	w := df150New(t, s)
	df150Put(t, w, "n", []byte("000"))
	a.tree = df150Commit(t, w).Tree
	mustOK(t, w.Close())
	a.vol = df179Volume(t, s, 1<<20)
	a.write(1)
	a.series = df179Take(t, s, "", a.members()...).Series
	return a
}

func (a *df207App) members() []CaptureMember {
	return []CaptureMember{{Name: "docs", Kind: "snapshot", Bucket: "shop", Prefix: "docs"}, {Name: "conf", Kind: "tree", ID: a.tree}, {Name: "disk", Kind: "volume", ID: a.vol}}
}

// write makes the state n, one part after the other: keys that only this state has, and some that all have.
func (a *df207App) write(n int) {
	t, s := a.t, a.s
	t.Helper()
	l := must2(s.captureSnapshotEntries("shop", "docs"))
	for i := range l {
		mustOK(t, s.DeleteObject("shop", l[i].Key))
	}
	for _, k := range []string{"n", "big", fmt.Sprint("only-", n)} {
		_, err := s.PutObject("shop", "docs/"+k, bytes.Repeat(fmt.Appendf(nil, "%03d", n), map[bool]int{true: 100_000, false: 1}[k == "big"]), "", nil)
		mustOK(t, err)
	}
	w := must2(s.FileTreeOpen(a.tree, 0))
	df150Put(t, w, "n", fmt.Appendf(nil, "%03d", n))
	df150Put(t, w, fmt.Sprint("only-", n), nil)
	if n > 1 {
		w.Remove(fmt.Sprint("only-", n-1))
	}
	df150Commit(t, w)
	mustOK(t, w.Close())
	vw := must2(s.VolumeOpenWriter(a.vol, 0))
	must2(vw.WriteAt(fmt.Appendf(nil, "%03d", n), 5000))
	must2(vw.Commit())
	mustOK(t, vw.Close())
}

// df207Read returns the state that all parts are in, or how they differ.
func (a *df207App) read(s *Store) (int, error) {
	l, err := s.captureSnapshotEntries("shop", "docs")
	if err != nil {
		return 0, err
	}
	var got []string
	for i := range l {
		got = append(got, l[i].Key)
	}
	_, man, err := s.HeadObject("shop", "docs/n")
	if err != nil {
		return 0, err
	}
	docs, err := s.manifestBytes(man)
	if err != nil {
		return 0, err
	}
	rd, err := s.FileTreeOpenReader(a.tree, 0)
	if err != nil {
		return 0, err
	}
	defer rd.Close()
	f, err := rd.Open("n")
	if err != nil {
		return 0, err
	}
	conf, disk := make([]byte, 3), make([]byte, 3)
	if _, err := f.ReadAt(conf, 0); err != nil {
		return 0, err
	}
	names, err := rd.ReadDir("")
	if err != nil {
		return 0, err
	}
	v, err := s.VolumeOpenReader(a.vol, 0)
	if err != nil {
		return 0, err
	}
	defer v.Close()
	if _, err := v.ReadAt(disk, 5000); err != nil {
		return 0, err
	}
	n, _ := strconv.Atoi(string(conf))
	only := fmt.Sprint("only-", n)
	if !bytes.Equal(docs, conf) || !bytes.Equal(disk, conf) || !slices.Equal(got, []string{"docs/big", "docs/n", "docs/" + only}) || len(names) != 2 || names[1].Path != only {
		return 0, fmt.Errorf("docs %s %q, conf %s %v, disk %s", docs, got, conf, names, disk)
	}
	return n, nil
}

func (a *df207App) is(n int) {
	a.t.Helper()
	if got, err := a.read(a.s); err != nil || got != n {
		a.t.Fatalf("the application is in state %d, want %d: %v", got, n, err)
	}
}

func (a *df207App) back(v CaptureRevert) (*CaptureReverted, error) {
	return a.s.CaptureRevert(context.Background(), CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Revert: &v}, 10)
}

// Going back and forth: the state is exact, what was there stays under its names, nothing but roots and rows is written, and
// whatever is not as expected or in use is refused with nothing changed.
func TestDF207Back(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	a := newDF207App(t, s)
	a.write(2)
	c2 := df179Take(t, s, a.series)
	a.write(3)
	plan := must2(a.back(CaptureRevert{Generation: 1, DryRun: true}))
	if plan.Refused != "" || plan.Capture != nil || plan.Changes.Members[0].Added != 1 || plan.Changes.Members[0].Removed != 1 || plan.Changes.Members[1].Changed != 1 || plan.Written != 3 || plan.Removed != 1 || plan.Roots != 2 {
		t.Fatalf("plan: %+v %+v", plan, plan.Changes)
	}
	a.is(3)
	r := must2(a.back(CaptureRevert{Generation: 1}))
	a.is(1)
	if r.Before != a.series+"@3" || r.Restores != a.series+"@1" || r.Capture.Generation != 4 || r.Capture.Restores != r.Restores || r.Written != 3 || r.Removed != 1 || r.Roots != 2 {
		t.Fatalf("%+v", r)
	}
	for g, n := range map[uint64]int{1: 1, 2: 2, 3: 3, 4: 1} { // every capture is what it was
		out := fmt.Sprintf("%s-out%d", dir, g)
		if _, err := s.CaptureRestore(a.series, g, out, nil, false); err != nil {
			t.Fatal(err)
		}
		if b := must2(os.ReadFile(out + "/docs/n")); string(b) != fmt.Sprintf("%03d", n) {
			t.Fatalf("capture %d has %s", g, b)
		}
		if c := must2(s.CaptureVerify(a.series, g)); len(c.Missing) > 0 {
			t.Fatal(c.Missing)
		}
		os.RemoveAll(out)
	}
	if d := must2(s.CaptureDiff(a.series, 1, "4", 10)); !d.Equal {
		t.Fatalf("the restored capture differs: %+v", d)
	}
	// Forward again; nothing moved, so the newest capture is the one before.
	r = must2(a.back(CaptureRevert{Generation: 3, Commitment: must2(s.CaptureAt(a.series, 3, false)).Commitment}))
	a.is(3)
	if r.Before != a.series+"@4" || r.Capture.Generation != 5 {
		t.Fatalf("%+v", r)
	}
	// The same request again changes nothing.
	req := CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: 2, Expect: 5}}
	first := must2(s.CaptureRevert(context.Background(), req, 0))
	a.is(2)
	again := must2(s.CaptureRevert(context.Background(), req, 0))
	if !again.Capture.Present || again.Capture.Commitment != first.Capture.Commitment || must2(s.CaptureAt(a.series, 0, false)).Generation != 6 {
		t.Fatalf("again: %+v", again)
	}
	if got := must2(s.CaptureAt(a.series, 6, false)); got.Commitment != first.Capture.Commitment || !slices.EqualFunc(got.Members, first.Capture.Members, func(x, y CaptureMember) bool { return x.root() == y.root() && x.Commitment == y.Commitment }) {
		t.Fatalf("the answer is not the record: %+v, %+v", got, first.Capture)
	}

	// Refused.
	quiet := func(what string, want error, v CaptureRevert) {
		t.Helper()
		n, gens := must2(a.read(s)), must2(s.FileTreeGenerations(a.series))
		if _, err := a.back(v); !errors.Is(err, want) {
			t.Fatalf("%s: %v", what, err)
		}
		if must2(a.read(s)) != n || !slices.Equal(gens, must2(s.FileTreeGenerations(a.series))) {
			t.Fatalf("%s: something changed", what)
		}
	}
	quiet("no such capture", errNoSuchFileTree, CaptureRevert{Generation: 99})
	quiet("another capture under the number", errVolumeConflict, CaptureRevert{Generation: 1, Commitment: c2.Commitment})
	quiet("not as expected", errTransactionCond, CaptureRevert{Generation: 1, Expect: 1})
	_, err := s.PutObject("shop", "docs/n", []byte("002"), "", nil) // the same bytes, but another version
	mustOK(t, err)
	quiet("a version is not as expected", errTransactionCond, CaptureRevert{Generation: 1, Expect: 6})
	quietBusy := func(what string) {
		quiet(what, errVolumeBusy, CaptureRevert{Generation: 1})
		if p := must2(a.back(CaptureRevert{Generation: 1, DryRun: true})); !strings.Contains(p.Refused, "in use") {
			t.Fatalf("%s: %+v", what, p)
		}
	}
	h := df179Session(t, s, a.vol)
	quietBusy("a volume in use")
	s.volHandles.close(h)
	w := must2(s.FileTreeOpen(a.tree, 0))
	quietBusy("a tree with a writer")
	mustOK(t, w.Close())

	// What a member gives away is refused, too: here a generation that somebody deleted by its number.
	gone := must2(s.CaptureAt(a.series, 2, false)).Members[1]
	mustOK(t, s.FileTreeDeleteGeneration(gone.ID, gone.Generation))
	quiet("a member is gone", errVolumeConflict, CaptureRevert{Generation: 2})

	// A member that came later stays; one under another root's name does not.
	ms := append(a.members(), CaptureMember{Name: "more", Kind: "tree", ID: a.tree})
	df179Take(t, s, a.series, ms[0], ms[2], CaptureMember{Name: "later", Kind: "snapshot", Bucket: "shop", Prefix: "later"})
	other := df150New(t, s)
	df150Put(t, other, "n", []byte("not the application's"))
	id := df150Commit(t, other).Tree
	for range 9 { // it has a generation of every number that a capture names
		df150Put(t, other, "n", []byte(newUUIDv7()))
		df150Commit(t, other)
	}
	mustOK(t, other.Close())
	df179Take(t, s, a.series, ms[0], CaptureMember{Name: "conf", Kind: "tree", ID: id}, ms[2])
	quiet("another tree under a member's name", errVolumeConflict, CaptureRevert{Generation: 1})
	df179Take(t, s, a.series, ms[0], ms[2], CaptureMember{Name: "later", Kind: "snapshot", Bucket: "shop", Prefix: "later"})
	quiet("a member that the series lost", errVolumeConflict, CaptureRevert{Generation: 1})
	df179Take(t, s, a.series, append(a.members(), CaptureMember{Name: "later", Kind: "snapshot", Bucket: "shop", Prefix: "later"})...)
	quiet("other members than expected", errVolumeConflict, CaptureRevert{Generation: 1, Expect: 6})
	_, err = s.PutObject("shop", "later/x", []byte("x"), "", nil)
	mustOK(t, err)
	r = must2(a.back(CaptureRevert{Generation: 1}))
	a.is(1)
	if _, _, err := s.HeadObject("shop", "later/x"); err != nil || len(r.Capture.Members) != 4 {
		t.Fatalf("%v, %+v", err, r.Capture)
	}

	// Prune takes the old ones; the restored state stays, as it has all of its members.
	must2(s.CapturePrune(a.series, 1))
	must2(s.FileTreeRetain(a.tree, 1))
	must2(s.VolumeRetain(a.vol, 1))
	must2(s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20}))
	if c := must2(s.CaptureVerify(a.series, 0)); len(c.Missing) > 0 || c.Restores == "" {
		t.Fatalf("%+v", c)
	}
	mustOK(t, s.Close())
	s = df163Open(t, dir)
	a.s = s
	a.is(1)
	if rep := must2(s.Verify(true)); !rep.OK() {
		t.Fatal(rep)
	}
}

// Whatever a crash leaves of going back is the state before or the state after, of all parts and of the series.
func TestDF207BackCrash(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	a := newDF207App(t, s)
	a.write(2)
	copies, points := map[string]string{}, []string{}
	withTestHook(t, func(p string) {
		if n := fmt.Sprintf("%s-%d", p, len(points)); len(points) < 60 {
			points = append(points, n)
			copies[n] = df191Copy(t, dir)
		}
	})
	r := must2(a.back(CaptureRevert{Generation: 1}))
	testHook = nil
	a.is(1)
	after, before := 0, 0
	for _, p := range points {
		c, err := OpenStore(copies[p])
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		n, err := a.read(c)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		head := must2(c.CaptureVerify(a.series, 0))
		if n == 1 {
			after++
		} else {
			before++
		}
		if (n == 1) != (head.Restores == a.series+"@1") || n == 1 && head.Commitment != r.Capture.Commitment || len(head.Missing) > 0 {
			t.Fatalf("%s: state %d, capture %+v", p, n, head)
		}
		if rep := must2(c.Verify(false)); !rep.OK() {
			t.Fatalf("%s: %+v", p, rep.Issues)
		}
		mustOK(t, c.Close())
	}
	if after < 3 || before < 3 {
		t.Fatalf("%d cuts before and %d after the decision: %v", before, after, points)
	}
}

// Writers go on while the application goes back again and again: every success finds the state it recorded as the one before, and
// readers of one instant never see parts of two states.
func TestDF207BackRace(t *testing.T) {
	s := df163Open(t, t.TempDir())
	a := newDF207App(t, s)
	a.write(2)
	df179Take(t, s, a.series)
	var stop atomic.Bool
	var pause atomic.Int64
	pause.Store(int64(50 * time.Millisecond))
	var wg sync.WaitGroup
	wg.Go(func() { // a client that knows nothing of captures
		for i := 0; !stop.Load(); i++ {
			if _, err := s.PutObject("shop", "docs/n", fmt.Appendf(nil, "%03d", 100+i%800), "", nil); err != nil {
				t.Error(err)
				return
			}
			if time.Sleep(time.Duration(i%7) * time.Millisecond); i%10 == 9 { // or a slow machine never comes between two writes
				time.Sleep(time.Duration(pause.Load()))
			}
		}
	})
	looks := 0
	wg.Go(func() {
		for !stop.Load() {
			x, err := s.captureSideNow(a.members())
			if err != nil {
				t.Error(err)
				return
			}
			var only string // the key that says which state the objects are of
			for _, e := range x.entries[0] {
				if strings.HasPrefix(e.Key, "docs/only-") {
					only = strings.TrimPrefix(e.Key, "docs/")
				}
			}
			names, err := x.hold.trees[volKey(a.tree, x.members[1].Generation)].ReadDir("")
			if err != nil || len(names) != 2 || names[1].Path != only {
				t.Errorf("objects of %s beside a tree of %v, %v", only, names, err)
			}
			looks++
			x.hold.close()
		}
	})
	done, refused := 0, 0
	for i := 0; done < 12 && !t.Failed(); i++ {
		r, err := a.back(CaptureRevert{Generation: uint64(1 + i%2)})
		if errors.Is(err, errTransactionCond) || errors.Is(err, errVolumeConflict) {
			if refused++; refused%20 == 0 {
				pause.Store(min(2*pause.Load(), int64(5*time.Second)))
			}
			continue
		}
		mustOK(t, err)
		done++
		_, g, _ := captureArg(r.Before)
		if d := must2(s.CaptureDiff(a.series, uint64(1+i%2), fmt.Sprint(r.Capture.Generation), 3)); !d.Equal {
			t.Fatalf("%+v", d)
		}
		// What the capture before does not have was not there: every version that the client wrote is retained or captured.
		b := must2(s.captureSideAt(a.series, g))
		rows := must2(s.historyRows("shop", "docs/n", "docs/n"))["docs/n"]
		for _, e := range b.entries[0] {
			if e.Key == "docs/n" && !slices.ContainsFunc(rows, func(v *historyVersionEntry) bool { return v.manifestUUID == e.ManifestUUID }) {
				t.Fatalf("version %s was given up", e.ManifestUUID)
			}
		}
		b.hold.close()
	}
	stop.Store(true)
	wg.Wait()
	if looks == 0 {
		t.Fatal("nobody looked")
	}
	t.Logf("%d done, %d refused, %d looks", done, refused, looks)
}

// Below an owner's address going back works for that owner's captures, for as long as all of their members are the owner's.
func TestDF207Owner(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(207, 5))
	cfg := df145Serve(t, s)
	at := map[string]syncClientConfig{}
	series := map[string]string{}
	for _, o := range []string{"alpha", "beta"} {
		_, roots := df184Owner(t, s, rng, o, []byte("same"))
		x := cfg
		x.Endpoint += zeros3OwnerPrefix + o
		at[o] = x
		var ms []CaptureMember
		for _, k := range roots {
			switch kind, id, _ := strings.Cut(k, ":"); kind {
			case "bucket":
				if !slices.ContainsFunc(ms, func(m CaptureMember) bool { return m.Kind == "snapshot" }) {
					ms = append(ms, CaptureMember{Name: "docs", Kind: "snapshot", Bucket: id})
				}
			case "tree":
				ms = append(ms, CaptureMember{Name: "t" + id[30:], Kind: "tree", ID: id})
			}
		}
		req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: o, Members: ms}
		mustOK(t, captureCall(x, http.MethodPost, url.Values{}, req, &CaptureResult{}))
		series[o] = req.Series
	}
	back := func(o, whose string) error {
		return captureCall(at[o], http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: series[whose], Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: 1}}, &CaptureReverted{})
	}
	diff := func(o, whose, with string) error {
		return captureCall(at[o], http.MethodGet, url.Values{"series": {series[whose]}, "generation": {"1"}, "with": {with}}, nil, &CaptureDiff{})
	}
	bucket := must2(s.CaptureAt(series["alpha"], 1, false)).Members[0].Bucket
	_, err := s.PutObject(bucket, "later", []byte("x"), "", nil)
	mustOK(t, err)
	mustOK(t, diff("alpha", "alpha", "now"))
	mustOK(t, back("alpha", "alpha"))
	if _, _, err := s.HeadObject(bucket, "later"); !errors.Is(err, errNoSuchKey) {
		t.Fatal(err)
	}
	for what, err := range map[string]error{"going back": back("alpha", "beta"), "a comparison": diff("alpha", "beta", "now"), "one with the other's": diff("alpha", "alpha", series["beta"]+"@1")} {
		if err == nil || !strings.Contains(err.Error(), "NoSuch") {
			t.Fatalf("%s through another owner: %v", what, err)
		}
	}
	df184Do(t, s, OwnerRequest{Op: "release", Owner: "alpha", Roots: []string{"bucket:" + bucket}})
	if err := cmp.Or(back("alpha", "alpha"), errors.New("done")); !strings.Contains(err.Error(), "NoSuch") {
		t.Fatalf("a bucket that is not the owner's any more: %v", err)
	}
}
