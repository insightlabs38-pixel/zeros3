package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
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
		if key[8] == 3 && val[0] == 4 && fresh { // woven: length, place, lanes of three, sources of digest and three (DF162)
			v := []byte(val[1:])
			uv := func() int { x, k := binary.Uvarint(v); v = v[k:]; return int(x) }
			uv()
			uv()
			for range 3 * uv() {
				uv()
			}
			for range uv() {
				r.chunks[[32]byte(v[:32])]++
				v = v[32:]
				uv()
				uv()
				uv()
			}
		} else if key[8] == 3 && val[0] != 0 && fresh {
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
	if string(b[:8]) != "ZS3FTREE" || le.Uint16(b[8:]) < 1 || le.Uint16(b[8:]) > 3 || crc32.Checksum(b[:len(b)-4], crc32.MakeTable(crc32.Castagnoli)) != le.Uint32(b[len(b)-4:]) ||
		hex.EncodeToString(b[16:32]) != strings.ReplaceAll(id, "-", "") || le.Uint64(b[32:]) != gen {
		t.Fatal("reference reader: root frame")
	}
	r := &df150Ref{t: t, s: s, rows: map[string]string{}, chunks: chunks, seen: seen}
	at := 144 + 48 // after the lineage and the counters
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
		typ := map[int]fs.FileMode{1: 0, 2: fs.ModeDir, 3: fs.ModeSymlink, 4: fs.ModeDevice | fs.ModeCharDevice, 5: fs.ModeDevice, 6: fs.ModeNamedPipe, 7: fs.ModeSocket}[n.typ]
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

// TestDF150TreeCanonical: an edited tree is the tree built from its rows, whatever the edits were.
func TestDF150TreeCanonical(t *testing.T) {
	df150Small(t, 300, 64<<10, 500)
	s := OpenStoreT(t, t.TempDir())
	apply := func(root volRef, rows []ftRow) volRef {
		k := s.newVolSink(0, &VolumeCommitStats{})
		r, err := ftEditTree(s, k, root, rows)
		mustOK(t, err)
		mustOK(t, k.flush())
		return r
	}
	for seed := range uint64(60) {
		rng := rand.New(rand.NewPCG(1, seed))
		m := &ftRows{}
		var root volRef
		for step := range 30 {
			d := &ftRows{}
			for range 1 + rng.IntN(40) {
				key, val := ftEntryKey(uint64(1+rng.IntN(60)), fmt.Sprintf("n%d", rng.IntN(4))), []byte(nil)
				if rng.IntN(1+int(seed%4)) == 0 {
					val = ftEncodeEntry(ftFile, 5)
				}
				d.set(key, val)
				m.set(key, val)
			}
			root = apply(root, d.all())
			if apply(root, nil) != root {
				t.Fatal("an edit without rows changed the tree")
			}
			live := slices.DeleteFunc(m.all(), func(r ftRow) bool { return r.val == nil })
			if want := apply(volRef{}, live); want != root {
				t.Fatalf("seed %d step %d: level %d %x, built at once %d %x", seed, step, root.level, root.sum[:4], want.level, want.sum[:4])
			}
		}
	}
}

func df150Bytes(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
	return b
}

// df150New opens a writer on a new tree.
func df150New(t testing.TB, s *Store) *FileTree {
	t.Helper()
	w, err := s.fileTreeNew()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.Close() })
	return w
}

