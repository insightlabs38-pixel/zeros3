package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Special files and extended attributes of file trees (DF197).

// df197Meta is what a path has beside df150State: device number and extended attributes.
type df197Meta map[string]string

func df197Line(dev uint64, xs map[string]string) string {
	out := fmt.Sprint(dev)
	for _, n := range slices.Sorted(maps.Keys(xs)) {
		out += fmt.Sprintf(" %q=%x", n, xs[n])
	}
	return out
}

func df197HostMeta(t testing.TB, dir string) df197Meta {
	t.Helper()
	out := df197Meta{}
	mustOKTB(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		var st syscall.Stat_t
		mustOKTB(t, syscall.Lstat(p, &st))
		if d.Type()&fs.ModeDevice == 0 {
			st.Rdev = 0
		}
		xs := map[string]string{}
		if d.Type() != fs.ModeSymlink { // read here by other calls than the engine's; links have a case of their own
			b := make([]byte, 4096)
			n, err := syscall.Listxattr(p, b)
			mustOKTB(t, err)
			for _, name := range strings.Split(string(b[:n]), "\x00") {
				if name == "" || name == rsOrigin {
					continue
				}
				v := make([]byte, 70_000)
				n, err := syscall.Getxattr(p, name, v)
				mustOKTB(t, err)
				xs[name] = string(v[:n])
			}
		}
		rel, _ := filepath.Rel(dir, p)
		out[strings.TrimPrefix(rel, ".")] = df197Line(uint64(st.Rdev), xs)
		return nil
	}))
	return out
}

// df197TreeMeta reads the same out of the raw rows, by the documented format alone.
func df197TreeMeta(t testing.TB, s *Store, id string, gen uint64, links bool) df197Meta {
	t.Helper()
	r := df150Decode(t, s, id, gen, map[[32]byte]int{}, map[[32]byte]bool{})
	be := binary.BigEndian
	dev, typ, xs, kids := map[uint64]uint64{}, map[uint64]byte{}, map[uint64]map[string]string{}, map[uint64]map[string]uint64{}
	for k, v := range r.rows {
		ino := be.Uint64([]byte(k))
		switch k[8] {
		case 1:
			b := []byte(v[1:])
			for range 7 { // mode, links, uid, gid, size, seconds, nanoseconds
				_, n := binary.Uvarint(b)
				b = b[n:]
			}
			if typ[ino] = v[0]; v[0] == 4 || v[0] == 5 {
				dev[ino], _ = binary.Uvarint(b)
			}
		case 2:
			if kids[ino] == nil {
				kids[ino] = map[string]uint64{}
			}
			kids[ino][k[9:]], _ = binary.Uvarint([]byte(v[1:]))
		case 4:
			if xs[ino] == nil {
				xs[ino] = map[string]string{}
			}
			if v[0] != 1 {
				t.Fatalf("reference reader: attribute row %q", v)
			}
			xs[ino][k[9:]] = v[1:]
		}
	}
	out := df197Meta{}
	var walk func(at string, ino uint64)
	walk = func(at string, ino uint64) {
		if out[at] = df197Line(dev[ino], xs[ino]); typ[ino] == 3 && !links {
			out[at] = "0"
		}
		for name, k := range kids[ino] {
			walk(strings.TrimPrefix(at+"/"+name, "/"), k)
		}
	}
	walk("", 1)
	return out
}

func (a df197Meta) same(t testing.TB, what string, b df197Meta) {
	t.Helper()
	for p, x := range a {
		if b[p] != x {
			t.Fatalf("%s: %q: %.300s, want %.300s", what, p, b[p], x)
		}
	}
	if len(a) != len(b) {
		t.Fatalf("%s: %d paths, want %d", what, len(b), len(a))
	}
}

