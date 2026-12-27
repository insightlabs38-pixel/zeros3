package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// df161Exact is df150Exact for a tree's head.
func df161Exact(t testing.TB, s *Store, tree string, want df150State) {
	t.Helper()
	r, err := s.FileTreeRootAt(tree, 0)
	if err != nil {
		t.Fatal(err)
	}
	df150Exact(t, s, tree, r.Gen, want)
}

// ---- a kernel in name only: requests given to the adapter without a device --------

type df161Kernel struct {
	t testing.TB
	m *Mount
}

func df161Mount(t testing.TB, s *Store, source string, opt MountOptions) df161Kernel {
	t.Helper()
	m, err := s.newMount(source, opt)
	if err != nil {
		t.Fatal(err)
	}
	m.stores = make(chan struct{}, 1)
	return df161Kernel{t, m}
}

// ask sends the fields (uint32, uint64, string: zero-terminated, []byte: as they are) and returns the answer's body.
func (k df161Kernel) ask(op uint32, node uint64, fields ...any) ([]byte, error) {
	var b []byte
	for _, f := range fields {
		switch x := f.(type) {
		case string:
			b = append(append(b, x...), 0)
		case int:
			b = binary.NativeEndian.AppendUint64(b, uint64(x))
		default:
			b, _ = binary.Append(b, binary.NativeEndian, x)
		}
	}
	buf := make([]byte, fuseMaxIO+4096)
	copy(buf[fuseInHeader:], b)
	out, err := k.m.answer(&fuseReq{op: op, node: node, uid: 7, gid: 8, b: buf[fuseInHeader : fuseInHeader+len(b)], buf: buf})
	if err != nil {
		return nil, mountErrno(err)
	}
	if out == nil {
		return nil, nil
	}
	return out[fuseOutHeader:], nil
}

func (k df161Kernel) must(op uint32, node uint64, fields ...any) []byte {
	k.t.Helper()
	b, err := k.ask(op, node, fields...)
	if err != nil {
		k.t.Fatalf("request %d on %d: %v", op, node, err)
	}
	return b
}

func (k df161Kernel) refused(want syscall.Errno, op uint32, node uint64, fields ...any) {
	k.t.Helper()
	if _, err := k.ask(op, node, fields...); err != want {
		k.t.Fatalf("request %d on %d: %v, want %v", op, node, err, want)
	}
}

func df161U64(b []byte, at int) uint64 { return binary.NativeEndian.Uint64(b[at:]) }

// list reads a directory from pos in answers of size bytes and returns names, inodes and positions; take > 0 uses
// only that many entries of each answer, as the kernel does when the caller's buffer is full.
func (k df161Kernel) list(dir, fh uint64, pos uint64, size, take, limit int) (names []string, inos, next []uint64) {
	k.t.Helper()
	for {
		b := k.must(fuseReaddir, dir, fh, pos, uint32(size), uint32(0), uint64(0), uint32(0), uint32(0))
		if len(b) > size {
			k.t.Fatal("an answer longer than asked for")
		}
		if len(b) == 0 {
			return names, inos, next
		}
		for n := 0; len(b) > 0 && (take == 0 || n < take); n++ {
			l := int(binary.NativeEndian.Uint32(b[16:]))
			inos, next, names = append(inos, df161U64(b, 0)), append(next, df161U64(b, 8)), append(names, string(b[24:24+l]))
			pos = next[len(next)-1]
			if b = b[24+(l+7)&^7:]; len(names) == limit {
				return names, inos, next
			}
		}
	}
}

// TestDF161Directories: positions stay good while entries are removed and added around them, whatever part of an
// answer the kernel used; on a pinned directory a position of one handle is good in another.
func TestDF161Directories(t *testing.T) {
	df150Small(t, 2000, 128<<10, 4000)
	s := OpenStoreT(t, t.TempDir())
	w := df150New(t, s)
	want := []string{".", ".."}
	mustOK(t, w.Mkdir("d", 0o755))
	for i := range 300 {
		n := fmt.Sprintf("%03d%s", i, strings.Repeat("x", i%60))
		df150Put(t, w, "d/"+n, nil)
		want = append(want, n)
	}
	r := df150Commit(t, w)
	mustOK(t, w.Close())
	k := df161Mount(t, s, "tree:"+r.Tree, MountOptions{Writable: true})
	d := df161U64(k.must(fuseLookup, 1, "d"), 0)
	open := func(k df161Kernel) uint64 { return df161U64(k.must(fuseOpendir, d, uint32(0), uint32(0)), 0) }
	for _, take := range []int{0, 1, 7} {
		if got, inos, _ := k.list(d, open(k), 0, 512, take, 0); !slices.Equal(got, want) || inos[0] != d || inos[1] != 1 {
			t.Fatalf("take %d: %d names, inodes %v", take, len(got), inos[:2])
		}
	}
	// rm -r: every name read is removed at once, and new ones appear before and after.
	fh := open(k)
	var seen []string
	for pos := uint64(0); ; {
		got, _, next := k.list(d, fh, pos, 512, 5, 5)
		if len(got) == 0 {
			break
		}
		for _, n := range got {
			if seen = append(seen, n); n[0] != '.' {
				k.must(fuseUnlink, d, n)
			}
		}
		if len(seen) == 100 {
			k.must(fuseMknod, d, uint32(0o644), uint32(0), uint32(0), uint32(0), "000")
			k.must(fuseMknod, d, uint32(0o644), uint32(0), uint32(0), uint32(0), "zzz")
		}
		pos = next[len(next)-1]
	}
	if !slices.Equal(seen, append(slices.Clone(want), "zzz")) {
		t.Fatalf("%d names seen while they were removed, want %d", len(seen), len(want)+1)
	}
	if got, _, _ := k.list(d, fh, 0, 4096, 0, 0); !slices.Equal(got, []string{".", "..", "000"}) {
		t.Fatalf("after a rewind: %v", got)
	}
	k.refused(syscall.ENOTEMPTY, fuseRmdir, 1, "d")
	k.must(fuseUnlink, d, "000")
	k.must(fuseRmdir, 1, "d")
	if got, _, _ := k.list(d, fh, 0, 4096, 0, 0); !slices.Equal(got, []string{".", ".."}) {
		t.Fatalf("a removed directory lists %v", got)
	}
	mustOK(t, k.m.fs.close())

	k = df161Mount(t, s, "tree:"+r.Tree+"@"+fmt.Sprint(r.Gen), MountOptions{})
	d = df161U64(k.must(fuseLookup, 1, "d"), 0)
	_, _, next := k.list(d, open(k), 0, 512, 0, 0)
	for _, i := range []int{0, 1, 2, 57, 200, 301} {
		if got, _, _ := k.list(d, open(k), next[i], 512, 0, 0); !slices.Equal(got, want[i+1:]) {
			t.Fatalf("from position %d of another handle: %d names, want %d", i, len(got), len(want)-i-1)
		}
	}
	mustOK(t, k.m.fs.close())
}

