package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type ov747Entry struct {
	info  FileTreeInfo
	layer int
	dirs  []int
}
type ov747View struct {
	readers []*FileTreeReader
	cache   map[string][]ov747Entry
	rows    int
}

func ov747Join(a, b string) string {
	if a == "" {
		return b
	}
	return a + "/" + b
}
func ov747Marker(i FileTreeInfo) (string, bool, error) {
	n := i.Path
	if !strings.HasPrefix(n, ".wh.") {
		return "", false, nil
	}
	if i.Type != 0 || i.Size != 0 || n == ".wh." {
		return "", true, fmt.Errorf("invalid overlay marker")
	}
	return strings.TrimPrefix(n, ".wh."), true, nil
}
func (v *ov747View) root() (ov747Entry, error) {
	l := len(v.readers) - 1
	i, e := v.readers[l].Stat("")
	x := ov747Entry{info: i, layer: l}
	for j := l; j >= 0; j-- {
		x.dirs = append(x.dirs, j)
	}
	return x, e
}
func (v *ov747View) list(parent ov747Entry) ([]ov747Entry, error) {
	p := parent.info.Path
	if parent.info.Type != fs.ModeDir {
		return nil, fmt.Errorf("not a directory")
	}
	if a, ok := v.cache[p]; ok {
		return a, nil
	}
	list := map[string]ov747Entry{}
	blocked := map[string]bool{}
	for _, l := range parent.dirs {
		rows, e := v.readers[l].ReadDir(p)
		if e != nil {
			return nil, e
		}
		v.rows += len(rows)
		opaque := false
		for _, i := range rows {
			_, marker, e := ov747Marker(i)
			if e != nil {
				return nil, e
			}
			if marker {
				continue
			}
			n := i.Path
			if blocked[n] {
				continue
			}
			x, ok := list[n]
			if !ok {
				i.Path = ov747Join(p, n)
				x = ov747Entry{info: i, layer: l}
				if i.Type == fs.ModeDir {
					x.dirs = []int{l}
				} else {
					blocked[n] = true
				}
				list[n] = x
			} else if x.info.Type == fs.ModeDir {
				if i.Type == fs.ModeDir {
					x.dirs = append(x.dirs, l)
					list[n] = x
				} else {
					blocked[n] = true
				}
			}
		}
		for _, i := range rows {
			target, marker, e := ov747Marker(i)
			if e != nil {
				return nil, e
			}
			if !marker {
				continue
			}
			if target == ".wh..opq" {
				opaque = true
			} else {
				blocked[target] = true
			}
		}
		if opaque {
			break
		}
	}
	out := make([]ov747Entry, 0, len(list))
	for _, x := range list {
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].info.Path < out[j].info.Path })
	// Bounded by cached directory count, not total row count. Oversized directories
	// are not cached. This deliberately simple prototype is not a mount API.
	if len(v.cache) < 64 && len(out) <= 512 {
		v.cache[p] = out
	}
	return out, nil
}
func (v *ov747View) lookup(p string) (ov747Entry, error) {
	x, e := v.root()
	if e != nil || p == "" {
		return x, e
	}
	if p != filepath.ToSlash(filepath.Clean(p)) || strings.HasPrefix(p, "/") || p == ".." || strings.HasPrefix(p, "../") {
		return x, fmt.Errorf("invalid path")
	}
	prefix := ""
	for _, n := range strings.Split(p, "/") {
		prefix = ov747Join(prefix, n)
		a, e := v.list(x)
		if e != nil {
			return x, e
		}
		j := sort.Search(len(a), func(j int) bool { return a[j].info.Path >= prefix })
		if j == len(a) || a[j].info.Path != prefix {
			return x, fs.ErrNotExist
		}
		x = a[j]
	}
	return x, nil
}
func (v *ov747View) walk(fn func(ov747Entry) error) error {
	x, e := v.root()
	if e != nil {
		return e
	}
	var walk func(ov747Entry) error
	walk = func(x ov747Entry) error {
		if e := fn(x); e != nil {
			return e
		}
		if x.info.Type == fs.ModeDir {
			a, e := v.list(x)
			if e != nil {
				return e
			}
			for _, y := range a {
				if e = walk(y); e != nil {
					return e
				}
			}
		}
		return nil
	}
	return walk(x)
}

