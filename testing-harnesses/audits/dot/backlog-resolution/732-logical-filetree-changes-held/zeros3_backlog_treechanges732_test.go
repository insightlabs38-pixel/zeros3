package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

type tree732View struct {
	info  map[string]FileTreeInfo
	alias map[uint64]string
}

func tree732Walk(r *FileTreeReader) (tree732View, error) {
	v := tree732View{map[string]FileTreeInfo{}, map[uint64]string{}}
	e := r.Walk("", func(i FileTreeInfo) error {
		v.info[i.Path] = i
		if prev, ok := v.alias[i.Ino]; !ok || i.Path < prev {
			v.alias[i.Ino] = i.Path
		}
		return nil
	})
	return v, e
}

type tree732Change struct {
	Path              string
	Type              string
	Meta, Body, Links bool
}
type tree732Stats struct {
	read, vector      int64
	skipped, compared int
}

func tree732Diff(a, b *FileTreeReader, fast bool) ([]tree732Change, tree732Stats, error) {
	x, e := tree732Walk(a)
	if e != nil {
		return nil, tree732Stats{}, e
	}
	y, e := tree732Walk(b)
	if e != nil {
		return nil, tree732Stats{}, e
	}
	var st tree732Stats
	var out []tree732Change
	keys := make([]string, 0, len(x.info)+len(y.info))
	for k := range x.info {
		keys = append(keys, k)
	}
	for k := range y.info {
		if _, ok := x.info[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	sum := func(r *FileTreeReader, i FileTreeInfo) ([32]byte, error) {
		f, e := r.openInfo(i)
		if e != nil {
			return [32]byte{}, e
		}
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, i.Size))
		st.read += n
		var result [32]byte
		h.Sum(result[:0])
		if e != nil || n != i.Size {
			return result, fmt.Errorf("full read %s: %d/%d %v", i.Path, n, i.Size, e)
		}
		return result, nil
	}
	for _, k := range keys {
		l, lok := x.info[k]
		r, rok := y.info[k]
		if !lok {
			out = append(out, tree732Change{Path: k, Type: "add"})
			continue
		}
		if !rok {
			out = append(out, tree732Change{Path: k, Type: "remove"})
			continue
		}
		c := tree732Change{Path: k, Type: "modify"}
		c.Meta = l.Type != r.Type || l.Mode != r.Mode || l.UID != r.UID || l.GID != r.GID || !l.Mtime.Equal(r.Mtime)
		c.Links = l.Nlink != r.Nlink || x.alias[l.Ino] != y.alias[r.Ino]
		if l.Type != r.Type || l.Size != r.Size || l.Target != r.Target {
			c.Body = true
		} else if l.Type == 0 {
			equal := false
			// Same-store immutable raw row equality is a logical identity shortcut,
			// never a new deep or physical-media verification guarantee.
			if fast && a.st.s == b.st.s && l.Size >= 0 {
				ax, e := a.st.view.extents(l.Ino, 0, l.Size)
				if e != nil {
					return nil, st, e
				}
				bx, e := b.st.view.extents(r.Ino, 0, r.Size)
				if e != nil {
					return nil, st, e
				}
				equal = len(ax) == len(bx)
				if equal {
					for j := range ax {
						av, bv := ax[j].encode(), bx[j].encode()
						st.vector += int64(len(av) + len(bv))
						if ax[j].end != bx[j].end || !bytes.Equal(av, bv) {
							equal = false
							break
						}
					}
				}
			}
			if equal {
				st.skipped++
			} else {
				st.compared++
				u, e := sum(a, l)
				if e != nil {
					return nil, st, e
				}
				v, e := sum(b, r)
				if e != nil {
					return nil, st, e
				}
				c.Body = u != v
			}
		}
		if c.Meta || c.Body || c.Links {
			out = append(out, c)
		}
	}
	return out, st, nil
}

