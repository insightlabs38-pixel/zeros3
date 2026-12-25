package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func b367Put(s *Store, b []byte) error {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", "file", ing, "application/octet-stream", nil, putCondition{})
	return e
}
func TestBacklogBundleOpen367Mixed(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	a := bytes.Clone(raw[1<<20 : 2<<20])
	b := bytes.Clone(a)
	copy(b[64<<10:68<<10], raw[7<<20:7<<20+4096])
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	dir367 := t.TempDir()
	var paths []string
	write := func(name string, fn func(io.Writer) error) {
		path := filepath.Join(dir367, name)
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		e = fn(f)
		ce := f.Close()
		if e != nil || ce != nil {
			t.Fatal(e, ce)
		}
		paths = append(paths, path)
	}

	snap := func(body []byte) string {
		if e := b367Put(s, body); e != nil {
			t.Fatal(e)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b"}
		d.Entries, e = s.captureSnapshotEntries("b", "")
		if e != nil {
			t.Fatal(e)
		}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		return d.SnapshotID
	}
	snapA := snap(a)
	snapB := snap(b)
	write("snap.base", func(w io.Writer) error { _, e := s.exportBundle(snapA, w, true); return e })
	write("snap.delta", func(w io.Writer) error { _, e := s.exportDelta(snapA, snapB, w, true); return e })
	va, e := s.VolumeImport(bytes.NewReader(a), int64(len(a)), VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	vw, e := s.VolumeOpenWriter(va.Volume, va.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = vw.WriteAt(b[64<<10:68<<10], 64<<10); e != nil {
		t.Fatal(e)
	}
	vb, e := vw.Commit()
	vw.Close()
	if e != nil {
		t.Fatal(e)
	}
	write("volume.base", func(w io.Writer) error { _, e := s.VolumeBundleExport(va.Volume, va.Gen, 0, w); return e })
	write("volume.delta", func(w io.Writer) error { _, e := s.VolumeBundleExport(vb.Volume, vb.Gen, va.Gen, w); return e })
	ta, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	tw, e := s.FileTreeOpen(ta.Tree, ta.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, e := tw.OpenFile("file", os.O_CREATE|os.O_RDWR, 0644)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt(a, 0); e != nil {
		t.Fatal(e)
	}
	f.Close()
	ta, e = tw.Commit()
	tw.Close()
	if e != nil {
		t.Fatal(e)
	}
	tw, e = s.FileTreeOpen(ta.Tree, ta.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, e = tw.OpenFile("file", os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt(b[64<<10:68<<10], 64<<10); e != nil {
		t.Fatal(e)
	}
	f.Close()
	tb, e := tw.Commit()
	tw.Close()
	if e != nil {
		t.Fatal(e)
	}
	write("tree.base", func(w io.Writer) error { _, e := s.FileTreeBundleExport(ta.Tree, ta.Gen, 0, w); return e })
	write("tree.delta", func(w io.Writer) error { _, e := s.FileTreeBundleExport(tb.Tree, tb.Gen, ta.Gen, w); return e })
	// A second copy of a legitimate full root, same descriptor and chunks.
	paths = append(paths, paths[0], paths[2])
	p, e := s.Verify(true)
	if e != nil || !p.OK() {
		t.Fatal("source native deep", e, p.Issues)
	}
	check := func(r io.ReaderAt, want []byte) {
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(r, 0, int64(len(want))))
		sum := sha256.Sum256(want)
		if e != nil || n != int64(len(want)) || !bytes.Equal(h.Sum(nil), sum[:]) {
			t.Fatal("native mixed full exact", e, n)
		}
	}
	for seed := 0; seed < 6; seed++ {
		names := append([]string(nil), paths...)
		if seed == 0 {
			for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
				names[i], names[j] = names[j], names[i]
			}
		} else {
			rand.New(rand.NewPCG(367, uint64(seed))).Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
		}
		var last bundleBaseKey
		for _, fast := range []bool{false, true} {
			var x *Store
			if fast {
				x, e = openBundles(names, true)
			} else {
				x, e = stockOpenBundles367(names, true)
			}
			if e != nil {
				t.Fatal("mixed native root open", e)
			}
			k := bundleAddedKey(x.bundles.last)
			if !fast {
				last = k
			} else if k != last {
				t.Fatal("same original last root")
			}
			for i, id := range []string{snapA, snapB} {
				f, e := x.SnapshotOpenFile(id, "file")
				if e != nil {
					t.Fatal(e)
				}
				check(f, [][]byte{a, b}[i])
			}
			for i, r := range []*VolumeRoot{va, vb} {
				rd, e := x.VolumeOpenReader(r.Volume, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				check(rd, [][]byte{a, b}[i])
				rd.Close()
			}
			for i, r := range []*FileTreeRoot{ta, tb} {
				rd, e := x.FileTreeOpenReader(r.Tree, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				f, e := rd.Open("file")
				if e != nil {
					t.Fatal(e)
				}
				check(f, [][]byte{a, b}[i])
				rd.Close()
			}
			if e = closeBundles(x); e != nil {
				t.Fatal(e)
			}
		}
	}
}