// TestDF161Refusals: what a kernel may still hold after it is gone, what is not supported, and requests that are too
// short are answered with their error, and none of them stops the writer or changes the tree.
func TestDF161Refusals(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	w := df150New(t, s)
	mustOK(t, w.Mkdir("d", 0o755))
	df150Put(t, w, "f", []byte("bytes"))
	mustOK(t, w.Symlink("f", "l"))
	r := df150Commit(t, w)
	mustOK(t, w.Close())
	id := "tree:" + r.Tree
	k := df161Mount(t, s, id, MountOptions{Writable: true})
	ino := func(n string) uint64 { return df161U64(k.must(fuseLookup, 1, n), 0) }
	if ino("none") != 0 {
		t.Fatal("a missing name has a node")
	}
	d, f, l := ino("d"), ino("f"), ino("l")
	const gone = 4711
	mk := []any{uint32(0o644), uint32(0), uint32(0), uint32(0)}
	for _, c := range []struct {
		want syscall.Errno
		op   uint32
		node uint64
		args []any
	}{
		{syscall.ESTALE, fuseGetattr, gone, nil},
		{syscall.ESTALE, fuseOpen, gone, []any{uint32(0), uint32(0)}},
		{syscall.ESTALE, fuseMkdir, gone, []any{uint32(0o755), uint32(0), "x"}},
		{syscall.ESTALE, fuseSetattr, gone, []any{make([]byte, 88)}},
		{syscall.ESTALE, fuseUnlink, gone, []any{"x"}},
		{syscall.ESTALE, fuseLink, 1, []any{gone, "x"}},
		{syscall.ENOTDIR, fuseMknod, f, append(slices.Clone(mk), "x")},
		{syscall.EEXIST, fuseMknod, 1, append(slices.Clone(mk), "f")},
		{syscall.EPERM, fuseMknod, 1, []any{uint32(syscall.S_IFMT | 0o644), uint32(0), uint32(0), uint32(0), "p"}},
		{syscall.EPERM, fuseLink, 1, []any{int(d), "x"}},
		{syscall.ENOENT, fuseUnlink, 1, []any{"none"}},
		{syscall.EISDIR, fuseUnlink, 1, []any{"d"}},
		{syscall.ENOTDIR, fuseRmdir, 1, []any{"f"}},
		{syscall.EEXIST, fuseRename2, 1, []any{1, uint32(1), uint32(0), "f", "d"}},
		{syscall.EINVAL, fuseRename2, 1, []any{1, uint32(2), uint32(0), "f", "d"}},
		{syscall.ENAMETOOLONG, fuseMkdir, 1, []any{uint32(0o755), uint32(0), strings.Repeat("n", 256)}},
		{syscall.ENAMETOOLONG, fuseLookup, 1, []any{strings.Repeat("n", 256)}},
		{syscall.ENAMETOOLONG, fuseSymlink, 1, []any{"x", strings.Repeat("n", 4096)}},
		{syscall.EINVAL, fuseReadlink, f, nil},
		{syscall.EINVAL, fuseOpen, l, []any{uint32(0), uint32(0)}},
		{syscall.ENOTDIR, fuseOpendir, f, []any{uint32(0), uint32(0)}},
		{syscall.EBADF, fuseRead, f, []any{99, 0, uint32(4096), uint32(0), 0, uint32(0), uint32(0)}},
		{syscall.EBADF, fuseRelease, f, []any{99, uint32(0), uint32(0), 0}},
		{syscall.ENOSYS, fuseLseek, f, []any{0, 0, uint32(3), uint32(0)}},
		{syscall.ENOSYS, 21, f, []any{make([]byte, 40)}}, // SETXATTR
		{syscall.ENOTTY, fuseIoctl, f, []any{make([]byte, 40)}},
		{syscall.EIO, fuseWrite, f, []any{make([]byte, 39)}},
		{syscall.EIO, fuseRename, 1, []any{1, "only one"}},
		{syscall.EIO, fuseLookup, 1, []any{[]byte("no end")}},
	} {
		k.refused(c.want, c.op, c.node, c.args...)
	}
	// A file that lost its last name while open: no links, no new name, its bytes stay, and it goes with its handle.
	for n, owner := range map[uint64]uint32{1: uint32(os.Geteuid()), d: uint32(os.Geteuid()), f: uint32(os.Geteuid()), l: uint32(os.Geteuid()),
		df161U64(k.must(fuseMkdir, d, uint32(0o755), uint32(0), "x"), 0): 7} { // made by this process, and by a caller of the mount
		if b := k.must(fuseGetattr, n, make([]byte, 16)); binary.NativeEndian.Uint32(b[16+68:]) != owner {
			t.Fatalf("inode %d belongs to %d, want %d", n, binary.NativeEndian.Uint32(b[16+68:]), owner)
		}
	}
	k.must(fuseRmdir, d, "x")
	fh := df161U64(k.must(fuseOpen, f, uint32(os.O_RDWR), uint32(0)), 0)
	k.must(fuseUnlink, 1, "f")
	if b := k.must(fuseGetattr, f, make([]byte, 16)); binary.NativeEndian.Uint32(b[16+64:]) != 0 || df161U64(b, 24) != 5 {
		t.Fatalf("attributes of an unlinked file: %x", b)
	}
	k.refused(syscall.ENOENT, fuseLink, 1, int(f), "again")
	if b := k.must(fuseRead, f, fh, 1, uint32(4096), uint32(0), 0, uint32(0), uint32(0)); string(b) != "ytes" {
		t.Fatalf("read %q", b)
	}
	k.must(fuseRelease, f, fh, uint32(0), uint32(0), 0)
	k.refused(syscall.ESTALE, fuseGetattr, f, make([]byte, 16))
	k.must(fuseFsyncdir, 1, 0, uint32(0), uint32(0))
	mustOK(t, k.m.fs.close())
	df161Exact(t, s, r.Tree, df150State{"": {typ: fs.ModeDir, mode: 0o755}, "d": {typ: fs.ModeDir, mode: 0o755, first: "d"}, "l": {typ: fs.ModeSymlink, first: "l", target: "f"}})

	k = df161Mount(t, s, id, MountOptions{})
	k.refused(syscall.EROFS, fuseMkdir, 1, uint32(0o755), uint32(0), "x")
	k.refused(syscall.EROFS, fuseFsync, 1, make([]byte, 16))
	if err := s.FileTreeDeleteGeneration(r.Tree, r.Gen+1); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("deleting a mounted generation: %v", err)
	}
	mustOK(t, k.m.fs.close())
	for _, c := range []struct {
		source string
		opt    MountOptions
	}{{"volume:x", MountOptions{}}, {id + "@0", MountOptions{}}, {id + "@99", MountOptions{}}, {id + "@1", MountOptions{Writable: true}}, {"snapshot:x", MountOptions{}},
		{"snapshot:" + newUUIDv7(), MountOptions{Writable: true}}} {
		if _, err := s.newMount(c.source, c.opt); err == nil {
			t.Fatalf("%+v was accepted", c)
		}
	}
}