func TestBacklogNativeTreeChanges732(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_732_ROOT")
	for _, family := range []string{"A", "B"} {
		t.Run(family, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			defer w.Close()
			if _, e = w.SyncDir(filepath.Join(root, "ext94", "tree"+family), "", FileTreeSyncOptions{}); e != nil {
				t.Fatal(e)
			}
			if e = w.MkdirAll("links", 0755); e != nil {
				t.Fatal(e)
			}
			if e = w.Link("src/old.go", "links/first"); e != nil {
				t.Fatal(e)
			}
			if e = w.Link("src/old.go", "links/second"); e != nil {
				t.Fatal(e)
			}
			if e = w.Clone("src/new.go", "links/clone"); e != nil {
				t.Fatal(e)
			}
			a, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			ar, e := s.FileTreeOpenReader(a.Tree, a.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer ar.Close()
			// No modifications first; then distinct edit families, including hardlink
			// grouping/rename and a logically identical partial rewrite.
			f, e := w.OpenFile("src/new.go", os.O_RDWR, 0)
			if e != nil {
				t.Fatal(e)
			}
			q := bytes.Repeat([]byte("modified-block-"), 512)
			if _, e = f.WriteAt(q, 8192); e != nil {
				t.Fatal(e)
			}
			f.Close()
			mode := uint32(0600)
			if e = w.SetAttr("src/old.go", FileTreeAttr{Mode: &mode}); e != nil {
				t.Fatal(e)
			}
			if e = w.Rename("bin/zeros3", "bin/renamed"); e != nil {
				t.Fatal(e)
			}
			if e = w.Remove("links/second"); e != nil {
				t.Fatal(e)
			}
			if e = w.Symlink("../src/new.go", "links/symlink"); e != nil {
				t.Fatal(e)
			}
			if e = w.Clone("src/new.go", "links/newclone"); e != nil {
				t.Fatal(e)
			}
			before, e := ar.Stat("links/clone")
			if e != nil {
				t.Fatal(e)
			}
			rd, e := ar.Open("links/clone")
			if e != nil {
				t.Fatal(e)
			}
			original := make([]byte, 4096)
			if n, e := rd.ReadAt(original, 128<<10); e != nil || n != len(original) {
				t.Fatal(n, e)
			}
			f, e = w.OpenFile("links/clone", os.O_RDWR, 0)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.WriteAt(original, 128<<10); e != nil {
				t.Fatal(e)
			}
			f.Close()
			if e = w.SetAttr("links/clone", FileTreeAttr{Mtime: &before.Mtime}); e != nil {
				t.Fatal(e)
			}
			b, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			br, e := s.FileTreeOpenReader(b.Tree, b.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer br.Close()
			for _, panel := range []struct {
				name string
				r    *FileTreeReader
			}{{"same", ar}, {"changed", br}} {
				var want []tree732Change
				for round := 0; round < 4; round++ {
					for arm := 0; arm < 2; arm++ {
						fast := (round+arm)%2 != 0
						runtime.GC()
						var u, v runtime.MemStats
						runtime.ReadMemStats(&u)
						start := time.Now()
						out, st, e := tree732Diff(ar, panel.r, fast)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&v)
						if e != nil {
							t.Fatal(e)
						}
						if round == 0 && arm == 0 {
							want = out
						} else if !slices.Equal(want, out) {
							t.Fatalf("different full/path result %v != %v", out, want)
						}
						t.Logf("family=%s panel=%s round=%d fast=%v changes=%d read=%d vector=%d skipped=%d compared=%d alloc=%d wall=%s", family, panel.name, round, fast, len(out), st.read, st.vector, st.skipped, st.compared, v.TotalAlloc-u.TotalAlloc, elapsed)
					}
				}
				if panel.name == "same" && len(want) != 0 {
					t.Fatal(want)
				}
				if panel.name == "changed" {
					by := map[string]tree732Change{}
					for _, c := range want {
						by[c.Path] = c
					}
					if !by["src/new.go"].Body || !by["src/old.go"].Meta || !by["links/first"].Links || by["bin/renamed"].Type != "add" || by["bin/zeros3"].Type != "remove" || by["links/second"].Type != "remove" || by["links/symlink"].Type != "add" || by["links/newclone"].Type != "add" || by["links/clone"].Body {
						t.Fatal("expected explicit changes", want)
					}
					t.Logf("exact semantic changes %v", want)
				}
			}
			if i, e := br.Stat("links/symlink"); e != nil || i.Type != fs.ModeSymlink {
				t.Fatal(i, e)
			}
			if e = ar.Check(); e != nil {
				t.Fatal(e)
			}
			if e = br.Check(); e != nil {
				t.Fatal(e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
		})
	}
}