func df150Open(t testing.TB, w *FileTree, path string) *FileTreeFile {
	t.Helper()
	h, err := w.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func df150Put(t testing.TB, w *FileTree, path string, b []byte) {
	t.Helper()
	h := df150Open(t, w, path)
	if err := h.Truncate(0); err != nil {
		t.Fatal(err)
	}
	if _, err := h.WriteAt(b, 0); err != nil {
		t.Fatal(err)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
}

func df150Commit(t testing.TB, w *FileTree) *FileTreeRoot {
	t.Helper()
	r, err := w.Commit()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestDF150ChunksAreObjectChunks: a file written in order, in any pieces and through any number of flushes, has the
// chunks of a PUT; small durable appends keep few extents and end in whole chunks; overwrites touch only their place.
func TestDF150ChunksAreObjectChunks(t *testing.T) {
	stage := ftStageBytes
	ftStageBytes = 1 << 20
	defer func() { ftStageBytes = stage }()
	s := OpenStoreT(t, t.TempDir())
	rng := rand.New(rand.NewPCG(150, 1))
	body := df150Bytes(rng, 5<<20)
	var cuts []int
	for at := 0; at < len(body); {
		n := findCDCBoundary(body[at:])
		at += n
		cuts = append(cuts, at)
	}
	w := df150New(t, s)
	h := df150Open(t, w, "f")
	for at := 0; at < len(body); {
		n := min(len(body)-at, 1+rng.IntN(300_000))
		_, err := h.WriteAt(body[at:at+n], int64(at))
		mustOK(t, err)
		at += n
	}
	mustOK(t, w.Clone("f", "copy")) // the end of the file is still staged: a clone needs it too
	df150Commit(t, w)
	ends := func(ino uint64) (out []int) {
		ext, err := w.st.view.extents(ino, 0, ftMaxFile)
		mustOK(t, err)
		for _, e := range ext {
			out = append(out, int(e.end))
		}
		return out
	}
	if got := ends(h.f.ino); !slices.Equal(got, cuts) {
		t.Fatalf("extents end at %v, an object's chunks at %v", got, cuts)
	}
	i, err := w.Stat("copy")
	mustOK(t, err)
	if got := ends(i.Ino); !slices.Equal(got, cuts) || i.Size != int64(len(body)) {
		t.Fatalf("the clone's extents end at %v", got)
	}
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "o", body, "", nil)
	mustOK(t, err)
	df150Put(t, w, "again", body)
	df150Commit(t, w)
	if st := w.LastCommit(); st.BlocksNew != 0 && os.Getenv("ZEROS3_G1_RETIRE_ALL") == "" {
		t.Fatalf("known bytes were stored again: %+v", st)
	}

	log := df150Open(t, w, "log")
	var want []byte
	most, stored := 0, int64(0)
	for range 400 {
		b := df150Bytes(rng, 500+rng.IntN(1000))
		_, err := log.Append(b)
		mustOK(t, err)
		want = append(want, b...)
		df150Commit(t, w)
		stored += w.LastCommit().BlockBytes
		loose, ext := 0, []ftExt(nil)
		ext, err = w.st.view.extents(log.f.ino, 0, ftMaxFile)
		mustOK(t, err)
		for _, e := range ext {
			if e.loose() {
				loose++
			}
		}
		most = max(most, loose)
	}
	if most > 14 || stored > 10*int64(len(want)) {
		t.Fatalf("%d loose extents at most, %d bytes stored for %d", most, stored, len(want))
	}
	got := make([]byte, len(want))
	if _, err := log.ReadAt(got, 0); err != nil || !bytes.Equal(got, want) {
		t.Fatal("the log differs")
	}
	var logCuts []int // but for the loose end, the log's extents are the chunks of a PUT of it
	for at := 0; at < len(want); {
		at += findCDCBoundary(want[at:])
		logCuts = append(logCuts, at)
	}
	if e := ends(log.f.ino); len(logCuts) < 4 || len(e) < len(logCuts)-3 || !slices.Equal(e[:len(logCuts)-3], logCuts[:len(logCuts)-3]) {
		t.Fatalf("the log's extents end at %v, a PUT's chunks at %v", e, logCuts)
	}

	_, err = h.WriteAt(body[:4096], 3<<20) // 4 KiB inside a 5 MiB file
	mustOK(t, err)
	df150Commit(t, w)
	if st := w.LastCommit(); st.BlockBytes != 4096 {
		t.Fatalf("a 4 KiB overwrite stored %d bytes", st.BlockBytes)
	}
}

// TestDF150MendExact: what is left of a chunk on both sides of an overwrite stays a part of it while it is much, and is
// written again, exactly, once it is at most a quarter; then the file no longer names the chunk.
func TestDF150MendExact(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	rng := rand.New(rand.NewPCG(150, 3))
	w := df150New(t, s)
	body := df150Bytes(rng, 1<<20)
	for _, c := range []struct {
		left  int64 // of ten parts of the chunk, on each side
		named bool
	}{{4, true}, {1, false}} {
		h := df150Open(t, w, fmt.Sprintf("f%d", c.left))
		want := slices.Clone(body)
		_, err := h.WriteAt(want, 0)
		mustOK(t, err)
		df150Commit(t, w)
		ext, err := w.st.view.extents(h.f.ino, 0, ftMaxFile)
		mustOK(t, err)
		e := ext[len(ext)/2]
		b := df150Bytes(rng, int(e.n-2*(e.n*c.left/10)))
		off := e.start() + e.n*c.left/10
		copy(want[off:], b)
		_, err = h.WriteAt(b, off)
		mustOK(t, err)
		r := df150Commit(t, w)
		ext, err = w.st.view.extents(h.f.ino, 0, ftMaxFile)
		mustOK(t, err)
		if named := slices.ContainsFunc(ext, func(x ftExt) bool { return x.sum == e.sum }); named != c.named {
			t.Fatalf("%d parts left: the chunk is named: %v", 2*c.left, named)
		}
		df150Exact(t, s, r.Tree, r.Gen, func() df150State {
			st := df150State{"": {typ: fs.ModeDir, mode: 0o755}, h.name: {mode: 0o644, nlink: 1, first: h.name, data: string(want)}}
			if c.left == 1 {
				rd, err := s.FileTreeOpenReader(r.Tree, r.Gen-1) // the other file, which this change did not touch
				mustOK(t, err)
				defer rd.Close()
				st["f4"] = df150Through(t, rd)["f4"]
			}
			return st
		}())
	}
}

// TestDF150UnlinkedOpenFile: a file without a name lives as long as a handle, against commits, retention and online
// gc, is in no generation, and is then reclaimed.
func TestDF150UnlinkedOpenFile(t *testing.T) {
	dead := ftDeadBytes
	ftDeadBytes = 0 // what a run deletes goes at once
	defer func() { ftDeadBytes = dead }()
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	rng := rand.New(rand.NewPCG(150, 2))
	w := df150New(t, s)
	body := df150Bytes(rng, 700_000)
	df150Put(t, w, "d/../f"[5:], body)
	mustOK(t, w.Link("f", "g"))
	df150Commit(t, w)
	h := df150Open(t, w, "f")
	ino := h.f.ino
	mustOK(t, w.Remove("f"))
	mustOK(t, w.Rename("g", "h")) // the inode keeps its number and its last name
	if i, err := w.Stat("h"); err != nil || i.Ino != ino || i.Nlink != 1 {
		t.Fatalf("after the rename: %+v %v", i, err)
	}
	mustOK(t, w.Remove("h"))
	extra := df150Bytes(rng, 300_000)
	_, err := h.WriteAt(extra, 600_000)
	mustOK(t, err)
	body = append(body[:600_000], extra...)
	r := df150Commit(t, w)
	if r.Counts != (FileTreeCounts{Dirs: 1}) {
		t.Fatalf("the generation counts %+v", r.Counts)
	}
	df150Put(t, w, "f", []byte("another file")) // the name again, not the inode
	_, err = h.WriteAt([]byte("x"), 0)
	mustOK(t, err)
	body[0] = 'x'
	r = df150Commit(t, w)
	_, err = s.FileTreeRetain(r.Tree, 1)
	mustOK(t, err)
	for range 3 {
		rep, err := s.maintainOnline(context.Background(), b4Opts())
		if err != nil {
			t.Fatalf("%v %+v", err, rep.Issues)
		}
		s.purgeReadCaches()
	}
	got := make([]byte, len(body))
	if n, err := h.ReadAt(got, 0); n != len(body) || err != nil && err != io.EOF || !bytes.Equal(got, body) {
		t.Fatalf("the unlinked file differs: %d %v", n, err)
	}
	if i, err := h.Stat(); err != nil || i.Nlink != 0 || i.Ino != ino {
		t.Fatalf("stat: %+v %v", i, err)
	}
	df150Exact(t, s, r.Tree, r.Gen, df150State{"": {typ: fs.ModeDir, mode: 0o755}, "f": {mode: 0o644, nlink: 1, first: "f", data: "another file"}})
	sums := slices.Clone(w.capSums)
	if len(sums) == 0 {
		t.Fatal("the unlinked file's chunks are not registered")
	}
	mustOK(t, h.Close())
	df150Put(t, w, "g", nil)
	df150Commit(t, w)
	s.sealSegments()
	for range 3 {
		_, err := s.maintainOnline(context.Background(), b4Opts())
		mustOK(t, err)
	}
	for _, c := range sums {
		if _, err := s.casRead(c.sum); err == nil {
			t.Fatal("a chunk outlived the file's last handle")
		}
	}
}

// df150Fixture is a closed store with one tree of several generations, a volume and an object.
func df150Fixture(t *testing.T, seed uint64) (dir, id string, want map[uint64]df150State) {
	t.Helper()
	dir = t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(150, seed))
	w := df150New(t, s)
	want = map[uint64]df150State{}
	cur := df150State{"": {typ: fs.ModeDir, mode: 0o755}, "d": {typ: fs.ModeDir, mode: 0o755, first: "d"}, "d/link": {typ: fs.ModeSymlink, first: "d/link", target: "../f0"}}
	mustOK(t, w.Mkdir("d", 0o755))
	mustOK(t, w.Symlink("../f0", "d/link"))
	for g := range 6 {
		for range 8 {
			p := fmt.Sprintf("d/f%d", rng.IntN(20))
			b := df150Bytes(rng, []int{rng.IntN(300), rng.IntN(200_000)}[rng.IntN(2)])
			df150Put(t, w, p, b)
			cur[p] = df150Entry{mode: 0o644, nlink: 1, first: p, data: string(b)}
		}
		if g == 3 { // a tree, not only runs
			for i := range 1500 {
				p := fmt.Sprintf("d/small%d", i)
				df150Put(t, w, p, []byte(p))
				cur[p] = df150Entry{mode: 0o644, nlink: 1, first: p, data: p}
			}
		}
		want[df150Commit(t, w).Gen] = maps.Clone(cur)
	}
	mustOK(t, w.Close())
	_, err = s.PutObject("b", "o", []byte(cur["d/small7"].data), "", nil)
	mustOK(t, err)
	_, err = s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	return dir, w.id, want
}

func df150All(t testing.TB, s *Store, id string, want map[uint64]df150State) {
	t.Helper()
	for g, st := range want {
		df150Exact(t, s, id, g, st)
	}
}

func TestDF150CrashCuts(t *testing.T) {
	df150Small(t, 2000, 128<<10, 4000)
	for _, point := range []string{hookVolumeBlocksStored, hookVolumeRootStaged, hookVolumeRootRenamed} {
		for _, skip := range []int{0, 1} { // the first or a later occurrence (an uncommitted flush, the commit)
			t.Run(fmt.Sprintf("%s-%d", point, skip), func(t *testing.T) {
				dir, host := t.TempDir(), t.TempDir()
				s, err := OpenStore(dir)
				mustOK(t, err)
				w := df150New(t, s)
				p := &df150Pair{t: t, rng: rand.New(rand.NewPCG(7, uint64(skip))), tree: w, dir: host, names: []string{"a", "b", "c", "d", "e"}, max: 60_000}
				mustOK(t, os.Chmod(host, 0o755))
				for range 200 {
					p.step()
				}
				g1 := df150Commit(t, w)
				old := df150Host(t, host)
				var h *FileTreeFile
				crashed, n := false, 0
				func() {
					defer func() { testHook = nil; crashed = recover() != nil }()
					testHook = func(p string) {
						if p == point {
							if n++; n > skip {
								panic("crash")
							}
						}
					}
					w.Mkdir("new", 0o700)
					h, _ = w.OpenFile("new/file", os.O_RDWR|os.O_CREATE, 0o600)
					h.WriteAt(bytes.Repeat([]byte("new "), 60_000), 0)
					w.Commit()
				}()
				if !crashed && (skip == 0 || point == hookVolumeBlocksStored) {
					t.Fatal("the cut was not reached")
				}
				for _, o := range p.open {
					o.f.Close()
				}
				s.Close()
				s.vols.trees = nil // the crashed writer's lock is abandoned with its process
				_, err = gcCollect(dir, true)
				mustOK(t, err)
				s = OpenStoreT(t, dir)
				neu := maps.Clone(old)
				neu["new"] = df150Entry{typ: fs.ModeDir, mode: 0o700, first: "new"}
				neu["new/file"] = df150Entry{mode: 0o600, nlink: 1, first: "new/file", data: strings.Repeat("new ", 60_000)}
				head, err := s.FileTreeRootAt(g1.Tree, 0)
				mustOK(t, err)
				isNew := !crashed || point == hookVolumeRootRenamed
				if (head.Gen == g1.Gen) == isNew {
					t.Fatalf("after the cut the head is generation %d (new=%v)", head.Gen, isNew)
				}
				df150Exact(t, s, g1.Tree, g1.Gen, old)
				if isNew {
					df150Exact(t, s, g1.Tree, head.Gen, neu)
				}
				if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
					t.Fatalf("verify: %v %+v", err, res)
				}
				again, err := s.FileTreeOpen(g1.Tree, head.Gen)
				mustOK(t, err)
				df150Put(t, again, "after", []byte("again"))
				df150Commit(t, again)
				mustOK(t, again.Close())
			})
		}
	}
}