// TestDF161Hello settles the protocol with kernels of different ages over a socket that keeps message bounds.
func TestDF161Hello(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	r, err := s.FileTreeCreate()
	mustOK(t, err)
	all := uint32(1<<32 - 1)
	for _, c := range []struct {
		major, minor, flags uint32
		rw, ok              bool
	}{{7, 28, all, false, true}, {7, 45, all, true, true}, {7, 27, all, false, false}, {8, 0, all, false, false}, {7, 31, all &^ fuseWriteback, true, false},
		{7, 31, all &^ fuseNoOpen, false, true}} {
		k := df161Mount(t, s, "tree:"+r.Tree, MountOptions{Writable: c.rw})
		pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_SEQPACKET|syscall.SOCK_CLOEXEC, 0)
		mustOK(t, err)
		k.m.fd = pair[0]
		req := make(fuseOut, 0)
		req.u32(104, fuseInit)
		req.u64(5, 0)
		req.u32(0, 0, 0, 0, c.major, c.minor, 131072, c.flags)
		_, err = syscall.Write(pair[1], append(req, make([]byte, 104-len(req))...))
		mustOK(t, err)
		if err := k.m.hello(); (err == nil) != c.ok {
			t.Fatalf("%+v: %v", c, err)
		}
		b := make([]byte, 200)
		n, err := syscall.Read(pair[1], b)
		mustOK(t, err)
		u32 := func(at int) uint32 { return binary.NativeEndian.Uint32(b[at:]) }
		if int(u32(0)) != n || df161U64(b, 8) != 5 || (u32(4) == 0) != c.ok {
			t.Fatalf("%+v: answer % x", c, b[:n])
		}
		if c.ok {
			f := u32(16 + 12)
			if n != 80 || u32(16) != 7 || u32(20) != min(c.minor, 31) || f&^c.flags != 0 || (f&fuseWriteback != 0) != c.rw || u32(16+20) != 1<<20 ||
				binary.NativeEndian.Uint16(b[16+28:]) != 256 || k.m.noOpen != (c.flags&fuseNoOpen != 0) {
				t.Fatalf("%+v: answer % x", c, b[:n])
			}
		}
		syscall.Close(pair[0])
		syscall.Close(pair[1])
		mustOK(t, k.m.fs.close())
	}
}

