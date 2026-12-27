package main

import (
	"bytes"

	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func cpu2081() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeMultiBaseBundles2084(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	droot := "/tmp/zs-resume/studies/2073/exports"
	hroot := "/tmp/zs-resume/studies/2076/replayed"
	var delta []string
	for i := 0; i < 5; i++ {
		delta = append(delta, filepath.Join(droot, fmt.Sprintf("v%d", i)))
	}
	cases := []struct {
		name string
		dirs []string
	}{{"delta", delta}, {"hudi-cow", []string{filepath.Join(hroot, "cow", "append1"), filepath.Join(hroot, "cow", "append2"), filepath.Join(hroot, "cow", "update"), filepath.Join(hroot, "cow", "delete")}}, {"hudi-mor", []string{filepath.Join(hroot, "mor", "append1"), filepath.Join(hroot, "mor", "append2"), filepath.Join(hroot, "mor", "update"), filepath.Join(hroot, "mor", "delete"), filepath.Join(hroot, "mor", "compact")}}}
	for _, q := range cases {
		t.Run(q.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			id := root.Tree
			var roots []*FileTreeRoot
			prior := map[string][]byte{}
			for _, dir := range q.dirs {
				want := map[string][]byte{}
				must(filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() {
						return nil
					}
					if !d.Type().IsRegular() {
						return fmt.Errorf("nonregular")
					}
					rel, e := filepath.Rel(dir, p)
					if e != nil {
						return e
					}
					b, e := os.ReadFile(p)
					if e != nil {
						return e
					}
					want[filepath.ToSlash(rel)] = b
					return nil
				}))
				w, e := s.FileTreeOpen(id, root.Gen)
				must(e)
				for n := range prior {
					if _, ok := want[n]; !ok {
						must(w.Remove(n))
					}
				}
				keys := make([]string, 0, len(want))
				for n := range want {
					keys = append(keys, n)
				}
				sort.Strings(keys)
				for _, n := range keys {
					b := want[n]
					if old, ok := prior[n]; ok && bytes.Equal(old, b) {
						continue
					}
					if d := path.Dir(n); d != "." {
						must(w.MkdirAll(d, 0755))
					}
					f, e := w.OpenFile(n, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
					must(e)
					if len(b) > 0 {
						nw, e := f.WriteAt(b, 0)
						must(e)
						if nw != len(b) {
							t.Fatal("short write")
						}
					}
					must(f.Close())
				}
				root, e = w.Commit()
				must(e)
				must(w.Close())
				roots = append(roots, root)
				prior = want
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			target := roots[len(roots)-1]
			bases := roots[:len(roots)-1]
			oracle := make([][]byte, len(bases))
			var encoded int64
			for i, b := range bases {
				var o bytes.Buffer
				r, e := s.FileTreeBundleExport(id, target.Gen, b.Gen, &o, 2)
				must(e)
				oracle[i] = o.Bytes()
				encoded += r.Chunks
			}
			render := func(shared bool) [][]byte {
				out := make([][]byte, len(bases))
				if shared {
					bs := make([]bytes.Buffer, len(bases))
					targets := make([]FileTreeBundleTarget, len(bs))
					for i, b := range bases {
						targets[i] = FileTreeBundleTarget{Base: b.Gen, Writer: &bs[i]}
					}
					results, e := s.FileTreeBundleExportMany(id, target.Gen, targets, 2)
					must(e)
					if len(results) != len(bases) {
						t.Fatal("actual native recipients")
					}
					for i := range bs {
						out[i] = bs[i].Bytes()
						if results[i].Root.Commitment() != target.Commitment() || results[i].BaseGeneration != bases[i].Gen || results[i].BundleBytes != int64(len(out[i])) {
							t.Fatal("exact native result")
						}
					}
				} else {
					for i, b := range bases {
						var o bytes.Buffer
						_, e := s.FileTreeBundleExport(id, target.Gen, b.Gen, &o, 2)
						must(e)
						out[i] = o.Bytes()
					}
				}
				for i, b := range out {
					if !bytes.Equal(b, oracle[i]) {
						t.Fatal("ordinary native bundle differs", i)
					}
				}
				return out
			}
			shared := render(true)
			plans := make([]rootBundleFanTarget, len(bases))
			for i, b := range bases {
				p, e := s.ftNeeds(target, b)
				must(e)
				plans[i] = rootBundleFanTarget{plan: p}
			}
			union, e := rootFanUnion(plans)
			must(e)
			t.Logf("actual native %s bases=%d separate-chunks=%d union-chunks=%d", q.name, len(bases), encoded, len(union))
			// Full and incremental outputs together remain ordinary bundles.
			var stockFull, gotFull, gotFirst bytes.Buffer
			_, e = s.FileTreeBundleExport(id, target.Gen, 0, &stockFull, 2)
			must(e)
			rr, e := s.FileTreeBundleExportMany(id, target.Gen, []FileTreeBundleTarget{{Base: 0, Writer: &gotFull}, {Base: bases[0].Gen, Writer: &gotFirst}}, 2)
			must(e)
			if len(rr) != 2 || rr[0].BaseGeneration != 0 || !bytes.Equal(stockFull.Bytes(), gotFull.Bytes()) || !bytes.Equal(oracle[0], gotFirst.Bytes()) {
				t.Fatal("full mixed exact")
			}
			if q.name == "delta" {
				// 64 real recipients can hold repeated earlier root states.
				buffers := make([]bytes.Buffer, 64)
				targets := make([]FileTreeBundleTarget, 64)
				for i := range targets {
					targets[i] = FileTreeBundleTarget{Base: bases[i%len(bases)].Gen, Writer: &buffers[i]}
				}
				rr, e := s.FileTreeBundleExportMany(id, target.Gen, targets, 2)
				must(e)
				if len(rr) != 64 {
					t.Fatal("64 actual recipients")
				}
				for i, b := range buffers {
					if !bytes.Equal(b.Bytes(), oracle[i%len(bases)]) {
						t.Fatal("repeated base output differs")
					}
				}
				// API fails on supplied invalid outputs and never silently writes short records.
				var sentinel bytes.Buffer
				if _, e = s.FileTreeBundleExportMany(id, target.Gen, []FileTreeBundleTarget{{Base: bases[0].Gen, Writer: &sentinel}, {Base: bases[1].Gen, Writer: nil}}, 2); e == nil || sentinel.Len() != 0 {
					t.Fatal("nil writer preflight")
				}
				if _, e = s.FileTreeBundleExportMany(id, target.Gen, []FileTreeBundleTarget{{Base: target.Gen, Writer: &sentinel}}, 2); e == nil || sentinel.Len() != 0 {
					t.Fatal("invalid base preflight")
				}
				if _, e = s.FileTreeBundleExportMany(id, target.Gen, []FileTreeBundleTarget{{Base: bases[0].Gen, Writer: shortBundle2084{}}}, 2); !errors.Is(e, io.ErrShortWrite) {
					t.Fatal("short writer", e)
				}
				if _, e = s.FileTreeBundleExportMany(id, target.Gen, []FileTreeBundleTarget{{Base: bases[0].Gen, Writer: &failBundle2084{}}}, 2); !errors.Is(e, io.ErrUnexpectedEOF) {
					t.Fatal("failing writer", e)
				}
				// Actual offline tree command staged output directory.
				parent := t.TempDir()
				dest := filepath.Join(parent, "many")
				generations := []uint64{0}
				for _, b := range bases {
					generations = append(generations, b.Gen)
				}
				var shown bytes.Buffer
				must(s.treeCommand("bundle-export-many", []string{id}, treeArgs{gen: target.Gen, bases: generations, out: dest}, bytes.NewReader(nil), &shown))
				got, e := os.ReadFile(filepath.Join(dest, "full.zs3t"))
				must(e)
				if !bytes.Equal(got, stockFull.Bytes()) {
					t.Fatal("actual command full")
				}
				for i, b := range bases {
					got, e := os.ReadFile(filepath.Join(dest, fmt.Sprintf("base-%020d.zs3t", b.Gen)))
					must(e)
					if !bytes.Equal(got, oracle[i]) {
						t.Fatal("actual command recipient")
					}
				}
				bad := filepath.Join(parent, "invalid")
				if _, e = s.exportTreeBundlesMany(id, target.Gen, []uint64{target.Gen}, bad); e == nil {
					t.Fatal("invalid CLI base")
				}
				if _, e = os.Lstat(bad); !os.IsNotExist(e) {
					t.Fatal("partial output directory")
				}
				if _, e = s.exportTreeBundlesMany(id, target.Gen, []uint64{bases[0].Gen, bases[0].Gen}, bad); e == nil {
					t.Fatal("duplicate CLI base")
				}
				if _, e = s.exportTreeBundlesMany(id, target.Gen, []uint64{bases[0].Gen}, dest); !errors.Is(e, fs.ErrExist) {
					t.Fatal("existing output", e)
				}
				staged, e := filepath.Glob(filepath.Join(parent, ".zs3t-many-*"))
				must(e)
				if len(staged) != 0 {
					t.Fatal("leaked staging directories")
				}
			}
			for i, b := range bases {
				var seed bytes.Buffer
				_, e := s.FileTreeBundleExport(id, b.Gen, 0, &seed, 2)
				must(e)
				dst, e := OpenStore(t.TempDir())
				must(e)
				_, e = dst.FileTreeBundleImport(bytes.NewReader(seed.Bytes()), false)
				must(e)
				imported, e := dst.FileTreeBundleImport(bytes.NewReader(shared[i]), false)
				must(e)
				if imported.Root.Commitment() != target.Commitment() {
					t.Fatal("native target commitment")
				}
				rd, e := dst.FileTreeOpenReader(id, target.Gen)
				must(e)
				got := map[string][]byte{}
				must(rd.Walk("", func(x FileTreeInfo) error {
					if x.Type == fs.ModeDir {
						return nil
					}
					f, e := rd.Open(x.Path)
					if e != nil {
						return e
					}
					b := make([]byte, x.Size)
					if len(b) > 0 {
						n, e := f.ReadAt(b, 0)
						if n != len(b) || e != nil && e != io.EOF {
							return fmt.Errorf("native short read")
						}
					}
					got[x.Path] = b
					return nil
				}))
				must(rd.Close())
				if !reflect.DeepEqual(got, prior) {
					t.Fatal("actual complete native target files")
				}
				v, e := dst.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				must(dst.Close())
			}
			for pair := 0; pair < 4; pair++ {
				for j := 0; j < 2; j++ {
					shared := (pair+j)%2 == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, now := cpu2081(), time.Now()
					out := render(shared)
					var bytesTotal int64
					for _, v := range out {
						bytesTotal += int64(len(v))
					}
					runtime.ReadMemStats(&b)
					t.Logf("actual %s pair=%d shared=%v cpu=%d wall=%d alloc=%d output=%d", q.name, pair, shared, cpu2081()-start, time.Since(now).Nanoseconds(), b.TotalAlloc-a.TotalAlloc, bytesTotal)
				}
			}
		})
	}
}

type shortBundle2084 struct{}

func (shortBundle2084) Write(p []byte) (int, error) { return len(p) - 1, nil }

type failBundle2084 struct{ calls int }

func (w *failBundle2084) Write(p []byte) (int, error) {
	w.calls++
	if w.calls > 1 {
		return 0, io.ErrUnexpectedEOF
	}
	return len(p), nil
}
