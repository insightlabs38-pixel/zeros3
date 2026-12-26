package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
)

type mountID1710 struct {
	member int
	inner  uint64
}
type member1710 struct {
	name string
	fs   mountFS
	vol  *VolumeReader
}
type mountView1710 struct {
	members []member1710
	mu      sync.Mutex
	ids     map[mountID1710]uint64
	back    []mountID1710
}

func (m *mountView1710) id(k mountID1710) uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n := m.ids[k]; n != 0 {
		return n
	}
	n := uint64(len(m.back)) + 2
	m.ids[k] = n
	m.back = append(m.back, k)
	return n
}
func (m *mountView1710) key(ino uint64) (mountID1710, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ino < 2 || ino-2 >= uint64(len(m.back)) {
		return mountID1710{}, syscall.ESTALE
	}
	return m.back[ino-2], nil
}
func initMountView1710(s *Store, rec ViewRecord, catalog bool) (out *mountView1710, err error) {
	m := &mountView1710{ids: map[mountID1710]uint64{}}
	defer func() {
		if err != nil {
			m.close()
		}
	}()
	for _, v := range rec.Members {
		if e := s.viewDescribe(&v); e != nil {
			return nil, e
		}
		item := member1710{name: strings.TrimSuffix(v.Path, "/")}
		switch v.Kind {
		case "volume":
			r, e := s.VolumeOpenReader(v.ID, v.Generation)
			if e != nil {
				return nil, e
			}
			if fmt.Sprintf("%x", r.root.commit) != v.Commitment {
				r.Close()
				return nil, fmt.Errorf("view commitment")
			}
			item.vol = r
		case "tree":
			r, e := s.FileTreeOpenReader(v.ID, v.Generation)
			if e != nil {
				return nil, e
			}
			if fmt.Sprintf("%x", r.root.commit) != v.Commitment {
				r.Close()
				return nil, fmt.Errorf("view commitment")
			}
			item.fs = &mountTree{st: &r.st, r: r, view: func(f func() error) error { defer s.beginRead()(); return f() }}
		case "snapshot":
			r, e := s.SnapshotOpenView(v.ID)
			if e != nil {
				return nil, e
			}
			// Existing snapshot adapter handles path collisions and optional lossless catalog.
			a, e := newMountSnap(r, SnapshotExportOptions{Prefix: v.Prefix, Catalog: catalog})
			if e != nil {
				r.Close()
				return nil, e
			}
			item.fs = a
		default:
			return nil, fmt.Errorf("kind")
		}
		m.members = append(m.members, item)
	}
	slices.SortFunc(m.members, func(a, b member1710) int { return strings.Compare(a.name, b.name) })
	for i := 1; i < len(m.members); i++ {
		if m.members[i-1].name == m.members[i].name {
			return nil, fmt.Errorf("root name collision")
		}
	}
	return m, nil
}
func (m *mountView1710) attr(ino uint64) (ftInode, error) {
	if ino == 1 {
		return ftInode{typ: ftDir, mode: 0555, nlink: 1}, nil
	}
	k, e := m.key(ino)
	if e != nil {
		return ftInode{}, e
	}
	v := m.members[k.member]
	if v.vol != nil {
		return ftInode{typ: ftFile, mode: 0444, nlink: 1, size: v.vol.root.Size, sec: v.vol.root.Created.Unix(), nsec: uint32(v.vol.root.Created.Nanosecond())}, nil
	}
	return v.fs.attr(k.inner)
}
func (m *mountView1710) lookup(dir uint64, name string) (uint64, ftInode, error) {
	if dir == 1 {
		for i, v := range m.members {
			if v.name == name {
				key := mountID1710{i, 1}
				if v.vol != nil {
					key.inner = 0
				}
				n := m.id(key)
				a, e := m.attr(n)
				return n, a, e
			}
		}
		return 0, ftInode{}, nil
	}
	k, e := m.key(dir)
	if e != nil {
		return 0, ftInode{}, e
	}
	v := m.members[k.member]
	if v.vol != nil {
		return 0, ftInode{}, syscall.ENOTDIR
	}
	n, a, e := v.fs.lookup(k.inner, name)
	if e != nil || n == 0 {
		return 0, a, e
	}
	return m.id(mountID1710{k.member, n}), a, nil
}
func (m *mountView1710) entries(dir uint64, after string, full bool, fn func(string, uint8, uint64, *ftInode) error) error {
	if dir == 1 {
		for i, v := range m.members {
			if v.name <= after {
				continue
			}
			k := mountID1710{i, 1}
			if v.vol != nil {
				k.inner = 0
			}
			n := m.id(k)
			a, e := m.attr(n)
			if e != nil {
				return e
			}
			var ap *ftInode
			if full {
				ap = &a
			}
			if e = fn(v.name, a.typ, n, ap); e != nil {
				return e
			}
		}
		return nil
	}
	k, e := m.key(dir)
	if e != nil {
		return e
	}
	v := m.members[k.member]
	if v.vol != nil {
		return syscall.ENOTDIR
	}
	return v.fs.entries(k.inner, after, full, func(name string, t uint8, n uint64, a *ftInode) error {
		return fn(name, t, m.id(mountID1710{k.member, n}), a)
	})
}
func (m *mountView1710) read(ino uint64, p []byte, off int64) (int, error) {
	k, e := m.key(ino)
	if e != nil {
		return 0, e
	}
	v := m.members[k.member]
	if v.vol != nil {
		n, e := v.vol.ReadAt(p, off)
		if e == io.EOF {
			e = nil
		}
		return n, e
	}
	return v.fs.read(k.inner, p, off)
}
func (m *mountView1710) around(ino uint64, off, end int64) (int64, int64, error) {
	k, e := m.key(ino)
	if e != nil {
		return 0, 0, e
	}
	v := m.members[k.member]
	if v.vol != nil {
		return off, end, nil
	}
	return v.fs.around(k.inner, off, end)
}
func (m *mountView1710) seek(ino uint64, off int64, hole bool) (int64, error) {
	k, e := m.key(ino)
	if e != nil {
		return 0, e
	}
	v := m.members[k.member]
	if v.vol != nil {
		return 0, syscall.ENOSYS
	}
	return v.fs.seek(k.inner, off, hole)
}
func (m *mountView1710) xattrs(ino uint64) ([]FileTreeXattr, error) {
	if ino == 1 {
		return nil, nil
	}
	k, e := m.key(ino)
	if e != nil {
		return nil, e
	}
	v := m.members[k.member]
	if v.vol != nil {
		return nil, nil
	}
	return v.fs.xattrs(k.inner)
}
func (m *mountView1710) files() int64 {
	n := int64(1)
	for _, v := range m.members {
		if v.vol != nil {
			n++
		} else {
			n += v.fs.files()
		}
	}
	return n
}
func (m *mountView1710) close() error {
	var e error
	for _, v := range m.members {
		if v.vol != nil {
			if x := v.vol.Close(); e == nil {
				e = x
			}
		} else if v.fs != nil {
			if x := v.fs.close(); e == nil {
				e = x
			}
		}
	}
	return e
}