func df197ACL(mask uint16) []byte {
	b := binary.LittleEndian.AppendUint32(nil, 2)
	for _, e := range [][3]uint32{{1, 6, 0xffffffff}, {2, 6, 1234}, {4, 4, 0xffffffff}, {0x10, uint32(mask), 0xffffffff}, {0x20, 0, 0xffffffff}} {
		b = binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(b, uint16(e[0])), uint16(e[1])), e[2])
	}
	return b
}

// df197Privileged says whether this process may make devices and set every kind of attribute here.
func df197Privileged(t *testing.T) bool {
	dir := t.TempDir()
	f := filepath.Join(dir, "f")
	mustOK(t, os.WriteFile(f, nil, 0o644))
	if err := errors.Join(syscall.Setxattr(f, "user.a", nil, 0), syscall.Setxattr(f, "trusted.a", nil, 0), syscall.Setxattr(f, "system.posix_acl_access", df197ACL(4), 0),
		syscall.Setxattr(f, "security.capability", df197Cap, 0), syscall.Mknod(filepath.Join(dir, "c"), syscall.S_IFCHR|0o600, 1<<8|3)); err != nil {
		t.Logf("NOT TESTED: this needs a privilege or a file system with attributes: %v", err)
		return false
	}
	return true
}

var df197Cap = []byte{1, 0, 0, 2, 0, 32, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}

// df197Special fills a directory with every kind of special file and attribute.
func df197Special(t *testing.T, dir string, rng *rand.Rand) {
	t.Helper()
	at := func(p string) string { return filepath.Join(dir, p) }
	mustOK(t, os.MkdirAll(at("dev/pts"), 0o755))
	mustOK(t, os.WriteFile(at("ping"), df150Bytes(rng, 50_000), 0o755))
	mustOK(t, os.WriteFile(at("note"), []byte("small"), 0o440))
	mustOK(t, os.Link(at("note"), at("dev/note2")))
	mustOK(t, os.Truncate(at("ping"), 400_000)) // with a hole: tar writes it in another way
	mustOK(t, os.Symlink("ping", at("link")))
	mustOK(t, syscall.Mknod(at("dev/null"), syscall.S_IFCHR|0o666, 1<<8|3))
	mustOK(t, syscall.Mknod(at("dev/loop300"), syscall.S_IFBLK|0o660, 7<<8|300&0xff|(300&^0xff)<<12))
	mustOK(t, syscall.Mknod(at("whiteout"), syscall.S_IFCHR, 0))
	mustOK(t, syscall.Mkfifo(at("pipe"), 0o622))
	mustOK(t, os.Link(at("pipe"), at("dev/pipe2")))
	mustOK(t, syscall.Mknod(at("sock"), syscall.S_IFSOCK|0o755, 0))
	for _, x := range []struct {
		path, name string
		value      []byte
	}{
		{"ping", "security.capability", df197Cap}, {"ping", "user.mime", []byte("a=b\nc\x00d")}, {"note", "user.empty", nil}, {"note", "user.long", df150Bytes(rng, 3000)},
		{"note", "system.posix_acl_access", df197ACL(4)}, {"dev", "system.posix_acl_default", df197ACL(6)}, {"dev", "trusted.overlay.opaque", []byte("y")},
		{"", "user.top", []byte("root")}, {"pipe", "trusted.p", []byte{0}},
	} {
		mustOK(t, syscall.Setxattr(at(x.path), x.name, x.value, 0))
	}
	mustOK(t, os.Chtimes(at("whiteout"), time.Unix(5, 6), time.Unix(5, 6)))
	mustOK(t, os.Chtimes(at("ping"), time.Unix(-7, 250), time.Unix(-7, 250)))
}

