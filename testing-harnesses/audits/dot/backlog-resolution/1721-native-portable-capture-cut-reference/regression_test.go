package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativePortableCaptureCut1721(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	path := t.TempDir()
	a, e := OpenStore(filepath.Join(path, "a"))
	ok(e)
	defer a.Close()
	a.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	ok(a.CreateBucket("fixture"))
	for i := range 512 {
		_, e = a.PutObject("fixture", fmt.Sprintf("key-%04d", i), src[i*4096:(i+1)*4096], "", nil)
		ok(e)
	}
	h, e := a.VolumeCreate(8<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := a.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	_, e = w.WriteAt(src[2<<20:3<<20], 1<<20)
	ok(e)
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	tr, e := a.FileTreeCreate()
	ok(e)
	tw, e := a.FileTreeOpen(tr.Tree, tr.Gen)
	ok(e)
	f, e := tw.OpenFile("native", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	ok(e)
	_, e = f.WriteAt(src[3<<20:4<<20], 0)
	ok(e)
	ok(f.Close())
	tr, e = tw.Commit()
	ok(e)
	ok(tw.Close())
	series := newUUIDv7()
	c, e := a.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "cross", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}, {Name: "disk", Kind: "volume", ID: h.Volume}, {Name: "files", Kind: "tree", ID: tr.Tree}}}, func() {})
	ok(e)
	v, e := a.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Capture: series, Generation: c.Generation}, nil)
	ok(e)
	var roots []archiveRoot
	for _, m := range c.Members {
		roots = append(roots, m.root())
	}
	roots = append(roots, archiveRoot{Kind: "tree", ID: series, Generation: c.Generation})
	file := filepath.Join(path, "capture.archive")
	out, e := os.Create(file)
	ok(e)
	st, e := writeArchive(a, nil, roots, out, archiveOptions{codec: archGzip, workers: 2})
	ok(e)
	ok(out.Close())
	arch, e := openBundles([]string{file}, true)
	ok(e)
	defer closeBundles(arch)
	for _, catalog := range []bool{false, true} {
		b, e := OpenStore(filepath.Join(path, fmt.Sprintf("b-%t", catalog)))
		ok(e)
		b.writeSnapCatalogs = catalog
		_, e = b.importArchives(arch, nil)
		ok(e)
		actual, e := b.CaptureAt(series, c.Generation, true)
		ok(e)
		if actual.Commitment != c.Commitment || len(actual.Missing) != 0 {
			t.Fatal("portable capture identity", actual)
		}
		dst, e := b.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Capture: series, Generation: c.Generation}, nil)
		ok(e)
		for i, m := range dst.Members {
			orig := v.Members[i]
			if m.Name != orig.Name || m.ID != orig.ID || m.Generation != orig.Generation {
				t.Fatal("fixed member identity")
			}
			if m.Kind != "snapshot" && m.Commitment != orig.Commitment {
				t.Fatal("typed root changed")
			}
			if m.Kind == "snapshot" {
				cat, e := b.snapCatalogAt(m.ID)
				ok(e)
				t.Logf("cut1721 requested_catalog=%t imported_catalog=%t portable=%s source_native=%s destination_native=%s source_cut=%s destination_cut=%s", catalog, cat != nil, c.Members[i].Commitment, orig.Commitment, m.Commitment, v.Cut, dst.Cut)
				for j := range 512 {
					f, e := b.SnapshotOpenFile(m.ID, fmt.Sprintf("key-%04d", j))
					ok(e)
					got := make([]byte, 4096)
					n, e := f.ReadAt(got, 0)
					if n != len(got) || e != nil || !bytes.Equal(got, src[j*4096:(j+1)*4096]) {
						t.Fatal("snapshot bytes")
					}
				}
			} else if m.Kind == "volume" {
				r, e := b.VolumeOpenReader(m.ID, m.Generation)
				ok(e)
				got := make([]byte, 1<<20)
				n, e := r.ReadAt(got, 1<<20)
				if n != len(got) || e != nil || !bytes.Equal(got, src[2<<20:3<<20]) {
					t.Fatal("volume bytes")
				}
				ok(r.Close())
			} else {
				r, e := b.FileTreeOpenReader(m.ID, m.Generation)
				ok(e)
				f, e := r.Open("native")
				ok(e)
				got := make([]byte, 1<<20)
				n, e := f.ReadAt(got, 0)
				if n != len(got) || e != nil || !bytes.Equal(got, src[3<<20:4<<20]) {
					t.Fatal("tree bytes")
				}
				ok(r.Close())
			}
		}
		if v.Cut != dst.Cut {
			if _, e = b.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Capture: series, Generation: c.Generation, Cut: v.Cut}, nil); e == nil {
				t.Fatal("different native cut accepted")
			}
		} else {
			same, e := b.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Capture: series, Generation: c.Generation, Cut: v.Cut}, nil)
			ok(e)
			ok(b.ViewEnd(same.View, nil))
		}
		vr, e := b.Verify(true)
		ok(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		ok(b.ViewEnd(dst.View, nil))
		ok(b.Close())
	}
	ok(a.ViewEnd(v.View, nil))
	t.Logf("cut1721 exact portable capture and all three typed member bodies over native archive bytes=%d", st.ArchiveBytes)
}
