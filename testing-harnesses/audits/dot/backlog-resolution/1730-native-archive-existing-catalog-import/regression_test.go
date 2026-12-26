package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func rawFiles1730(root string) (int64, error) {
	var n int64
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			x, e := d.Info()
			if e != nil {
				return e
			}
			if x.Mode().IsRegular() {
				n += x.Size()
			}
		}
		return nil
	})
	return n, e
}
func TestBacklogNativeArchiveCatalogImport1730(t *testing.T) {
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
	key := func(i int) string { return fmt.Sprintf("dir/key-%05d", i) }
	const count = 8192
	for i := range count {
		off := (i % 512) * 4096
		_, e = a.PutObject("fixture", key(i), src[off:off+4096], "", nil)
		ok(e)
	}
	var roots []archiveRoot
	var frames [][]byte
	var wanted [4]map[int][]byte
	current := map[int][]byte{}
	for j := range 4 {
		if j > 0 {
			for i := range 8 {
				k := i*1003 + j
				off := (j*64 + i + 512) * 4096
				b := src[off : off+4096]
				_, e = a.PutObject("fixture", key(k), b, "", nil)
				ok(e)
				current[k] = b
			}
		}
		wanted[j] = map[int][]byte{}
		for k, b := range current {
			wanted[j][k] = b
		}
		id := newUUIDv7()
		ok(a.publishSnapshotOf(id, "fixture"))
		c, e := a.snapCatalogAt(id)
		ok(e)
		if c == nil {
			t.Fatal("source catalog")
		}
		_, frame, e := a.readSnapshotFrame(id)
		ok(e)
		frames = append(frames, frame)
		roots = append(roots, archiveRoot{Kind: "snapshot", ID: id})
	}
	file := filepath.Join(path, "all.archive")
	out, e := os.Create(file)
	ok(e)
	st, e := writeArchive(a, nil, roots, out, archiveOptions{codec: archGzip, workers: 2})
	ok(e)
	ok(out.Close())
	arch, e := openBundles([]string{file}, true)
	ok(e)
	defer closeBundles(arch)
	var deltas, rootBytes []int64
	for _, enabled := range []bool{false, true} {
		dir := filepath.Join(path, fmt.Sprintf("dest-%t", enabled))
		b, e := OpenStore(dir)
		ok(e)
		b.writeSnapCatalogs = true
		ok(b.CreateBucket("seed"))
		for i := range 512 {
			_, e = b.PutObject("seed", fmt.Sprintf("seed-%04d", i), []byte(fmt.Sprintf("independent seed %04d", i)), "", nil)
			ok(e)
		}
		seed := newUUIDv7()
		ok(b.publishSnapshotOf(seed, "seed"))
		if !b.hasFeature(snapCatFeature) {
			t.Fatal("seed did not enable existing format")
		}
		b.writeSnapCatalogs = enabled
		before, e := rawFiles1730(dir)
		ok(e)
		start := time.Now()
		r, e := b.importArchives(arch, nil)
		ok(e)
		elapsed := time.Since(start)
		if len(r.Imported) != 4 {
			t.Fatal("import roots", r)
		}
		after, e := rawFiles1730(dir)
		ok(e)
		var descriptors int64
		for i, root := range roots {
			c, e := b.snapCatalogAt(root.ID)
			ok(e)
			if (c != nil) != enabled {
				t.Fatal("catalog policy", enabled, c != nil)
			}
			st, e := os.Stat(b.snapshotPath(root.ID))
			ok(e)
			descriptors += st.Size()
			_, frame, e := b.readSnapshotFrame(root.ID)
			ok(e)
			if !bytes.Equal(frame, frames[i]) {
				t.Fatal("portable frame changed")
			}
			for j := range 32 {
				n := (j*257 + i) % count
				f, e := b.SnapshotOpenFile(root.ID, key(n))
				ok(e)
				got := make([]byte, 4096)
				k, e := f.ReadAt(got, 0)
				off := (n % 512) * 4096
				want := src[off : off+4096]
				if changed := wanted[i][n]; changed != nil {
					want = changed
				}
				if k != len(got) || e != nil || !bytes.Equal(got, want) {
					t.Fatal("native body", i, n)
				}
			}
			for k, want := range wanted[i] {
				f, e := b.SnapshotOpenFile(root.ID, key(k))
				ok(e)
				got := make([]byte, 4096)
				n, e := f.ReadAt(got, 0)
				if n != len(got) || e != nil || !bytes.Equal(got, want) {
					t.Fatal("changed body", i, k)
				}
			}
		}
		rep, e := b.importArchives(arch, nil)
		ok(e)
		if len(rep.Imported) != 0 || len(rep.Present) != 4 {
			t.Fatal("idempotent archive", rep)
		}
		v, e := b.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		deltas = append(deltas, after-before)
		rootBytes = append(rootBytes, descriptors)
		t.Logf("archive1730 catalog=%t archive_bytes=%d import_delta_raw_files=%d descriptor_bytes=%d import_ns=%d", enabled, st.ArchiveBytes, after-before, descriptors, elapsed.Nanoseconds())
		ok(b.Close())
	}
	if deltas[1] >= deltas[0] || rootBytes[1] >= rootBytes[0] {
		t.Fatal("no complete raw-file benefit", deltas, rootBytes)
	}
	// Fresh store without marker must retain legacy form, irrespective of the
	// writer flag. Archive import does not raise the destination profile.
	b, e := OpenStore(filepath.Join(path, "fresh"))
	ok(e)
	defer b.Close()
	b.writeSnapCatalogs = true
	if b.hasFeature(snapCatFeature) {
		t.Fatal("fresh marker")
	}
	_, e = b.importArchives(arch, roots[:1])
	ok(e)
	c, e := b.snapCatalogAt(roots[0].ID)
	ok(e)
	if c != nil || b.hasFeature(snapCatFeature) {
		t.Fatal("format raised")
	}
	_, frame, e := b.readSnapshotFrame(roots[0].ID)
	ok(e)
	if !bytes.Equal(frame, frames[0]) {
		t.Fatal("fresh frame")
	}
}
