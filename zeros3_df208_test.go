package main

// DF208: branches of a file tree brought together (section 16za2). The oracle is a merge that this file does by itself: it reads
// the three states whole, through the public reader, and applies the rules of the documentation to every file and every name. It knows nothing
// of maps, rows, or what changed.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// df208Ino is one file, directory or link of a state, whole.
type df208Ino struct {
	typ            fs.FileMode
	mode, uid, gid uint32
	mtime          int64
	dev            uint64
	data, target   df208Text
	xs             map[string]string
	names          map[ftName]bool
}

// df208Text prints as its length and digest.
type df208Text string

func (x df208Text) String() string {
	return fmt.Sprintf("%d:%x", len(x), sha256.Sum256([]byte(x)))[:14]
}

type df208State map[uint64]*df208Ino

func df208Read(t *testing.T, r *FileTreeReader) df208State {
	t.Helper()
	out, at := df208State{}, map[string]uint64{}
	mustOK(t, r.Walk("", func(i FileTreeInfo) error {
		at[i.Path] = i.Ino
		x := out[i.Ino]
		if x == nil {
			x = &df208Ino{typ: i.Type, mode: i.Mode, uid: i.UID, gid: i.GID, mtime: i.Mtime.UnixNano(), dev: i.Device, target: df208Text(i.Target), xs: map[string]string{}, names: map[ftName]bool{}}
			xs, err := r.Xattrs(i.Path)
			if err != nil {
				return err
			}
			for _, a := range xs {
				x.xs[a.Name] = string(a.Value)
			}
			if i.Type == 0 {
				f, err := r.Open(i.Path)
				if err != nil {
					return err
				}
				b := make([]byte, i.Size)
				if n, err := f.ReadAt(b, 0); n != len(b) || err != nil {
					return fmt.Errorf("%s: %d bytes: %w", i.Path, n, err)
				}
				x.data = df208Text(b)
			}
			out[i.Ino] = x
		}
		if i.Path != "" {
			dir := path.Dir(i.Path)
			if dir == "." {
				dir = ""
			}
			x.names[ftName{at[dir], path.Base(i.Path)}] = true
		}
		return nil
	}))
	return out
}

func (s df208State) entries() map[ftName]uint64 {
	out := map[ftName]uint64{}
	for n, x := range s {
		for k := range x.names {
			out[k] = n
		}
	}
	return out
}

func (s df208State) kids(dir uint64) (names []string, at map[string]uint64) {
	at = map[string]uint64{}
	for k, n := range s.entries() {
		if k.dir == dir {
			at[k.name] = n
			names = append(names, k.name)
		}
	}
	slices.Sort(names)
	return names, at
}

// paths lists the state by path, with everything but numbers; names of one file share a letter.
func (s df208State) paths() map[string]string {
	out := map[string]string{}
	var walk func(p string, n uint64)
	first := map[uint64]string{}
	walk = func(p string, n uint64) {
		x := s[n]
		if x == nil {
			out[p] = fmt.Sprintf("nothing: %d", n)
			return
		}
		if first[n] == "" {
			first[n] = p + "/"
		}
		out[p] = fmt.Sprintf("%v %o %d:%d %d %d %v %v %v %s %d", x.typ, x.mode, x.uid, x.gid, x.mtime, x.dev, x.target, x.data, x.xs, first[n], len(x.names))
		if x.typ == fs.ModeDir {
			names, at := s.kids(n)
			for _, name := range names {
				walk(strings.TrimPrefix(p+"/"+name, "/"), at[name])
			}
		}
	}
	walk("", 1)
	return out
}

func (a *df208Ino) same(b *df208Ino) bool {
	return a.typ == b.typ && a.mode == b.mode && a.uid == b.uid && a.gid == b.gid && a.dev == b.dev && a.data == b.data && a.target == b.target && maps.Equal(a.xs, b.xs)
}

// renumber gives inodes other numbers.
func (s df208State) renumber(to map[uint64]uint64) df208State {
	num := func(n uint64) uint64 { return cmp.Or(to[n], n) }
	out := df208State{}
	for n, x := range s {
		y := *x
		y.names = map[ftName]bool{}
		for k := range x.names {
			y.names[ftName{num(k.dir), k.name}] = true
		}
		out[num(n)] = &y
	}
	return out
}

// align finds what s made anew under a name of old where it was the same thing. alone says that a number is used by s only.
func (s df208State) align(old df208State, gone, made func(n uint64) bool) map[uint64]uint64 {
	to := map[uint64]uint64{}
	var down func(a, b uint64)
	down = func(a, b uint64) {
		_, was := old.kids(a)
		names, is := s.kids(b)
		for _, name := range names {
			x, y := was[name], is[name]
			if x == 0 {
				continue
			}
			p, q := old[x], s[y]
			if x == y {
				if p.typ == fs.ModeDir {
					down(x, y)
				}
				continue
			}
			if gone(x) && made(y) && p.typ == q.typ && len(p.names) == 1 && len(q.names) == 1 && (p.typ == fs.ModeDir || p.same(q)) {
				to[y] = x
				if p.typ == fs.ModeDir {
					down(x, y)
				}
			}
		}
	}
	for n, x := range old { // a directory may have moved: look at each that both have
		if y := s[n]; x.typ == fs.ModeDir && y != nil && y.typ == fs.ModeDir {
			down(n, n)
		}
	}
	return to
}

// df208Sides gives both sides the numbers of the merge; to has those of ours.
func df208Sides(b, o, t df208State) (_, _ df208State, to map[uint64]uint64) {
	lacks := func(s df208State) func(n uint64) bool { return func(n uint64) bool { return s[n] == nil } }
	to = o.align(b, lacks(o), lacks(b))
	o1, t1 := o.renumber(to), t.renumber(t.align(b, lacks(t), lacks(b)))
	return o1, t1.renumber(t1.align(o1, lacks(b), func(n uint64) bool { return b[n] == nil && o1[n] == nil })), to
}