func TestDF150DamageFailsClosed(t *testing.T) {
	dir0, id, _ := df150Fixture(t, 3)
	for _, what := range []string{"root bit", "root renamed", "stray file", "node", "run", "chunk"} {
		t.Run(what, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "s")
			mustOK(t, exec.Command("cp", "-a", dir0, dir).Run())
			s, err := OpenStore(dir)
			mustOK(t, err)
			s.sealSegments()
			r, err := s.FileTreeRootAt(id, 0)
			mustOK(t, err)
			path := s.rootPath(fileTreeKind, id, 3)
			b, err := os.ReadFile(path)
			mustOK(t, err)
			damage := func(sum [32]byte) {
				loc, ok := s.packLookup(sum)
				if !ok {
					mustOK(t, os.Remove(s.chunkPath(sum)))
					return
				}
				p := s.packSnap().packs[loc.pack].path
				b, err := os.ReadFile(p)
				mustOK(t, err)
				b[int(loc.off)+int(loc.stored)/2] ^= 0x40
				mustOK(t, os.WriteFile(p, b, 0o644))
			}
			switch what {
			case "root bit":
				b[70] ^= 1
				mustOK(t, os.WriteFile(path, b, 0o644))
			case "root renamed":
				mustOK(t, os.WriteFile(s.rootPath(fileTreeKind, id, 2), b, 0o644))
			case "stray file":
				mustOK(t, os.WriteFile(filepath.Join(s.rootDir(fileTreeKind, id), "note.txt"), nil, 0o644))
			case "node":
				damage(r.tree.sum)
			case "run":
				damage(r.runs[0].sum)
			case "chunk":
				ref := df150Decode(t, s, id, r.Gen, map[[32]byte]int{}, map[[32]byte]bool{})
				for _, k := range slices.Sorted(maps.Keys(ref.rows)) {
					if v := ref.rows[k]; k[8] == ftKindExtent && v[0] != ftInline {
						damage([32]byte([]byte(v[1:33])))
						break
					}
				}
			}
			mustOK(t, s.Close())
			s, err = OpenStore(dir)
			mustOK(t, err)
			if res, err := s.Verify(true); err != nil || res.OK() {
				t.Fatalf("deep verify passed: %v", err)
			}
			if what == "node" || what == "run" || what == "chunk" {
				rd, err := s.FileTreeOpenReader(id, 0)
				if err == nil {
					_, err = rd.Digest()
					rd.Close()
				}
				if err == nil {
					t.Fatal("damaged content was read")
				}
			}
			mustOK(t, s.Close())
			if what != "chunk" { // a chunk names nothing, so only it is damage
				before := df150Files(t, dir)
				if _, err := gcCollect(dir, true); err == nil {
					t.Fatal("gc ran over an unreadable root")
				}
				if !maps.Equal(before, df150Files(t, dir)) {
					t.Fatal("a refused gc changed the store")
				}
			}
		})
	}
}