func df197States(t *testing.T, s *Store, id string, gen uint64, dir string) {
	t.Helper()
	want := df150Host(t, dir)
	got := df150Decode(t, s, id, gen, map[[32]byte]int{}, map[[32]byte]bool{}).state()
	for _, m := range []df150State{want, got} { // a special file's links are counted by neither helper
		for p, e := range m {
			if e.typ != 0 && e.typ != fs.ModeDir && e.typ != fs.ModeSymlink {
				e.first, e.nlink = "", 0
				m[p] = e
			}
		}
	}
	if d := want.diff(got); d != "" {
		t.Fatalf("generation %d:\n%s", gen, d)
	}
	df197HostMeta(t, dir).same(t, fmt.Sprint("generation ", gen), df197TreeMeta(t, s, id, gen, false))
	df197Attrs(t, s, id, gen, dir)
	r, err := s.FileTreeOpenReader(id, gen)
	mustOK(t, err)
	mustOK(t, errors.Join(r.Check(), r.Close()))
}

// TestDF197Meta: special files and extended attributes of a host directory are in the tree, by both ways of syncing, change
// with the host, and come back in every form a tree leaves the store in.
func TestDF197Meta(t *testing.T) {
	if !df197Privileged(t) {
		return
	}
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	rng := rand.New(rand.NewPCG(197, 60))
	dir := filepath.Join(t.TempDir(), "src")
	mustOK(t, os.Mkdir(dir, 0o755))
	at := func(p string) string { return filepath.Join(dir, p) }
	mustOK(t, os.WriteFile(at("ping"), nil, 0o755))
	twin := df150New(t, s)
	cfg := treeSyncConfig{Peer: c, Dir: dir, Workers: 2, Cache: t.TempDir()}
	digest := func(id string, gen uint64) [32]byte {
		t.Helper()
		r, err := s.FileTreeOpenReader(id, gen)
		mustOK(t, err)
		defer r.Close()
		sum, err := r.Digest()
		mustOK(t, err)
		return sum
	}
	version := func(id string, gen uint64) uint16 {
		t.Helper()
		r, err := s.FileTreeRootAt(id, gen)
		mustOK(t, err)
		return binary.LittleEndian.Uint16(r.raw[8:])
	}
	gen := uint64(0)
	sync := func() TreeSyncResult {
		t.Helper()
		res := df197Sync(t, cfg)
		r := df197Root(t, res.Root)
		gen, cfg.Tree = r.Generation, r.Tree
		df197States(t, s, cfg.Tree, gen, dir)
		if again := df197Sync(t, cfg); again.Status != "unchanged" {
			t.Fatalf("again: %+v", again)
		}
		before := twin.Head().Gen
		if _, err := twin.SyncDir(dir, "", FileTreeSyncOptions{}); err != nil {
			t.Fatal(err)
		}
		off := df150Commit(t, twin)
		if digest(off.Tree, off.Gen) != digest(cfg.Tree, gen) {
			t.Fatal("offline and online differ")
		}
		if again, err := twin.SyncDir(dir, "", FileTreeSyncOptions{}); err != nil || again.Xattrs+again.Attrs+again.Created+again.Updated != 0 || twin.dirty() || before >= off.Gen {
			t.Fatalf("offline again: %+v %v", again, err)
		}
		return res
	}
	sync()
	if version(cfg.Tree, 1) != 1 || slices.Contains(s.format.Features, ftMetaFeature) {
		t.Fatal("an ordinary tree needs a newer reader")
	}
	df197Special(t, dir, rng)
	res := sync()
	if version(cfg.Tree, 2) != 3 || !slices.Contains(s.format.Features, ftMetaFeature) || res.Sync.Xattrs != 10 { // names of one special file or link become files of their own
		t.Fatalf("%+v", res)
	}
	full := gen

	// Changes that no other attribute shows, and types that change.
	mustOK(t, syscall.Setxattr(at("ping"), "user.mime", []byte("other"), 0))
	mustOK(t, syscall.Removexattr(at("note"), "user.empty"))
	mustOK(t, syscall.Setxattr(at("note"), "user.b", []byte("between"), 0))
	if res = sync(); res.Sync.Xattrs != 3 || res.Sync.BytesRead != 0 || res.Sync.Attrs != 0 {
		t.Fatalf("%+v", res.Sync)
	}
	for _, p := range []string{"dev/null", "whiteout", "pipe", "sock"} {
		mustOK(t, os.Remove(at(p)))
	}
	mustOK(t, syscall.Mknod(at("dev/null"), syscall.S_IFCHR|0o666, 1<<8|5)) // only the number
	mustOK(t, os.WriteFile(at("whiteout"), []byte("file"), 0o600))
	mustOK(t, syscall.Mknod(at("pipe"), syscall.S_IFSOCK|0o600, 0))
	mustOK(t, os.Mkdir(at("sock"), 0o700))
	sync()
	cfg.Opt = FileTreeSyncOptions{SkipSpecial: true, NoXattrs: true}
	mustOK(t, syscall.Setxattr(at("ping"), "user.unseen", nil, 0))
	if res = df197Sync(t, cfg); len(res.Sync.Skipped) != 4 || res.Sync.Xattrs != 0 {
		t.Fatalf("%+v", res.Sync)
	}
	cfg.Opt = FileTreeSyncOptions{}
	sync()

	// Out again: a directory, twice from the server, a tar stream unpacked by tar, an archive read by its own reader, a bundle and a transfer.
	src := filepath.Join(t.TempDir(), "full")
	rd, err := s.FileTreeOpenReader(cfg.Tree, full)
	mustOK(t, err)
	r, err := rd.Export("", src, true)
	mustOK(t, err)
	if r.Special != 6 || r.LeftOut != 0 {
		t.Fatalf("%+v", r)
	}
	df197States(t, s, cfg.Tree, full, src)
	owned := df197HostMeta(t, src)
	plain := filepath.Join(t.TempDir(), "plain")
	r, err = rd.Export("", plain, false)
	mustOK(t, err)
	if r.Special != 3 || r.LeftOut != 3+4 { // three devices; capability, opaque and trusted.p twice
		t.Fatalf("%+v", r)
	}
	got := df197HostMeta(t, plain)
	if got["ping"] != df197Line(0, map[string]string{"user.mime": "a=b\nc\x00d"}) || got["dev"] != df197Line(0, map[string]string{"system.posix_acl_default": string(df197ACL(6))}) {
		t.Fatalf("%q", got)
	}
	out := filepath.Join(t.TempDir(), "out")
	for _, g := range []uint64{gen, full} { // the second changes what the first left, attributes of files it keeps too
		var b bytes.Buffer
		mustOK(t, treeClient{c}.command("export", []string{cfg.Tree}, treeArgs{gen: g, out: out, owner: true, far: treeRemote{workers: 2, update: true, remove: true}}, nil, &b))
		df197HostMeta(t, out).same(t, "restore", df197TreeMeta(t, s, cfg.Tree, g, false))
	}
	if tool, err := exec.LookPath("tar"); err == nil {
		file, to := filepath.Join(t.TempDir(), "t.tar"), t.TempDir()
		f, err := os.Create(file)
		mustOK(t, err)
		r, err := rd.Tar("", f)
		mustOK(t, errors.Join(err, f.Close()))
		if r.Special != 5 || r.LeftOut != 1 {
			t.Fatalf("%+v", r)
		}
		if b, err := exec.Command(tool, "--numeric-owner", "--xattrs", "--xattrs-include=*", "-xpf", file, "-C", to).CombinedOutput(); err != nil {
			t.Fatalf("tar: %v\n%s", err, b)
		}
		want := maps.Clone(owned)
		delete(want, "sock")
		want.same(t, "tar", df197HostMeta(t, to))
		if fi, err := os.Stat(filepath.Join(to, "ping")); err != nil || !fi.ModTime().Equal(time.Unix(-7, 250)) { // a sparse member
			t.Fatal(fi.ModTime(), err)
		}
	}
	mustOK(t, rd.Close())
	if py, err := exec.LookPath("python3"); err == nil {
		file, to := filepath.Join(t.TempDir(), "a.tar"), filepath.Join(t.TempDir(), "py")
		f, err := os.Create(file)
		mustOK(t, err)
		mustOK(t, errors.Join(s.exportArchive(url.Values{"tree": {cfg.Tree + "@all"}}, f, func() {}), f.Close()))
		reader := filepath.Join(t.TempDir(), "reader.py")
		mustOK(t, os.WriteFile(reader, []byte(archiveReader), 0o644))
		if b, err := exec.Command(py, "-I", "-B", reader, "extract", file, "-r", fmt.Sprintf("%s@%d", cfg.Tree, full), "-o", to).CombinedOutput(); err != nil || len(b) > 0 {
			t.Fatalf("%v\n%s", err, b)
		}
		owned.same(t, "the archive's reader", df197HostMeta(t, to))
		dst := filepath.Join(t.TempDir(), "store")
		if _, err := importArchiveFiles(dst, []string{file}, nil); err != nil {
			t.Fatal(err)
		}
		d, err := OpenStore(dst)
		mustOK(t, err)
		df197States(t, d, cfg.Tree, gen, dir)
		mustOK(t, d.Close())
	}
	b, _ := OpenStore(t.TempDir())
	defer b.Close()
	if _, err := transferRoot(rootTransferConfig{Source: c, Dest: df145Serve(t, b), Kind: fileTreeKind, ID: cfg.Tree, Workers: 2}); err != nil {
		t.Fatal(err)
	}
	df197States(t, b, cfg.Tree, gen, dir)
	if !slices.Contains(b.format.Features, ftMetaFeature) {
		t.Fatal("the receiving store does not say what it holds")
	}
	var bundle bytes.Buffer
	_, err = s.FileTreeBundleExport(cfg.Tree, full, 0, &bundle)
	mustOK(t, err)
	e, _ := OpenStore(t.TempDir())
	defer e.Close()
	_, err = e.FileTreeBundleImport(&bundle, false)
	mustOK(t, err)
	df197TreeMeta(t, s, cfg.Tree, full, true).same(t, "bundle", df197TreeMeta(t, e, cfg.Tree, full, true))
	// Other views show files only.
	rd, err = s.FileTreeOpenReader(cfg.Tree, full)
	mustOK(t, err)
	defer rd.Close()
	page, _, err := rd.listKeys("", "", "", 1000, false)
	mustOK(t, err)
	if len(page.contents) != 3 {
		t.Fatalf("%d keys", len(page.contents))
	}
	if _, err := rd.Open("pipe"); !errors.Is(err, syscall.ENXIO) {
		t.Fatal(err)
	}
	rep, err := s.Verify(true)
	mustOK(t, err)
	if len(rep.Issues) != 0 {
		t.Fatalf("%+v", rep.Issues)
	}
}

