package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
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

type tree734View struct {
	info  map[string]FileTreeInfo
	alias map[uint64]string
}

func tree734Walk(r *FileTreeReader) (tree734View, error) {
	v := tree734View{map[string]FileTreeInfo{}, map[uint64]string{}}
	e := r.Walk("", func(i FileTreeInfo) error {
		v.info[i.Path] = i
		if prev, ok := v.alias[i.Ino]; !ok || i.Path < prev {
			v.alias[i.Ino] = i.Path
		}
		return nil
	})
	return v, e
}

type tree734Change struct {
	Path              string
	Type              string
	Meta, Body, Links bool
}
type tree734Stats struct {
	read, vector      int64
	skipped, compared int
}

func tree734Diff(a, b *FileTreeReader, fast bool) ([]tree734Change, tree734Stats, error) {
	x, e := tree734Walk(a)
	if e != nil {
		return nil, tree734Stats{}, e
	}
	y, e := tree734Walk(b)
	if e != nil {
		return nil, tree734Stats{}, e
	}
	var st tree734Stats
	var out []tree734Change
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
			out = append(out, tree734Change{Path: k, Type: "add"})
			continue
		}
		if !rok {
			out = append(out, tree734Change{Path: k, Type: "remove"})
			continue
		}
		c := tree734Change{Path: k, Type: "modify"}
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

func TestBacklogNativeTreeChanges734(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_734_ROOT")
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
				var want []tree734Change
				for round := 0; round < 4; round++ {
					for arm := 0; arm < 3; arm++ {
						mode := (round + arm) % 3
						runtime.GC()
						var u, v runtime.MemStats
						runtime.ReadMemStats(&u)
						start := time.Now()
						var out []tree734Change
						var st tree734Stats
						var e error
						if mode == 2 {
							actual, err := panel.r.Changes(ar)
							e = err
							for _, x := range actual {
								out = append(out, tree734Change{Path: x.Path, Type: x.Kind, Meta: x.Metadata, Body: x.Content, Links: x.Links})
							}
						} else {
							out, st, e = tree734Diff(ar, panel.r, mode == 1)
						}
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
						t.Logf("family=%s panel=%s round=%d arm=%d changes=%d read=%d vector=%d skipped=%d compared=%d alloc=%d wall=%s", family, panel.name, round, mode, len(out), st.read, st.vector, st.skipped, st.compared, v.TotalAlloc-u.TotalAlloc, elapsed)
					}
				}
				if panel.name == "same" && len(want) != 0 {
					t.Fatal(want)
				}
				if panel.name == "changed" {
					by := map[string]tree734Change{}
					for _, c := range want {
						by[c.Path] = c
					}
					if !by["src/new.go"].Body || !by["src/old.go"].Meta || !by["links/first"].Links || by["bin/renamed"].Type != "add" || by["bin/zeros3"].Type != "remove" || by["links/second"].Type != "remove" || by["links/symlink"].Type != "add" || by["links/newclone"].Type != "add" || by["links/clone"].Body {
						t.Fatal("expected explicit changes", want)
					}
					t.Logf("exact semantic changes %v", want)
				}
			}
			var buf bytes.Buffer
			if e = s.treeCommand("changes", []string{a.Tree}, treeArgs{base: a.Gen, gen: b.Gen}, bytes.NewReader(nil), &buf); e != nil {
				t.Fatal(e)
			}
			var got []FileTreeChange
			if e = json.Unmarshal(buf.Bytes(), &got); e != nil {
				t.Fatal(e)
			}
			want, e := br.Changes(ar)
			if e != nil || !slices.Equal(got, want) {
				t.Fatal(got, want, e)
			}
			if e = s.treeCommand("changes", []string{a.Tree}, treeArgs{}, bytes.NewReader(nil), &buf); e == nil {
				t.Fatal("missing base accepted")
			}
			back, e := ar.Changes(br)
			if e != nil {
				t.Fatal(e)
			}
			inverse := map[string]string{}
			for _, x := range back {
				inverse[x.Path] = x.Kind
			}
			for _, x := range got {
				v := x.Kind
				if v == "add" {
					v = "remove"
				} else if v == "remove" {
					v = "add"
				}
				if inverse[x.Path] != v {
					t.Fatal("reverse", x, inverse)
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

func TestBacklogTreeChangesLifecycle734(t *testing.T) {
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	create := func(split bool, different bool) (*Store, *FileTreeReader) {
		t.Helper()
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		w, e := s.fileTreeNew()
		if e != nil {
			t.Fatal(e)
		}
		f, e := w.OpenFile("file", os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		data := bytes.Repeat([]byte("same"), 256<<10)
		if different {
			data[len(data)-1] ^= 1
		}
		if split {
			if _, e = f.WriteAt(data[:333333], 0); e != nil {
				t.Fatal(e)
			}
			if _, e = f.WriteAt(data[333333:], 333333); e != nil {
				t.Fatal(e)
			}
		} else if _, e = f.WriteAt(data, 0); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		if e = w.Link("file", "alias"); e != nil {
			t.Fatal(e)
		}
		if e = w.SetAttr("", FileTreeAttr{Mtime: &fixed}); e != nil {
			t.Fatal(e)
		}
		if e = w.SetAttr("file", FileTreeAttr{Mtime: &fixed}); e != nil {
			t.Fatal(e)
		}
		root, e := w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		w.Close()
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		return s, rd
	}
	a, x := create(false, false)
	defer a.Close()
	defer x.Close()
	b, y := create(true, false)
	defer b.Close()
	defer y.Close()
	c, z := create(true, true)
	defer c.Close()
	defer z.Close()
	same, e := y.Changes(x)
	if e != nil || len(same) != 0 {
		t.Fatal("cross-store equal bodies", same, e)
	}
	changed, e := z.Changes(x)
	if e != nil || len(changed) != 2 || !changed[0].Content || !changed[1].Content || changed[0].Links || changed[1].Links {
		t.Fatal("cross-store changed hardlink bodies", changed, e)
	}
	if _, e = x.Changes(nil); e == nil {
		t.Fatal("nil base")
	}
	if e = y.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = x.Changes(y); !errors.Is(e, errFileTreeClosed) {
		t.Fatal("closed base", e)
	}
	if _, e = y.Changes(x); !errors.Is(e, errFileTreeClosed) {
		t.Fatal("closed target", e)
	}
	for _, s := range []*Store{a, b, c} {
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal(v, e)
		}
	}
}