func df150Files(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	for _, d := range []string{"packs", "chunks", "filetrees"} {
		mustOK(t, filepath.WalkDir(filepath.Join(dir, d), func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				fi, ierr := e.Info()
				if ierr != nil {
					return ierr
				}
				out[p] = fi.Size()
			}
			return err
		}))
	}
	return out
}

// TestDF150Fences: the store feature, one writer, expected heads, busy roots, and transports that cannot carry trees.
func TestDF150Fences(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	if slices.Contains(s.formatSnapshot().Features, fileTreeFeature) {
		t.Fatal("a store without trees carries the feature")
	}
	r, err := s.FileTreeCreate()
	mustOK(t, err)
	w, err := s.FileTreeOpen(r.Tree, 1)
	mustOK(t, err)
	if _, err := s.FileTreeOpen(r.Tree, 0); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("a second writer: %v", err)
	}
	if err := s.FileTreeDelete(r.Tree); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("delete under a writer: %v", err)
	}
	mustOK(t, w.Mkdir("d", 0o755))
	df150Commit(t, w)
	if again := df150Commit(t, w); again.Gen != 2 {
		t.Fatalf("a commit without changes made generation %d", again.Gen)
	}
	rd, err := s.FileTreeOpenReader(r.Tree, 1)
	mustOK(t, err)
	if err := s.FileTreeDeleteGeneration(r.Tree, 1); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("delete under a reader: %v", err)
	}
	if err := s.FileTreeDeleteGeneration(r.Tree, 2); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("delete of the head: %v", err)
	}
	mustOK(t, rd.Close())
	mustOK(t, rd.Close())
	mustOK(t, w.Mkdir("lost", 0o755))
	h := df150Open(t, w, "lost/f")
	mustOK(t, w.Close())
	if _, err := h.WriteAt([]byte("x"), 0); !errors.Is(err, errFileTreeClosed) {
		t.Fatalf("write through a closed writer: %v", err)
	}
	mustOK(t, h.Close())
	if _, err := s.FileTreeOpen(r.Tree, 1); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("a stale expected head: %v", err)
	}
	f, err := s.FileTreeFork(r.Tree, 1)
	mustOK(t, err)
	if f.Gen != 1 || f.OriginID != r.Tree || f.OriginGen != 1 || f.Origin != r.Commitment() {
		t.Fatalf("fork: %+v", f)
	}
	mustOK(t, s.FileTreeDelete(f.Tree))
	if ids, err := s.FileTrees(); err != nil || !slices.Equal(ids, []string{r.Tree}) {
		t.Fatalf("trees %v %v", ids, err)
	}
	mustOK(t, s.Close())
	var sf storeFormat
	b, err := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	mustOK(t, err)
	mustOK(t, json.Unmarshal(b, &sf))
	if !slices.Contains(sf.Features, fileTreeFeature) {
		t.Fatalf("features %v", sf.Features)
	}
	// The engine before this feature must refuse the store. DF150_OLD_ENGINE names such a binary.
	if old := os.Getenv("DF150_OLD_ENGINE"); old != "" {
		if out, err := exec.Command(old, "verify", "-store", dir).CombinedOutput(); err == nil || !strings.Contains(string(out), fileTreeFeature) {
			t.Fatalf("the old engine did not refuse: %v\n%s", err, out)
		}
	}
	if err := copyLegacyStore(dir, filepath.Join(t.TempDir(), "legacy")); err == nil {
		t.Fatal("a legacy copy dropped the tree")
	}
	s, err = OpenStoreShared(dir)
	mustOK(t, err)
	defer s.Close()
	if _, err := s.FileTreeCreate(); err == nil {
		t.Fatal("a read-only store created a tree")
	}
	if _, err := s.FileTreeFork(r.Tree, 0); err == nil {
		t.Fatal("a read-only store forked a tree")
	}
}

