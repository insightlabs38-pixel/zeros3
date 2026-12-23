package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"
	"testing"
)

// df150Small shrinks the writer's bounds so that small trees reach every path: levels, runs, folds, flushes.
func df150Small(t *testing.T, overlay, stage, delta int64) {
	t.Helper()
	a, b, c, d, e, f, g := ftNodeMin, ftNodeTarget, ftNodeMax, ftOverlayBytes, ftStageBytes, ftDeltaBytes, volCacheBytes
	ftNodeMin, ftNodeTarget, ftNodeMax, ftOverlayBytes, ftStageBytes, ftDeltaBytes, volCacheBytes = 200, 700, 3000, overlay, stage, delta, 256<<10
	t.Cleanup(func() {
		ftNodeMin, ftNodeTarget, ftNodeMax, ftOverlayBytes, ftStageBytes, ftDeltaBytes, volCacheBytes = a, b, c, d, e, f, g
	})
}

// ---- an independent reader of the documented format -----------------------------

// df150Ref decodes a generation from its file and chunks alone. It shares no decoding code with the engine.
type df150Ref struct {
	t      testing.TB
	s      *Store
	rows   map[string]string // the merged map
	chunks map[[32]byte]int  // the live graph's count: once per distinct node, once per extent row of a distinct node
	seen   map[[32]byte]bool
	leaves int
}

func (r *df150Ref) chunk(sum [32]byte, n int) []byte {
	r.t.Helper()
	b, err := r.s.casRead(sum)
	if err != nil || len(b) != n || sha256.Sum256(b) != sum {
		r.t.Fatalf("reference reader: chunk %x: %d bytes, want %d: %v", sum[:6], len(b), n, err)
	}
	return b
}

func (r *df150Ref) node(sum [32]byte, n, level int, first string) {
	r.t.Helper()
	b := r.chunk(sum, n)
	fresh := !r.seen[sum]
	if fresh {
		r.seen[sum] = true
		r.chunks[sum]++
	}
	if string(b[:4]) != "ZFN1" || int(b[4]) != level || b[5]|b[6]|b[7] != 0 {
		r.t.Fatalf("reference reader: node header at level %d", level)
	}
	count := binary.LittleEndian.Uint32(b[8:])
	b = b[12:]
	uv := func() int { v, k := binary.Uvarint(b); b = b[k:]; return int(v) }
	key := ""
	r.leaves++
	for i := range count {
		same, more := uv(), uv()
		next := key[:same] + string(b[:more])
		b = b[more:]
		if i > 0 && next <= key || i == 0 && first != "" && next != first {
			r.t.Fatalf("reference reader: key order")
		}
		if key = next; level > 0 && level < 255 {
			kid := [32]byte(b[:32])
			b = b[32:]
			r.node(kid, uv(), level-1, key)
			continue
		}
		v := uv()
		if v == 0 {
			delete(r.rows, key)
			continue
		}
		val := string(b[:v-1])
		b = b[v-1:]
		r.rows[key] = val
		if key[8] == 3 && val[0] != 0 && fresh {
			r.chunks[[32]byte([]byte(val[1:33]))]++
		}
	}
	if len(b) != 0 {
		r.t.Fatal("reference reader: trailing bytes")
	}
}

func df150Decode(t testing.TB, s *Store, id string, gen uint64, chunks map[[32]byte]int, seen map[[32]byte]bool) *df150Ref {
	t.Helper()
	le := binary.LittleEndian
	b, err := os.ReadFile(filepath.Join(s.root, "filetrees", id, fmt.Sprintf("%016x.zft", gen)))
	if err != nil {
		t.Fatal(err)
	}
	if string(b[:8]) != "ZS3FTREE" || le.Uint16(b[8:]) != 1 || crc32.Checksum(b[:len(b)-4], crc32.MakeTable(crc32.Castagnoli)) != le.Uint32(b[len(b)-4:]) ||
		hex.EncodeToString(b[16:32]) != strings.ReplaceAll(id, "-", "") || le.Uint64(b[32:]) != gen {
		t.Fatal("reference reader: root frame")
	}
	r := &df150Ref{t: t, s: s, rows: map[string]string{}, chunks: chunks, seen: seen}
	at := 144 + 40 // after the lineage and the counters
	if n := int(le.Uint32(b[at+32:])); n > 0 {
		r.node([32]byte(b[at:at+32]), n, int(b[at+36]), "")
	}
	at += 37
	runs := le.Uint32(b[at:])
	at += 4
	for range runs {
		r.node([32]byte(b[at:at+32]), int(le.Uint32(b[at+32:])), 255, "")
		at += 37
	}
	if at != len(b)-4 {
		t.Fatal("reference reader: root length")
	}
	return r
}