// TestDF197Links: attributes of symbolic links, which need a privilege.
func TestDF197Links(t *testing.T) {
	if !df197Privileged(t) {
		return
	}
	s := OpenStoreT(t, t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "l")
	mustOK(t, os.Symlink("nowhere", p))
	mustOK(t, setHostXattr(p, true, "trusted.mark", []byte("on the link"), false))
	w := df150New(t, s)
	_, err := w.SyncDir(dir, "", FileTreeSyncOptions{})
	mustOK(t, err)
	r := df150Commit(t, w)
	if m := df197TreeMeta(t, s, r.Tree, 1, true); m["l"] != df197Line(0, map[string]string{"trusted.mark": "on the link"}) {
		t.Fatalf("%q", m)
	}
	rd, err := s.FileTreeOpenReader(r.Tree, 1)
	mustOK(t, err)
	defer rd.Close()
	out := filepath.Join(t.TempDir(), "o")
	_, err = rd.Export("", out, true)
	mustOK(t, err)
	if xs, err := hostXattrs(filepath.Join(out, "l"), true); err != nil || len(xs) != 1 || string(xs[0].Value) != "on the link" {
		t.Fatal(xs, err)
	}
}

// TestDF197MetaModel: random changes of attributes and special files against a model, through clones, links, renames, removals,
// open handles of removed files, commits and folds.
func TestDF197MetaModel(t *testing.T) {
	df150Small(t, 2500, 1<<20, 15_000)
	s := OpenStoreT(t, t.TempDir())
	w := df150New(t, s)
	rng := rand.New(rand.NewPCG(197, 70))
	type inode struct {
		typ uint8
		dev uint64
		xs  map[string]string
	}
	model, names := map[string]*inode{}, []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	type lost struct {
		h *FileTreeFile
		n *inode
	}
	var open []lost
	path := func() string { return names[rng.IntN(len(names))] }
	for i := range 3000 {
		p, q := path(), path()
		n, xname := model[p], fmt.Sprint("user.", rng.IntN(6))
		ok := func(err error, want bool) {
			t.Helper()
			if (err == nil) != want {
				t.Fatalf("step %d, %s %s: %v", i, p, q, err)
			}
		}
		switch rng.IntN(9) {
		case 0:
			k := uint8(1 + rng.IntN(7))
			switch dev := uint64(0); k {
			case ftFile:
				h, err := w.OpenFile(p, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644)
				if ok(err, n == nil); err == nil {
					model[p] = &inode{typ: k, xs: map[string]string{}}
					if rng.IntN(3) == 0 {
						open = append(open, lost{h, model[p]})
					} else {
						h.Close()
					}
				}
			case ftDir, ftLink:
			default:
				if k <= ftBlock {
					dev = uint64(rng.Uint32())
				}
				if err := w.Mknod(p, ftTypes[k].mode, 0o600, dev); err == nil || n != nil {
					if ok(err, n == nil); err == nil {
						model[p] = &inode{k, dev, map[string]string{}}
					}
				} else {
					t.Fatal(err)
				}
			}
		case 1, 2, 3:
			v := df150Bytes(rng, []int{0, 1, 40, 3000}[rng.IntN(4)])
			if ok(w.SetXattr(p, xname, v), n != nil); n != nil {
				n.xs[xname] = string(v)
			}
		case 4:
			_, have := "", false
			if n != nil {
				_, have = n.xs[xname]
				delete(n.xs, xname)
			}
			ok(w.RemoveXattr(p, xname), have)
		case 5:
			if ok(w.Remove(p), n != nil); n != nil {
				delete(model, p)
			}
		case 6:
			if ok(w.Rename(p, q), n != nil); n != nil && model[q] != n { // two names of one file stay
				model[q] = n
				delete(model, p)
			}
		case 7:
			if err := w.Link(p, q); err == nil {
				ok(err, n != nil && model[q] == nil)
				model[q] = n
			}
		case 8:
			if err := w.Clone(p, q); err == nil {
				ok(err, n != nil && n.typ == ftFile && model[q] == nil)
				model[q] = &inode{n.typ, 0, maps.Clone(n.xs)}
			}
		}
		for k := range open { // attributes stay with a file as long as it is open
			xs, err := w.meant(open[k].h.f.ino).xattrs(open[k].h.f.ino)
			mustOK(t, err)
			got := map[string]string{}
			for _, x := range xs {
				got[x.Name] = string(x.Value)
			}
			if !maps.Equal(got, open[k].n.xs) {
				t.Fatalf("step %d: an open file has %d attributes, want %d", i, len(got), len(open[k].n.xs))
			}
		}
		if len(open) > 5 {
			mustOK(t, open[0].h.Close())
			open = open[1:]
		}
		if i%60 == 59 {
			r := df150Commit(t, w)
			want := df197Meta{"": "0"}
			for p, n := range model {
				want[p] = df197Line(n.dev, n.xs)
			}
			want.same(t, fmt.Sprint("step ", i), df197TreeMeta(t, s, r.Tree, r.Gen, true))
			rd, err := s.FileTreeOpenReader(r.Tree, r.Gen)
			mustOK(t, err)
			mustOK(t, errors.Join(rd.Check(), rd.Close()))
		}
	}
	for _, err := range []error{w.SetXattr("", "", nil), w.SetXattr("", strings.Repeat("n", 256), nil), w.SetXattr("", "a\x00b", nil), w.SetXattr("", "user.x", make([]byte, ftMaxXattr+1)),
		w.SetXattr("none", "user.x", nil), w.RemoveXattr("", "user.none"), w.Mknod("x", 0, 0, 0), w.Mknod("x", fs.ModeDir, 0, 0), w.Mknod("x", fs.ModeNamedPipe, 0, 5), w.Mknod("x", fs.ModeDevice, 0, 1<<32)} {
		if err == nil {
			t.Fatal("taken")
		}
	}
	mustOK(t, w.usable())
	mustOK(t, w.SetXattr("", "user.x", make([]byte, ftMaxXattr))) // the longest
	r := df150Commit(t, w)
	if m := df197TreeMeta(t, s, r.Tree, r.Gen, true); len(m[""]) < 2*ftMaxXattr {
		t.Fatal(len(m[""]))
	}
}