func TestDF150Bundle(t *testing.T) {
	dir, id, want := df150Fixture(t, 5)
	s := OpenStoreT(t, dir)
	export := func(gen, base uint64) []byte {
		var b bytes.Buffer
		res, err := s.FileTreeBundleExport(id, gen, base, &b)
		mustOK(t, err)
		if res.BundleBytes != int64(b.Len()) {
			t.Fatalf("reported %d bytes, wrote %d", res.BundleBytes, b.Len())
		}
		return b.Bytes()
	}
	d := OpenStoreT(t, t.TempDir())
	take := func(b []byte, ok bool, status string) {
		t.Helper()
		res, err := d.FileTreeBundleImport(bytes.NewReader(b), false)
		if (err == nil) != ok || ok && res.Status != status {
			t.Fatalf("import: %v %+v", err, res)
		}
	}
	full, inc := export(2, 0), export(5, 2)
	take(inc, false, "")
	take(full[:len(full)-40], false, "")
	for _, at := range []int{3, 90, 400, len(full) / 2, len(full) - 3} {
		bad := slices.Clone(full)
		bad[at] ^= 4
		take(bad, false, "")
	}
	if ids, err := d.FileTrees(); err != nil || len(ids) != 0 {
		t.Fatalf("a refused bundle left %v %v", ids, err)
	}
	take(full, true, "imported")
	take(full, true, "present")
	take(export(3, 0), false, "")
	take(export(4, 3), false, "")
	take(inc, true, "imported")
	df150Exact(t, d, id, 2, want[2])
	df150Exact(t, d, id, 5, want[5])
	if len(inc) > len(export(5, 0))*9/10 {
		t.Fatalf("incremental %d of %d bytes", len(inc), len(export(5, 0)))
	}
	res, err := d.FileTreeBundleImport(bytes.NewReader(full), true)
	mustOK(t, err)
	df150Exact(t, d, res.Root.Tree, 1, want[2])
	if _, err := d.VolumeBundleImport(bytes.NewReader(full), false); err == nil {
		t.Fatal("a tree was imported as a volume")
	}
	if r, err := d.Verify(true); err != nil || !r.OK() || r.FileTreeRootCount != 3 {
		t.Fatalf("verify: %v %+v", err, r)
	}
}