// TestDF161CopyRange compares copies between and within files, holes, short, staged and unlinked files with byte
// arrays, and proves that a long copy stores no byte of data again.
func TestDF161CopyRange(t *testing.T) {
	df150Small(t, 4000, 512<<10, 8000)
	s := OpenStoreT(t, t.TempDir())
	w := df150New(t, s)
	rng := rand.New(rand.NewPCG(161, 1))
	const files = 3
	var h [files]*FileTreeFile
	var want [files][]byte
	for i := range h {
		h[i] = df150Open(t, w, fmt.Sprint("f", i))
	}
	grow := func(i int, end int64) {
		if n := end - int64(len(want[i])); n > 0 {
			want[i] = append(want[i], make([]byte, n)...)
		}
	}
	for step := range 700 {
		i, j := rng.IntN(files), rng.IntN(files)
		switch rng.IntN(7) {
		case 0:
			b, off := df150Bytes(rng, 1+rng.IntN(150_000)), rng.Int64N(300_000)
			_, err := h[i].WriteAt(b, off)
			mustOK(t, err)
			grow(i, off+int64(len(b)))
			copy(want[i][off:], b)
		case 1:
			n := rng.Int64N(400_000) >> rng.IntN(12)
			mustOK(t, h[i].Truncate(n))
			grow(i, n)
			want[i] = want[i][:n]
		case 2:
			if off := rng.Int64N(300_000); off < int64(len(want[i])) {
				n := rng.Int64N(60_000)
				mustOK(t, h[i].Punch(off, n))
				clear(want[i][off:min(off+n, int64(len(want[i])))])
			}
		case 3:
			df150Commit(t, w)
		case 4:
			if step > 600 && i == 2 {
				w.Remove("f2") // the copies go on with a file that has no name
			}
		default:
			soff, doff, n := rng.Int64N(300_000), rng.Int64N(300_000), rng.Int64N(200_000)
			var got int64
			err := h[j].with(true, "copy", func() (err error) { got, err = w.copyRange(h[j].f, h[i].f, doff, soff, n); return err })
			real := max(min(n, int64(len(want[i]))-soff), 0)
			if real > 0 && i == j && doff < soff+real && soff < doff+real {
				if err != syscall.EINVAL {
					t.Fatalf("overlapping ranges: %v", err)
				}
				continue
			}
			if err != nil || got != real {
				t.Fatalf("step %d: copied %d of %d: %v", step, got, real, err)
			}
			if real > 0 {
				b := slices.Clone(want[i][soff : soff+real])
				grow(j, doff+real)
				copy(want[j][doff:], b)
			}
		}
		for i := range h {
			got := make([]byte, len(want[i])+1)
			if n, err := h[i].ReadAt(got, 0); n != len(want[i]) || err != nil && err != io.EOF || !bytes.Equal(got[:n], want[i]) {
				t.Fatalf("step %d: file %d has %d bytes, want %d (%v)", step, i, n, len(want[i]), err)
			}
		}
	}
	big := df150Bytes(rng, 3<<20)
	df150Put(t, w, "big", big)
	df150Commit(t, w)
	src, dst := df150Open(t, w, "big"), df150Open(t, w, "copy")
	mustOK(t, dst.with(true, "copy", func() error { _, err := w.copyRange(dst.f, src.f, 4096, 100_000, 2<<20); return err }))
	r := df150Commit(t, w)
	if st := w.LastCommit(); st.DataBlocks != 0 {
		t.Fatalf("the copy stored %d chunks", st.DataBlocks)
	}
	dir := df150State{"": {typ: fs.ModeDir, mode: 0o755}, "big": {mode: 0o644, nlink: 1, first: "big", data: string(big)},
		"copy": {mode: 0o644, nlink: 1, first: "copy", data: string(make([]byte, 4096)) + string(big[100_000:100_000+2<<20])}}
	for i := range files {
		if i != 2 {
			dir[fmt.Sprint("f", i)] = df150Entry{mode: 0o644, nlink: 1, first: fmt.Sprint("f", i), data: string(want[i])}
		} else if _, err := w.Stat("f2"); err == nil {
			dir["f2"] = df150Entry{mode: 0o644, nlink: 1, first: "f2", data: string(want[2])}
		}
	}
	for _, x := range append(h[:], src, dst) {
		mustOK(t, x.Close())
	}
	df150Commit(t, w)
	df161Exact(t, s, r.Tree, dir)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// df161Tree reads everything below a node through requests, short reads in random order included.
func (k df161Kernel) tree(rng *rand.Rand) map[string]string {
	k.t.Helper()
	out := map[string]string{}
	var down func(at string, ino uint64)
	down = func(at string, ino uint64) {
		fh := df161U64(k.must(fuseOpendir, ino, uint32(0), uint32(0)), 0)
		names, inos, _ := k.list(ino, fh, 0, 4096, 0, 0)
		for i, n := range names[2:] {
			p := strings.TrimPrefix(at+"/"+n, "/")
			e := k.must(fuseLookup, ino, n)
			if df161U64(e, 0) != inos[i+2] {
				k.t.Fatalf("%q: inode %d in the listing, %d in the lookup", p, inos[i+2], df161U64(e, 0))
			}
			if binary.NativeEndian.Uint32(e[40+60:])&syscall.S_IFMT == syscall.S_IFDIR {
				out[p] = "/"
				down(p, inos[i+2])
				continue
			}
			size := int(df161U64(e, 40+8))
			b := make([]byte, size)
			step := 4096 << rng.IntN(9)
			offs := []int{}
			for off := 0; off < size; off += step {
				offs = append(offs, off)
			}
			for _, x := range rng.Perm(len(offs)) {
				copy(b[offs[x]:], k.must(fuseRead, inos[i+2], 0, offs[x], uint32(step), uint32(0), 0, uint32(0), uint32(0)))
			}
			out[p] = string(b)
		}
	}
	down("", 1)
	return out
}

// TestDF161Snapshot: a mounted snapshot is the directory that snapshot export writes, in both modes, whole and below
// a prefix, and cannot be deleted while it is mounted.
func TestDF161Snapshot(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(161, 2))
	objs := map[string]string{"plain": "1", "p/q/r": "deep", "p/q.x": "", "p/marker/": "", "p-q": "sorts between", "p/ü": "u", "big": string(df150Bytes(rng, 700_000))}
	bad := map[string]string{"p/q": "also a directory", "x//y": "2", "../up": "3"}
	put := func(m map[string]string) {
		for k, v := range m {
			_, err := s.PutObject("b", k, []byte(v), "", nil)
			mustOK(t, err)
		}
	}
	put(objs)
	clean := df140Snap(t, s, "b")
	put(bad)
	mixed := df140Snap(t, s, "b")
	if _, err := s.newMount("snapshot:"+mixed, MountOptions{}); !errors.Is(err, errSnapExportConflict) {
		t.Fatalf("keys that are no files: %v", err)
	}
	for _, c := range []struct {
		source  string
		id      string
		prefix  string
		catalog bool
	}{{"snapshot:" + clean, clean, "", false}, {"snapshot:" + clean + "/p", clean, "p", false}, {"snapshot:" + mixed, mixed, "", true}} {
		out := filepath.Join(t.TempDir(), "out")
		_, err := s.SnapshotExport(c.id, out, SnapshotExportOptions{Prefix: c.prefix, Catalog: c.catalog})
		mustOK(t, err)
		want := df151Tree(t, out)
		k := df161Mount(t, s, c.source, MountOptions{Catalog: c.catalog})
		got := k.tree(rng)
		if c.catalog {
			if !strings.Contains(got[".zeros3/catalog.json"], "x//y") {
				t.Fatal("no catalog")
			}
			want, got = df151NoCatalog(want), df151NoCatalog(got)
		} else {
			delete(want, ".zeros3")
			delete(want, ".zeros3/catalog.json")
		}
		df151Same(t, c.source, got, want)
		for p, v := range want { // times and modes too
			if v == "/" {
				continue
			}
			fi, err := os.Stat(filepath.Join(out, p))
			mustOK(t, err)
			ino := uint64(1)
			var e []byte
			for n := range strings.SplitSeq(p, "/") {
				e = k.must(fuseLookup, ino, n)
				ino = df161U64(e, 0)
			}
			if at := time.Unix(int64(df161U64(e, 40+32)), int64(binary.NativeEndian.Uint32(e[40+52:]))); !at.Equal(fi.ModTime()) || binary.NativeEndian.Uint32(e[40+60:])&0o7777 != uint32(fi.Mode().Perm()) {
				t.Fatalf("%s: time %v, the export's %v", p, at, fi.ModTime())
			}
		}
		if err := s.deleteSnapshot(c.id); !errors.Is(err, errSnapshotBusy) {
			t.Fatalf("deleting a mounted snapshot: %v", err)
		}
		mustOK(t, k.m.fs.close())
	}
	mustOK(t, s.deleteSnapshot(clean))
}

// TestDF161OwnGenerations: a writable mount removes what it committed on the way, but not the generation it began
// with, one that a reader holds, or anything with History.
func TestDF161OwnGenerations(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	r, err := s.FileTreeCreate()
	mustOK(t, err)
	for _, history := range []bool{false, true} {
		first, err := s.FileTreeRootAt(r.Tree, 0)
		mustOK(t, err)
		k := df161Mount(t, s, "tree:"+r.Tree, MountOptions{Writable: true, History: history})
		var held *FileTreeReader
		for i := range 6 {
			k.must(fuseMkdir, 1, uint32(0o755), uint32(0), fmt.Sprint(history, i))
			k.must(fuseFsyncdir, 1, make([]byte, 16))
			if i == 2 {
				held, err = s.FileTreeOpenReader(r.Tree, 0)
				mustOK(t, err)
			}
		}
		check := func(want ...uint64) {
			t.Helper()
			mustOK(t, k.m.prune())
			gens, err := s.FileTreeGenerations(r.Tree)
			mustOK(t, err)
			gens = slices.DeleteFunc(gens, func(g uint64) bool { return g < first.Gen })
			if history {
				want = []uint64{0, 1, 2, 3, 4, 5, 6}
			}
			for i := range want {
				want[i] += first.Gen
			}
			if !slices.Equal(gens, want) {
				t.Fatalf("generations %v, want %v", gens, want)
			}
		}
		check(0, 3, 6)
		mustOK(t, held.Close())
		check(0, 6)
		mustOK(t, k.m.fs.close())
	}
}