// TestDF197Kernel: attributes and special files through a real mount, and what the kernel is told where a tree has none.
func TestDF197Kernel(t *testing.T) { df161InNamespace(t, "xattrs") }

func df197Kernel(t *testing.T) {
	s, dir := OpenStoreT(t, t.TempDir()), t.TempDir()
	r, err := s.FileTreeCreate()
	mustOK(t, err)
	get := func(p, name string) string {
		b := make([]byte, 5000)
		n, err := syscall.Getxattr(filepath.Join(dir, p), name, b)
		if err != nil {
			return err.Error()
		}
		return string(b[:n])
	}
	at := func(p string) string { return filepath.Join(dir, p) }
	m := df161Mounted(t, s, "tree:"+r.Tree, dir, MountOptions{Writable: true})
	mustOK(t, os.WriteFile(at("f"), []byte("x"), 0o644))
	if err := syscall.Setxattr(at("f"), "user.a", nil, 0); !errors.Is(err, syscall.EOPNOTSUPP) {
		t.Fatal(err)
	}
	mustOK(t, errors.Join(m.Shutdown(), m.Wait()))
	if r, err := s.FileTreeRootAt(r.Tree, 0); err != nil || r.meta {
		t.Fatal(r, err)
	}
	m = df161Mounted(t, s, "tree:"+r.Tree, dir, MountOptions{Writable: true, Xattrs: true})
	long := strings.Repeat("v", 4000)
	mustOK(t, syscall.Setxattr(at("f"), "user.a", []byte("1"), 1))
	if err := syscall.Setxattr(at("f"), "user.a", nil, 1); err != syscall.EEXIST {
		t.Fatal(err)
	}
	if err := syscall.Setxattr(at("f"), "user.b", nil, 2); err != syscall.ENODATA {
		t.Fatal(err)
	}
	mustOK(t, syscall.Setxattr(at("f"), "user.long", []byte(long), 0))
	mustOK(t, syscall.Setxattr(at("f"), "user.gone", nil, 0))
	mustOK(t, syscall.Removexattr(at("f"), "user.gone"))
	if err := syscall.Setxattr(at("f"), "system.posix_acl_access", df197ACL(4), 0); !errors.Is(err, syscall.EOPNOTSUPP) {
		t.Fatal(err)
	}
	mustOK(t, syscall.Mkfifo(at("p"), 0o644))
	if b, err := os.ReadFile(at("f")); err != nil || string(b) != "x" {
		t.Fatal(b, err)
	}
	mustOK(t, errors.Join(m.Shutdown(), m.Wait()))
	want := df197Meta{"": "0", "p": "0", "f": df197Line(0, map[string]string{"user.a": "1", "user.long": long})}
	head, err := s.FileTreeRootAt(r.Tree, 0)
	mustOK(t, err)
	want.same(t, "after the mount", df197TreeMeta(t, s, r.Tree, head.Gen, true))
	w, err := s.FileTreeOpen(r.Tree, 0) // an ACL gets in by a sync, and is not shown
	mustOK(t, err)
	mustOK(t, w.SetXattr("f", "system.posix_acl_access", df197ACL(4)))
	df150Commit(t, w)
	mustOK(t, w.Close())
	for _, opt := range []MountOptions{{}, {Writable: true}} { // the tree has some now: no option is needed
		if opt.Writable {
			m = df161Mounted(t, s, "tree:"+r.Tree, dir, opt)
		} else if m, err = s.Mount("tree:"+r.Tree, dir, opt); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, 200)
		n, err := syscall.Listxattr(at("f"), b)
		if err != nil || string(b[:n]) != "user.a\x00user.long\x00" || get("f", "user.a") != "1" || get("f", "user.long") != long || get("f", "user.none") != syscall.ENODATA.Error() {
			t.Fatalf("%q %v %q", b[:max(n, 0)], err, get("f", "user.a"))
		}
		if _, err := syscall.Getxattr(at("f"), "user.long", b); err != syscall.ERANGE {
			t.Fatal(err)
		}
		if fi, err := os.Lstat(at("p")); err != nil || fi.Mode() != fs.ModeNamedPipe|0o644 {
			t.Fatal(fi, err)
		}
		if err := syscall.Setxattr(at("f"), "user.a", []byte("1"), 0); (err == nil) != opt.Writable {
			t.Fatal(err)
		}
		mustOK(t, errors.Join(m.Shutdown(), m.Wait()))
	}
}