// TestDF150CheckFindsBrokenMaps: rows that are each valid but do not make a file system are refused as a whole, by
// Check and so by a bundle import.
func TestDF150CheckFindsBrokenMaps(t *testing.T) {
	s, d := OpenStoreT(t, t.TempDir()), OpenStoreT(t, t.TempDir())
	inode := func(n ftInode) []byte { return n.encode() }
	dir := func(parent uint64) []byte { return inode(ftInode{typ: ftDir, mode: 0o755, nlink: 1, parent: parent}) }
	file := func(links uint32, size int64) []byte { return inode(ftInode{typ: ftFile, nlink: links, size: size}) }
	ext := func(end int64, n int) []byte {
		e := ftExt{end: end, n: int64(n), flags: ftChunk, sum: sha256.Sum256(make([]byte, 100)), clen: 100}
		return e.encode()
	}
	base := map[string][]byte{
		ftKey(1, ftKindInode): dir(1), ftEntryKey(1, "d"): ftEncodeEntry(ftDir, 2), ftEntryKey(1, "f"): ftEncodeEntry(ftFile, 3),
		ftKey(2, ftKindInode): dir(1), ftKey(3, ftKindInode): file(1, 200),
	}
	for _, c := range []struct {
		name string
		set  map[string][]byte
		del  string
		ok   bool
	}{
		{"valid", nil, "", true},
		{"no root directory", nil, ftKey(1, ftKindInode), false},
		{"no inode row", nil, ftKey(3, ftKindInode), false},
		{"no name", nil, ftEntryKey(1, "f"), false},
		{"link count", map[string][]byte{ftKey(3, ftKindInode): file(2, 200)}, "", false},
		{"entry type", map[string][]byte{ftEntryKey(1, "f"): ftEncodeEntry(ftLink, 3)}, "", false},
		{"entries in a file", map[string][]byte{ftEntryKey(3, "f"): ftEncodeEntry(ftFile, 3), ftKey(3, ftKindInode): file(2, 200)}, "", false},
		{"wrong parent", map[string][]byte{ftKey(2, ftKindInode): dir(5)}, "", false},
		{"cycle", map[string][]byte{ftKey(5, ftKindInode): dir(6), ftKey(6, ftKindInode): dir(5), ftEntryKey(5, "x"): ftEncodeEntry(ftDir, 6), ftEntryKey(6, "x"): ftEncodeEntry(ftDir, 5)}, "", false},
		{"two names of a directory", map[string][]byte{ftEntryKey(1, "e"): ftEncodeEntry(ftDir, 2)}, "", false},
		{"overlapping extents", map[string][]byte{ftExtentKey(3, 100): ext(100, 100), ftExtentKey(3, 150): ext(150, 100)}, "", false},
		{"extent past the end", map[string][]byte{ftExtentKey(3, 201): ext(201, 100)}, "", false},
		{"number not given out", map[string][]byte{ftKey(99, ftKindInode): file(1, 0), ftEntryKey(1, "z"): ftEncodeEntry(ftFile, 99)}, "", false},
	} {
		rows := maps.Clone(base)
		maps.Copy(rows, c.set)
		delete(rows, c.del)
		var sorted []ftRow
		counts := FileTreeCounts{}
		for _, k := range slices.Sorted(maps.Keys(rows)) {
			sorted = append(sorted, ftRow{k, rows[k]})
			if k[8] == ftKindInode {
				in, err := ftDecodeInode(rows[k])
				mustOK(t, err)
				switch in.typ {
				case ftFile:
					counts.Files, counts.Bytes = counts.Files+1, counts.Bytes+in.size
				case ftDir:
					counts.Dirs++
				}
			}
		}
		k := s.newVolSink(0, &VolumeCommitStats{})
		z := make([]byte, 100)
		mustOK(t, k.put(sha256.Sum256(z), z, false))
		tree, err := ftEditTree(s, k, volRef{}, sorted)
		mustOK(t, err)
		mustOK(t, k.flush())
		r := &FileTreeRoot{Tree: newUUIDv7(), Gen: 1, Created: time.Now(), nextIno: 50, tree: tree, Counts: counts}
		mustOK(t, s.ftPublish(r, nil))
		rd, err := s.FileTreeOpenReader(r.Tree, 1)
		mustOK(t, err)
		if err := rd.Check(); (err == nil) != c.ok {
			t.Fatalf("%s: check says %v", c.name, err)
		}
		mustOK(t, rd.Close())
		var b bytes.Buffer
		_, err = s.FileTreeBundleExport(r.Tree, 1, 0, &b)
		mustOK(t, err)
		if _, err := d.FileTreeBundleImport(&b, false); (err == nil) != c.ok {
			t.Fatalf("%s: import says %v", c.name, err)
		}
	}
}

