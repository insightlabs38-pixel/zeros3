package main

import (
	"bytes"
	"crypto/sha256"

	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"

	"syscall"
	"testing"
	"time"
)

func cpu2096() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeCapsuleMemo2096(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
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
	derive := func(r *FileTreeRoot, memo *expDigestMemo) (*expDerived, error) {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		if e != nil {
			return nil, e
		}
		defer rd.Close()
		files, inos, e := ckTreeFiles(rd)
		if e != nil {
			return nil, e
		}
		var sum func(string) ([32]byte, error)
		if memo != nil {
			sum = func(n string) ([32]byte, error) { return memo.file(rd, files, inos[n], n) }
		}
		return expDerive(files, ExperimentRole{Member: "data", Role: "data"}, func() (*CheckpointReader, error) { return ckFilesReader(files) }, sum)
	}
	for _, limit := range []int{0, 1, expDigestMemoEntries} {
		memo := &expDigestMemo{limit: limit}
		for j, r := range roots {
			v, e := derive(r, memo)
			must(e)
			if !bytes.Equal(v.files, oracle[j]) {
				t.Fatal("bounded exact native memo")
			}
		}
		if len(memo.byGeometry) > limit {
			t.Fatal("bounded optional cache")
		}
	}
	bench := func(name string, roots []*FileTreeRoot, oracle [][]byte) {
		for pair := 0; pair < 4; pair++ {
			for step := 0; step < 2; step++ {
				candidate := (pair+step)%2 != 0
				var memo *expDigestMemo
				if candidate {
					memo = &expDigestMemo{limit: expDigestMemoEntries}
				}
				runtime.GC()
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				start, ct := time.Now(), cpu2096()
				for j, r := range roots {
					v, e := derive(r, memo)
					must(e)
					if !bytes.Equal(v.files, oracle[j]) {
						t.Fatal("exact parallel native memo")
					}
				}
				wall, cpu := time.Since(start), cpu2096()-ct
				runtime.ReadMemStats(&y)
				entries := 0
				if memo != nil {
					entries = len(memo.byGeometry)
				}
				t.Logf("actual %s pair=%d memo=%t entries=%d cpu=%d wall=%d alloc=%d", name, pair, candidate, entries, cpu, wall.Nanoseconds(), y.TotalAlloc-x.TotalAlloc)
			}
		}
	}
	bench("shared-real", roots, oracle)
	var unique []*FileTreeRoot
	var uniqueOracle [][]byte
	for i := 0; i < 3; i++ {
		r, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		data := make([]byte, 2<<20)
		rand.New(rand.NewSource(int64(i + 20960))).Read(data)
		put(w, "unique.bin", bytes.NewReader(data))
		r, e = w.Commit()
		must(e)
		must(w.Close())
		unique = append(unique, r)
		v, e := derive(r, nil)
		must(e)
		uniqueOracle = append(uniqueOracle, v.files)
	}
	bench("disjoint", unique, uniqueOracle)
	// Actual three-role capture exercises the integrated expWrite path.
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "memo-native", Experiment: &ExperimentRequest{}}
	for j, r := range roots {
		name := fmt.Sprintf("run-%d", j)
		req.Members = append(req.Members, CaptureMember{Name: name, Kind: "tree", ID: r.Tree})
		req.Experiment.Roles = append(req.Experiment.Roles, ExperimentRole{Member: name, Role: "data"})
	}
	c, e := s.CaptureTake(req, nil)
	must(e)
	x, e := s.ExperimentShow(req.Series, c.Generation, true)
	must(e)
	if len(x.Parts) != len(roots) {
		t.Fatal("actual role count")
	}
	for j, p := range x.Parts {
		b, e := s.expList(&x.ExperimentRecord, p.Member, ".files")
		must(e)
		if !bytes.Equal(b, oracle[j]) || p.Physical != fmt.Sprintf("%x", sha256.Sum256(oracle[j])) {
			t.Fatal("actual capsule list")
		}
	}
	for _, a := range x.Available {
		if !a.Ready {
			t.Fatal("actual capsule not ready", a)
		}
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	dest := filepath.Join(t.TempDir(), "restore")
	recovered, e := s.ExperimentRestore(req.Series, c.Generation, dest, false)
	must(e)
	if !recovered.Recovered {
		t.Fatal("exact native restore")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual integrated native multi-role capsule and exact restore roots=%d", len(roots))
}
