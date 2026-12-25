package main

// Exact owner test helper declarations extracted from zeros3_df150_test.go.
import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
)

type df150Entry struct {
	typ    fs.FileMode
	mode   uint32
	nlink  int
	first  string // the first path of the same inode
	data   string
	target string
}

type df150State map[string]df150Entry

func (a df150State) diff(b df150State) string {
	var out []string
	for p, e := range a {
		if x, ok := b[p]; !ok {
			out = append(out, "missing "+p)
		} else if x != e {
			i := 0
			for i < min(len(x.data), len(e.data)) && x.data[i] == e.data[i] {
				i++
			}
			x.data, e.data = fmt.Sprint(len(x.data)), fmt.Sprint(len(e.data))
			out = append(out, fmt.Sprintf("%s: %+v, got %+v (data differ at %d)", p, e, x, i))
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			out = append(out, "extra "+p)
		}
	}
	sort.Strings(out)
	return strings.Join(out[:min(len(out), 5)], "\n")
}

func df150Through(t testing.TB, r *FileTreeReader) df150State {
	t.Helper()
	out, first := df150State{}, map[uint64]string{}
	err := r.Walk("", func(i FileTreeInfo) error {
		if _, ok := first[i.Ino]; !ok {
			first[i.Ino] = i.Path
		}
		e := df150Entry{typ: i.Type, mode: i.Mode, first: first[i.Ino], target: i.Target}
		if i.Type == fs.ModeSymlink {
			e.mode = 0
		}
		if i.Type == 0 {
			f, err := r.Open(i.Path)
			if err != nil {
				return err
			}
			b := make([]byte, i.Size)
			if n, err := f.ReadAt(b, 0); n != len(b) || err != nil {
				return fmt.Errorf("%s: read %d: %w", i.Path, n, err)
			}
			e.data, e.nlink = string(b), int(i.Nlink)
		}
		out[i.Path] = e
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func df150Bytes(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
	return b
}

func df150New(t testing.TB, s *Store) *FileTree {
	t.Helper()
	w, err := s.fileTreeNew()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.Close() })
	return w
}

func df150Commit(t testing.TB, w *FileTree) *FileTreeRoot {
	t.Helper()
	r, err := w.Commit()
	if err != nil {
		t.Fatal(err)
	}
	return r
}