// TestDF150SyncAndExport: a host directory survives the way in and out, and a second sync reads only what changed.
func TestDF150SyncAndExport(t *testing.T) {
	src := t.TempDir()
	rng := rand.New(rand.NewPCG(150, 9))
	put := func(p string, b []byte) {
		t.Helper()
		mustOK(t, os.MkdirAll(filepath.Dir(filepath.Join(src, p)), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(src, p), b, 0o644))
	}
	for i := range 60 {
		put(fmt.Sprintf("d%d/f%d", i%7, i), df150Bytes(rng, []int{0, 100, 3000, 200_000}[i%4]))
	}
	put("tool", df150Bytes(rng, 10))
	mustOK(t, os.Chmod(filepath.Join(src, "tool"), 0o755))
	mustOK(t, syscall.Chmod(filepath.Join(src, "d1"), 0o2750))
	mustOK(t, os.Symlink("../tool", filepath.Join(src, "d1", "ln")))
	mustOK(t, os.Link(filepath.Join(src, "d1/f1"), filepath.Join(src, "d2/hard")))
	mustOK(t, os.Mkdir(filepath.Join(src, "empty"), 0o700))
	sparse, err := os.Create(filepath.Join(src, "sparse"))
	mustOK(t, err)
	_, err = sparse.WriteAt([]byte("middle"), 5<<20)
	mustOK(t, err)
	mustOK(t, sparse.Truncate(1<<30))
	mustOK(t, sparse.Close())
	old := time.Unix(-86400, 123456789)
	mustOK(t, os.Chtimes(filepath.Join(src, "tool"), old, old))
	small := func() df150State { // the big sparse file is compared by its size and holes
		st := df150Host(t, src)
		return st
	}
	s := OpenStoreT(t, t.TempDir())
	w := df150New(t, s)
	res, err := w.SyncDir(src, "in/here", FileTreeSyncOptions{})
	mustOK(t, err)
	if res.BytesRead > 8<<20 || res.Seen != 60+7+5 {
		t.Fatalf("first sync: %+v", res)
	}
	r := df150Commit(t, w)
	back := func(r *FileTreeRoot) string {
		rd, err := s.FileTreeOpenReader(r.Tree, r.Gen)
		mustOK(t, err)
		defer rd.Close()
		mustOK(t, rd.Check())
		out := filepath.Join(t.TempDir(), "out")
		_, err = rd.Export("in/here", out, false)
		mustOK(t, err)
		if d := small().diff(df150Host(t, out)); d != "" {
			t.Fatalf("export:\n%s", d)
		}
		mustOK(t, filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			a, _ := os.Lstat(p)
			rel, _ := filepath.Rel(src, p)
			b, err := os.Lstat(filepath.Join(out, rel))
			if err == nil && d.Type() != fs.ModeSymlink && !a.ModTime().Equal(b.ModTime()) {
				t.Fatalf("%s: time %v, want %v", rel, b.ModTime(), a.ModTime())
			}
			return err
		}))
		fi, err := os.Stat(filepath.Join(out, "sparse"))
		mustOK(t, err)
		if fi.Sys().(*syscall.Stat_t).Blocks > 2048 {
			t.Fatal("the hole was filled")
		}
		if _, err := rd.Export("in/here", out, false); !errors.Is(err, fs.ErrExist) {
			t.Fatalf("export over an existing directory: %v", err)
		}
		return out
	}
	back(r)
	res, err = w.SyncDir(src, "in/here", FileTreeSyncOptions{})
	if err != nil || res.BytesRead+res.Created+res.Updated+res.Removed+res.Attrs != 0 {
		t.Fatalf("a second sync: %+v %v", res, err)
	}
	before, err := w.Stat("in/here/d3/f3")
	mustOK(t, err)
	put("d3/f3", df150Bytes(rng, 5000))
	put("d9/new", []byte("n"))
	mustOK(t, os.RemoveAll(filepath.Join(src, "d4")))
	mustOK(t, os.Remove(filepath.Join(src, "d5/f5"))) // a file becomes a directory
	put("d5/f5/below", []byte("b"))
	put("d2/hard.tmp", []byte("no longer the same file"))
	mustOK(t, os.Rename(filepath.Join(src, "d2/hard.tmp"), filepath.Join(src, "d2/hard")))
	mustOK(t, os.Link(filepath.Join(src, "tool"), filepath.Join(src, "tool2")))
	mustOK(t, os.Truncate(filepath.Join(src, "sparse"), 6<<20))
	mustOK(t, os.Chmod(filepath.Join(src, "empty"), 0o711))
	res, err = w.SyncDir(src, "in/here", FileTreeSyncOptions{})
	mustOK(t, err)
	if after, err := w.Stat("in/here/d3/f3"); err != nil || after.Ino != before.Ino || after.Size != 5000 {
		t.Fatalf("a changed file: %+v, was %+v", after, before)
	}
	t.Logf("%+v", res)
	r2 := df150Commit(t, w)
	back(r2)
	mustOK(t, syscall.Mkfifo(filepath.Join(src, "fifo"), 0o600))
	if res, err := w.SyncDir(src, "in/here", FileTreeSyncOptions{}); err != nil || res.Created != 1 { // since DF197
		t.Fatalf("a FIFO: %+v %v", res, err)
	}
	if i, err := w.Stat("in/here/fifo"); err != nil || i.Type != fs.ModeNamedPipe || i.Mode != 0o600 {
		t.Fatalf("a FIFO: %+v %v", i, err)
	}
	res, err = w.SyncDir(src, "in/here", FileTreeSyncOptions{SkipSpecial: true})
	if err != nil || !slices.Equal(res.Skipped, []string{"in/here/fifo"}) {
		t.Fatalf("skip special: %+v %v", res, err)
	}
}