// df208Merge merges whole states. conflicts are "kind path|path..."; there is no state with some.
func df208Merge(b, o, t df208State) (m df208State, conflicts []string) {
	o, t, _ = df208Sides(b, o, t)
	eb, eo, et := b.entries(), o.entries(), t.entries()
	em := map[ftName]uint64{}
	bad := map[uint64]string{}
	names := map[ftName]bool{}
	for _, l := range []map[ftName]uint64{eb, eo, et} {
		for k := range l {
			names[k] = true
		}
	}
	clash := map[ftName]bool{}
	for k := range names {
		switch {
		case eo[k] == et[k], et[k] == eb[k]:
			em[k] = eo[k]
		case eo[k] == eb[k]:
			em[k] = et[k]
		default:
			clash[k] = true
		}
	}
	diff := func(a, b map[ftName]bool) map[ftName]bool {
		out := map[ftName]bool{}
		for k := range a {
			if !b[k] {
				out[k] = true
			}
		}
		return out
	}
	all := map[uint64]bool{}
	for _, s := range []df208State{b, o, t} {
		for n := range s {
			all[n] = true
		}
	}
	m = df208State{}
	none := &df208Ino{}
	or := func(x *df208Ino) *df208Ino {
		if x == nil {
			return none
		}
		return x
	}
	for n := range all {
		B, O, T := b[n], o[n], t[n]
		var x *df208Ino
		remO, remT := diff(or(B).names, or(O).names), diff(or(B).names, or(T).names)
		addO, addT := diff(or(O).names, or(B).names), diff(or(T).names, or(B).names)
		both := B == nil && O != nil && T != nil
		for k := range remO {
			both = both || remT[k]
		}
		left := 0
		for k, y := range em {
			if y == n || y != 0 && k.dir == n {
				left++
			}
		}
		switch {
		case both && !maps.Equal(addO, addT) && O != nil && T != nil:
			bad[n] = "rename"
		case both && !maps.Equal(addO, addT):
			bad[n] = "deleted"
		case B != nil && (O == nil) != (T == nil):
			d := or(O)
			add := addO
			if O == nil {
				d, add = T, addT
			}
			switch {
			case !B.same(d) || len(add) > 0:
				bad[n] = "deleted"
			case left > 0:
				bad[n] = "directory"
			}
		case O == nil && T == nil:
		case T == nil:
			x = O
		case O == nil:
			x = T
		default:
			y := *O
			x = &y
			var data, attr bool
			pick := func(b, o, t string, bad *bool) string {
				if o == t || t == b {
					return o
				}
				if o == b {
					return t
				}
				*bad = true
				return o
			}
			nb := "none"
			if B != nil {
				nb = ""
			}
			at := func(x *df208Ino, f func(x *df208Ino) string) string {
				if x == nil {
					return nb
				}
				return f(x)
			}
			for i, f := range []func(x *df208Ino) string{func(x *df208Ino) string { return fmt.Sprint(x.mode) }, func(x *df208Ino) string { return fmt.Sprint(x.uid) }, func(x *df208Ino) string { return fmt.Sprint(x.gid) }} {
				fmt.Sscan(pick(at(B, f), f(O), f(T), &attr), []*uint32{&x.mode, &x.uid, &x.gid}[i])
			}
			x.data = df208Text(pick(at(B, func(x *df208Ino) string { return string(x.data) }), string(O.data), string(T.data), &data))
			x.xs = map[string]string{}
			keys := maps.Clone(O.xs)
			maps.Copy(keys, T.xs)
			for k := range keys {
				get := func(x *df208Ino) string {
					if v, ok := or(x).xs[k]; ok {
						return "=" + v
					}
					return ""
				}
				if v := pick(get(B), get(O), get(T), &attr); v != "" {
					x.xs[k] = v[1:]
				}
			}
			switch {
			case B == nil || O.mtime != B.mtime && T.mtime != B.mtime:
				x.mtime = max(O.mtime, T.mtime)
			case O.mtime == B.mtime:
				x.mtime = T.mtime
			}
			links := 0
			for _, y := range em {
				if y == n {
					links++
				}
			}
			for k := range clash { // not decided, so not gone
				if eb[k] == n || eo[k] == n || et[k] == n {
					links++
				}
			}
			switch {
			case links == 0 && n != 1:
				bad[n] = "deleted"
			case data:
				bad[n] = "content"
			case attr:
				bad[n] = "attributes"
			}
		}
		if x != nil {
			y := *x
			y.names = map[ftName]bool{}
			m[n] = &y
		}
	}
	at := func(n uint64, k ftName) string { // where it is, in ours, theirs or the base: a file with several names has any of them
		if n == 1 {
			return "."
		}
		for _, s := range []df208State{o, t, b} {
			var l []ftName
			if n == 0 && s.entries()[k] != 0 {
				l = []ftName{k}
			} else if n != 0 && s[n] != nil {
				l = slices.Collect(maps.Keys(s[n].names))
			}
			var out []string
			for _, q := range l {
				p := q.name
				for q.dir != 1 {
					for up := range s[q.dir].names {
						q = up
					}
					p = q.name + "/" + p
				}
				out = append(out, p)
			}
			if len(out) > 0 {
				slices.Sort(out)
				return strings.Join(out, "|")
			}
		}
		return "?"
	}
	for n, kind := range bad {
		conflicts = append(conflicts, kind+" "+at(n, ftName{}))
	}
	for k := range clash {
		if bad[eo[k]] == "" && bad[et[k]] == "" {
			conflicts = append(conflicts, "name "+at(0, k))
		}
	}
	if len(conflicts) == 0 {
		for k, n := range em {
			if n != 0 {
				m[n].names[k] = true
			}
		}
		for n, x := range m { // directories under each other
			if n != 1 && x.typ == fs.ModeDir {
				at, steps := n, 0
				for ; at != 1 && steps <= len(m); steps++ {
					for k := range m[at].names {
						at = k.dir
					}
				}
				if at != 1 {
					conflicts = append(conflicts, "cycle")
				}
			}
		}
	}
	slices.Sort(conflicts)
	return m, conflicts
}

// df208SameConflicts compares "kind path" with "kind path|path...", one to one.
func df208SameConflicts(want, got []string) bool {
	left := slices.Clone(want)
	for _, g := range got {
		kind, p, _ := strings.Cut(g, " ")
		i := slices.IndexFunc(left, func(w string) bool {
			k, l, _ := strings.Cut(w, " ")
			return k == kind && slices.Contains(strings.Split(l, "|"), p)
		})
		if i < 0 {
			return false
		}
		left = slices.Delete(left, i, i+1)
	}
	return len(left) == 0
}

// df208Edit changes a tree at random; what it calls is what a mount, a batch or a sync calls.
type df208Edit struct {
	t    *testing.T
	rng  *rand.Rand
	w    *FileTree
	tag  string
	n    int
	wide bool // names of its own only, so that sides seldom meet
}

func (e *df208Edit) all() (files, dirs []string) {
	dirs = []string{""}
	mustOK(e.t, e.w.Walk("", func(i FileTreeInfo) error {
		if i.IsDir() && i.Path != "" {
			dirs = append(dirs, i.Path)
		} else if i.Type == 0 {
			files = append(files, i.Path)
		}
		return nil
	}))
	return files, dirs
}

func (e *df208Edit) step() {
	t, w, rng := e.t, e.w, e.rng
	files, dirs := e.all()
	pick := func(l []string) string { return l[rng.IntN(len(l))] }
	e.n++
	name := path.Join(pick(dirs), fmt.Sprintf("n%d", rng.IntN(4)))
	if e.wide || rng.IntN(3) == 0 {
		name = path.Join(pick(dirs), fmt.Sprintf("%s%d", e.tag, e.n))
	}
	size := []int{0, 5, 700, 3000, 90_000}[rng.IntN(5)]
	body := df150Bytes(rand.New(rand.NewPCG(uint64(rng.IntN(3)), uint64(size))), size) // both sides may write the same
	if e.wide {
		body = df150Bytes(rng, size+1)
	}
	try := func(err error) { // what the tree refuses is no change
		var pe *fs.PathError
		if err != nil && !errors.As(err, &pe) {
			t.Fatal(err)
		}
	}
	file, dir := "", pick(dirs)
	if len(files) > 0 {
		file = pick(files)
	}
	switch k := rng.IntN(16); {
	case k <= 2 || file == "":
		if h, err := w.OpenFile(name, os.O_RDWR|os.O_CREATE, 0o644); err == nil {
			mustOK(t, h.Truncate(0))
			_, err := h.WriteAt(body, 0)
			mustOK(t, err)
			mustOK(t, h.Close())
		}
	case k <= 4:
		h := df150Open(t, w, file)
		_, err := h.WriteAt([]byte{byte(rng.IntN(3)), 1, 2}, int64(rng.IntN(2000)))
		mustOK(t, err)
		mustOK(t, h.Close())
	case k == 5: // as editors save
		old := df150Open(t, w, file)
		i, err := old.Stat()
		mustOK(t, err)
		same := make([]byte, i.Size)
		old.ReadAt(same, 0)
		mustOK(t, old.Close())
		if rng.IntN(2) == 0 {
			same = body
		}
		tmp := path.Join(path.Dir(file), ".tmp")
		df150Put(t, w, tmp, same)
		mode := i.Mode
		mustOK(t, w.SetAttr(tmp, FileTreeAttr{Mode: &mode, UID: &i.UID, GID: &i.GID}))
		mustOK(t, w.Rename(tmp, file))
	case k <= 7:
		try(w.Rename(file, name))
	case k == 8:
		if dir != "" {
			try(w.Rename(dir, name))
		}
	case k == 9:
		mustOK(t, w.Remove(file))
	case k == 10:
		if dir != "" && rng.IntN(2) == 0 {
			mustOK(t, w.RemoveAll(dir))
			if rng.IntN(2) == 0 {
				mustOK(t, w.Mkdir(dir, 0o755))
				df150Put(t, w, dir+"/n1", body)
			}
		}
	case k == 11:
		try(w.Link(file, name))
	case k == 12:
		mode := []uint32{0o600, 0o644, 0o755}[rng.IntN(3)]
		mustOK(t, w.SetAttr(pick([]string{file, dir}), FileTreeAttr{Mode: &mode}))
	case k == 13:
		mustOK(t, w.SetXattr(pick([]string{file, dir}), fmt.Sprintf("user.a%d", rng.IntN(3)), []byte{byte(rng.IntN(3))}))
	case k == 14:
		try(w.Symlink([]string{"x", "y"}[rng.IntN(2)], name))
	case k == 15:
		try(w.Mkdir(name, 0o755))
	}
}

func df208Branch(t *testing.T, s *Store, id string, gen uint64) string {
	t.Helper()
	r, err := s.FileTreeFork(id, gen)
	mustOK(t, err)
	return r.Tree
}

func df208Open(t *testing.T, s *Store, id string) *FileTree {
	t.Helper()
	w, err := s.FileTreeOpen(id, 0)
	mustOK(t, err)
	return w
}

// df208Do changes the head of a tree and commits.
func df208Do(t *testing.T, s *Store, id string, fn func(w *FileTree)) *FileTreeRoot {
	t.Helper()
	w := df208Open(t, s, id)
	defer w.Close()
	fn(w)
	return df150Commit(t, w)
}

func df208At(t *testing.T, s *Store, id string, gen uint64) df208State {
	t.Helper()
	r, err := s.FileTreeOpenReader(id, gen)
	mustOK(t, err)
	defer r.Close()
	mustOK(t, r.Check())
	return df208Read(t, r)
}