// df150Entry is one path of a state: what the tree, its raw rows and the host file system must agree on.
type df150Entry struct {
	typ    fs.FileMode
	mode   uint32
	nlink  int
	first  string // the first path of the same inode
	data   string
	target string
}

type df150State map[string]df150Entry

func (a df150State) diff(b df150State) string {
	var out []string
	for p, e := range a {
		if x, ok := b[p]; !ok {
			out = append(out, "missing "+p)
		} else if x != e {
			i := 0
			for i < min(len(x.data), len(e.data)) && x.data[i] == e.data[i] {
				i++
			}
			x.data, e.data = fmt.Sprint(len(x.data)), fmt.Sprint(len(e.data))
			out = append(out, fmt.Sprintf("%s: %+v, got %+v (data differ at %d)", p, e, x, i))
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			out = append(out, "extra "+p)
		}
	}
	sort.Strings(out)
	return strings.Join(out[:min(len(out), 5)], "\n")
}

// state derives the paths from the raw rows.
func (r *df150Ref) state() df150State {
	be := binary.BigEndian
	type inode struct {
		typ, mode, nlink int
		size             int64
		target           string
		data             []byte
	}
	inodes := map[uint64]*inode{}
	kids := map[uint64]map[string]uint64{}
	for _, k := range slices.Sorted(maps.Keys(r.rows)) {
		v := []byte(r.rows[k])
		ino := be.Uint64([]byte(k))
		uv := func() int64 { x, n := binary.Uvarint(v); v = v[n:]; return int64(x) }
		switch k[8] {
		case 1:
			n := &inode{typ: int(v[0])}
			v = v[1:]
			n.mode, n.nlink, _, _, n.size = int(uv()), int(uv()), uv(), uv(), uv()
			uv() // seconds, nanoseconds, parent
			uv()
			uv()
			n.target = string(v)
			if n.typ == 1 {
				n.data = make([]byte, n.size)
			}
			inodes[ino] = n
		case 2:
			if kids[ino] == nil {
				kids[ino] = map[string]uint64{}
			}
			v = v[1:]
			kids[ino][k[9:]] = uint64(uv())
		case 3:
			end := int64(be.Uint64([]byte(k[9:])))
			if v[0] == 0 {
				copy(inodes[ino].data, v[1:])
				continue
			}
			sum := [32]byte(v[1:33])
			v = v[33:]
			n, clen, off := uv(), uv(), uv()
			copy(inodes[ino].data[end-n:end], r.chunk(sum, int(clen))[off:off+n])
		}
	}
	out, first := df150State{}, map[uint64]string{}
	var walk func(at string, ino uint64)
	walk = func(at string, ino uint64) {
		n := inodes[ino]
		if n == nil {
			r.t.Fatalf("reference reader: %s names inode %d, which has no row", at, ino)
		}
		if _, ok := first[ino]; !ok {
			first[ino] = at
		}
		typ := map[int]fs.FileMode{1: 0, 2: fs.ModeDir, 3: fs.ModeSymlink}[n.typ]
		e := df150Entry{typ: typ, mode: uint32(n.mode), nlink: n.nlink, first: first[ino], data: string(n.data), target: n.target}
		if n.typ != 1 {
			e.nlink = 0
		}
		if n.typ == 3 {
			e.mode = 0
		}
		out[at] = e
		for _, name := range slices.Sorted(maps.Keys(kids[ino])) {
			walk(strings.TrimPrefix(at+"/"+name, "/"), kids[ino][name])
		}
	}
	walk("", 1)
	if len(first) != len(inodes) {
		r.t.Fatalf("reference reader: %d inodes, %d reachable", len(inodes), len(first))
	}
	return out
}