// TestDF161FailedPublish: a root that cannot be staged beside the chunks' barrier fails the commit, leaves the head
// and nothing else behind.
func TestDF161FailedPublish(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("one"))
	r := df150Commit(t, w)
	df150Put(t, w, "f", bytes.Repeat([]byte("two"), 50_000))
	tmp := filepath.Join(dir, "tmp")
	mustOK(t, os.Rename(tmp, tmp+".away"))
	_, err := w.Commit()
	mustOK(t, os.Rename(tmp+".away", tmp))
	if err == nil {
		t.Fatal("committed without a staged root")
	}
	if _, err := w.Commit(); err == nil {
		t.Fatal("the writer went on")
	}
	mustOK(t, w.Close())
	left, err := os.ReadDir(tmp)
	mustOK(t, err)
	for _, e := range left {
		if strings.HasPrefix(e.Name(), "cas-") {
			t.Fatalf("%s was left", e.Name())
		}
	}
	df161Exact(t, s, r.Tree, df150State{"": {typ: fs.ModeDir, mode: 0o755}, "f": {mode: 0o644, nlink: 1, first: "f", data: "one"}})
}

// FuzzDF161Requests gives a writable mount any requests: each gets an answer or an errno, and the tree stays whole.
func FuzzDF161Requests(f *testing.F) {
	le := binary.NativeEndian
	req := func(op, node uint32, body ...byte) []byte {
		return append(le.AppendUint16(le.AppendUint16([]byte{byte(op)}, uint16(node)), uint16(len(body))), body...)
	}
	f.Add(slices.Concat(req(fuseCreate, 1, append(make([]byte, 16), "new\x00"...)...), req(fuseWrite, 4, append([]byte{1, 15: 0, 16: 3, 39: 0}, "abc"...)...), req(fuseFsync, 4, make([]byte, 16)...)))
	f.Add(slices.Concat(req(fuseOpen, 3, make([]byte, 8)...), req(fuseCopyRange, 3, append([]byte{1, 24: 1, 33: 64, 41: 8}, make([]byte, 14)...)...), req(fuseUnlink, 1, []byte("f\x00")...)))
	f.Add(slices.Concat(req(fuseRename2, 1, append([]byte{2, 15: 0}, "f\x00g\x00"...)...), req(fuseReaddir, 2, make([]byte, 40)...), req(fuseLink, 1, append([]byte{3, 7: 0}, "h\x00"...)...)))
	f.Add(slices.Concat(req(fuseSetattr, 3, append([]byte{0x2f, 1, 16: 9, 17: 9}, make([]byte, 70)...)...), req(fuseFallocate, 3, make([]byte, 32)...), req(fuseSymlink, 1, []byte("s\x00t\x00")...)))
	dir := f.TempDir()
	s, err := OpenStore(dir)
	mustOKTB(f, err)
	f.Cleanup(func() { s.Close() })
	base := df150New(f, s)
	mustOKTB(f, base.Mkdir("d", 0o755))
	df150Put(f, base, "f", bytes.Repeat([]byte("0123456789"), 5000))
	r := df150Commit(f, base)
	mustOKTB(f, base.Close())
	f.Fuzz(func(t *testing.T, b []byte) {
		fork, err := s.FileTreeFork(r.Tree, r.Gen)
		mustOK(t, err)
		k := df161Mount(t, s, "tree:"+fork.Tree, MountOptions{Writable: true})
		for n := 0; len(b) >= 5 && n < 40; n++ {
			op, node, l := uint32(b[0]), uint64(le.Uint16(b[1:])), int(le.Uint16(b[3:]))
			b = b[5:]
			l = min(l, len(b))
			body := b[:l]
			b = b[l:]
			if op == fuseFallocate || op == fuseSetattr || op == fuseWrite || op == fuseCopyRange { // keep files short enough to read
				for at := range body {
					if at%8 > 2 && at < 40 {
						body[at] = 0
					}
				}
			}
			k.ask(op, node, body)
		}
		mustOK(t, k.m.commit())
		mustOK(t, k.m.fs.close())
		rd, err := s.FileTreeOpenReader(fork.Tree, 0)
		mustOK(t, err)
		mustOK(t, rd.Check())
		mustOK(t, rd.Close())
		mustOK(t, s.FileTreeDelete(fork.Tree))
	})
}

// ---- the real kernel ------------------------------------------------------------

// df161InNamespace runs one of the cases below in a process of its own with a private mount table, so nothing is
// mounted on the machine and no privilege is needed. A machine without /dev/fuse says so in the log.
func df161InNamespace(t *testing.T, what string) {
	if f, err := os.OpenFile("/dev/fuse", os.O_RDWR, 0); err != nil {
		t.Logf("NOT TESTED: this machine has no usable FUSE device: %v", err)
		return
	} else {
		f.Close()
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^TestDF161Helper$", "-test.v")
	cmd.Env = append(os.Environ(), "DF161_CHILD="+what)
	cmd.SysProcAttr = &syscall.SysProcAttr{Unshareflags: syscall.CLONE_NEWNS}
	if os.Geteuid() != 0 {
		cmd.SysProcAttr = &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER | syscall.CLONE_NEWNS,
			UidMappings: []syscall.SysProcIDMap{{HostID: os.Geteuid(), Size: 1}}, GidMappings: []syscall.SysProcIDMap{{HostID: os.Getegid(), Size: 1}}}
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		if bytes.Contains(out, []byte("DF161 NO MOUNT")) || len(out) == 0 && errors.Is(err, syscall.EPERM) {
			t.Logf("NOT TESTED: this machine refuses private mounts: %v\n%s", err, out)
			return
		}
		t.Fatalf("%v\n%s", err, out)
	}
	if !bytes.Contains(out, []byte("DF161 DONE")) {
		t.Fatalf("the case did not run:\n%s", out)
	}
}