func df208Same(t *testing.T, what string, want, got df208State) {
	t.Helper()
	a, b := want.paths(), got.paths()
	for p, x := range a {
		if b[p] != x {
			t.Fatalf("%s: %q is\n%.300s, want\n%.300s", what, p, b[p], x)
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			t.Fatalf("%s: %q should not be there", what, p)
		}
	}
}

func df208Kinds(m *TreeMerged) (out []string) {
	for _, c := range m.Conflicts {
		out = append(out, c.Kind+" "+c.Path)
	}
	slices.Sort(out)
	return out
}

// TestDF208Model merges random branches of random trees, several times over, against the oracle.
func TestDF208Model(t *testing.T) {
	clock := time.Unix(1e9, 0)
	now := ftNow
	ftNow = func() time.Time { clock = clock.Add(time.Second); return clock }
	defer func() { ftNow = now }()
	stats := map[string]int{}
	first := uint64(0)
	fmt.Sscan(os.Getenv("DF208_FIRST"), &first)
	for seed := first; seed < first+uint64(df208Seeds(40)); seed++ {
		overlay := []int64{0, 6 << 10}[seed%2]
		df150Small(t, overlay, 1<<20, 1<<20)
		s := df163Open(t, t.TempDir())
		rng := rand.New(rand.NewPCG(208, seed))
		w := df150New(t, s)
		e := &df208Edit{t: t, rng: rng, w: w, tag: "b"}
		for range 60 {
			e.step()
		}
		main := df150Commit(t, w).Tree
		mustOK(t, w.Close())
		branch := df208Branch(t, s, main, 0)
		for round := range 6 {
			steps := []int{1, 3, 8}[rng.IntN(3)]
			wide := rng.IntN(2) == 0
			for i, id := range []string{main, branch} {
				if rng.IntN(8) == 0 {
					continue
				}
				df208Do(t, s, id, func(w *FileTree) {
					e := &df208Edit{t: t, rng: rng, w: w, tag: fmt.Sprintf("r%d.%d-", round, i), wide: wide}
					for range steps {
						e.step()
					}
				})
			}
			into, from := main, branch
			if rng.IntN(3) == 0 {
				into, from = from, into
			}
			what := fmt.Sprintf("seed %d round %d", seed, round)
			ours, theirs := df208At(t, s, into, 0), df208At(t, s, from, 0)
			plan, err := s.FileTreeMerge(into, TreeMergeRequest{From: TransactionFrom{ID: from}, Plan: true})
			mustOK(t, err)
			got, err := s.FileTreeMerge(into, TreeMergeRequest{From: TransactionFrom{ID: from}})
			mustOK(t, err)
			if stats[got.Status]++; got.Status != plan.Status || !slices.Equal(df208Kinds(got), df208Kinds(plan)) {
				t.Fatalf("%s: planned %+v, got %+v", what, plan, got)
			}
			if got.Status == "unchanged" && got.Base == "" {
				continue
			}
			b, err := parseTreeAt(got.Base)
			mustOK(t, err)
			want, bad := df208Merge(df208At(t, s, b.ID, b.Generation), ours, theirs)
			if len(bad) > 0 && bad[0] == "cycle" && len(got.Conflicts) > 0 && got.Conflicts[0].Kind == "cycle" {
				stats["cycle"]++
			} else if !df208SameConflicts(bad, df208Kinds(got)) {
				t.Fatalf("%s: conflicts %q, want %q\n%v", what, df208Kinds(got), bad, df208Show(got, ours, theirs, df208At(t, s, b.ID, b.Generation)))
			}
			for _, c := range got.Conflicts {
				stats[c.Kind]++
			}
			if len(bad) > 0 {
				df208Same(t, what+": after conflicts", ours, df208At(t, s, into, 0))
				prefer := []string{"ours", "theirs"}[rng.IntN(2)]
				res, err := s.FileTreeMerge(into, TreeMergeRequest{From: TransactionFrom{ID: from}, Prefer: prefer})
				mustOK(t, err)
				if res.Status != "merged" || res.Resolved == 0 {
					t.Fatalf("%s: %+v", what, res)
				}
				df208Preferred(t, what, df208At(t, s, b.ID, b.Generation), ours, theirs, df208At(t, s, into, 0), prefer)
			} else {
				df208Same(t, what, want, df208At(t, s, into, 0))
			}
			// The merge is known: again is nothing, and the way back is a fast-forward.
			if again, err := s.FileTreeMerge(into, TreeMergeRequest{From: TransactionFrom{ID: from}}); err != nil || again.Status != "unchanged" {
				t.Fatalf("%s: again: %+v %v", what, again, err)
			}
			if got.Status != "unchanged" && rng.IntN(2) == 0 {
				back, err := s.FileTreeMerge(from, TreeMergeRequest{From: TransactionFrom{ID: into}})
				if err != nil || back.Status != "fast-forward" && back.Status != "unchanged" { // unchanged: the result was what the branch had
					t.Fatalf("%s: back: %+v %v", what, back, err)
				}
				df208Same(t, what+": back", df208At(t, s, into, 0), df208At(t, s, from, 0))
			}
		}
		mustOK(t, s.Close())
	}
	t.Log(stats)
	for _, k := range []string{"merged", "fast-forward", "content", "attributes", "name", "rename", "deleted", "directory"} {
		if stats[k] == 0 && df208Seeds(40) >= 40 {
			t.Errorf("no %s", k)
		}
	}
}

func df208Seeds(n int) int {
	if x := os.Getenv("DF208_SEEDS"); x != "" {
		fmt.Sscan(x, &n)
	}
	return n
}

// df208Preferred checks what must hold whoever's changes count: what only one side touched is as that side has it, and content comes from one of them.
func df208Preferred(t *testing.T, what string, b, o, theirs, m df208State, prefer string) {
	t.Helper()
	has := m
	o, theirs, to := df208Sides(b, o, theirs)
	m = m.renumber(to)
	for n, x := range m {
		B, O, T := b[n], o[n], theirs[n]
		from := func(f func(x *df208Ino) string) bool {
			return O != nil && f(O) == f(x) || T != nil && f(T) == f(x) || B != nil && f(B) == f(x)
		}
		if O == nil && T == nil && B == nil || !from(func(x *df208Ino) string { return string(x.data + x.target) }) || !from(func(x *df208Ino) string { return fmt.Sprint(x.mode) }) {
			t.Fatalf("%s: %d is of nobody:\n%v\nbase %v\nours %v\ntheirs %v", what, n, x, B, O, T)
		}
		if B != nil && O != nil && T != nil && O.data != B.data && T.data != B.data {
			want := O
			if prefer == "theirs" {
				want = T
			}
			if x.data != want.data && x.data != B.data {
				t.Fatalf("%s: content of %d is not %s", what, n, prefer)
			}
		}
	}
	win, lose := o, theirs
	if prefer == "theirs" {
		win, lose = lose, win
	}
	for n, x := range win { // new files of the side that counts are all there
		if b[n] == nil && lose[n] == nil && m[n] == nil {
			if x.typ == fs.ModeDir { // unless they became one with the other's
				continue
			}
			found := false
			for _, y := range has {
				found = found || y.same(x)
			}
			if !found {
				t.Fatalf("%s: %d of %s is lost", what, n, prefer)
			}
		}
	}
}

func (x *df208Ino) String() string {
	if x == nil {
		return "nothing"
	}
	return fmt.Sprintf("{%v %o %d %v %v %q %v}", x.typ, x.mode, x.mtime/1e9, x.data, x.target, x.xs, x.names)
}

func df208Show(m *TreeMerged, sides ...df208State) (out string) {
	for _, c := range m.Conflicts {
		for _, x := range []*TreeConflictOf{c.Base, c.Ours, c.Theirs} {
			if x == nil {
				continue
			}
			out += fmt.Sprintf("%s %s %d:\n", c.Kind, x.Path, x.Inode)
			for _, s := range sides {
				out += fmt.Sprintf("   %v\n", s[x.Inode])
			}
		}
	}
	return out
}

// df208Two makes a tree with files, forks it, and changes both.
func df208Two(t *testing.T, s *Store, base, ours, theirs func(w *FileTree)) (main, branch string) {
	t.Helper()
	w := df150New(t, s)
	base(w)
	main = df150Commit(t, w).Tree
	mustOK(t, w.Close())
	branch = df208Branch(t, s, main, 0)
	df208Do(t, s, main, ours)
	df208Do(t, s, branch, theirs)
	return main, branch
}

