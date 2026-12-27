package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func cpu2092() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogCapsuleGeometryMemo2092(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put := func(w *FileTree, name string, r io.Reader) {
		t.Helper()
		if d := filepath.ToSlash(filepath.Dir(name)); d != "." {
			must(w.MkdirAll(d, 0755))
		}
		f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
		must(e)
		buf := make([]byte, 1<<20)
		at := int64(0)
		for {
			n, e := r.Read(buf)
			if n > 0 {
				m, x := f.WriteAt(buf[:n], at)
				must(x)
				if m != n {
					t.Fatal("short write")
				}
				at += int64(n)
			}
			if e == io.EOF {
				break
			}
			must(e)
		}
		must(f.Close())
	}
	// Real producer data, independently preserved by prior studies.
	dataset, e := os.Open("/tmp/zs-resume/studies/2088/real.tar")
	must(e)
	put(w, "train/publaynet.tar", dataset)
	must(dataset.Close())
	for _, q := range []struct{ prefix, path string }{{"table-delta", "/tmp/zs-resume/studies/2073/exports/v4"}, {"table-hudi", "/tmp/zs-resume/studies/2076/replayed/mor/compact"}} {
		must(filepath.WalkDir(q.path, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			rel, e := filepath.Rel(q.path, p)
			must(e)
			f, e := os.Open(p)
			must(e)
			put(w, filepath.ToSlash(filepath.Join(q.prefix, rel)), f)
			return f.Close()
		}))
	}
	raw := make([]byte, 16<<20)
	rand.New(rand.NewSource(2092)).Read(raw)
	put(w, "weights/control.bin", bytes.NewReader(raw))
	f, e := w.OpenFile("weights/sparse", os.O_CREATE|os.O_RDWR, 0644)
	must(e)
	must(f.Truncate(8 << 20))
	_, e = f.WriteAt([]byte("end"), (8<<20)-3)
	must(e)
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	second, e := s.FileTreeFork(root.Tree, root.Gen)
	must(e)
	third, e := s.FileTreeFork(root.Tree, root.Gen)
	must(e)
	edit, e := s.FileTreeOpen(third.Tree, third.Gen)
	must(e)
	f, e = edit.OpenFile("weights/control.bin", os.O_RDWR, 0644)
	must(e)
	_, e = f.WriteAt([]byte("changed actual tensor bytes"), 4<<20)
	must(e)
	must(f.Close())
	third, e = edit.Commit()
	must(e)
	must(edit.Close())
	roots := []*FileTreeRoot{root, second, third}
	var oracle [][]byte
	for _, r := range roots {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		files, _, e := ckTreeFiles(rd)
		must(e)
		d, e := expDerive(files, ExperimentRole{Member: "data", Role: "data"}, func() (*CheckpointReader, error) { return ckFilesReader(files) })
		must(e)
		oracle = append(oracle, d.files)
		rd.Close()
	}
	if !bytes.Equal(oracle[0], oracle[1]) || bytes.Equal(oracle[1], oracle[2]) {
		t.Fatal("actual native semantic controls")
	}
	for pair := 0; pair < 4; pair++ {
		for step := 0; step < 2; step++ {
			memo := (pair+step)%2 == 1
			cache := map[[32]byte][32]byte{}
			runtime.GC()
			var m1, m2 runtime.MemStats
			runtime.ReadMemStats(&m1)
			start, ct := time.Now(), cpu2092()
			var fetched int64
			hits := 0
			for j, r := range roots {
				rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
				must(e)
				files, inos, e := ckTreeFiles(rd)
				must(e)
				names := append([]string(nil), files.names...)
				sort.Strings(names)
				var output bytes.Buffer
				for _, name := range names {
					file := expFile{path: name, size: files.size[name]}
					var key [32]byte
					if memo {
						h := sha256.New()
						var frame [16]byte
						binary.LittleEndian.PutUint64(frame[:8], uint64(file.size))
						h.Write(frame[:8])
						done := s.beginRead()
						ext, e := rd.st.view.extents(inos[name], 0, file.size)
						done()
						must(e)
						for _, x := range ext {
							b := x.encode()
							binary.LittleEndian.PutUint64(frame[:8], uint64(x.end))
							binary.LittleEndian.PutUint64(frame[8:], uint64(len(b)))
							h.Write(frame[:])
							h.Write(b)
						}
						h.Sum(key[:0])
					}
					if got, ok := cache[key]; memo && ok {
						file.sum = got
						hits++
					} else {
						f, e := files.open(name)
						must(e)
						file.sum, e = expSum(f, 0, file.size)
						must(e)
						must(f.Close())
						fetched += file.size
						if memo {
							cache[key] = file.sum
						}
					}
					output.WriteString(file.line())
				}
				if !bytes.Equal(output.Bytes(), oracle[j]) {
					t.Fatal("exact capsule file-list identity")
				}
				rd.Close()
			}
			wall, cpu := time.Since(start), cpu2092()-ct
			runtime.ReadMemStats(&m2)
			t.Logf("actual roots=%d pair=%d memo=%t bytes=%d hits=%d entries=%d cpu=%d wall=%d alloc=%d", len(roots), pair, memo, fetched, hits, len(cache), cpu, wall.Nanoseconds(), m2.TotalAlloc-m1.TotalAlloc)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual native cross-tree controls roots=%d changed=%s", len(roots), fmt.Sprintf("%x", sha256.Sum256(oracle[2])))
}