func TestDF161KernelScript(t *testing.T)   { df161InNamespace(t, "script") }
func TestDF161KernelCrash(t *testing.T)    { df161InNamespace(t, "crash") }
func TestDF161KernelTogether(t *testing.T) { df161InNamespace(t, "together") }
func TestDF161KernelPinned(t *testing.T)   { df161InNamespace(t, "pinned") }

func TestDF161Helper(t *testing.T) {
	what := os.Getenv("DF161_CHILD")
	if what == "" {
		return // not started by df161InNamespace
	}
	if serve, ok := strings.CutPrefix(what, "serve|"); ok { // store|tree|directory|writable: a mount to be killed
		x := strings.Split(serve, "|")
		s, err := OpenStore(x[0])
		mustOK(t, err)
		m, err := s.Mount("tree:"+x[1], x[2], MountOptions{Writable: x[3] == "true"})
		mustOK(t, err)
		fmt.Println("DF161 READY")
		m.Wait()
		return
	}
	probe := t.TempDir()
	s := OpenStoreT(t, t.TempDir())
	r, err := s.FileTreeCreate()
	mustOK(t, err)
	m, err := s.Mount("tree:"+r.Tree, probe, MountOptions{})
	if err != nil {
		fmt.Println("DF161 NO MOUNT", err)
		os.Exit(1)
	}
	mustOK(t, m.Shutdown())
	mustOK(t, m.Wait())
	map[string]func(*testing.T){"script": df161Script, "crash": df161Crash, "together": df161Together, "pinned": df161Pinned, "xattrs": df197Kernel, "transaction": df228Kernel}[what](t)
	if !t.Failed() {
		fmt.Println("DF161 DONE")
	}
}

// df161Mounted mounts from this process, which a test may do with care. The first poll of a file in a mount asks the
// server, and Go's own poller asks it, on open, in a way that the garbage collector waits for; a server in the same
// process would then wait for the collector. The kernel asks once, so one poll by an ordinary call settles it.
func df161Mounted(t *testing.T, s *Store, source, dir string, opt MountOptions) *Mount {
	t.Helper()
	m, err := s.Mount(source, dir, opt)
	mustOK(t, err)
	name, flag := dir+"/big", syscall.O_RDONLY
	if opt.Writable {
		name, flag = dir+"/.first", syscall.O_RDWR|syscall.O_CREAT
	}
	fd, err := syscall.Open(name, flag, 0o600)
	mustOK(t, err)
	p := struct {
		fd            int32
		events, found int16
	}{int32(fd), 1, 0}
	var now syscall.Timespec
	if _, _, e := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(&p)), 1, uintptr(unsafe.Pointer(&now)), 0, 0, 0); e != 0 {
		t.Fatal(e)
	}
	mustOK(t, syscall.Close(fd))
	if opt.Writable {
		mustOK(t, syscall.Unlink(name))
	}
	return m
}