// df208Ops gives a function that carries out lines of a batch.
func df208Ops(t *testing.T, lines string) func(w *FileTree) {
	return func(w *FileTree) {
		t.Helper()
		b := treeBatch{body: []byte(lines)}
		mustOK(t, b.each(func(n int, op *FileTreeOp) error {
			if op.Text != nil { // ZEROS*N, RUN*N: long contents, the same for the same letter
				if c, n, ok := strings.Cut(*op.Text, "*"); ok {
					k := 0
					fmt.Sscan(n, &k)
					x := string(df150Bytes(rand.New(rand.NewPCG(uint64(c[0]), 1)), k))
					op.Data, op.Text = []byte(x), nil
				}
			}
			return w.Apply(op)
		}))
	}
}

// TestDF208Cases: what the documentation says, case by case, and that resolving one conflict decides that one.
func TestDF208Cases(t *testing.T) {
	clock := time.Unix(1e9, 0)
	now := ftNow
	ftNow = func() time.Time { clock = clock.Add(time.Second); return clock }
	defer func() { ftNow = now }()
	s := df163Open(t, t.TempDir())
	base := `{"op":"mkdir","path":"a/b","all":true} {"op":"put","path":"a/f","text":"one"} {"op":"put","path":"a/g","text":"two"} {"op":"put","path":"big","text":"B*400000"}
		{"op":"mkdir","path":"c"} {"op":"put","path":"c/h","text":"three"} {"op":"link","path":"a/g","to":"g2"} {"op":"mknod","path":"p","type":"fifo"} {"op":"symlink","path":"l","target":"x"}`
	for _, c := range []struct{ name, ours, theirs, conflicts, resolve, want string }{
		{"a directory moves, a file is put into it", `{"op":"rename","path":"a","to":"z"}`, `{"op":"put","path":"a/new","text":"n"} {"op":"put","path":"a/f","text":"1"}`, "", "",
			"big c c/h g2 l p z z/b z/f=1 z/g=two z/new=n"},
		{"content and mode of one file", `{"op":"write","path":"a/f","text":"O"}`, `{"op":"setattr","path":"a/f","mode":"600"} {"op":"setxattr","path":"a/f","name":"user.x","text":"v"}`, "", "", "a/f=One"},
		{"two moves", `{"op":"rename","path":"a/f","to":"o"}`, `{"op":"rename","path":"a/f","to":"t"}`, "rename o", "o=theirs", "t=one"},
		{"two moves, ours", `{"op":"rename","path":"a/f","to":"o"}`, `{"op":"rename","path":"a/f","to":"t"}`, "rename o", "o=ours", "o=one"},
		{"content", `{"op":"write","path":"big","text":"ours","offset":10}`, `{"op":"write","path":"big","text":"theirs","offset":390000}`, "content big", "big=theirs", "big"},
		{"changed and removed", `{"op":"write","path":"a/f","text":"O"}`, `{"op":"remove","path":"a/f"}`, "deleted a/f", "a/f=theirs", "a a/b a/g=two big c c/h g2 l p"},
		{"removed and changed", `{"op":"remove","path":"a/f"}`, `{"op":"write","path":"a/f","text":"T"}`, "deleted a/f", "a/f=theirs", "a/f=Tne"},
		{"a directory removed, and filled", `{"op":"remove","path":"c","all":true}`, `{"op":"put","path":"c/new","text":"n"}`, "directory c", "c=theirs", "a a/b a/f a/g big c c/new=n g2 l p"},
		{"a directory removed, and a file in it changed", `{"op":"remove","path":"c","all":true}`, `{"op":"write","path":"c/h","text":"T"}`, "deleted c/h", "c/h=theirs", "a a/b a/f a/g big c c/h=Three g2 l p"},
		{"a directory removed, and filled, ours", `{"op":"remove","path":"c","all":true}`, `{"op":"put","path":"c/new","text":"n"}`, "directory c", "c=ours", "a a/b a/f a/g big g2 l p"},
		{"moved into a directory that goes", `{"op":"rename","path":"a/f","to":"c/f"}`, `{"op":"remove","path":"c","all":true}`, "directory c", "c=theirs", "a/f=one a a/b a/g big g2 l p"},
		{"below each other", `{"op":"rename","path":"a","to":"c/a"}`, `{"op":"rename","path":"c","to":"a/c"}`, "cycle c/a", "c/a=ours", "c/a/f=one c/h=three"},
		{"one name, two files", `{"op":"put","path":"n","text":"o"}`, `{"op":"put","path":"n","text":"t"}`, "name n", "n=theirs", "n=t"},
		{"one name, one content", `{"op":"put","path":"n","text":"same"}`, `{"op":"put","path":"n","text":"same"}`, "", "", "n=same"},
		{"directories made twice", `{"op":"mkdir","path":"n/m","all":true} {"op":"put","path":"n/m/o","text":"o"}`, `{"op":"mkdir","path":"n/m","all":true} {"op":"put","path":"n/m/t","text":"t"}`, "", "", "n/m/o=o n/m/t=t"},
		{"a directory made again", `{"op":"remove","path":"c","all":true} {"op":"mkdir","path":"c"} {"op":"put","path":"c/h","text":"three"}`, `{"op":"write","path":"c/h","text":"T"}`, "", "", "c/h=Three"},
		{"each removes another name", `{"op":"remove","path":"a/g"}`, `{"op":"remove","path":"g2"}`, "deleted g2", "g2=ours", "a a/b a/f big c c/h g2=two l p"},
		{"a further name, and content", `{"op":"link","path":"a/g","to":"g3"}`, `{"op":"write","path":"g2","text":"T"}`, "", "", "a/g=Two g2=Two g3=Two"},
		{"attributes", `{"op":"setattr","path":"a/f","mode":"600"} {"op":"setxattr","path":"c","name":"user.x","text":"o"}`, `{"op":"setattr","path":"a/f","mode":"640"} {"op":"setxattr","path":"c","name":"user.x","text":"t"}`,
			"attributes a/f;attributes c", "a/f=ours;c=theirs", "a/f"},
		{"names swapped", `{"op":"rename","path":"a/f","to":"t"} {"op":"rename","path":"c/h","to":"a/f"} {"op":"rename","path":"t","to":"c/h"}`, `{"op":"write","path":"a/f","text":"T"}`, "", "", "a/f=three c/h=Tne"},
		{"a file for a directory", `{"op":"remove","path":"c","all":true} {"op":"put","path":"c","text":"file"}`, `{"op":"put","path":"a/f","text":"1"}`, "", "", "c=file a/f=1"},
		{"special files", `{"op":"mknod","path":"n","type":"fifo"}`, `{"op":"mknod","path":"n","type":"fifo"} {"op":"mknod","path":"s","type":"socket"} {"op":"setattr","path":"p","mode":"600"}`, "", "", "n s p"},
	} {
		main, branch := df208Two(t, s, df208Ops(t, base), df208Ops(t, c.ours), df208Ops(t, c.theirs))
		from := TransactionFrom{ID: branch}
		req := TreeMergeRequest{From: from}
		got, err := s.FileTreeMerge(main, req)
		mustOK(t, err)
		if x := strings.Join(df208Kinds(got), ";"); x != c.conflicts {
			t.Fatalf("%s: %q", c.name, x)
		}
		if c.name == "content" {
			o, th := got.Conflicts[0].Ours.Changed, got.Conflicts[0].Theirs.Changed
			if len(o) != 1 || o[0].Off != 0 || len(th) != 1 || th[0].Off+th[0].Len != 400000 || o[0].Len+th[0].Len >= 400000 {
				t.Fatal("ranges:", o, th)
			}
		}
		if c.conflicts != "" {
			if head := must2(s.FileTreeRootAt(main, 0)); head.Gen != 2 {
				t.Fatal(c.name, "published with conflicts")
			}
			req.Resolve = map[string]string{"nowhere": "ours"}
			for _, r := range strings.Split(c.resolve, ";") {
				p, w, _ := strings.Cut(r, "=")
				req.Resolve[p] = w
			}
			if _, err := s.FileTreeMerge(main, req); !errors.Is(err, errVolumeArgument) {
				t.Fatal(c.name, "a path that is not in conflict:", err)
			}
			delete(req.Resolve, "nowhere")
			if got, err = s.FileTreeMerge(main, req); err != nil || got.Status != "merged" {
				t.Fatalf("%s: %+v %v", c.name, got, err)
			}
		}
		r := must2(s.FileTreeOpenReader(main, 0))
		mustOK(t, r.Check())
		all := map[string]string{}
		mustOK(t, r.Walk("", func(i FileTreeInfo) error {
			if i.Path != "" {
				all[i.Path] = ""
			}
			if i.Type == 0 {
				b := make([]byte, i.Size)
				must2(r.Open(i.Path)).ReadAt(b, 0)
				all[i.Path] = string(b)
			}
			return nil
		}))
		want := strings.Fields(c.want)
		for _, w := range want {
			p, text, ok := strings.Cut(w, "=")
			if x, there := all[p]; !there || ok && x != text {
				t.Fatalf("%s: %q is %.20q (%v)", c.name, p, x, there)
			}
		}
		if len(want) > 8 && len(want) != len(all) {
			t.Fatalf("%s: %q", c.name, slices.Sorted(maps.Keys(all)))
		}
		if c.name == "attributes" && (must2(r.Stat("a/f")).Mode != 0o600 || string(must2(r.Xattrs("c"))[0].Value) != "t") {
			t.Fatal("attributes: a wrong side")
		}
		mustOK(t, r.Close())
	}
}