var _ mountFS = (*mountView1710)(nil)

func TestBacklogNativeCompositeViewMount1710(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	source, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	ok(s.CreateBucket("bucket"))
	for i := range 128 {
		_, e = s.PutObject("bucket", fmt.Sprintf("dir/key-%03d", i), source[i*4096:(i+1)*4096], "", nil)
		ok(e)
	}
	tr, e := s.FileTreeCreate()
	ok(e)
	w, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	ok(e)
	ok(w.MkdirAll("dir", 0755))
	for i := range 128 {
		ok(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("dir/file-%03d", i), Data: source[i*4096 : (i+1)*4096]}))
	}
	ok(w.Link("dir/file-000", "alias"))
	tr, e = w.Commit()
	ok(e)
	ok(w.Close())
	vol, e := s.VolumeCreate(16<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	vw, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	ok(e)
	_, e = vw.WriteAt(source[:4096], 8192)
	ok(e)
	vol, e = vw.Commit()
	ok(e)
	ok(vw.Close())
	rec, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "snap", Kind: "snapshot", Bucket: "bucket"}, {Name: "tree", Kind: "tree", ID: tr.Tree, Generation: tr.Gen}, {Name: "disk", Kind: "volume", ID: vol.Volume, Generation: vol.Gen}}}, nil)
	ok(e)
	x, done, e := s.views.use(rec.View, nil)
	ok(e)
	m, e := initMountView1710(s, rec.ViewRecord, false)
	ok(e)
	lookup := func(dir uint64, name string) uint64 {
		n, _, e := m.lookup(dir, name)
		ok(e)
		if n == 0 {
			t.Fatal("missing", name)
		}
		return n
	}
	var names []string
	ok(m.entries(1, "", true, func(n string, t uint8, i uint64, a *ftInode) error { names = append(names, n); return nil }))
	if !slices.Equal(names, []string{"disk.img", "snap", "tree"}) {
		t.Fatal("root", names)
	}
	tree, snap, disk := lookup(1, "tree"), lookup(1, "snap"), lookup(1, "disk.img")
	td, sd := lookup(tree, "dir"), lookup(snap, "dir")
	file, alias := lookup(td, "file-000"), lookup(tree, "alias")
	if file != alias || lookup(sd, "key-000") == file || lookup(1, "disk.img") != disk {
		t.Fatal("composite inode identity")
	}
	actual := []struct {
		ino  uint64
		path string
		off  int64
		n    int
	}{{disk, "disk.img", 4096, 8192}, {file, "tree/dir/file-000", 0, 4096}, {alias, "tree/alias", 0, 4096}, {lookup(sd, "key-000"), "snap/dir/key-000", 17, 1000}}
	for _, v := range actual {
		b := make([]byte, v.n)
		n, e := m.read(v.ino, b, v.off)
		ok(e)
		f, e := x.file(v.path)
		ok(e)
		r, e := f.reader(s)
		ok(e)
		want := make([]byte, v.n)
		w, e := r.ReadAt(want, v.off)
		if e != nil && e != io.EOF {
			t.Fatal(e)
		}
		if n != w || !bytes.Equal(b[:n], want[:w]) {
			t.Fatal("native view bytes", v.path)
		}
	}
	var partial []string
	ok(m.entries(td, "file-100", false, func(n string, typ uint8, i uint64, a *ftInode) error { partial = append(partial, n); return nil }))
	if len(partial) != 27 || partial[0] != "file-101" {
		t.Fatal("stable directory continuation")
	}
	m.mu.Lock()
	n := len(m.back)
	m.mu.Unlock()
	t.Logf("mount1710 view_files=%d lazy_global_inodes=%d remaining_after_100=%d", m.files(), n, len(partial))
	ok(m.close())
	done()
	ok(s.ViewEnd(rec.View, nil))
	// Native snapshot namespace collision is not silently converted to a
	// second ambiguous inode. Existing catalog option is a distinct policy.
	ok(s.CreateBucket("conflict"))
	_, e = s.PutObject("conflict", "a", []byte("file"), "", nil)
	ok(e)
	_, e = s.PutObject("conflict", "a/b", []byte("child"), "", nil)
	ok(e)
	cr, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "snap", Kind: "snapshot", Bucket: "conflict"}}}, nil)
	ok(e)
	if m, e := initMountView1710(s, cr.ViewRecord, false); e == nil {
		m.close()
		t.Fatal("strict snapshot path accepted")
	}
	catalog, e := initMountView1710(s, cr.ViewRecord, true)
	ok(e)
	ok(catalog.close())
	ok(s.ViewEnd(cr.View, nil))
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