// df161Run applies n random system calls to a directory and writes what each returned. mmap allows mappings, which
// need the mount's server in another process: a page fault holds the memory map that the server's allocator needs.
func df161Run(t *testing.T, root string, seed uint64, n int, mmap bool, log io.Writer) {
	rng := rand.New(rand.NewPCG(161, seed))
	names := []string{"a", "b", "c", "d", "e"}
	name := func() string {
		p := root
		for range 1 + rng.IntN(3) {
			p += "/" + names[rng.IntN(len(names))]
		}
		return p
	}
	say := func(what string, err error, more ...any) {
		no := "ok"
		var e syscall.Errno
		if errors.As(err, &e) {
			no = e.Error()
		} else if err != nil {
			no = err.Error()
		}
		if no == syscall.EISDIR.Error() && what == "rename" {
			no = syscall.ENOTEMPTY.Error() // a file over a directory above it: file systems differ
		}
		fmt.Fprintln(log, what, no, fmt.Sprint(more...))
	}
	type file struct {
		*os.File
		flag int
	}
	var open []file
	call := func(nr uintptr, a ...uintptr) (uintptr, error) {
		a = append(a, make([]uintptr, 6-len(a))...)
		r, _, e := syscall.Syscall6(nr, a[0], a[1], a[2], a[3], a[4], a[5])
		if e != 0 {
			return 0, e
		}
		return r, nil
	}
	str := func(p string) uintptr { b, _ := syscall.BytePtrFromString(p); return uintptr(unsafe.Pointer(b)) }
	cwd := ^uintptr(99) // AT_FDCWD, -100
	for i := range n {
		fmt.Fprint(log, i, " ")
		if len(open) > 0 && rng.IntN(100) < 55 {
			k := rng.IntN(len(open))
			f := open[k]
			fi, err := f.Stat()
			mustOK(t, err)
			size := fi.Size()
			off, l := rng.Int64N(200_000), 1+rng.IntN(1<<rng.IntN(18))
			switch op := rng.IntN(14); op {
			case 0, 1, 2:
				var err error
				if b := df150Payload(rng, l); f.flag&os.O_APPEND != 0 {
					_, err = f.Write(b)
				} else {
					_, err = f.WriteAt(b, off)
				}
				say("write", err)
			case 3, 4, 5:
				b := make([]byte, l)
				n, err := f.ReadAt(b, off)
				say("read", err, n, fmt.Sprintf(" %x", fingerprint32(b[:n])))
			case 6:
				say("truncate", f.Truncate(rng.Int64N(size+1000)))
			case 7:
				_, err := call(syscall.SYS_FALLOCATE, f.Fd(), 3, uintptr(off), uintptr(l)) // punch, keep size
				say("punch", err)
			case 8:
				_, err := call(syscall.SYS_FALLOCATE, f.Fd(), 16, uintptr(off), uintptr(l)) // zero, may grow
				say("zero", err)
			case 9:
				g := open[rng.IntN(len(open))]
				in, out := off, rng.Int64N(200_000)
				if g.flag&os.O_APPEND == 0 && (g.Name() != f.Name() || in+int64(l) <= out || out+int64(l) <= in) {
					n, err := call(df161CopyFileRange, f.Fd(), uintptr(unsafe.Pointer(&in)), g.Fd(), uintptr(unsafe.Pointer(&out)), uintptr(l), 0)
					if errors.Is(err, syscall.EINVAL) { // two names of one file
						err, n = nil, 0
					}
					say("copy", err, n)
				}
			case 10:
				if mmap && size > 0 && f.flag&os.O_RDWR != 0 {
					b, err := syscall.Mmap(int(f.Fd()), 0, int(size), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
					mustOK(t, err)
					at := rng.Int64N(size)
					copy(b[at:], "through a mapping")
					h := fingerprint32(b)
					mustOK(t, syscall.Munmap(b))
					say("mmap", nil, h)
				}
			case 11:
				say("sync", f.Sync())
			case 12:
				say("fstat", nil, fi.Size(), " ", fi.Sys().(*syscall.Stat_t).Nlink, " ", fi.Mode())
			default:
				say("close", f.Close())
				open = slices.Delete(open, k, k+1)
			}
			continue
		}
		switch rng.IntN(13) {
		case 0, 1:
			say("mkdir", os.Mkdir(name(), 0o755))
		case 2:
			say("rmdir", syscall.Rmdir(name()))
		case 3:
			say("unlink", syscall.Unlink(name()))
		case 4, 5:
			say("rename", syscall.Rename(name(), name()))
		case 6:
			_, err := call(df161Renameat2, cwd, str(name()), cwd, str(name()), 1)
			say("noreplace", err)
		case 7:
			say("link", syscall.Link(name(), name()))
		case 8:
			say("symlink", os.Symlink(names[rng.IntN(5)], name()))
		case 9:
			p := name()
			at := time.Unix(rng.Int64N(1<<32), rng.Int64N(1e9))
			err := os.Chtimes(p, at, at)
			var got string
			if fi, e := os.Stat(p); e == nil && err == nil {
				got = fi.ModTime().UTC().String()
			}
			say("utimens", err, got)
		case 10:
			say("chmod", os.Chmod(name(), fs.FileMode(rng.IntN(0o1000)|0o600)))
		case 11:
			d, err := os.ReadDir(name())
			var l []string
			for _, e := range d {
				l = append(l, e.Name()+e.Type().String())
			}
			say("list", err, l)
		default:
			flag := []int{os.O_RDONLY, os.O_RDWR, os.O_RDWR, os.O_WRONLY | os.O_APPEND}[rng.IntN(4)]
			for _, x := range []int{os.O_CREATE, os.O_CREATE, os.O_TRUNC, os.O_EXCL} {
				flag |= x * rng.IntN(2)
			}
			if flag&os.O_CREATE == 0 {
				flag &^= os.O_EXCL
			}
			f, err := os.OpenFile(name(), flag, 0o644)
			if err == nil {
				if fi, _ := f.Stat(); fi.IsDir() || len(open) > 12 {
					f.Close()
					say("open", nil, "closed")
					continue
				}
				open = append(open, file{f, flag})
			}
			say("open", err)
		}
	}
	for _, f := range open {
		mustOK(t, f.Close())
	}
}

// df161CopyFileRange is the system call: 326 on amd64, 285 where the generic table is used.
var df161CopyFileRange = map[bool]uintptr{true: 326, false: 285}[runtime.GOARCH == "amd64"]

var df161Renameat2 = map[bool]uintptr{true: 316, false: 276}[runtime.GOARCH == "amd64"]

var fingerprint32 = func(b []byte) uint32 {
	h := uint32(2166136261)
	for _, c := range b {
		h = (h ^ uint32(c)) * 16777619
	}
	return h
}

func df161Script(t *testing.T) {
	for seed := range uint64(3) {
		s := OpenStoreT(t, t.TempDir())
		r, err := s.FileTreeCreate()
		mustOK(t, err)
		host, dir := t.TempDir(), t.TempDir()
		mustOK(t, os.Chmod(host, 0o755))
		m := df161Mounted(t, s, "tree:"+r.Tree, dir, MountOptions{Writable: true, Commit: 30 * time.Millisecond})
		var a, b bytes.Buffer
		df161Run(t, dir, seed, 3000, false, &a)
		df161Run(t, host, seed, 3000, false, &b)
		x, y := strings.Split(a.String(), "\n"), strings.Split(b.String(), "\n")
		for i := range x {
			if i >= len(y) || x[i] != y[i] {
				t.Fatalf("seed %d: the mount says %q, the host %q; before: %q", seed, x[i], y[min(i, len(y)-1)], x[max(0, i-4):i])
			}
		}
		want := df150Host(t, host)
		if d := want.diff(df150Host(t, dir)); d != "" {
			t.Fatalf("seed %d, mounted:\n%s", seed, d)
		}
		mustOK(t, m.Shutdown())
		mustOK(t, m.Wait())
		df161Exact(t, s, r.Tree, want)
		if gens, err := s.FileTreeGenerations(r.Tree); err != nil || len(gens) != 2 {
			t.Fatalf("generations %v %v", gens, err)
		}
	}
}

// df161Serve mounts a tree from a process of its own.
func df161Serve(t *testing.T, store, tree, dir string, writable bool) *exec.Cmd {
	t.Helper()
	srv := exec.Command(os.Args[0], "-test.run", "^TestDF161Helper$")
	srv.Env = append(os.Environ(), fmt.Sprintf("DF161_CHILD=serve|%s|%s|%s|%v", store, tree, dir, writable))
	srv.Stderr = os.Stderr
	out, err := srv.StdoutPipe()
	mustOK(t, err)
	mustOK(t, srv.Start())
	ready := make([]byte, len("DF161 READY"))
	if _, err := io.ReadFull(out, ready); err != nil || string(ready) != "DF161 READY" {
		t.Fatalf("%q %v", ready, err)
	}
	return srv
}

// df161Crash kills the process behind a mount: the tree is as the last fsync left it. The script maps files too, and
// so does the reader of what is left.
func df161Crash(t *testing.T) {
	for seed := range uint64(3) {
		store, dir, host := t.TempDir(), t.TempDir(), t.TempDir()
		mustOK(t, os.Chmod(host, 0o755))
		s, err := OpenStore(store)
		mustOK(t, err)
		r, err := s.FileTreeCreate()
		mustOK(t, err)
		mustOK(t, s.Close())
		srv := df161Serve(t, store, r.Tree, dir, true)
		var a, b bytes.Buffer
		df161Run(t, dir, 10+seed, 1500, true, &a)
		df161Run(t, host, 10+seed, 1500, true, &b)
		if a.String() != b.String() {
			t.Fatalf("seed %d: the mount and the host answered differently", seed)
		}
		want := df150Host(t, host)
		d, err := os.Open(dir)
		mustOK(t, err)
		mustOK(t, d.Sync())
		mustOK(t, d.Close())
		for i := range 50 { // not synced
			mustOK(t, os.WriteFile(fmt.Sprintf("%s/late%d", dir, i), make([]byte, 5000), 0o644))
		}
		mustOK(t, srv.Process.Kill())
		srv.Wait()
		if _, err := os.ReadDir(dir); err == nil {
			t.Fatal("the mount outlived its process")
		}
		mustOK(t, syscall.Unmount(dir, syscall.MNT_DETACH))
		_, err = gcCollect(store, true)
		mustOK(t, err)
		s, err = OpenStore(store)
		mustOK(t, err)
		df161Exact(t, s, r.Tree, want)
		mustOK(t, s.Close())
		srv = df161Serve(t, store, r.Tree, dir, false)
		if d := want.diff(df150Host(t, dir)); d != "" {
			t.Fatalf("seed %d, mounted again:\n%s", seed, d)
		}
		for p, e := range want {
			if e.typ != 0 || e.data == "" {
				continue
			}
			f, err := os.Open(filepath.Join(dir, p))
			mustOK(t, err)
			m, err := syscall.Mmap(int(f.Fd()), 0, len(e.data), syscall.PROT_READ, syscall.MAP_SHARED)
			mustOK(t, err)
			if string(m) != e.data {
				t.Fatalf("the mapping of %s differs", p)
			}
			mustOK(t, syscall.Munmap(m))
			mustOK(t, f.Close())
		}
		mustOK(t, syscall.Unmount(dir, 0))
		mustOK(t, srv.Wait())
	}
}

// df161Together: processes' worth of threads on one mount, each in its own directory, beside commits, collection and
// repacking; then the mount is abandoned under an open file.
func df161Together(t *testing.T) {
	df150Small(t, 6<<10, 256<<10, 8<<10)
	mountOwnMax = 3
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	r, err := s.FileTreeCreate()
	mustOK(t, err)
	dir := t.TempDir()
	m := df161Mounted(t, s, "tree:"+r.Tree, dir, MountOptions{Writable: true, Commit: 20 * time.Millisecond})
	const workers = 4
	hosts := make([]string, workers)
	var wg, bg sync.WaitGroup
	stop := make(chan struct{})
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if rep, err := s.maintainOnline(t.Context(), b4Opts()); err != nil && !errors.Is(err, errMaintWait) {
				t.Errorf("maintenance: %v %+v", err, rep.Issues)
				return
			}
		}
	})
	for i := range hosts {
		hosts[i] = t.TempDir()
		mustOK(t, os.Chmod(hosts[i], 0o755))
		mustOK(t, os.Mkdir(fmt.Sprintf("%s/w%d", dir, i), 0o755))
		wg.Go(func() {
			var a, b bytes.Buffer
			df161Run(t, fmt.Sprintf("%s/w%d", dir, i), uint64(20+i), 700, false, &a)
			df161Run(t, hosts[i], uint64(20+i), 700, false, &b)
			if a.String() != b.String() {
				t.Errorf("worker %d: the mount and the host answered differently", i)
			}
		})
	}
	wg.Wait()
	close(stop)
	bg.Wait()
	want := df150State{"": {typ: fs.ModeDir, mode: 0o755}}
	for i, h := range hosts {
		at := fmt.Sprintf("w%d", i)
		for p, e := range df150Host(t, h) {
			e.first = filepath.Join(at, e.first)
			want[filepath.Join(at, p)] = e
		}
	}
	mustOK(t, os.WriteFile(dir+"/open", []byte("still"), 0o644))
	want["open"] = df150Entry{mode: 0o644, nlink: 1, first: "open", data: "still"}
	f, err := os.Open(dir + "/open")
	mustOK(t, err)
	if err := m.Shutdown(); !errors.Is(err, syscall.EBUSY) {
		t.Fatalf("unmounting under an open file: %v", err)
	}
	m.Abandon()
	mustOK(t, m.Wait())
	if _, err := f.Stat(); err != nil && !errors.Is(err, syscall.ENOTCONN) {
		t.Fatal(err)
	}
	f.Close()
	df161Exact(t, s, r.Tree, want)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// df161Pinned reads a generation in every way at once while its tree moves on: short and long reads, holes.