func df208Try(t *testing.T, s *Store, into, from string) (*TreeMerged, error) {
	t.Helper()
	return s.FileTreeMerge(into, TreeMergeRequest{From: TransactionFrom{ID: from}})
}

func df208Put(t *testing.T, s *Store, id, path, text string) *FileTreeRoot {
	t.Helper()
	return df208Do(t, s, id, func(w *FileTree) { df150Put(t, w, path, []byte(text)) })
}

func df208Stat(s *Store, id, path string) (FileTreeInfo, error) {
	r, err := s.FileTreeOpenReader(id, 0)
	if err != nil {
		return FileTreeInfo{}, err
	}
	defer r.Close()
	return r.Stat(path)
}

// TestDF208Lineage: the common generation is found from the heads alone, or the merge is refused; and numbers of files stay theirs.
func TestDF208Lineage(t *testing.T) {
	s := df163Open(t, t.TempDir())
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("f"))
	main := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	fails := func(what, into, from, say string) {
		t.Helper()
		if m, err := df208Try(t, s, into, from); !errors.Is(err, errTreeNoBase) || !strings.Contains(err.Error(), say) {
			t.Fatalf("%s: %+v %v", what, m, err)
		}
	}
	version := func(id string) int {
		b := must2(os.ReadFile(s.rootPath(fileTreeKind, id, must2(s.FileTreeRootAt(id, 0)).Gen)))
		if r, err := parseFileTreeRoot(b); err != nil || !bytes.Equal(r.raw, b) {
			t.Fatal(err)
		}
		return int(b[8])
	}
	has := func(id, path string) bool { _, err := df208Stat(s, id, path); return err == nil }
	a, b := df208Branch(t, s, main, 0), df208Branch(t, s, main, 0)
	if version(a) != 1 || s.hasFeature(ftMergeFeature) {
		t.Fatal("a fork needs the new format")
	}
	df208Put(t, s, a, "a", "a")
	df208Put(t, s, b, "b", "b")
	df208Put(t, s, main, "m", "m")
	// Merged one after the other, with every generation but the heads gone: what came from a is still known after b.
	inoA := must2(df208Stat(s, a, "a")).Ino
	for _, x := range []string{a, b} {
		if m := must2(df208Try(t, s, main, x)); m.Status != "merged" || !strings.HasPrefix(m.Base, main) {
			t.Fatalf("%+v", m)
		}
	}
	if version(main) != 4 || !s.hasFeature(ftMergeFeature) || must2(df208Stat(s, main, "a")).Ino != inoA {
		t.Fatal("version, feature or number")
	}
	df208Do(t, s, main, func(w *FileTree) { mustOK(t, w.Remove("a")); mustOK(t, w.Rename("b", "b2")) })
	df208Put(t, s, a, "a2", "a2")
	df208Do(t, s, b, func(w *FileTree) { mustOK(t, w.SetAttr("b", FileTreeAttr{Mode: new(uint32)})) })
	if n := must2(s.FileTreeRetain(main, 1)); n != 4 {
		t.Fatal(n)
	}
	for _, x := range []string{a, b} {
		if m := must2(df208Try(t, s, main, x)); m.Status != "merged" || !strings.HasPrefix(m.Base, x) {
			t.Fatalf("%+v", m)
		}
	}
	if has(main, "a") || !has(main, "a2") || has(main, "b") || must2(df208Stat(s, main, "b2")).Mode != 0 {
		t.Fatal("what was merged before came again")
	}
	// Retention keeps the common generation of the way back while both trees are there (DF238). Deleted by its number it is gone:
	// main's old one, but the fork's first generation is the same; the next one has nothing that stands for it.
	base := must2(s.FileTreeRootAt(main, 0)).Gen
	d := df208Branch(t, s, main, 0)
	df208Put(t, s, main, "m2", "m")
	mustOK2(s.FileTreeRetain(main, 1))
	mustOK(t, s.FileTreeDeleteGeneration(main, base))
	if m := must2(df208Try(t, s, d, main)); m.Status != "fast-forward" || m.Base != d+"@1" {
		t.Fatalf("%+v", m)
	}
	df208Put(t, s, d, "d", "d")
	df208Put(t, s, main, "m3", "m")
	mustOK2(s.FileTreeRetain(main, 1))
	mustOK(t, s.FileTreeDeleteGeneration(main, base+1))
	fails("the base is gone", main, d, "no longer there")
	// Each took the other's state while both went on.
	e := df208Branch(t, s, main, 0)
	g1, g2 := df208Put(t, s, main, "x1", "1").Gen, df208Put(t, s, e, "x2", "2").Gen
	at := func(into, from string, gen uint64) *TreeMerged {
		return must2(s.FileTreeMerge(into, TreeMergeRequest{From: TransactionFrom{ID: from, Generation: gen}}))
	}
	at(main, e, g2)
	at(e, main, g1)
	df208Put(t, s, main, "x3", "3")
	fails("criss-cross", main, e, "choose one of")
	if m := must2(s.FileTreeMerge(main, TreeMergeRequest{From: TransactionFrom{ID: e}, Base: &TransactionFrom{ID: e, Generation: g2}})); m.Status != "merged" || !has(main, "x3") || !has(main, "x1") {
		t.Fatalf("%+v", m)
	}
	if _, err := s.FileTreeMerge(main, TreeMergeRequest{From: TransactionFrom{ID: e}, Base: &TransactionFrom{ID: b, Generation: 99}}); !errors.Is(err, errTreeNoBase) {
		t.Fatal(err)
	}
	// Forks of forks: the common generation is two steps up. When a fork between is gone nobody knows what it included.
	top := must2(s.FileTreeCreate()).Tree
	df208Put(t, s, top, "t", "t")
	mid := df208Branch(t, s, top, 0)
	df208Put(t, s, mid, "mid", "mid")
	low := df208Branch(t, s, mid, 0)
	df208Put(t, s, low, "low", "low")
	df208Put(t, s, top, "t2", "t2")
	if version(low) != 1 {
		t.Fatal("a fork of a fork needs the new format")
	}
	if m := must2(df208Try(t, s, top, low)); m.Status != "merged" || m.Base != top+"@2" || !has(top, "mid") {
		t.Fatalf("%+v", m)
	}
	low2 := df208Branch(t, s, low, 0)
	df208Put(t, s, low2, "low2", "l")
	mustOK(t, s.FileTreeDelete(low))
	df208Put(t, s, mid, "mid2", "m")
	fails("who was between is gone", mid, low2, "neither")
	if m := must2(df208Try(t, s, top, low2)); m.Status != "merged" || !has(top, "low2") { // but this one took it: its own first generation is the base
		t.Fatalf("%+v", m)
	}
	if m := must2(df208Try(t, s, mid, top)); m.Status != "merged" || m.Base != mid+"@2" || !has(mid, "t2") {
		t.Fatalf("%+v", m)
	}
	// Published and deleted, as releases are: other branches from before are merged as ever.
	early := df208Branch(t, s, top, 0)
	df208Put(t, s, early, "early", "e")
	next := df208Branch(t, s, top, 0)
	df208Put(t, s, next, "next", "n")
	gen := must2(s.FileTreeRootAt(top, 0)).Gen
	mustOK2(s.Transact(context.Background(), TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: top, Expect: gen, From: &TransactionFrom{ID: next, Generation: 2}}}}))
	mustOK(t, s.FileTreeDelete(next))
	if m := must2(df208Try(t, s, top, early)); m.Status != "merged" || m.Base != fmt.Sprintf("%s@%d", top, gen) {
		t.Fatalf("%+v", m)
	}
	// A generation of a build before, which did not say so.
	x := *must2(s.FileTreeRootAt(top, 0))
	x.ParentGen, x.Parent, x.Gen, x.listed, x.known = x.Gen, x.commit, x.Gen+1, false, nil
	x.OriginID, x.OriginGen = next, 2
	mustOK(t, s.ftPublish(&x, nil))
	df208Put(t, s, early, "late", "l")
	fails("so it is not known what else", top, early, "for sure")
	other := must2(s.FileTreeCreate())
	fails("nothing in common", main, other.Tree, "neither")
	if _, err := df208Try(t, s, main, main); !errors.Is(err, errVolumeArgument) {
		t.Fatal(err)
	}
	if rep := must2(s.Verify(true)); !rep.OK() {
		t.Fatalf("%+v", rep.Issues)
	}
}

