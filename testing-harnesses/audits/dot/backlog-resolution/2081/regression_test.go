package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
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

type fanSink2081 struct {
	w                     io.Writer
	hw                    *bundleHashWriter
	plan                  []bundleChunkDesc
	next                  int
	stored, nraw, npacked int64
}
type fanPrice2081 struct{ unionChunks, unionLogical, unionStored, separateChunks, separateLogical, separateStored int64 }

func cpu2081() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func fanRootBundles2081(s *Store, target *FileTreeRoot, bases []*FileTreeRoot, writers []io.Writer) (p fanPrice2081, err error) {
	if len(bases) != len(writers) || len(bases) == 0 {
		return p, fmt.Errorf("reference invalid recipients")
	}
	sinks := make([]fanSink2081, len(bases))
	var union []bundleChunkDesc
	for i, b := range bases {
		done := s.beginRead()
		plan, e := s.ftNeeds(target, b)
		done()
		if e != nil {
			return p, e
		}
		var logical int64
		for _, c := range plan {
			logical += int64(c.length)
		}
		p.separateChunks += int64(len(plan))
		p.separateLogical += logical
		union = append(union, plan...)
		hw := &bundleHashWriter{w: writers[i], h: sha256.New()}
		hdr := make([]byte, volBundleHeader)
		copy(hdr, ftBundleMagic)
		binary.BigEndian.PutUint16(hdr[8:], volBundleVersion)
		binary.BigEndian.PutUint16(hdr[10:], volBundleDelta)
		binary.BigEndian.PutUint32(hdr[12:], uint32(len(target.raw)))
		binary.BigEndian.PutUint64(hdr[16:], uint64(len(plan)))
		binary.BigEndian.PutUint64(hdr[24:], uint64(logical))
		binary.BigEndian.PutUint64(hdr[32:], b.Gen)
		copy(hdr[40:], b.commit[:])
		if _, e = hw.Write(append(hdr, target.raw...)); e != nil {
			return p, e
		}
		sinks[i] = fanSink2081{w: writers[i], hw: hw, plan: plan}
	}
	union, err = planBundleChunks(union)
	if err != nil {
		return p, err
	}
	p.unionChunks = int64(len(union))
	for _, c := range union {
		p.unionLogical += int64(c.length)
	}
	rec := make([]byte, bundleChunkHdr)
	err = s.codeBundleChunks(union, func(int) bool { return true }, true, func(i int, c *bundleCodedChunk) error {
		u := union[i]
		p.unionStored += int64(len(c.payload))
		sent := false
		for j := range sinks {
			q := &sinks[j]
			if q.next >= len(q.plan) || q.plan[q.next].sha != u.sha {
				continue
			}
			if q.plan[q.next].length != u.length {
				return fmt.Errorf("reference length mismatch")
			}
			if e := writeBundleChunkRecord(q.hw, rec, u, c.payload, c.codec); e != nil {
				return e
			}
			q.next++
			q.stored += int64(len(c.payload))
			p.separateStored += int64(len(c.payload))
			if c.codec == bundleCodecDeflate {
				q.npacked++
			} else {
				q.nraw++
			}
			sent = true
		}
		if !sent {
			return fmt.Errorf("unreferenced union chunk")
		}
		return nil
	}, 2)
	if err != nil {
		return p, err
	}
	for i := range sinks {
		q := &sinks[i]
		if q.next != len(q.plan) {
			return p, fmt.Errorf("unfilled recipient plan")
		}
		if _, err = q.hw.Write(volBundleFooter(q.stored, q.nraw, q.npacked)); err != nil {
			return p, err
		}
		if _, err = q.w.Write(q.hw.h.Sum(nil)); err != nil {
			return p, err
		}
	}
	return p, nil
}
func TestBacklogActualMultiBaseNativeFan2081(t *testing.T) {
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
			render := func(shared bool) ([][]byte, fanPrice2081) {
				out := make([][]byte, len(bases))
				var p fanPrice2081
				if shared {
					bs := make([]bytes.Buffer, len(bases))
					writers := make([]io.Writer, len(bs))
					for i := range bs {
						writers[i] = &bs[i]
					}
					var e error
					p, e = fanRootBundles2081(s, target, bases, writers)
					must(e)
					for i := range bs {
						out[i] = bs[i].Bytes()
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
				return out, p
			}
			shared, p := render(true)
			if p.separateChunks != encoded || p.unionChunks > p.separateChunks {
				t.Fatal("union coding count")
			}
			t.Logf("actual %s bases=%d separate-chunks=%d union-chunks=%d separate-logical=%d union-logical=%d separate-coded=%d union-coded=%d", q.name, len(bases), p.separateChunks, p.unionChunks, p.separateLogical, p.unionLogical, p.separateStored, p.unionStored)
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
					out, _ := render(shared)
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