func df161Pinned(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	w := df150New(t, s)
	rng := rand.New(rand.NewPCG(161, 3))
	big := df150Bytes(rng, 5_000_001)
	h := df150Open(t, w, "big")
	for off := 0; off < len(big); off += 70_001 { // extents of many sizes
		_, err := h.WriteAt(big[off:min(off+70_001, len(big))], int64(off))
		mustOK(t, err)
		if off%3 == 0 {
			df150Commit(t, w)
		}
	}
	for range 9 {
		off := rng.IntN(len(big) - 300_000)
		n := 1 + rng.IntN(300_000)
		mustOK(t, h.Punch(int64(off), int64(n)))
		clear(big[off : off+n])
	}
	mustOK(t, h.Close())
	r := df150Commit(t, w)
	dir := t.TempDir()
	m := df161Mounted(t, s, "tree:"+r.Tree, dir, MountOptions{})
	df150Put(t, w, "big", []byte("another"))
	df150Commit(t, w)
	name := dir + "/big"
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(uint64(i), 4))
			f, err := os.Open(name)
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			for range 400 {
				off := rng.IntN(len(big))
				b := make([]byte, 1+rng.IntN(1<<(4+rng.IntN(17))))
				n, err := f.ReadAt(b, int64(off))
				if err != nil && err != io.EOF || !bytes.Equal(b[:n], big[off:min(off+len(b), len(big))]) {
					t.Errorf("read of %d at %d: %d %v", len(b), off, n, err)
					return
				}
			}
		})
	}
	wg.Wait()
	f, err := os.Open(name)
	mustOK(t, err)
	data := 0
	for at := int64(0); ; {
		a, err := f.Seek(at, 3) // SEEK_DATA
		if errors.Is(err, syscall.ENXIO) {
			a = int64(len(big))
		} else {
			mustOK(t, err)
		}
		if bytes.ContainsFunc(big[at:a], func(r rune) bool { return r != 0 }) {
			t.Fatalf("data in the hole at %d", at)
		}
		if a == int64(len(big)) {
			break
		}
		at, err = f.Seek(a, 4) // SEEK_HOLE
		mustOK(t, err)
		data += int(at - a)
	}
	var stored int
	rd, err := s.FileTreeOpenReader(r.Tree, r.Gen)
	mustOK(t, err)
	x, err := rd.Open("big")
	mustOK(t, err)
	mustOK(t, x.Extents(func(e FileTreeExtent) error { stored += int(e.Len); return nil }))
	if data != stored || data == len(big) {
		t.Fatalf("%d bytes of data, %d stored", data, stored)
	}
	mustOK(t, rd.Close())
	mustOK(t, f.Close())
	mustOK(t, m.Shutdown())
	mustOK(t, m.Wait())
	if maps.Equal(s.vols.readers, map[string]int{}) == false {
		t.Fatalf("readers left: %v", s.vols.readers)
	}
}
