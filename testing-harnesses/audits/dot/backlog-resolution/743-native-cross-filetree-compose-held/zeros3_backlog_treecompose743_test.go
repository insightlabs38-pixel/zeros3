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
	"strings"
	"syscall"
	"testing"
	"time"
)

type tree743Source struct {
	r      *FileTreeReader
	prefix string
}
type tree743Stats struct {
	mapped, copied, physical    int64
	files, aliases, dirs, links int
}

func tree743Attrs(w *FileTree, path string, i FileTreeInfo) error {
	return w.SetAttr(path, FileTreeAttr{Mode: &i.Mode, UID: &i.UID, GID: &i.GID, Mtime: &i.Mtime})
}
func tree743Compose(s *Store, sources []tree743Source, direct bool) (*FileTreeRoot, tree743Stats, error) {
	var st tree743Stats
	release := s.beginOp()
	defer release()
	w, e := s.fileTreeNew()
	if e != nil {
		return nil, st, e
	}
	defer w.Close()
	handles := &packHandles{scratch: true}
	defer handles.close()
	seen := map[[32]byte]int64{}
	for _, src := range sources {
		if direct && src.r.st.s != s {
			return nil, st, fmt.Errorf("direct reference requires same store")
		}
		var dirs []FileTreeInfo
		aliases := map[uint64]string{}
		e = src.r.Walk("", func(i FileTreeInfo) error {
			path := src.prefix
			if i.Path != "" {
				path += "/" + i.Path
			}
			switch i.Type {
			case fs.ModeDir:
				if e := w.MkdirAll(path, i.Mode); e != nil {
					return e
				}
				i.Path = path
				dirs = append(dirs, i)
				st.dirs++
				return nil
			case fs.ModeSymlink, 0:
			default:
				return fmt.Errorf("unsupported source type %v", i.Type)
			}
			if first, ok := aliases[i.Ino]; ok {
				if e := w.Link(first, path); e != nil {
					return e
				}
				st.aliases++
				return tree743Attrs(w, path, i)
			}
			aliases[i.Ino] = path
			if i.Type == fs.ModeSymlink {
				if e := w.Symlink(i.Target, path); e != nil {
					return e
				}
				st.links++
				return tree743Attrs(w, path, i)
			}
			if direct {
				ext, e := src.r.st.view.extents(i.Ino, 0, i.Size)
				if e != nil {
					return e
				}
				var end int64
				for _, row := range ext {
					if row.flags == ftWoven {
						return fmt.Errorf("woven root mapping is outside reference scope")
					}
					if row.start() < end || row.end > i.Size {
						return fmt.Errorf("source extent geometry")
					}
					end = row.end
					row.chunks(func(sum [32]byte, n int64) {
						if e != nil {
							return
						}
						if z, ok := seen[sum]; ok {
							if z != n {
								e = fmt.Errorf("same digest different length")
							}
							return
						}
						if !s.knownPresent(sum, int(n)) {
							e = fmt.Errorf("physical chunk not available")
							return
						}
						b, err := s.casReadH(sum, nil, handles)
						if err != nil || int64(len(b)) != n || sha256.Sum256(b) != sum {
							e = fmt.Errorf("physical proof %v", err)
							return
						}
						if len(seen) < 4096 {
							seen[sum] = n
						}
						st.physical += n
					})
					if e != nil {
						return e
					}
				}
				e = w.write(func() error {
					if i.Size > ftMaxBytes-w.counts.Bytes {
						return syscall.ENOSPC
					}
					parent, name, e := w.free("compose reference", path)
					if e != nil {
						return e
					}
					node := ftNew(ftFile, i.Mode)
					node.size = i.Size
					ino, e := w.add(parent, name, node)
					if e != nil {
						return e
					}
					for _, row := range ext {
						w.st.view.delta.set(ftExtentKey(ino, row.end), row.encode())
					}
					w.counts.Bytes += i.Size
					return nil
				})
				if e != nil {
					return e
				}
				st.mapped += i.Size
			} else {
				rd, e := src.r.openInfo(i)
				if e != nil {
					return e
				}
				f, e := w.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, i.Mode)
				if e != nil {
					return e
				}
				buffer := make([]byte, min(int64(1<<20), max(i.Size, 1)))
				for at := int64(0); at < i.Size; {
					n := min(int64(len(buffer)), i.Size-at)
					k, e := rd.ReadAt(buffer[:n], at)
					if e != nil || int64(k) != n {
						f.Close()
						return fmt.Errorf("source full read %v", e)
					}
					k, e = f.WriteAt(buffer[:n], at)
					if e != nil || int64(k) != n {
						f.Close()
						return fmt.Errorf("destination write %v", e)
					}
					at += n
				}
				if e = f.Close(); e != nil {
					return e
				}
				st.copied += i.Size
			}
			st.files++
			return tree743Attrs(w, path, i)
		})
		if e != nil {
			return nil, st, e
		}
		for i := len(dirs) - 1; i >= 0; i-- {
			if e = tree743Attrs(w, dirs[i].Path, dirs[i]); e != nil {
				return nil, st, e
			}
		}
	}
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if e = w.SetAttr("", FileTreeAttr{Mtime: &fixed}); e != nil {
		return nil, st, e
	}
	r, e := w.Commit()
	return r, st, e
}
func tree743Allocated(dir string) (int64, error) {
	var n int64
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			n += st.Blocks * 512
		}
		return nil
	})
	return n, err
}
func TestBacklogNativeTreeCompose743(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_743_ROOT")
	var want [32]byte
	for _, direct := range []bool{false, true} {
		t.Run(fmt.Sprintf("direct=%v", direct), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			var sources []tree743Source
			fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			for _, fam := range []string{"A", "B"} {
				w, e := s.fileTreeNew()
				if e != nil {
					t.Fatal(e)
				}
				if _, e = w.SyncDir(filepath.Join(root, "ext94", "tree"+fam), "", FileTreeSyncOptions{}); e != nil {
					t.Fatal(e)
				}
				if e = w.MkdirAll("extra", 0755); e != nil {
					t.Fatal(e)
				}
				i, e := w.Stat("src/old.go")
				if e != nil {
					t.Fatal(e)
				}
				if e = w.Link("src/old.go", "extra/alias"); e != nil {
					t.Fatal(e)
				}
				if e = w.SetAttr("src/old.go", FileTreeAttr{Mtime: &i.Mtime}); e != nil {
					t.Fatal(e)
				}
				if e = w.Clone("src/new.go", "extra/clone"); e != nil {
					t.Fatal(e)
				}
				if e = w.Symlink("../src/new.go", "extra/link"); e != nil {
					t.Fatal(e)
				}
				if e = w.SetAttr("extra/link", FileTreeAttr{Mtime: &fixed}); e != nil {
					t.Fatal(e)
				}
				f, e := w.OpenFile("extra/sparse", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = f.WriteAt(bytes.Repeat([]byte(fam), 4096), 8<<20); e != nil {
					t.Fatal(e)
				}
				if e = f.Truncate(16 << 20); e != nil {
					t.Fatal(e)
				}
				f.Close()
				for _, k := range []string{"extra", "src", "extra/sparse", ""} {
					if e = w.SetAttr(k, FileTreeAttr{Mtime: &fixed}); e != nil {
						t.Fatal(e)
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
				sources = append(sources, tree743Source{rd, fam})
			}
			before, e := tree743Allocated(dir)
			if e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			r, st, e := tree743Compose(s, sources, direct)
			if e != nil {
				t.Fatal(e)
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&b)
			after, e := tree743Allocated(dir)
			if e != nil {
				t.Fatal(e)
			}
			dest, e := s.FileTreeOpenReader(r.Tree, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			for _, src := range sources {
				linkGroups := map[uint64]uint64{}
				e = src.r.Walk("", func(i FileTreeInfo) error {
					path := src.prefix
					if i.Path != "" {
						path += "/" + i.Path
					}
					j, e := dest.Stat(path)
					if e != nil {
						return e
					}
					if i.Mode != j.Mode || i.Type != j.Type || i.Size != j.Size || i.UID != j.UID || i.GID != j.GID || !i.Mtime.Equal(j.Mtime) || i.Target != j.Target || i.Nlink != j.Nlink {
						return fmt.Errorf("metadata differs %s: %+v %+v", path, i, j)
					}
					if old, ok := linkGroups[i.Ino]; ok && old != j.Ino {
						return fmt.Errorf("hardlink topology differs")
					}
					linkGroups[i.Ino] = j.Ino
					if i.Type == 0 && strings.HasSuffix(i.Path, "extra/sparse") {
						f, e := src.r.openInfo(i)
						if e != nil {
							return e
						}
						g, e := dest.openInfo(j)
						if e != nil {
							return e
						}
						h1, h2 := sha256.New(), sha256.New()
						if n, e := io.Copy(h1, io.NewSectionReader(f, 0, i.Size)); e != nil || n != i.Size {
							return fmt.Errorf("source sparse read %v", e)
						}
						if n, e := io.Copy(h2, io.NewSectionReader(g, 0, j.Size)); e != nil || n != j.Size || !bytes.Equal(h1.Sum(nil), h2.Sum(nil)) {
							return fmt.Errorf("sparse content")
						}
						if direct {
							a, e := src.r.st.view.extents(i.Ino, 0, i.Size)
							if e != nil {
								return e
							}
							b, e := dest.st.view.extents(j.Ino, 0, j.Size)
							if e != nil || len(a) != len(b) {
								return fmt.Errorf("direct sparse extent count")
							}
							for k := range a {
								if a[k].end != b[k].end || !bytes.Equal(a[k].encode(), b[k].encode()) {
									return fmt.Errorf("direct sparse extent geometry")
								}
							}
						}
					}
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
			}
			digest, e := dest.Digest()
			if e != nil {
				t.Fatal(e)
			}
			if !direct {
				want = digest
			} else if digest != want {
				t.Fatalf("stock/direct complete logical digest %x != %x", digest, want)
			}
			if e = dest.Check(); e != nil {
				t.Fatal(e)
			}
			dest.Close()
			t.Logf("treecompose743 direct=%v files=%d aliases=%d dirs=%d links=%d mapped=%d copied=%d physical_checked=%d alloc=%d disk_delta=%d wall=%s digest=%x", direct, st.files, st.aliases, st.dirs, st.links, st.mapped, st.copied, st.physical, b.TotalAlloc-a.TotalAlloc, after-before, elapsed, digest)
			for _, src := range sources {
				id := src.r.Root().Tree
				src.r.Close()
				if e = s.FileTreeDelete(id); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			gc, e := gcCollect(dir, true)
			if e != nil || gc.FileTreeRootCount != 1 {
				t.Fatal(gc, e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			dest, e = s.FileTreeOpenReader(r.Tree, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer dest.Close()
			if d, e := dest.Digest(); e != nil || d != digest {
				t.Fatal("post-GC complete tree", d, e)
			}
			if e = dest.Check(); e != nil {
				t.Fatal(e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
		})
	}
}