// Forks of builds before gave the numbers that their origin gave, too.
func TestDF208OldForks(t *testing.T) {
	s := df163Open(t, t.TempDir())
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("f"))
	r := df150Commit(t, w)
	mustOK(t, w.Close())
	old := *r
	old.OriginID, old.OriginGen, old.Origin = r.Tree, r.Gen, r.commit
	old.Tree, old.Gen, old.ParentGen = newUUIDv7(), 1, 0
	mustOK(t, s.ftPublish(&old, nil))
	df208Put(t, s, r.Tree, "ours", "ours")
	df208Put(t, s, old.Tree, "theirs", "theirs")
	number := func(id, path string) uint64 { return must2(df208Stat(s, id, path)).Ino }
	if number(r.Tree, "ours") != number(old.Tree, "theirs") {
		t.Fatal("not such a fork")
	}
	if m := must2(df208Try(t, s, r.Tree, old.Tree)); m.Status != "merged" || number(r.Tree, "ours") == number(r.Tree, "theirs") {
		t.Fatalf("%+v", m)
	}
	df208At(t, s, r.Tree, 0)
	df208Put(t, s, old.Tree, "more", "more")
	for _, p := range [][2]string{{r.Tree, old.Tree}, {old.Tree, r.Tree}} {
		if m, err := df208Try(t, s, p[0], p[1]); !errors.Is(err, errTreeNoBase) || !strings.Contains(err.Error(), "new fork") {
			t.Fatalf("%+v %v", m, err)
		}
	}
}

// TestDF208Roots: the list of merged trees in a root, its bound, and roots that are not right.
func TestDF208Roots(t *testing.T) {
	s := df163Open(t, t.TempDir())
	main := must2(s.FileTreeCreate()).Tree
	var branches []string
	for i := range ftMaxKnown + 5 {
		b := df208Branch(t, s, main, 0)
		df208Put(t, s, b, fmt.Sprint("b", i), "b")
		df208Put(t, s, main, fmt.Sprint("m", i), "m")
		if m := must2(df208Try(t, s, main, b)); m.Status != "merged" {
			t.Fatalf("%d: %+v", i, m)
		}
		if branches = append(branches, b); i < 4 { // a tree that is gone need not be known
			mustOK(t, s.FileTreeDelete(b))
		}
		r := must2(s.FileTreeRootAt(main, 0))
		if r.partial || len(r.known) > ftMaxKnown || len(r.raw) > volRootMaxSize {
			t.Fatalf("%d: %d trees, partial %v, %d bytes", i, len(r.known), r.partial, len(r.raw))
		}
	}
	r := must2(s.FileTreeRootAt(main, 0))
	b := df208Branch(t, s, main, 0)
	df208Put(t, s, b, "x", "x")
	df208Put(t, s, main, "y", "y")
	if _, err := df208Try(t, s, main, b); !errors.Is(err, errTreeNoBase) || !strings.Contains(err.Error(), "for sure") {
		t.Fatal(err)
	}
	if m := must2(s.FileTreeMerge(main, TreeMergeRequest{From: TransactionFrom{ID: b}, Base: &TransactionFrom{ID: main, Generation: r.Gen}})); m.Status != "merged" {
		t.Fatalf("%+v", m)
	}
	// A longest root still parses, and one with another order, a repeated or its own tree, or a cut list does not.
	long := *r
	for len(long.runs) < volMaxRuns {
		long.runs = append(long.runs, volRef{sum: [32]byte{1}, n: 100, level: volRunLevel})
	}
	if long.seal(); len(long.raw) > volRootMaxSize {
		t.Fatal("a root can be too long:", len(long.raw))
	}
	must2(parseFileTreeRoot(long.raw))
	for i, bad := range []func(x *FileTreeRoot){func(x *FileTreeRoot) { x.known[0], x.known[1] = x.known[1], x.known[0] }, func(x *FileTreeRoot) { x.known[1] = x.known[0] },
		func(x *FileTreeRoot) { x.known[0].tree = x.Tree }, func(x *FileTreeRoot) { x.known[0].gen = 0 }, func(x *FileTreeRoot) { x.known = append(x.known, ftKnown{tree: newUUIDv7(), gen: 1}) }} {
		x := *r
		x.known = slices.Clone(r.known)
		bad(&x)
		x.seal()
		if _, err := parseFileTreeRoot(x.raw); !errors.Is(err, errFileTreeRoot) {
			t.Fatal(i, err)
		}
	}
}

func FuzzDF208Root(f *testing.F) {
	r := &FileTreeRoot{Tree: newUUIDv7(), Gen: 3, ParentGen: 2, Parent: [32]byte{1}, Created: time.Unix(1, 0), nextIno: 9, Counts: FileTreeCounts{Dirs: 1}, meta: true, listed: true, partial: true}
	r.tree = volRef{sum: [32]byte{2}, n: 99}
	r.known = []ftKnown{{tree: newUUIDv7(), gen: 1, commit: [32]byte{3}, blind: true}, {tree: newUUIDv7(), gen: 2, commit: [32]byte{4}, anew: true}}
	r.seal()
	f.Add(r.raw[:len(r.raw)-4])
	r.known = nil
	r.seal()
	f.Add(r.raw[:len(r.raw)-4])
	f.Fuzz(func(t *testing.T, b []byte) {
		b = binary.LittleEndian.AppendUint32(slices.Clip(b), crc32.Checksum(b, castagnoliTable))
		if x, err := parseFileTreeRoot(b); err == nil && !bytes.Equal(x.raw, b) {
			t.Fatal("read as another root")
		}
	})
}

// TestDF208Crash: at every step of a merge a crash leaves the tree before or after it, and the merge can be done again.
func TestDF208Crash(t *testing.T) {
	for _, ff := range []bool{false, true} {
		dir := t.TempDir()
		s := df163Open(t, dir)
		main, branch := df208Two(t, s, func(w *FileTree) { df150Put(t, w, "f", df150Bytes(rand.New(rand.NewPCG(1, 1)), 200_000)) },
			func(w *FileTree) {
				if !ff {
					mustOK(t, w.Rename("f", "g"))
				}
			}, func(w *FileTree) { df150Put(t, w, "f", df150Bytes(rand.New(rand.NewPCG(1, 2)), 200_000)) })
		before := df208At(t, s, main, 0).paths()
		gen := must2(s.FileTreeRootAt(main, 0)).Gen
		var copies []string
		withTestHook(t, func(p string) { copies = append(copies, df191Copy(t, dir)) })
		m := must2(df208Try(t, s, main, branch))
		testHook = nil
		after := df208At(t, s, main, 0).paths()
		seen := map[uint64]int{}
		for _, c := range copies {
			s := OpenStoreT(t, c)
			head := must2(s.FileTreeRootAt(main, 0))
			seen[head.Gen]++
			want := before
			if head.Gen > gen {
				want = after
			}
			if !maps.Equal(df208At(t, s, main, 0).paths(), want) {
				t.Fatal("neither before nor after")
			}
			if x := must2(df208Try(t, s, main, branch)); (x.Status == "unchanged") != (head.Gen > gen) || !maps.Equal(df208At(t, s, main, 0).paths(), after) {
				t.Fatalf("again: %+v", x)
			}
			if rep := must2(s.Verify(true)); !rep.OK() {
				t.Fatalf("%+v", rep.Issues)
			}
		}
		if ff != (m.Status == "fast-forward") || seen[gen] == 0 || seen[gen+1] == 0 {
			t.Fatalf("%+v, cuts %v", m, seen)
		}
	}
}

