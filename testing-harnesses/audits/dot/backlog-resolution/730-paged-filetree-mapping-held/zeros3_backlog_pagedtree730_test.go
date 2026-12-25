package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type tree730Repeat struct {
	b  []byte
	at int
}

func (r *tree730Repeat) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k := copy(p[n:], r.b[r.at:])
		n += k
		r.at = (r.at + k) % len(r.b)
	}
	return n, nil
}

// Paged source walker has bounded list traversal, no full flat chunk list.
// Source CAS must be independently present and read-verified; ordinary
// fallback is outside this reference when any row cannot be physically read.
func tree730Walk(s *Store, m *servedManifest, visit func(int64, int64, [32]byte) error) error {
	var err error
	var at int64
	emit := func(n int64, sum [32]byte) {
		if err != nil {
			return
		}
		if n <= 0 || n > cdcMaxChunkSize || at > m.man.TotalLength-n {
			err = fmt.Errorf("row bounds at %d length %d", at, n)
			return
		}
		at += n
		err = visit(at, n, sum)
	}
	if m.list != nil {
		e := listWalk(m.list, 0, 0, m.base, s.listNodeServed, func(ref *listRef, _, rows []byte, pos int64, e error) {
			if err != nil {
				return
			}
			if e != nil {
				err = e
				return
			}
			if ref.level != 0 {
				return
			}
			if pos != at {
				err = fmt.Errorf("list offset %d vs %d", pos, at)
				return
			}
			for ; len(rows) > 0; rows = rows[manifestBinChunk:] {
				var sum [32]byte
				copy(sum[:], rows[:32])
				emit(int64(binary.LittleEndian.Uint32(rows[32:])), sum)
			}
		})
		if e != nil {
			return e
		}
	}
	if err != nil {
		return err
	}
	if at != m.base {
		return fmt.Errorf("tail base %d vs %d", at, m.base)
	}
	for i := 0; i < m.chunkCount(); i++ {
		emit(m.length(i), m.sum(i))
	}
	if err != nil {
		return err
	}
	if at != m.man.TotalLength {
		return fmt.Errorf("logical length %d vs %d", at, m.man.TotalLength)
	}
	return nil
}
func TestBacklogNativePagedTree730(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_730_ROOT")
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			files, err := os.ReadFile(filepath.Join(root, "ext94", "files"+name+".tsv"))
			if err != nil {
				t.Fatal(err)
			}
			// Choose largest source file from each complete, already published fixture.
			var chosen string
			var n int64
			for _, l := range bytes.Split(bytes.TrimSpace(files), []byte("\n")) {
				cols := bytes.SplitN(l, []byte("\t"), 3)
				if len(cols) != 3 {
					t.Fatal(string(l))
				}
				var k int64
				if _, e := fmt.Sscanf(string(cols[0]), "%d", &k); e != nil {
					t.Fatal(e)
				}
				if k > n {
					n = k
					chosen = string(cols[2])
				}
			}
			data, err := os.ReadFile(filepath.Join(root, "ext94", "tree"+name, chosen))
			if err != nil || len(data) == 0 {
				t.Fatal(chosen, err)
			}
			const size int64 = 132 << 20
			want := sha256.New()
			if _, err = io.Copy(want, io.LimitReader(&tree730Repeat{b: data}, size)); err != nil {
				t.Fatal(err)
			}
			for _, kind := range []string{"stream", "flatten", "walk"} {
				t.Run(kind, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					if e = s.CreateBucket("src"); e != nil {
						t.Fatal(e)
					}
					release := s.beginOp()
					ing, e := s.ingestStream(io.LimitReader(&tree730Repeat{b: data}, size), true, ingestOptions{size: size, overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("src", "data", ing, "application/octet-stream", nil, putCondition{})
					}
					release()
					if e != nil {
						t.Fatal(e)
					}
					_, sm, e := s.headServed("src", "data")
					if e != nil || sm.list == nil {
						t.Fatal("not actually paged", e, sm.list)
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					release = s.beginOp()
					w, e := s.fileTreeNew()
					if e != nil {
						release()
						t.Fatal(e)
					}
					defer w.Close()
					h := sha256.New()
					var rows int
					var bytesMapped int64
					if kind == "stream" {
						f, e := w.OpenFile("data", os.O_CREATE|os.O_RDWR, 0600)
						if e != nil {
							release()
							t.Fatal(e)
						}
						in := s.composeManifest(sm.man.ManifestUUID, sm.sha, size)
						rd := in.open(0, size)
						buf := make([]byte, 1<<20)
						for at := int64(0); at < size; {
							n := min(int64(len(buf)), size-at)
							if _, e = io.ReadFull(rd, buf[:n]); e != nil {
								release()
								t.Fatal(e)
							}
							h.Write(buf[:n])
							if k, e := f.WriteAt(buf[:n], at); e != nil || int64(k) != n {
								release()
								t.Fatal(k, e)
							}
							at += n
						}
						if e = rd.Close(); e != nil {
							release()
							t.Fatal(e)
						}
						if e = f.Close(); e != nil {
							release()
							t.Fatal(e)
						}
					} else {
						handles := &packHandles{scratch: true}
						defer handles.close()
						e = w.write(func() error {
							d, n, e := w.free("map", "data")
							if e != nil {
								return e
							}
							node := ftNew(ftFile, 0600)
							node.size = size
							ino, e := w.add(d, n, node)
							if e != nil {
								return e
							}
							emit := func(end, n int64, sum [32]byte) error {
								if !s.knownPresent(sum, int(n)) {
									return fmt.Errorf("missing physical row %x", sum)
								}
								data, e := s.casReadH(sum, nil, handles)
								if e != nil || int64(len(data)) != n {
									return fmt.Errorf("read proof %v", e)
								}
								if sha256.Sum256(data) != sum {
									return fmt.Errorf("physical digest")
								}
								h.Write(data)
								flag := uint8(ftChunk)
								if end == size {
									flag = ftChunkOp
								}
								x := ftExt{end: end, n: n, flags: flag, sum: sum, clen: n}
								w.st.view.delta.set(ftExtentKey(ino, end), x.encode())
								rows++
								bytesMapped += n
								return nil
							}
							if kind == "flatten" {
								flat, e := s.listWhole(sm)
								if e != nil {
									return e
								}
								if flat.base != 0 || flat.start(flat.chunkCount()) != size {
									return fmt.Errorf("flat bounds")
								}
								for i := range flat.chunkCount() {
									if e = emit(flat.start(i+1), flat.length(i), flat.sum(i)); e != nil {
										return e
									}
								}
							} else if e = tree730Walk(s, sm, emit); e != nil {
								return e
							}
							w.counts.Bytes += size
							return nil
						})
						if e != nil {
							release()
							t.Fatal(e)
						}
					}
					if !bytes.Equal(h.Sum(nil), want.Sum(nil)) || fmt.Sprintf("%x", h.Sum(nil)) != sm.man.ObjectSHA256 {
						release()
						t.Fatal("flat source identity")
					}
					r, e := w.Commit()
					release()
					if e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if e = w.Close(); e != nil {
						t.Fatal(e)
					}
					t.Logf("family=%s fixture=%s source=%d logical=%d mode=%s list_rows=%d tail_rows=%d mapped=%d extents=%d alloc=%d wall=%s sha=%x", name, chosen, len(data), size, kind, sm.list.rows, sm.chunkCount(), bytesMapped, rows, b.TotalAlloc-a.TotalAlloc, elapsed, want.Sum(nil))
					if e = s.DeleteObject("src", "data"); e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					zero := 0
					if _, e = pruneHistoryStore(dir, historyPruneOptions{Bucket: "src", KeepLast: &zero}, true); e != nil {
						t.Fatal(e)
					}
					gc, e := gcCollect(dir, true)
					if e != nil || gc.CurrentRootCount != 0 || gc.HistoricalRootCount != 0 || gc.FileTreeRootCount != 1 {
						t.Fatal(gc, e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer rd.Close()
					f, e := rd.Open("data")
					if e != nil {
						t.Fatal(e)
					}
					check := sha256.New()
					k, e := io.Copy(check, io.NewSectionReader(f, 0, size))
					if e != nil || k != size || !bytes.Equal(check.Sum(nil), want.Sum(nil)) {
						t.Fatal("readback", k, e)
					}
					if e = rd.Check(); e != nil {
						t.Fatal(e)
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal(v, e)
					}
				})
			}
		})
	}
}
