package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"path"
	"slices"
	"strings"
	"syscall"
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
			if _, ok := left[to]; ok && c.Change != "added" && c.Change != "renamed" {
				t.Fatalf("%q (now %q) is listed as removed and is there", p, to)
			}
			continue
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
	for i := range 30 {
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
	id, all := snap("app"), snap("")
	do := func(q TransactionRequest) (TransactionResult, error) {
		return s.Transact(context.Background(), q)
	}
	same := []TransactionCondition{{Prefix: "s3://b/app/", Snapshot: id}}
	back := []TransactionChange{{RestorePrefix: "s3://b/app/", Snapshot: id}}
	if r, err := do(TransactionRequest{If: same, Do: back}); err != nil || r.Transaction != "" || r.Unchanged != 30 {
		t.Fatalf("nothing to do: %+v, %v", r, err)
	}
	for name, change := range map[string]func(){
		"added first":  func() { put("app/", "x") },
		"added last":   func() { put("app/99", "x") },
		"changed":      func() { put("app/07", "two") },
		"same content": func() { put("app/07", "one 7") },
		"first gone":   func() { mustOK(t, s.DeleteObject("b", "app/00")) },
		"last gone":    func() { mustOK(t, s.DeleteObject("b", "app/29")) },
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
	for _, overlay := range []int64{0, 6 << 10} {
		df150Small(t, overlay, 1<<20, 1<<20)
		dir := t.TempDir()
		s := df163Open(t, dir)
		rng := rand.New(rand.NewPCG(2071, uint64(overlay)))
		w := df150New(t, s)
		vol := df179Volume(t, s, 4<<20)
		vw, err := s.VolumeOpenWriter(vol, 0)
		mustOK(t, err)
		trees, disks := map[uint64]map[string]string{}, map[uint64][32]byte{1: {}}
		digest := func(gen uint64) [32]byte {
			d, _, err := s.VolumeDigest(vol, gen)
			mustOK(t, err)
			return d
		}
		disks[1] = digest(1)
		for g := range 6 {
			for i := range 25 {
				df150Put(t, w, fmt.Sprintf("f%d", (g*17+i)%80), df150Bytes(rng, 10+rng.IntN(3000)))
			}
			if g == 3 {
				mustOK(t, w.Remove("f60"))
			}
			r := df150Commit(t, w)
			trees[r.Gen] = df207State(t, s, w.id, r.Gen)
			if g == 2 || g == 4 {
				mustOK(t, vw.Resize(int64(3+g)<<20))
			}
			for range 20 {
				_, err := vw.WriteAt(df150Bytes(rng, 5000), rng.Int64N(2<<20))
				mustOK(t, err)
			}
			v, err := vw.CommitNote(fmt.Appendf(nil, `{"g":%d}`, g))
			mustOK(t, err)
			disks[v.Gen] = digest(v.Gen)
		}
		ino := w.nextIno
		for _, g := range []uint64{1, 5, 2, 6, 3} {
			mustOK(t, w.Apply(&FileTreeOp{Op: "revert", Generation: g}))
			r := df150Commit(t, w)
			trees[r.Gen] = trees[g]
			if n := w.LastCommit(); n.BlocksNew+n.NodesNew != 0 || r.nextIno < ino || r.Gen != uint64(len(trees)) {
				t.Fatalf("tree to %d: %+v, next inode %d", g, n, r.nextIno)
			}
			if !maps.Equal(df207State(t, s, w.id, 0), trees[g]) {
				t.Fatalf("tree to %d", g)
			}
			mustOK(t, vw.Revert(g))
			v, err := vw.Commit()
			mustOK(t, err)
			disks[v.Gen] = disks[g]
			old, err := s.VolumeRootAt(vol, g)
			mustOK(t, err)
			if d := digest(0); d != disks[g] || v.Size != old.Size || !bytes.Equal(v.Note, old.Note) || vw.LastCommit().BlocksNew+vw.LastCommit().NodesNew != 0 {
				t.Fatalf("volume to %d", g)
			}
		}
		mustOK(t, w.Revert(w.head.Gen))
		mustOK(t, vw.Revert(vw.head.Gen))
		if r, v := df150Commit(t, w), must2(vw.Commit()); r.Gen != uint64(len(trees)) || v.Gen != uint64(len(disks)) {
			t.Fatal("to the head: a generation was made")
		}
		// Changes after going back, in the same commit.
		mustOK(t, w.Revert(4))
		df150Put(t, w, "after", []byte("x"))
		mustOK(t, vw.Revert(4))
		_, err = vw.WriteAt([]byte("x"), 100)
		mustOK(t, err)
		if err := w.Revert(2); !errors.Is(err, syscall.EINVAL) {
			t.Fatal(err)
		}
		if err := vw.Revert(2); !errors.Is(err, errVolumeArgument) {
			t.Fatal(err)
		}
		df150Commit(t, w)
		must2(vw.Commit())
		want := maps.Clone(trees[4])
		want["after"] = "---------- 644  x"
		if got := df207State(t, s, w.id, 0); !maps.Equal(got, want) {
			t.Fatalf("a change after going back: %q", got["after"])
		}
		if err := w.Revert(99); !errors.Is(err, syscall.EINVAL) {
			t.Fatal(err)
		}
		// The old ones go, and the store after them.
		mustOK(t, w.Revert(3))
		last := df150Commit(t, w).Gen
		mustOK(t, vw.Revert(3))
		must2(vw.Commit())
		must2(s.FileTreeRetain(w.id, 1))
		must2(s.VolumeRetain(vol, 1))
		must2(s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20}))
		mustOK(t, w.Close())
		mustOK(t, vw.Close())
		mustOK(t, s.Close())
		s = df163Open(t, dir)
		if !maps.Equal(df207State(t, s, w.id, last), trees[3]) || digest(0) != disks[3] {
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
