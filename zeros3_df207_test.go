package main

import (
	"bytes"
	"fmt"
	"maps"
	"math/rand/v2"
	"path"
	"slices"
	"strings"
	"testing"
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
