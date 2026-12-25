package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var err754Page = errors.New("requested page complete")

func scan754(r *FileTreeReader, p, after string, limit int, fn func(FileTreeInfo) error) error {
	defer r.st.s.beginRead()()
	n := 0
	e := r.st.readDir(p, after, func(name string, typ uint8, ino uint64) error {
		in, e := r.st.inode(ino)
		if e != nil {
			return e
		}
		if e = fn(ftInfo(name, ino, &in)); e != nil {
			return e
		}
		n++
		if limit > 0 && n == limit {
			return err754Page
		}
		return nil
	})
	if errors.Is(e, err754Page) {
		return nil
	}
	return e
}

type measure754Writer struct {
	h           hash.Hash
	first, time time.Time
	n           int64
}

func (w *measure754Writer) Write(b []byte) (int, error) {
	if w.n == 0 {
		w.first = time.Now()
	}
	n, e := w.h.Write(b)
	w.n += int64(n)
	return n, e
}
func TestBacklogTreeList754(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_754_ROOT")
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
			if e = w.MkdirAll("wide", 0755); e != nil {
				t.Fatal(e)
			}
			for j := 0; j < 16384; j++ {
				p := fmt.Sprintf("wide/f%05d", j)
				f, e := w.OpenFile(p, os.O_CREATE|os.O_RDWR, 0644)
				if e != nil {
					t.Fatal(e)
				}
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
				if j%256 == 0 {
					if e = w.Link("src/old.go", fmt.Sprintf("wide/link%05d", j)); e != nil {
						t.Fatal(e)
					}
				}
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
			stock, e := rd.ReadDir("wide")
			if e != nil {
				t.Fatal(e)
			}
			if len(stock) != 16448 {
				t.Fatal("count", len(stock))
			}
			// Complete selected-page scan in exact order, every metadata field and
			// boundary; callback error propagated unchanged.
			j := 0
			after := ""
			for j < len(stock) {
				n := 0
				e = scan754(rd, "wide", after, 257, func(x FileTreeInfo) error {
					want := stock[j]
					if x != want {
						t.Fatalf("exact wide entry %d %+v %+v", j, x, want)
					}
					j++
					n++
					after = x.Path
					return nil
				})
				if e != nil || n == 0 {
					t.Fatal("page", n, e)
				}
			}
			stop := errors.New("consumer stopped")
			if e = scan754(rd, "wide", "", 0, func(FileTreeInfo) error { return stop }); !errors.Is(e, stop) {
				t.Fatal(e)
			}
			for _, p := range []string{"missing", "src/old.go"} {
				_, want := rd.ReadDir(p)
				got := scan754(rd, p, "", 0, func(FileTreeInfo) error { return nil })
				if fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatal("error semantics", p, got, want)
				}
			}
			for _, limit := range []int{32, 256, len(stock)} {
				var wantDigest string
				for round := 0; round < 3; round++ {
					for arm := 0; arm < 2; arm++ {
						mode := (round + arm) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						wr := &measure754Writer{h: sha256.New(), time: at}
						enc := json.NewEncoder(wr)
						n := 0
						if mode == 0 {
							rows, e := rd.ReadDir("wide")
							if e != nil {
								t.Fatal(e)
							}
							for _, x := range rows[:limit] {
								if e = enc.Encode(x); e != nil {
									t.Fatal(e)
								}
								n++
							}
						} else {
							e = scan754(rd, "wide", "", limit, func(x FileTreeInfo) error { n++; return enc.Encode(x) })
							if e != nil {
								t.Fatal(e)
							}
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						d := fmt.Sprintf("%x", wr.h.Sum(nil))
						if wantDigest == "" {
							wantDigest = d
						} else if d != wantDigest {
							t.Fatal("serialized digest")
						}
						if n != limit {
							t.Fatal("count", n)
						}
						t.Logf("family=%s entries=%d mode=%d round=%d bytes=%d alloc=%d first=%s wall=%s digest=%s", fam, limit, mode, round, wr.n, b.TotalAlloc-a.TotalAlloc, wr.first.Sub(at), wall, d)
					}
				}
			}
		})
	}
}