func df150Host(t testing.TB, dir string) df150State {
	t.Helper()
	out, first := df150State{}, map[uint64]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if rel == "." {
			rel = ""
		}
		st := fi.Sys().(*syscall.Stat_t)
		if _, ok := first[st.Ino]; !ok {
			first[st.Ino] = rel
		}
		e := df150Entry{typ: fi.Mode().Type(), mode: st.Mode & 0o7777, first: first[st.Ino]}
		switch e.typ {
		case 0:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			e.data, e.nlink = string(b), int(st.Nlink)
		case fs.ModeSymlink:
			e.mode = 0
			e.target, err = os.Readlink(p)
		}
		out[rel] = e
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// df150Through reads a generation through the public reader.
func df150Through(t testing.TB, r *FileTreeReader) df150State {
	t.Helper()
	out, first := df150State{}, map[uint64]string{}
	err := r.Walk("", func(i FileTreeInfo) error {
		if _, ok := first[i.Ino]; !ok {
			first[i.Ino] = i.Path
		}
		e := df150Entry{typ: i.Type, mode: i.Mode, first: first[i.Ino], target: i.Target}
		if i.Type == fs.ModeSymlink {
			e.mode = 0
		}
		if i.Type == 0 {
			f, err := r.Open(i.Path)
			if err != nil {
				return err
			}
			b := make([]byte, i.Size)
			if n, err := f.ReadAt(b, 0); n != len(b) || err != nil {
				return fmt.Errorf("%s: read %d: %w", i.Path, n, err)
			}
			e.data, e.nlink = string(b), int(i.Nlink)
		}
		out[i.Path] = e
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// df150Exact proves a generation against a state in every way there is to read one.
func df150Exact(t testing.TB, s *Store, id string, gen uint64, want df150State) {
	t.Helper()
	if d := want.diff(df150Decode(t, s, id, gen, map[[32]byte]int{}, map[[32]byte]bool{}).state()); d != "" {
		t.Fatalf("generation %d, raw rows:\n%s", gen, d)
	}
	r, err := s.FileTreeOpenReader(id, gen)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Check(); err != nil {
		t.Fatalf("generation %d: %v", gen, err)
	}
	if d := want.diff(df150Through(t, r)); d != "" {
		t.Fatalf("generation %d, reader:\n%s", gen, d)
	}
}

func df150Payload(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	switch rng.IntN(5) {
	case 0: // zeros
	case 1:
		for i := range b {
			b[i] = "abcdefgh"[rng.IntN(8)]
		}
	default:
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
	}
	return b
}

func df150Errno(err error) string {
	var e syscall.Errno
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &e):
		return e.Error()
	case errors.Is(err, fs.ErrNotExist):
		return syscall.ENOENT.Error()
	case errors.Is(err, fs.ErrExist):
		return syscall.EEXIST.Error()
	case errors.Is(err, io.EOF):
		return "EOF"
	}
	return err.Error()
}

// df150Pair runs each operation on a tree and on a directory of the host's file system, the oracle.
type df150Pair struct {
	t     *testing.T
	rng   *rand.Rand
	tree  *FileTree
	dir   string
	open  []df150Handle
	names []string
	max   int
}

type df150Handle struct {
	h    *FileTreeFile
	f    *os.File
	flag int
}

func (p *df150Pair) same(what string, tree, host error) bool {
	p.t.Helper()
	if a, b := df150Errno(tree), df150Errno(host); a != b {
		if a == syscall.EISDIR.Error() && b == syscall.ENOTEMPTY.Error() {
			return false // a file renamed over a directory above it: Linux calls that not empty
		}
		p.t.Fatalf("%s: the tree says %s (%v), the host %s", what, a, tree, b)
	}
	return tree == nil
}

// path makes a random path, mostly of existing directories; never through a symbolic link, which a host follows.
func (p *df150Pair) path() string {
	at := ""
	for range 1 + p.rng.IntN(4) {
		n := p.names[p.rng.IntN(len(p.names))]
		if at != "" {
			if fi, err := os.Lstat(filepath.Join(p.dir, at)); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
				return at
			}
			n = at + "/" + n
		}
		at = n
	}
	return at
}

func (p *df150Pair) step() {
	t, rng := p.t, p.rng
	a, b := p.path(), p.path()
	ha, hb := filepath.Join(p.dir, a), filepath.Join(p.dir, b)
	switch k := rng.IntN(100); {
	case k < 14:
		err := os.Mkdir(ha, 0o700)
		if p.same("mkdir "+a, p.tree.Mkdir(a, 0o755), err) {
			mustOK(t, os.Chmod(ha, 0o755))
		}
	case k < 30:
		flag := []int{0, os.O_CREATE, os.O_CREATE, os.O_CREATE | os.O_EXCL, os.O_CREATE | os.O_TRUNC}[rng.IntN(5)] | os.O_RDWR
		_, was := os.Lstat(ha)
		f, herr := os.OpenFile(ha, flag|syscall.O_NOFOLLOW, 0o600)
		h, err := p.tree.OpenFile(a, flag, 0o640)
		if p.same(fmt.Sprintf("open %s %x", a, flag), err, herr) {
			if was != nil {
				mustOK(t, f.Chmod(0o640))
			}
			p.open = append(p.open, df150Handle{h, f, flag})
			if len(p.open) > 12 {
				p.close(rng.IntN(len(p.open)))
			}
		}
	case k < 36:
		target := fmt.Sprintf("nowhere/%d", rng.IntN(9))
		p.same("symlink "+a, p.tree.Symlink(target, a), os.Symlink(target, ha))
	case k < 42:
		p.same("link "+a+" "+b, p.tree.Link(a, b), os.Link(ha, hb))
	case k < 54:
		p.same("rename "+a+" "+b, p.tree.Rename(a, b), syscall.Rename(ha, hb))
	case k < 64:
		p.same("remove "+a, p.tree.Remove(a), os.Remove(ha))
	case k < 65:
		p.same("remove all "+a, p.tree.RemoveAll(a), os.RemoveAll(ha))
	case k < 68:
		if fi, err := os.Lstat(ha); err == nil && fi.Mode()&fs.ModeSymlink == 0 {
			m := uint32(rng.IntN(0o10000))
			mustOK(t, syscall.Chmod(ha, m))
			mustOK(t, p.tree.SetAttr(a, FileTreeAttr{Mode: &m}))
		}
	case k < 72:
		if fi, err := os.Lstat(ha); err == nil && fi.Mode().IsRegular() {
			if _, err := os.Lstat(hb); err != nil {
				data, err := os.ReadFile(ha)
				mustOK(t, err)
				if p.same("clone "+a+" "+b, p.tree.Clone(a, b), os.WriteFile(hb, data, 0o600)) {
					mustOK(t, syscall.Chmod(hb, fi.Sys().(*syscall.Stat_t).Mode&0o7777))
				}
			}
		}
	default:
		if len(p.open) == 0 {
			return
		}
		p.file(rng.IntN(len(p.open)))
	}
}

func (p *df150Pair) close(i int) {
	mustOK(p.t, p.open[i].h.Close())
	mustOK(p.t, p.open[i].f.Close())
	p.open = slices.Delete(p.open, i, i+1)
}

func (p *df150Pair) file(i int) {
	t, rng, o := p.t, p.rng, p.open[i]
	fi, err := o.f.Stat()
	mustOK(t, err)
	size := fi.Size()
	n := []int{rng.IntN(200), rng.IntN(5000), rng.IntN(100_000), rng.IntN(p.max)}[rng.IntN(4)]
	switch k := rng.IntN(20); {
	case k < 9:
		off := rng.Int64N(size + 1)
		if rng.IntN(6) == 0 {
			off += int64(rng.IntN(p.max))
		}
		if off+int64(n) > int64(2*p.max) {
			return
		}
		b := df150Payload(rng, n)
		if n > 0 {
			_, err = o.f.WriteAt(b, off)
		}
		m, terr := o.h.WriteAt(b, off)
		if p.same("write", terr, err); m != n {
			t.Fatalf("wrote %d of %d", m, n)
		}
	case k < 12:
		if size > int64(2*p.max) {
			return
		}
		b := df150Payload(rng, n)
		off, err := o.h.Append(b)
		if _, herr := o.f.WriteAt(b, size); err != nil || herr != nil || off != size {
			t.Fatalf("append at %d, want %d: %v %v", off, size, err, herr)
		}
	case k < 14:
		to := rng.Int64N(size + 1)
		if rng.IntN(4) == 0 {
			to += int64(rng.IntN(p.max))
		}
		p.same("truncate", o.h.Truncate(to), o.f.Truncate(to))
	case k < 15:
		off, n := rng.Int64N(size+1), int64(n+1)
		p.same("punch", o.h.Punch(off, n), syscall.Fallocate(int(o.f.Fd()), 3, off, n)) // PUNCH_HOLE | KEEP_SIZE
	case k < 18:
		off := rng.Int64N(size + 10)
		a, b := make([]byte, n), make([]byte, n)
		x, err := o.h.ReadAt(a, off)
		y, herr := o.f.ReadAt(b, off)
		if n > 0 && (x != y || !bytes.Equal(a[:x], b[:y]) || df150Errno(err) != df150Errno(herr)) {
			t.Fatalf("read %d at %d of %d: %d %v, want %d %v", n, off, size, x, err, y, herr)
		}
	case k < 19:
		i, err := o.h.Stat()
		mustOK(t, err)
		if nl := fi.Sys().(*syscall.Stat_t).Nlink; i.Size != size || uint64(i.Nlink) != uint64(nl) {
			t.Fatalf("stat: %+v, want size %d, %d links", i, size, nl)
		}
	default:
		p.close(i)
	}
}

// TestDF150Differential runs random operations on a tree and on the host's file system: results, errors, and every
// committed generation must be equal, through commits, uncommitted flushes, reopening, gc and repack.
func TestDF150Differential(t *testing.T) {
	seeds := uint64(4)
	fmt.Sscan(os.Getenv("DF150_SEEDS"), &seeds) // a longer soak
	for seed := range seeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			k := seed % 4
			df150Small(t, []int64{6 << 10, 300, 40 << 10, 6 << 10}[k], []int64{300 << 10, 64 << 10, 8 << 20, 1 << 20}[k], []int64{4 << 10, 500, 1 << 20, 1 << 20}[k])
			dir, host := t.TempDir(), t.TempDir()
			mustOK(t, os.Chmod(host, 0o755))
			s, err := OpenStore(dir)
			mustOK(t, err)
			r, err := s.FileTreeCreate()
			mustOK(t, err)
			tree, err := s.FileTreeOpen(r.Tree, 1)
			mustOK(t, err)
			names := []string{"a", "b", "c", "dir", "a file with a longer name", "x\xffnot utf-8", "zz", "Dir"}
			p := &df150Pair{t: t, rng: rand.New(rand.NewPCG(150, seed)), tree: tree, dir: host, names: names, max: 300_000}
			want := map[uint64]df150State{1: df150Host(t, host)}
			stats := struct{ folds, uncommitted, lost, levels int }{}
			for i := range 1600 {
				p.step()
				tree.mu.RLock()
				if tree.folded || len(tree.capSums) > 0 {
					stats.uncommitted++
				}
				for _, f := range tree.st.open {
					if f.lost != nil {
						stats.lost++
						break
					}
				}
				tree.mu.RUnlock()
				if i%23 != 22 {
					continue
				}
				h, err := tree.Commit()
				mustOK(t, err)
				if tree.LastCommit().Folded {
					stats.folds++
				}
				stats.levels = max(stats.levels, int(h.tree.level))
				want[h.Gen] = df150Host(t, host)
				df150Exact(t, s, h.Tree, h.Gen, want[h.Gen])
				if i%400 != 390 {
					continue
				}
				for len(p.open) > 0 {
					p.close(0)
				}
				mustOK(t, tree.Close())
				for g := range want {
					if g%3 == 0 && g != h.Gen {
						mustOK(t, s.FileTreeDeleteGeneration(h.Tree, g))
						delete(want, g)
					}
				}
				mustOK(t, s.Close())
				_, err = gcCollect(dir, true)
				mustOK(t, err)
				_, err = repackStore(dir, repackOptions{MaxLivePercent: 90, TargetBytes: 1 << 20})
				mustOK(t, err)
				s, err = OpenStore(dir)
				mustOK(t, err)
				for g, w := range want {
					df150Exact(t, s, h.Tree, g, w)
				}
				if res, err := s.Verify(true); err != nil || !res.OK() || res.FileTreeRootCount != len(want) {
					t.Fatalf("verify: %v %+v", err, res)
				}
				tree, err = s.FileTreeOpen(h.Tree, h.Gen)
				mustOK(t, err)
				p.tree = tree
			}
			t.Logf("%d generations kept, %+v", len(want), stats)
			if stats.lost == 0 || stats.folds == 0 || k < 2 && (stats.uncommitted == 0 || stats.levels == 0) {
				t.Fatalf("the workload did not reach every path: %+v", stats)
			}
			mustOK(t, tree.Close())
			mustOK(t, s.Close())
		})
	}
}