// TestDF197MetaRoots: a root that says less than its rows hold, or more than a reader knows, is refused.
func TestDF197MetaRoots(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	w := df150New(t, s)
	mustOK(t, w.SetXattr("", "user.a", []byte("b")))
	r := df150Commit(t, w)
	low := *r
	low.meta = false
	low.seal()
	rd := &FileTreeReader{root: &low, st: ftState{s: s}}
	var err error
	rd.st.view, err = s.ftOpenView(&low)
	mustOK(t, err)
	if err := rd.Check(); !errors.Is(err, errFileTreeNode) {
		t.Fatal(err)
	}
	for i, v := range map[int]byte{8: 4, 10: 2, 11: 1} {
		b := bytes.Clone(r.raw)
		b[i] = v
		binary.LittleEndian.PutUint32(b[len(b)-4:], crc32.Checksum(b[:len(b)-4], castagnoliTable))
		if _, err := parseFileTreeRoot(b); !errors.Is(err, errFileTreeRoot) {
			t.Fatalf("byte %d: %v", i, err)
		}
	}
	weave := *r
	weave.woven = true
	weave.seal()
	if x, err := parseFileTreeRoot(weave.raw); err != nil || !x.woven || !x.meta {
		t.Fatal(x, err)
	}
	for k, v := range map[string]string{ftXattrKey(1, "") + "": "\x01", ftXattrKey(1, "a"): "", ftXattrKey(1, "b"): "\x02x", ftXattrKey(1, "c\x00"): "\x01", ftXattrKey(1, "d"): "\x01" + strings.Repeat("x", ftMaxXattr+1)} {
		if ftCheckRow(k, []byte(v)) == nil {
			t.Fatalf("%q", k)
		}
	}
	for _, in := range []ftInode{{typ: 8, nlink: 1}, {typ: ftFifo, nlink: 1, parent: 1}, {typ: ftChar, nlink: 1, parent: 1 << 32}, {typ: ftSock, nlink: 1, size: 1}, {typ: ftBlock, nlink: 1, target: "x"}} {
		if _, err := ftDecodeInode(in.encode()); err == nil {
			t.Fatalf("%+v", in)
		}
	}
	var out bytes.Buffer
	mustOK(t, s.treeCommand("xattrs", []string{r.Tree, ""}, treeArgs{}, nil, &out))
	var x FileTreeXattr
	if json.Unmarshal(out.Bytes(), &x); x.Name != "user.a" || string(x.Value) != "b" {
		t.Fatal(out.String())
	}
}
