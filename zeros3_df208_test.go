package main

// DF208: branches of a file tree brought together (section 16za2). The oracle is a merge that this file does by itself: it reads
// the three states whole, through the public reader, and applies the rules of the documentation to every file and every name. It knows nothing
// of maps, rows, or what changed.

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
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

// df208Merge merges whole states. conflicts are "kind path"; there is no state with some.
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
	at := func(n uint64, k ftName) string { // where it is: in ours, theirs or the base
		for _, s := range []df208State{o, t, b} {
			q := k
			if n != 0 {
				if n == 1 {
					return "."
				}
				if s[n] == nil {
					continue
				}
				q = slices.SortedFunc(maps.Keys(s[n].names), ftNameCmp)[0]
			} else if s.entries()[k] == 0 {
				continue
			}
			p := q.name
			for q.dir != 1 {
				for up := range s[q.dir].names {
					q = up
				}
				p = q.name + "/" + p
			}
			return p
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
			} else if !slices.Equal(bad, df208Kinds(got)) {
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

var _ = hex.EncodeToString
var _ = json.Marshal
var _ = bytes.Equal
var _ = filepath.Join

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