// TestDF208Transaction: merges, and an object that names the result, are decided together.
func TestDF208Transaction(t *testing.T) {
	s := df163Open(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	text := func(id, p string) string {
		r := must2(s.FileTreeOpenReader(id, 0))
		defer r.Close()
		f, err := r.Open(p)
		if err != nil {
			return ""
		}
		b := make([]byte, f.Info.Size)
		f.ReadAt(b, 0)
		return string(b)
	}
	base := func(w *FileTree) { df150Put(t, w, "f", []byte("f")) }
	put := func(p, x string) func(w *FileTree) { return func(w *FileTree) { df150Put(t, w, p, []byte(x)) } }
	m1, b1 := df208Two(t, s, base, put("o", "o"), put("t", "t"))
	m2, b2 := df208Two(t, s, base, put("f", "ours"), put("f", "theirs"))
	m3, b3 := df208Two(t, s, base, func(*FileTree) {}, put("f", "ff"))
	from := func(id string) *TransactionFrom { return &TransactionFrom{ID: id, Generation: 2} }
	q := TransactionRequest{Do: []TransactionChange{df204Obj("now", "merged")}, Roots: []TransactionRoot{
		{Tree: m1, Expect: 2, From: from(b1), Merge: &TransactionMerge{}}, {Tree: m2, Expect: 2, From: from(b2), Merge: &TransactionMerge{}}, {Tree: m3, Expect: 1, From: from(b3), Merge: &TransactionMerge{}}}}
	q.Version = 2
	if _, err := s.Transact(context.Background(), q); !errors.Is(err, errTreeConflict) {
		t.Fatal(err)
	}
	if text(m1, "t") != "" || text(m3, "f") != "f" {
		t.Fatal("a part of a refused transaction")
	}
	q.Roots[1].Merge.Resolve = map[string]string{"f": "theirs"}
	res := must2(s.Transact(context.Background(), q))
	if len(res.Roots) != 3 || res.Roots[0].Generation != 3 || text(m1, "t")+text(m1, "o")+text(m2, "f")+text(m3, "f") != "totheirsff" {
		t.Fatalf("%+v", res)
	}
	for _, x := range [][2]string{{m1, b1}, {m2, b2}, {m3, b3}} { // and they know what they took
		if m := must2(df208Try(t, s, x[0], x[1])); m.Status != "unchanged" {
			t.Fatalf("%+v", m)
		}
	}
	for _, r := range []TransactionRoot{{Tree: m1, Expect: 3, Merge: &TransactionMerge{}}, {Tree: m1, Expect: 3, From: from(m1), Merge: &TransactionMerge{}},
		{Tree: newUUIDv7(), Create: true, From: from(b1), Merge: &TransactionMerge{}}, {Tree: m1, Expect: 3, From: from(b1), Merge: &TransactionMerge{Prefer: "both"}}} {
		if _, err := s.Transact(context.Background(), TransactionRequest{Version: 2, Roots: []TransactionRoot{r}}); !errors.Is(err, errTransaction) {
			t.Fatalf("%+v: %v", r, err)
		}
	}
	// A branch published as it is (from without merge) leaves what the tree knew.
	b4 := df208Branch(t, s, m1, 0)
	df208Put(t, s, b4, "x", "x")
	q = TransactionRequest{Version: 2, Roots: []TransactionRoot{{Tree: m1, Expect: 3, From: from(b4)}}}
	mustOK2(s.Transact(context.Background(), q))
	df208Do(t, s, m1, func(w *FileTree) { mustOK(t, w.Remove("t")) })
	df208Put(t, s, b1, "t2", "t2")
	if m := must2(df208Try(t, s, m1, b1)); m.Status != "merged" || !strings.HasPrefix(m.Base, b1) || text(m1, "t") != "" || text(m1, "t2") != "t2" {
		t.Fatalf("%+v", m)
	}
}

// TestDF208Commands: diff and merge say and do the same on a store and on its server, beside writers and maintenance.
func TestDF208Commands(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	out := func(side int, cmd string, a treeArgs, args ...string) (string, error) {
		var b bytes.Buffer
		a.far.workers = 2
		if side == 0 {
			err := s.treeCommand(cmd, args, a, nil, &b)
			return b.String(), err
		}
		err := treeClient{c}.command(cmd, args, a, nil, &b)
		return b.String(), err
	}
	put := func(p, x string) func(w *FileTree) { return func(w *FileTree) { df150Put(t, w, p, []byte(x)) } }
	for side := range 2 {
		main, branch := df208Two(t, s, put("f", "f"), put("f", "ours"), func(w *FileTree) { put("f", "theirs")(w); put("n", "n")(w) })
		var d TreeDiff
		x, err := out(side, "diff", treeArgs{common: true}, main, branch+"@2")
		mustOK(t, err)
		mustOK(t, json.Unmarshal([]byte(x), &d))
		if d.From != main+"@1" || d.To != branch+"@2" || d.Added != 1 || d.Changed != 1 || d.Changes[0].Path != "f" {
			t.Fatalf("%s", x)
		}
		a := treeArgs{}
		a.merge.Plan = true
		var m TreeMerged
		x, err = out(side, "merge", a, main, branch)
		mustOK(t, json.Unmarshal([]byte(x), &m))
		if err == nil || !errors.Is(err, errTreeConflict) || m.Status != "conflicts" || m.Conflicts[0].Kind != "content" || m.Conflicts[0].Ours.Path != "f" {
			t.Fatalf("%v %s", err, x)
		}
		a.merge.Resolve = map[string]string{"f": "ours"}
		if x, err = out(side, "merge", a, main, branch); err != nil || !strings.Contains(x, `"merged"`) || must2(s.FileTreeRootAt(main, 0)).Gen != 2 {
			t.Fatal(err, x)
		}
		a.merge.Plan = false
		a.expect = 1
		if _, err = out(side, "merge", a, main, branch); !errors.Is(err, errVolumeConflict) {
			t.Fatal(err)
		}
		a.expect = 2
		if x, err = out(side, "merge", a, main, branch); err != nil || !strings.Contains(x, `"generation": 3`) {
			t.Fatal(err, x)
		}
		if _, err = out(side, "merge", treeArgs{}, main, must2(s.FileTreeCreate()).Tree); !errors.Is(err, errTreeNoBase) {
			t.Fatal(err)
		}
		if _, err = out(side, "merge", treeArgs{}, main, newUUIDv7()); !errors.Is(err, errNoSuchFileTree) {
			t.Fatal(err)
		}
		if _, err = out(side, "merge", treeArgs{}, main+"@2", branch); err == nil {
			t.Fatal("into an old generation")
		}
	}
	resp, _, err := c.signAndDo(context.Background(), http.MethodPost, zeros3TreePrefix+"merge?tree="+newUUIDv7(), []byte(`{"from":{"id":"x"},"other":1}`), nil)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatal(err, resp)
	}
}

// TestDF208Together: branches are written and merged by many at once, beside collection, and nothing acknowledged is lost.
func TestDF208Together(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("f"))
	main := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	stop := make(chan struct{})
	var side, wg sync.WaitGroup
	side.Go(func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(3 * time.Millisecond):
				s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
			}
		}
	})
	for k := range 4 {
		wg.Go(func() {
			b, err := s.FileTreeFork(main, 0)
			if err != nil {
				t.Error(err)
				return
			}
			for i := range 8 {
				body := df150Bytes(rand.New(rand.NewPCG(uint64(k), uint64(i))), 70_000)
				batch, _ := json.Marshal(FileTreeOp{Op: "put", Path: fmt.Sprintf("k%d-%d", k, i), Data: body})
				tb := treeBatch{body: batch}
				if _, err := s.FileTreeApply(b.Tree, FileTreeApplyOptions{}, tb.each); err != nil {
					t.Error(err)
				}
				body, _ = json.Marshal(TreeMergeRequest{From: TransactionFrom{ID: b.Tree}})
				var m TreeMerged
				if err := (treeClient{c}).do(http.MethodPost, "merge", volValues("tree", main), body, &m); err != nil || m.Status != "merged" && m.Status != "fast-forward" {
					t.Error(m, err)
				}
				if i%3 == 2 {
					if m, err := s.FileTreeMerge(b.Tree, TreeMergeRequest{From: TransactionFrom{ID: main}}); err != nil || len(m.Conflicts) > 0 {
						t.Error(m, err)
					}
				}
			}
		})
	}
	wg.Wait()
	close(stop)
	side.Wait()
	r := must2(s.FileTreeOpenReader(main, 0))
	defer r.Close()
	mustOK(t, r.Check())
	for k := range 4 {
		for i := range 8 {
			f := must2(r.Open(fmt.Sprintf("k%d-%d", k, i)))
			b := make([]byte, f.Info.Size)
			mustOK2(f.ReadAt(b, 0))
			if !bytes.Equal(b, df150Bytes(rand.New(rand.NewPCG(uint64(k), uint64(i))), 70_000)) {
				t.Fatal(k, i)
			}
		}
	}
	if rep := must2(s.Verify(true)); !rep.OK() {
		t.Fatalf("%+v", rep.Issues)
	}
}