// TestDF150SharedHandles: goroutines use handles of the same files, change the namespace, commit, read old
// generations and collect garbage at once. Every range has one writer, so its bytes are known.
func TestDF150SharedHandles(t *testing.T) {
	df150Small(t, 6<<10, 256<<10, 8<<10)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	w := df150New(t, s)
	const workers, span, files = 4, 40_000, 3
	for i := range files {
		df150Put(t, w, fmt.Sprintf("f%d", i), make([]byte, workers*span))
	}
	df150Commit(t, w)
	fail := make(chan error, 2*workers+2)
	stop := make(chan struct{})
	var wg, bg sync.WaitGroup
	for id := range workers {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(151, uint64(id)))
			var hs [files]*FileTreeFile
			var mine [files][]byte
			for i := range hs {
				h, err := w.OpenFile(fmt.Sprintf("f%d", i), os.O_RDWR, 0)
				if err != nil {
					fail <- err
					return
				}
				defer h.Close()
				hs[i], mine[i] = h, make([]byte, span)
			}
			for n := range 120 {
				i := rng.IntN(files)
				off, b := rng.IntN(span-1), df150Payload(rng, 1+rng.IntN(9000))
				b = b[:min(len(b), span-off)]
				if _, err := hs[i].WriteAt(b, int64(id*span+off)); err != nil {
					fail <- err
					return
				}
				copy(mine[i][off:], b)
				got := make([]byte, span)
				if _, err := hs[i].ReadAt(got, int64(id*span)); err != nil && err != io.EOF || !bytes.Equal(got, mine[i]) {
					fail <- fmt.Errorf("worker %d read other bytes than it wrote: %v", id, err)
					return
				}
				p := fmt.Sprintf("w%d", id)
				if err := errors.Join(w.Mkdir(p, 0o755), w.Rename(p, p+"x"), w.Remove(p+"x")); err != nil {
					fail <- err
					return
				}
				if n == 60 && id == 0 { // the others go on with a file that has no name
					if err := w.Remove("f2"); err != nil {
						fail <- err
						return
					}
				}
				if n%9 == 0 {
					if err := hs[i].Sync(); err != nil {
						fail <- err
						return
					}
				}
			}
		})
	}
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if rep, err := s.maintainOnline(context.Background(), b4Opts()); err != nil && !errors.Is(err, errMaintWait) {
				fail <- fmt.Errorf("%w %+v", err, rep.Issues)
				return
			}
			if _, err := s.FileTreeRetain(w.id, 2); err != nil {
				fail <- err
				return
			}
		}
	})
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			r, err := s.FileTreeOpenReader(w.id, 0)
			if errors.Is(err, errNoSuchFileTree) {
				continue // deleted by retention between the listing and the open
			}
			if err == nil {
				err = r.Check()
				if err == nil {
					_, err = r.Digest()
				}
				r.Close()
			}
			if err != nil {
				fail <- err
				return
			}
		}
	})
	wg.Wait()
	close(stop)
	bg.Wait()
	select {
	case err := <-fail:
		t.Fatal(err)
	default:
	}
	r := df150Commit(t, w)
	if r.Counts != (FileTreeCounts{Files: 2, Dirs: 1, Bytes: 2 * workers * span}) {
		t.Fatalf("counts %+v", r.Counts)
	}
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

func FuzzDF150Decoders(f *testing.F) {
	r := &FileTreeRoot{Tree: "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b", Gen: 2, Created: time.Unix(1, 2), ParentGen: 1, Parent: [32]byte{1}, nextIno: 9,
		Counts: FileTreeCounts{1, 2, 3, 4}, tree: volRef{[32]byte{2}, 90, 1}, runs: []volRef{{[32]byte{3}, 60, volRunLevel}}}
	r.seal()
	f.Add(r.raw)
	in := ftInode{typ: ftFile, mode: 0o644, nlink: 1, size: 300, sec: -5, nsec: 7}
	e := ftExt{end: 300, n: 200, flags: ftChunk, sum: [32]byte{4}, clen: 500, off: 100}
	i := ftExt{end: 3, n: 3, data: []byte("abc")}
	leaf := &ftNode{keys: []string{ftKey(1, ftKindInode), ftEntryKey(1, "name"), ftEntryKey(1, "name2"), ftExtentKey(2, 3), ftExtentKey(2, 300)},
		vals: [][]byte{in.encode(), ftEncodeEntry(ftFile, 2), ftEncodeEntry(ftDir, 3), i.encode(), e.encode()}}
	f.Add(leaf.encode())
	leaf.level, leaf.vals[1] = volRunLevel, nil
	f.Add(leaf.encode())
	f.Add((&ftNode{level: 1, keys: leaf.keys[:2], kids: []volRef{{n: 50}, {n: 60}}}).encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if r, err := parseFileTreeRoot(b); err == nil && !bytes.Equal(r.raw, b) {
			t.Fatal("root accepted but not canonical")
		}
		for _, level := range []uint8{0, 1, 2, volRunLevel} {
			n, err := parseFTNode(b, level)
			if err != nil {
				continue
			}
			if !bytes.Equal(n.encode(), b) {
				t.Fatal("node accepted but not canonical")
			}
			if !slices.IsSorted(n.keys) {
				t.Fatal("keys out of order")
			}
			if _, err := ftParseEdges(b, level); err != nil {
				t.Fatalf("edges of an accepted node: %v", err)
			}
			for i, v := range n.vals {
				if v == nil {
					continue
				}
				var again []byte
				switch n.keys[i][8] {
				case ftKindInode:
					x, _ := ftDecodeInode(v)
					again = x.encode()
				case ftKindEntry:
					typ, ino, _ := ftDecodeEntry(v)
					again = ftEncodeEntry(typ, ino)
				case ftKindExtent:
					x, _ := ftDecodeExtent(n.keys[i], v)
					again = x.encode()
				}
				if !bytes.Equal(again, v) {
					t.Fatal("row accepted but not canonical")
				}
			}
		}
	})
}