// Independent eager oracle: snapshot whole native layers, apply removals to
// lower-layer state first, then apply non-marker entries in native DFS order.
func ov747Eager(rs []*FileTreeReader) (map[string]ov747Entry, int, error) {
	out := map[string]ov747Entry{}
	rows := 0
	erase := func(p string, self bool) {
		for k := range out {
			if (self && k == p) || (k != p && (p == "" || strings.HasPrefix(k, p+"/"))) {
				delete(out, k)
			}
		}
	}
	for l, r := range rs {
		var layer []FileTreeInfo
		e := r.Walk("", func(i FileTreeInfo) error { layer = append(layer, i); return nil })
		if e != nil {
			return nil, rows, e
		}
		rows += len(layer)
		for _, i := range layer {
			if i.Path == "" {
				continue
			}
			n := i
			n.Path = filepath.Base(i.Path)
			target, mark, e := ov747Marker(n)
			if e != nil {
				return nil, rows, e
			}
			if !mark {
				continue
			}
			parent := filepath.Dir(i.Path)
			if parent == "." {
				parent = ""
			}
			if target == ".wh..opq" {
				erase(parent, false)
			} else {
				erase(ov747Join(parent, target), true)
			}
		}
		for _, i := range layer {
			if i.Path != "" && strings.HasPrefix(filepath.Base(i.Path), ".wh.") {
				continue
			}
			if old, ok := out[i.Path]; ok && (i.Type != fs.ModeDir || old.info.Type != fs.ModeDir) {
				erase(i.Path, true)
			}
			out[i.Path] = ov747Entry{info: i, layer: l}
		}
	}
	return out, rows, nil
}
func ov747Equal(a, b ov747Entry) bool {
	x, y := a.info, b.info
	return a.layer == b.layer && x.Path == y.Path && x.Ino == y.Ino && x.Type == y.Type && x.Mode == y.Mode && x.UID == y.UID && x.GID == y.GID && x.Size == y.Size && x.Mtime.Equal(y.Mtime) && x.Target == y.Target
}
func ov747Digest(rs []*FileTreeReader, walk func(func(ov747Entry) error) error) ([32]byte, error) {
	var sum [32]byte
	h := sha256.New()
	first := map[[2]uint64]int{}
	buf := make([]byte, 1<<20)
	n := 0
	e := walk(func(x ov747Entry) error {
		i := x.info
		var data [32]byte
		if i.Type == 0 {
			f, e := rs[x.layer].openInfo(i)
			if e != nil {
				return e
			}
			d := sha256.New()
			k, e := io.CopyBuffer(d, io.NewSectionReader(f, 0, i.Size), buf)
			if e != nil || k != i.Size {
				return fmt.Errorf("full read %s %v", i.Path, e)
			}
			d.Sum(data[:0])
		}
		key := [2]uint64{uint64(x.layer), i.Ino}
		same, ok := first[key]
		if !ok {
			first[key] = n
			same = n
		}
		n++
		fmt.Fprintf(h, "%q %d %o %d %d %d %d.%09d %q %x %d\n", i.Path, uint32(i.Type), i.Mode, i.UID, i.GID, i.Size, i.Mtime.Unix(), i.Mtime.Nanosecond(), i.Target, data, same)
		return nil
	})
	h.Sum(sum[:0])
	return sum, e
}
func ov747EagerWalk(m map[string]ov747Entry, fn func(ov747Entry) error) error {
	children := map[string][]string{}
	for p := range m {
		if p == "" {
			continue
		}
		parent := filepath.Dir(p)
		if parent == "." {
			parent = ""
		}
		children[parent] = append(children[parent], p)
	}
	for _, l := range children {
		sort.Strings(l)
	}
	var walk func(string) error
	walk = func(p string) error {
		if e := fn(m[p]); e != nil {
			return e
		}
		for _, c := range children[p] {
			if e := walk(c); e != nil {
				return e
			}
		}
		return nil
	}
	return walk("")
}
func TestBacklogOverlay748(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_747_ROOT")
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			var rs []*FileTreeReader
			defer func() {
				for _, r := range rs {
					r.Close()
				}
			}()
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			for l := 0; l < 3; l++ {
				w, e := s.fileTreeNew()
				must(e)
				put := func(p string, b []byte) {
					t.Helper()
					parent := filepath.Dir(p)
					if parent != "." {
						must(w.MkdirAll(parent, 0755))
					}
					f, e := w.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0644)
					must(e)
					if len(b) > 0 {
						n, e := f.WriteAt(b, 0)
						must(e)
						if n != len(b) {
							t.Fatal("short write")
						}
					}
					must(f.Close())
					must(w.SetAttr(p, FileTreeAttr{Mtime: &fixed}))
				}
				switch l {
				case 0:
					_, e = w.SyncDir(filepath.Join(root, "ext94", "tree"+fam), "", FileTreeSyncOptions{})
					must(e)
					must(w.MkdirAll("links", 0755))
					must(w.Link("src/old.go", "links/alias"))
					must(w.Link("src/old.go", "links/another"))
					put("etc/config", []byte("base config"))
					for j := 0; j < 4096; j++ {
						put(fmt.Sprintf("wide/f%05d", j), nil)
					}
				case 1:
					put(".wh.bin", nil)
					put("bin", []byte("middle file"))
					put("src/.wh.old.go", nil)
					other := "B"
					if fam == "B" {
						other = "A"
					}
					b, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+other, "src", "old.go"))
					must(e)
					put("src/old.go", b)
					must(w.Link("src/old.go", "src/additional.go"))
					must(w.Link("src/old.go", "src/retained.go"))
					put("links/.wh.another", nil)
					put("data/cldr/.wh..wh..opq", nil)
					put("data/cldr/new.json", []byte("{\"mid\":1}"))
					put("etc/config", []byte("middle config"))
				case 2:
					put("bin/tool", []byte("new tool"))
					put("src/.wh.additional.go", nil)
					must(w.Symlink("old.go", "src/new.go"))
					put("data/cldr/top.json", []byte("{\"top\":1}"))
					put("etc/.wh.config", nil)
					put("etc/config", []byte("top config"))
				}
				must(w.SetAttr("", FileTreeAttr{Mtime: &fixed}))
				r, e := w.Commit()
				must(e)
				must(w.Close())
				rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
				must(e)
				must(rd.Check())
				rs = append(rs, rd)
			}
			eager, _, e := ov747Eager(rs)
			must(e)
			newView := func() *ov747View { return &ov747View{readers: rs, cache: map[string][]ov747Entry{}} }
			v := newView()
			count := 0
			must(v.walk(func(x ov747Entry) error {
				y, ok := eager[x.info.Path]
				if !ok || !ov747Equal(x, y) {
					return fmt.Errorf("mismatch %s %+v %+v", x.info.Path, x, y)
				}
				count++
				return nil
			}))
			if count != len(eager) {
				t.Fatal("count", count, len(eager))
			}
			for _, p := range []string{"bin/zeros3", "src/additional.go", "links/another", "etc/.wh.config", "src/new.go/child"} {
				if _, e := v.lookup(p); e == nil {
					t.Fatal("hidden path visible", p)
				}
			}
			x, e := v.lookup("src/old.go")
			must(e)
			y, e := v.lookup("src/retained.go")
			must(e)
			if x.layer != y.layer || x.info.Ino != y.info.Ino {
				t.Fatal("retained hardlink")
			}
			z, e := v.lookup("links/alias")
			must(e)
			if z.layer == x.layer {
				t.Fatal("cross-layer inode alias")
			}
			d, e := ov747Digest(rs, v.walk)
			must(e)
			ed, e := ov747Digest(rs, func(fn func(ov747Entry) error) error { return ov747EagerWalk(eager, fn) })
			must(e)
			if d != ed {
				t.Fatal("digest mismatch")
			}
			point := &ov748Point{rs: rs}
			for k, want := range eager {
				got, e := point.lookup(k)
				must(e)
				if !ov747Equal(got, want) {
					t.Fatal("direct point mismatch", k, got, want)
				}
			}
			for _, p := range []string{"bin/zeros3", "src/additional.go", "links/another", "etc/.wh.config", "src/new.go/child"} {
				if _, e := point.lookup(p); e == nil {
					t.Fatal("hidden point path", p)
				}
			}
			paths := []string{"wide/f04095", "wide/f00001", "src/old.go", "src/retained.go", "bin/tool", "etc/config", "data/cldr/new.json", "data/cldr/top.json", "links/alias"}
			var keys []string
			for k, x := range eager {
				if x.info.Type == 0 {
					keys = append(keys, k)
				}
			}
			sort.Strings(keys)
			paths = append(paths, keys...)
			t.Logf("family=%s exact_visible=%d digest=%x", fam, count, d)
			for _, n := range []int{1, 32, 256, 1024} {
				n = min(n, len(paths))
				for _, mode := range []int{0, 1, 2} {
					for rep := 0; rep < 3; rep++ {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						rows := 0
						if mode == 2 {
							point := &ov748Point{rs: rs}
							for j := 0; j < n; j++ {
								x, e := point.lookup(paths[j])
								must(e)
								if !ov747Equal(x, eager[paths[j]]) {
									t.Fatal("point lookup")
								}
							}
							rows = point.probes
						} else if mode == 1 {
							v := newView()
							for j := 0; j < n; j++ {
								x, e := v.lookup(paths[j])
								must(e)
								if !ov747Equal(x, eager[paths[j]]) {
									t.Fatal("lazy lookup")
								}
							}
							rows = v.rows
						} else {
							m, r, e := ov747Eager(rs)
							must(e)
							rows = r
							for j := 0; j < n; j++ {
								x, ok := m[paths[j]]
								if !ok || !ov747Equal(x, eager[paths[j]]) {
									t.Fatal("eager lookup")
								}
							}
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("family=%s lookup=%d mode=%d rep=%d scanned_or_probes=%d alloc=%d wall=%s", fam, n, mode, rep, rows, b.TotalAlloc-a.TotalAlloc, wall)
					}
				}
			}
		})
	}
}