// TestDF208Track changes working copies at random. The sync must make the tree equal to the directory, as without a track file, and a
// file that lived on the host all the time keeps its number, whatever its name.
func TestDF208Track(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	for seed := range uint64(df208Seeds(16)) {
		rng := rand.New(rand.NewPCG(208, seed))
		host, file := filepath.Join(t.TempDir(), "d"), filepath.Join(t.TempDir(), "track")
		mustOK(t, os.Mkdir(host, 0o755))
		h := &df197Host{t: t, rng: rng, dir: host}
		for range 25 {
			h.step()
		}
		do := func(cmd string, a treeArgs, args ...string) string {
			t.Helper()
			var b bytes.Buffer
			a.track, a.far.workers = file, 2
			if seed%2 == 0 {
				mustOK(t, s.treeCommand(cmd, args, a, nil, &b))
			} else {
				mustOK(t, treeClient{c}.command(cmd, args, a, nil, &b))
			}
			return b.String()
		}
		do("import", treeArgs{}, host)
		var head struct{ Tree string }
		mustOK(t, json.Unmarshal([]byte(strings.SplitN(string(must2(os.ReadFile(file))), "\n", 2)[0]), &head))
		tree := head.Tree
		if seed%4 >= 2 { // or exported
			host = filepath.Join(t.TempDir(), "d")
			mustOK(t, os.Remove(file))
			do("export", treeArgs{out: host}, tree)
			h.dir = host
		}
		numbers := func() map[hostID]uint64 {
			out := map[hostID]uint64{}
			r := must2(s.FileTreeOpenReader(tree, 0))
			defer r.Close()
			mustOK(t, r.Walk("", func(i FileTreeInfo) error {
				fi, err := os.Lstat(filepath.Join(host, i.Path))
				if err != nil {
					return err
				}
				if id, ok := hostIDOf(filepath.Join(host, i.Path), fi); ok && (i.IsDir() || i.Nlink == 1 && fi.Sys().(*syscall.Stat_t).Nlink == 1 && i.Type == 0) {
					out[id] = i.Ino
				}
				return nil
			}))
			return out
		}
		kept, all := 0, 0
		for round := range 4 {
			was := numbers()
			if len(was) == 0 {
				t.Skip("this file system does not say when a file was made")
			}
			for range 1 + rng.IntN(10) {
				if dirs, files := h.paths(fs.ModeDir), h.paths(0); rng.IntN(2) == 0 { // moves, of which there are few otherwise
					from := slices.Concat(dirs[1:], files)
					if len(from) > 0 {
						os.Rename(from[rng.IntN(len(from))], filepath.Join(dirs[rng.IntN(len(dirs))], fmt.Sprint("mv", round, rng.IntN(9))))
					}
				} else {
					h.step()
				}
			}
			do("sync", treeArgs{}, host, tree)
			df150Exact(t, s, tree, must2(s.FileTreeRootAt(tree, 0)).Gen, df150Host(t, host))
			df197Attrs(t, s, tree, 0, host)
			for id, n := range numbers() {
				if x, ok := was[id]; ok {
					if all++; x == n {
						kept++
					}
				}
			}
		}
		if kept < all*98/100 {
			t.Fatalf("seed %d: %d of %d files kept their numbers", seed, kept, all)
		}
		// Another one changed the branch: the directory has not seen it.
		df208Put(t, s, tree, "elsewhere", "x")
		if err := s.treeCommand("sync", []string{host, tree}, treeArgs{track: file}, nil, &bytes.Buffer{}); !errors.Is(err, errVolumeConflict) {
			t.Fatal(err)
		}
	}
}

// TestDF208Marks: what only the branch has needs of readers (woven extents, special files, attributes) the tree's root says after the merge, too.
func TestDF208Marks(t *testing.T) {
	s := df163Open(t, t.TempDir())
	src := df150Bytes(rand.New(rand.NewPCG(208, 6)), 400_000)
	var want []byte
	main, branch := df208Two(t, s, func(w *FileTree) { df150Put(t, w, "src", src) }, func(w *FileTree) { df150Put(t, w, "ours", []byte("o")) }, func(w *FileTree) {
		ext := must2(w.st.view.extents(must2(w.Stat("src")).Ino, 0, int64(len(src))))
		first := slices.MaxFunc(ext, func(a, b ftExt) int { return cmp.Compare(a.n, b.n) })
		const run, stride = 3000, 4000
		rows := (first.n - run) / stride
		for i := range rows {
			at := first.start() + i*stride
			want = append(want, src[at:at+run]...)
		}
		e := ftExt{end: rows * run, n: rows * run, flags: ftWoven, weave: (&ftWeave{src: []ftSource{{first.sum, first.clen, 0, first.n}}, lanes: []ftLane{{run, stride, 0}}}).seal()}
		h := df150Open(t, w, "woven")
		mustOK(t, h.mapRange(0, e.n, []ftExt{e}))
		mustOK(t, h.Close())
		df208Ops(t, `{"op":"mknod","path":"fifo","type":"fifo"} {"op":"setxattr","path":"src","name":"user.x","text":"v"}`)(w)
	})
	if m := must2(df208Try(t, s, main, branch)); m.Status != "merged" {
		t.Fatalf("%+v", m)
	}
	if r := must2(s.FileTreeRootAt(main, 0)); !r.woven || !r.meta {
		t.Fatalf("%+v", r)
	}
	at := df208At(t, s, main, 0)
	for _, x := range at {
		if x.names[ftName{1, "woven"}] && string(x.data) != string(want) || x.names[ftName{1, "src"}] && x.xs["user.x"] != "v" {
			t.Fatal(x)
		}
	}
	if rep := must2(s.Verify(true)); !rep.OK() {
		t.Fatalf("%+v", rep.Issues)
	}
}

// TestDF208Reused: a host gives a new file the number of one that is gone. That is not a rename.
func TestDF208Reused(t *testing.T) {
	s := df163Open(t, t.TempDir())
	host, file := filepath.Join(t.TempDir(), "d"), filepath.Join(t.TempDir(), "track")
	mustOK(t, os.Mkdir(host, 0o755))
	old := filepath.Join(host, "old")
	mustOK(t, os.WriteFile(old, []byte("old"), 0o644))
	var out bytes.Buffer
	mustOK(t, s.treeCommand("import", []string{host}, treeArgs{track: file}, nil, &out))
	k := must2(openTreeTrack(file, host, "", ""))
	if len(k.at) == 0 {
		t.Skip("this file system does not say when a file was made")
	}
	number := func(p string) uint64 { return uint64(must2(os.Lstat(p)).Sys().(*syscall.Stat_t).Ino) }
	gone, same := number(old), "new"
	time.Sleep(20 * time.Millisecond) // times of files are as coarse as the kernel's clock
	mustOK(t, os.WriteFile(filepath.Join(host, same), []byte("new"), 0o644))
	mustOK(t, os.Remove(old))
	text := string(must2(os.ReadFile(file))) // as if it had the number of the old one, which a host may do at any time but not when asked to
	now := strings.Replace(text, fmt.Sprintf(" %d ", gone), fmt.Sprintf(" %d ", number(filepath.Join(host, same))), 1)
	if now == text {
		t.Fatal(text)
	}
	mustOK(t, os.WriteFile(file, []byte(now), 0o600))
	was := must2(df208Stat(s, k.Head.Tree, "old")).Ino
	mustOK(t, s.treeCommand("sync", []string{host, k.Head.Tree}, treeArgs{track: file}, nil, &out))
	if is := must2(df208Stat(s, k.Head.Tree, same)); is.Ino == was {
		t.Fatal("taken for the old file")
	}
	for _, bad := range []string{"", "{}\n", strings.Replace(string(must2(os.ReadFile(file))), "\n", "\nx", 1)} {
		mustOK(t, os.WriteFile(file, []byte(bad), 0o600))
		if _, err := openTreeTrack(file, host, k.Head.Tree, ""); err == nil {
			t.Fatalf("read as a track file: %.40q", bad)
		}
	}
	if _, err := openTreeTrack(filepath.Join(host, "x"), host, "", ""); err == nil {
		t.Fatal("a track file inside of the directory")
	}
}

// TestDF208OtherStore: a branch comes back from another store. Its base is a generation by its commitment, not by its number.
func TestDF208OtherStore(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("f"))
	main := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	b := OpenStoreT(t, df191Copy(t, dir))
	df208Put(t, s, main, "here", "h")
	df208Put(t, b, main, "there", "t")
	send := func(gen uint64) string {
		t.Helper()
		f := must2(b.FileTreeFork(main, gen)).Tree
		df208Put(t, b, f, "branch", "b")
		var x bytes.Buffer
		mustOK2(b.FileTreeBundleExport(f, 0, 0, &x))
		mustOK2(s.FileTreeBundleImport(&x, false))
		return f
	}
	if m := must2(df208Try(t, s, main, send(1))); m.Status != "merged" || m.Base != main+"@1" {
		t.Fatalf("%+v", m)
	}
	df208Put(t, s, main, "more", "m")
	if m, err := df208Try(t, s, main, send(2)); !errors.Is(err, errTreeNoBase) {
		t.Fatalf("%+v %v", m, err)
	}
}
