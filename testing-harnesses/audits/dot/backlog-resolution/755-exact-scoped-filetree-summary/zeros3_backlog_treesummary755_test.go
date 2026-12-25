package main

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

type summary755 struct {
	dirs, files, links, bytes uint64
	min, max                  int64
}

func (a *summary755) merge(b summary755) error {
	if b.dirs > math.MaxUint64-a.dirs || b.files > math.MaxUint64-a.files || b.links > math.MaxUint64-a.links || b.bytes > math.MaxUint64-a.bytes {
		return fmt.Errorf("summary overflow")
	}
	if b.files > 0 {
		if a.files == 0 {
			a.min, a.max = b.min, b.max
		} else {
			a.min = min(a.min, b.min)
			a.max = max(a.max, b.max)
		}
	}
	a.dirs += b.dirs
	a.files += b.files
	a.links += b.links
	a.bytes += b.bytes
	return nil
}
func (a *summary755) add(i FileTreeInfo) error {
	var b summary755
	switch i.Type {
	case fs.ModeDir:
		b.dirs = 1
	case fs.ModeSymlink:
		b.links = 1
	case 0:
		if i.Size < 0 {
			return fmt.Errorf("bad size")
		}
		b.files = 1
		b.bytes = uint64(i.Size)
		b.min = i.Size
		b.max = i.Size
	default:
		return fmt.Errorf("unsupported type")
	}
	return a.merge(b)
}

type summary755Result struct {
	value summary755
	err   string
}

func summary755Check(rd *FileTreeReader, p string) (string, error) {
	i, e := rd.Stat(p)
	if e != nil {
		return "", e
	}
	if i.Type != fs.ModeDir {
		return "", ftErr("summary", p, syscall.ENOTDIR)
	}
	names, e := ftSplit("summary", p)
	if e != nil {
		return "", e
	}
	return strings.Join(names, "/"), nil
}
func summary755Scalar(rd *FileTreeReader, paths []string) ([]summary755Result, int, error) {
	out := make([]summary755Result, len(paths))
	rows := 0
	for j, p := range paths {
		_, e := summary755Check(rd, p)
		if e != nil {
			out[j].err = e.Error()
			continue
		}
		e = rd.Walk(p, func(i FileTreeInfo) error { rows++; return out[j].value.add(i) })
		if e != nil {
			return nil, rows, e
		}
	}
	return out, rows, nil
}
func summary755Contains(p, q string) bool { return p == q || p == "" || strings.HasPrefix(q, p+"/") }
func summary755Batch(rd *FileTreeReader, paths []string) ([]summary755Result, int, error) {
	out := make([]summary755Result, len(paths))
	unique := map[string][]int{}
	for j, p := range paths {
		q, e := summary755Check(rd, p)
		if e != nil {
			out[j].err = e.Error()
			continue
		}
		unique[q] = append(unique[q], j)
	}
	var scopes []string
	for p := range unique {
		scopes = append(scopes, p)
	}
	sort.Strings(scopes)
	// Choose exactly the requested scopes having no requested ancestor.
	var covers []string
	for _, p := range scopes {
		if p == "" {
			covers = append(covers, p)
			continue
		}
		has := false
		for q := p; q != ""; {
			q = filepath.Dir(q)
			if q == "." {
				q = ""
			}
			if _, ok := unique[q]; ok {
				has = true
				break
			}
		}
		if !has {
			covers = append(covers, p)
		}
	}
	type selected struct {
		p string
		v summary755
	}
	rows := 0
	for _, cover := range covers {
		var stack []selected
		pop := func() error {
			x := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, j := range unique[x.p] {
				out[j].value = x.v
			}
			if len(stack) > 0 {
				return stack[len(stack)-1].v.merge(x.v)
			}
			return nil
		}
		e := rd.Walk(cover, func(i FileTreeInfo) error {
			rows++
			p := cover
			if i.Path != "" {
				if p != "" {
					p += "/"
				}
				p += i.Path
			}
			for len(stack) > 0 && !summary755Contains(stack[len(stack)-1].p, p) {
				if e := pop(); e != nil {
					return e
				}
			}
			if _, ok := unique[p]; ok {
				stack = append(stack, selected{p: p})
			}
			if len(stack) == 0 {
				return fmt.Errorf("cover mismatch")
			}
			return stack[len(stack)-1].v.add(i)
		})
		if e != nil {
			return nil, rows, e
		}
		for len(stack) > 0 {
			if e = pop(); e != nil {
				return nil, rows, e
			}
		}
	}
	return out, rows, nil
}
func TestBacklogTreeSummary755(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_755_ROOT")
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.SyncDir(filepath.Join(root, "ext94", "tree"+fam), "", FileTreeSyncOptions{}); e != nil {
				t.Fatal(e)
			}
			for j := 0; j < 1024; j++ {
				p := fmt.Sprintf("deep/group%03d/sub%02d/a/b/c/d/e/f", j/32, (j/4)%8)
				if e = w.MkdirAll(p, 0755); e != nil {
					t.Fatal(e)
				}
				if e = w.Link("src/old.go", fmt.Sprintf("%s/file%04d", p, j)); e != nil {
					t.Fatal(e)
				}
			}
			if e = w.MkdirAll("empty", 0755); e != nil {
				t.Fatal(e)
			}
			if e = w.Symlink("old.go", "src/link"); e != nil {
				t.Fatal(e)
			}
			f, e := w.OpenFile("src/sparse", os.O_CREATE|os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Truncate(16 << 20); e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			r, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			if e = rd.Check(); e != nil {
				t.Fatal(e)
			}
			nested := []string{"", "deep", "data", "src", "empty", "missing", "src/link", "src/old.go", "//deep/./group000"}
			var disjoint []string
			for j := 0; j < 32; j++ {
				g := fmt.Sprintf("deep/group%03d", j)
				nested = append(nested, g, g+"/sub00", g+"/sub00/a/b")
				disjoint = append(disjoint, g+"/sub00/a/b")
			}
			for _, p := range []struct {
				name  string
				paths []string
			}{{"nested", nested}, {"disjoint", disjoint}, {"small", []string{"empty", "src", "deep/group000/sub00/a/b", "src"}}} {
				want, _, e := summary755Scalar(rd, p.paths)
				if e != nil {
					t.Fatal(e)
				}
				for rep := 0; rep < 5; rep++ {
					for arm := 0; arm < 2; arm++ {
						mode := (rep + arm) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var got []summary755Result
						var rows int
						if mode == 0 {
							got, rows, e = summary755Scalar(rd, p.paths)
						} else {
							got, rows, e = summary755Batch(rd, p.paths)
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						if e != nil || len(got) != len(want) {
							t.Fatal(e, len(got), len(want))
						}
						for j, x := range got {
							if x != want[j] {
								t.Fatal("exact scope", p.paths[j], x, want[j])
							}
						}
						t.Logf("summary755 family=%s profile=%s scopes=%d mode=%d rep=%d rows=%d alloc=%d wall=%s", fam, p.name, len(p.paths), mode, rep, rows, b.TotalAlloc-a.TotalAlloc, wall)
					}
				}
			}
		})
	}
}
