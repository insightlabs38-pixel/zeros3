//go:build f30lab

// F30 lab: independent state oracles (a sparse byte model for volumes, a
// pointer-tree model for the file system), workload generators and trace
// parsers. The oracles share no code with the systems they check.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// ---------------------------------------------------------------------------
// block

type bop struct {
	Kind byte // 'W' write, 'Z' write zeroes, 'T' trim, 'F' flush, 'S' snapshot/clone
	Off  uint64
	N    int
	FUA  bool
	Seed uint64 // data: deterministic bytes from (Seed, offset)
}

// bdata produces the bytes of a write: deterministic, partly compressible
// (half of each 512-byte sector repeats), never all zero.
func bdata(seed uint64, off uint64, n int) []byte {
	b := make([]byte, n)
	for s := 0; s < n; s += 512 {
		r := rand.New(rand.NewPCG(seed, off+uint64(s)))
		e := min(s+512, n)
		for i := s; i < e; i += 8 {
			v := r.Uint64() | 1
			for j := 0; j < 8 && i+j < e; j++ {
				b[i+j] = byte(v >> (8 * j))
			}
		}
		if e-s > 256 {
			copy(b[s+256:e], b[s:s+256])
		}
	}
	return b
}

// bmodel is the oracle for a volume: 4 KiB pages, absent = zero.
type bmodel struct {
	cap   uint64
	tpage uint64 // trim granularity of the volume under test
	pages map[uint64][]byte
}

func newBModel(cap, tpage uint64) *bmodel {
	return &bmodel{cap: cap, tpage: tpage, pages: map[uint64][]byte{}}
}

func (m *bmodel) clone() *bmodel {
	c := newBModel(m.cap, m.tpage)
	for k, v := range m.pages {
		c.pages[k] = v // pages are replaced, never edited in place
	}
	return c
}

func (m *bmodel) set(off uint64, data []byte, zero bool, n int) {
	for n > 0 {
		pi, po := off/4096, off%4096
		k := int(min(uint64(n), 4096-po))
		old := m.pages[pi]
		pg := make([]byte, 4096)
		copy(pg, old)
		if zero {
			clear(pg[po : po+uint64(k)])
		} else {
			copy(pg[po:], data[:k])
			data = data[k:]
		}
		if xAllZero(pg) {
			delete(m.pages, pi)
		} else {
			m.pages[pi] = pg
		}
		off += uint64(k)
		n -= k
	}
}

func (m *bmodel) apply(o bop) {
	switch o.Kind {
	case 'W':
		m.set(o.Off, bdata(o.Seed, o.Off, o.N), false, o.N)
	case 'Z':
		m.set(o.Off, nil, true, o.N)
	case 'T':
		first := (o.Off + m.tpage - 1) / m.tpage * m.tpage
		end := (o.Off + uint64(o.N)) / m.tpage * m.tpage
		if end > first {
			m.set(first, nil, true, int(end-first))
		}
	}
}

func (m *bmodel) digest() string {
	keys := make([]uint64, 0, len(m.pages))
	for k := range m.pages {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	h := sha256.New()
	var b [8]byte
	for _, k := range keys {
		binary.BigEndian.PutUint64(b[:], k)
		h.Write(b[:])
		h.Write(m.pages[k])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// volumeDigest reads a volume the same way: every non-zero 4 KiB page.
func volumeDigest(v *xvVolume, span uint64) (string, error) {
	h := sha256.New()
	var b [8]byte
	buf := make([]byte, 1<<20)
	for off := uint64(0); off < span; off += uint64(len(buf)) {
		n := min(uint64(len(buf)), span-off)
		if err := v.Read(buf[:n], off); err != nil {
			return "", err
		}
		for p := uint64(0); p < n; p += 4096 {
			pg := buf[p : p+4096]
			if !xAllZero(pg) {
				binary.BigEndian.PutUint64(b[:], (off+p)/4096)
				h.Write(b[:])
				h.Write(pg)
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// block workload profiles
type bprof struct {
	Name      string
	Cap       uint64
	Ops       int
	FlushEach int // writes per flush (0: flush only at end)
}

func zipfIdx(r *rand.Rand, n uint64, s float64) uint64 {
	// skewed toward low indices: x = n * u^(1/(1-s))
	x := uint64(float64(n) * math.Pow(r.Float64(), 1/(1-s)))
	if x >= n {
		x = n - 1
	}
	return x
}

// genBlock produces a deterministic op list for a named profile.
func genBlock(profile string, seed uint64, cap uint64, nops int) []bop {
	r := rand.New(rand.NewPCG(seed, 0xF30))
	var ops []bop
	ds := seed << 20
	w := func(off uint64, n int) {
		ds++
		ops = append(ops, bop{Kind: 'W', Off: off, N: n, Seed: ds})
	}
	sec := func(x uint64) uint64 { return x / 512 * 512 }
	switch profile {
	case "rand4k": // small random overwrite over 1 GiB, flush every 8 writes
		span := min(cap, 1<<30) / 4096
		for i := 0; i < nops; i++ {
			w(r.Uint64N(span)*4096, 4096)
			if i%8 == 7 {
				ops = append(ops, bop{Kind: 'F'})
			}
		}
	case "rand4k_sync": // every write is FUA (database-like)
		span := min(cap, 1<<30) / 4096
		for i := 0; i < nops; i++ {
			ds++
			ops = append(ops, bop{Kind: 'W', Off: r.Uint64N(span) * 4096, N: 4096, Seed: ds, FUA: true})
		}
	case "rand512": // sub-page sector writes
		span := min(cap, 1<<30) / 512
		for i := 0; i < nops; i++ {
			w(r.Uint64N(span)*512, 512)
			if i%16 == 15 {
				ops = append(ops, bop{Kind: 'F'})
			}
		}
	case "seq": // sequential 256 KiB writes, flush every 4 MiB
		off := uint64(0)
		for i := 0; i < nops; i++ {
			if off+256<<10 > cap {
				off = 0
			}
			w(off, 256<<10)
			off += 256 << 10
			if i%16 == 15 {
				ops = append(ops, bop{Kind: 'F'})
			}
		}
	case "sparse": // scattered writes over the whole (large) capacity
		for i := 0; i < nops; i++ {
			w(sec(r.Uint64N(cap-65536)), 4096*int(1+r.IntN(4)))
			if i%8 == 7 {
				ops = append(ops, bop{Kind: 'F'})
			}
		}
	case "burst": // bursts of 256 writes in a 16 MiB window, then flush
		for i := 0; i < nops; i++ {
			base := (uint64(i/256) * (16 << 20)) % min(cap, 4<<30)
			w(base+r.Uint64N(4096)*4096, 4096)
			if i%256 == 255 {
				ops = append(ops, bop{Kind: 'F'})
			}
		}
	case "churn": // hot set rewritten, discards and zeroing
		span := min(cap, 64<<20) / 4096
		for i := 0; i < nops; i++ {
			switch x := r.IntN(10); {
			case x < 7:
				w(r.Uint64N(span)*4096, 4096*int(1+r.IntN(2)))
			case x < 9:
				ops = append(ops, bop{Kind: 'T', Off: r.Uint64N(span) * 4096, N: 4096 * (1 + r.IntN(32))})
			default:
				ops = append(ops, bop{Kind: 'Z', Off: sec(r.Uint64N(span * 4096)), N: 512 * (1 + r.IntN(64))})
			}
			if i%8 == 7 {
				ops = append(ops, bop{Kind: 'F'})
			}
		}
	case "mixed": // zipf-hot 4 KiB overwrites, cold 64 KiB writes, reads elsewhere
		span := min(cap, 1<<30) / 4096
		for i := 0; i < nops; i++ {
			if r.IntN(10) < 8 {
				w(zipfIdx(r, span, 0.9)*4096, 4096)
			} else {
				w(r.Uint64N(span-16)*4096, 65536)
			}
			if i%8 == 7 {
				ops = append(ops, bop{Kind: 'F'})
			}
		}
	case "snap": // random overwrite with a snapshot every 512 writes
		span := min(cap, 256<<20) / 4096
		for i := 0; i < nops; i++ {
			w(r.Uint64N(span)*4096, 4096)
			if i%8 == 7 {
				ops = append(ops, bop{Kind: 'F'})
			}
			if i%512 == 511 {
				ops = append(ops, bop{Kind: 'S'})
			}
		}
	default:
		panic("unknown block profile " + profile)
	}
	ops = append(ops, bop{Kind: 'F'})
	return ops
}

// traceBlock parses an strace log of one file's pwrite64/write/fsync/
// fdatasync/fallocate calls into block ops (offsets rounded to sectors).
// Each sync call becomes a flush.
func traceBlock(path string, fileSuffix string, cap uint64) ([]bop, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fds := map[string]bool{}
	pos := map[string]uint64{}
	reOpen := regexp.MustCompile(`openat\([^,]+, "([^"]+)", ([^)]*)\)\s+=\s+(\d+)`)
	rePw := regexp.MustCompile(`^(?:\d+ +)?pwrite64\((\d+)(?:<[^>]*>)?,.*, (\d+), (\d+)\)\s+=\s+(\d+)`)
	reW := regexp.MustCompile(`^(?:\d+ +)?write\((\d+)(?:<[^>]*>)?,.*, (\d+)\)\s+=\s+(\d+)`)
	reSync := regexp.MustCompile(`^(?:\d+ +)?f(?:data)?sync\((\d+)(?:<[^>]*>)?\)\s+=\s+0`)
	reLseek := regexp.MustCompile(`^(?:\d+ +)?lseek\((\d+)(?:<[^>]*>)?, (-?\d+), SEEK_(SET|CUR|END)\)\s+=\s+(\d+)`)
	reClose := regexp.MustCompile(`^(?:\d+ +)?close\((\d+)(?:<[^>]*>)?\)\s+=\s+0`)
	reFall := regexp.MustCompile(`^(?:\d+ +)?fallocate\((\d+)(?:<[^>]*>)?, ([^,]+), (\d+), (\d+)\)\s+=\s+0`)
	var ops []bop
	var ds uint64 = 0x7ace
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		ln := sc.Text()
		if m := reOpen.FindStringSubmatch(ln); m != nil {
			if strings.HasSuffix(m[1], fileSuffix) {
				fds[m[3]] = true
				pos[m[3]] = 0
			}
			continue
		}
		if m := reClose.FindStringSubmatch(ln); m != nil {
			delete(fds, m[1])
			continue
		}
		emit := func(off uint64, n int) {
			if n <= 0 {
				return
			}
			s := off / 512 * 512
			e := (off + uint64(n) + 511) / 512 * 512
			if e > cap {
				return
			}
			ds++
			ops = append(ops, bop{Kind: 'W', Off: s, N: int(e - s), Seed: ds})
		}
		if m := rePw.FindStringSubmatch(ln); m != nil && fds[m[1]] {
			n, _ := strconv.Atoi(m[4])
			off, _ := strconv.ParseUint(m[3], 10, 64)
			emit(off, n)
			continue
		}
		if m := reW.FindStringSubmatch(ln); m != nil && fds[m[1]] {
			n, _ := strconv.Atoi(m[3])
			emit(pos[m[1]], n)
			pos[m[1]] += uint64(n)
			continue
		}
		if m := reLseek.FindStringSubmatch(ln); m != nil && fds[m[1]] {
			p, _ := strconv.ParseUint(m[4], 10, 64)
			pos[m[1]] = p
			continue
		}
		if m := reFall.FindStringSubmatch(ln); m != nil && fds[m[1]] && strings.Contains(m[2], "PUNCH_HOLE") {
			off, _ := strconv.ParseUint(m[3], 10, 64)
			n, _ := strconv.Atoi(m[4])
			ops = append(ops, bop{Kind: 'T', Off: off / 512 * 512, N: n / 512 * 512})
			continue
		}
		if m := reSync.FindStringSubmatch(ln); m != nil && fds[m[1]] {
			ops = append(ops, bop{Kind: 'F'})
		}
	}
	ops = append(ops, bop{Kind: 'F'})
	return ops, sc.Err()
}

// ---------------------------------------------------------------------------
// file system

type fop struct {
	Kind  string // mkdir create write trunc unlink rmdir rename link chmod open close fsync sync
	P, Q  string
	FD    int // index into the workload's descriptor table
	Off   uint64
	N     int
	Mode  uint32
	Excl  bool
	Trunc bool
	W     bool
	Seed  uint64
}

type mNode struct {
	dir    bool
	kids   map[string]*mNode
	parent *mNode
	data   []byte
	mode   uint32
	nlink  int
	opens  int
}

type mFD struct {
	n *mNode
	w bool
}

// fsModel is the oracle: a pointer tree with hard links as shared nodes.
type fsModel struct {
	root *mNode
	fds  map[int]*mFD
}

func newFSModel() *fsModel {
	r := &mNode{dir: true, kids: map[string]*mNode{}, mode: 0o755, nlink: 2}
	r.parent = r
	return &fsModel{root: r, fds: map[int]*mFD{}}
}

func (m *fsModel) resolve(p string) (*mNode, string, *mNode, error) {
	cs, err := splitPathModel(p)
	if err != nil {
		return nil, "", nil, err
	}
	if len(cs) == 0 {
		return nil, "", m.root, nil
	}
	d := m.root
	for _, c := range cs[:len(cs)-1] {
		if !d.dir {
			return nil, "", nil, syscall.ENOTDIR
		}
		n := d.kids[c]
		if n == nil {
			return nil, "", nil, syscall.ENOENT
		}
		d = n
	}
	if !d.dir {
		return nil, "", nil, syscall.ENOTDIR
	}
	name := cs[len(cs)-1]
	return d, name, d.kids[name], nil
}

func splitPathModel(p string) ([]string, error) {
	if len(p) == 0 || p[0] != '/' {
		return nil, syscall.EINVAL
	}
	var out []string
	for _, c := range strings.Split(p[1:], "/") {
		switch {
		case c == "":
		case c == "." || c == ".." || len(c) > 255:
			return nil, syscall.EINVAL
		default:
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *fsModel) unlinkNode(parent *mNode, name string, n *mNode) {
	delete(parent.kids, name)
	n.nlink--
}

// apply runs one op; fd numbers are the workload's own slots.
func (m *fsModel) apply(o fop, read func(n int) []byte) error {
	switch o.Kind {
	case "mkdir":
		d, name, n, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if n != nil || name == "" {
			return syscall.EEXIST
		}
		d.kids[name] = &mNode{dir: true, kids: map[string]*mNode{}, parent: d, mode: o.Mode, nlink: 2}
		d.nlink++
	case "create":
		d, name, n, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if name == "" {
			return syscall.EISDIR
		}
		if n != nil {
			if o.Excl {
				return syscall.EEXIST
			}
			if n.dir {
				return syscall.EISDIR
			}
			if o.Trunc {
				n.data = nil
			}
		} else {
			n = &mNode{mode: o.Mode, nlink: 1}
			d.kids[name] = n
		}
		n.opens++
		m.fds[o.FD] = &mFD{n: n, w: true}
	case "open":
		_, _, n, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if n == nil {
			return syscall.ENOENT
		}
		if n.dir && o.W {
			return syscall.EISDIR
		}
		n.opens++
		m.fds[o.FD] = &mFD{n: n, w: o.W}
	case "write":
		h := m.fds[o.FD]
		if h == nil || !h.w {
			return syscall.EBADF
		}
		if h.n.dir {
			return syscall.EISDIR
		}
		data := bdata(o.Seed, o.Off, o.N)
		if end := o.Off + uint64(o.N); uint64(len(h.n.data)) < end {
			nd := make([]byte, end)
			copy(nd, h.n.data)
			h.n.data = nd
		}
		copy(h.n.data[o.Off:], data)
	case "trunc":
		h := m.fds[o.FD]
		if h == nil {
			return syscall.EBADF
		}
		if !h.w || h.n.dir {
			return syscall.EINVAL
		}
		nd := make([]byte, o.Off)
		copy(nd, h.n.data)
		h.n.data = nd
	case "close":
		h := m.fds[o.FD]
		if h == nil {
			return syscall.EBADF
		}
		delete(m.fds, o.FD)
		h.n.opens--
	case "chmod":
		_, _, n, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if n == nil {
			return syscall.ENOENT
		}
		n.mode = o.Mode
	case "unlink":
		d, name, n, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if n == nil {
			return syscall.ENOENT
		}
		if name == "" || n.dir {
			return syscall.EISDIR
		}
		m.unlinkNode(d, name, n)
	case "rmdir":
		d, name, n, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if name == "" {
			return syscall.EPERM
		}
		if n == nil {
			return syscall.ENOENT
		}
		if !n.dir {
			return syscall.ENOTDIR
		}
		if len(n.kids) > 0 {
			return syscall.ENOTEMPTY
		}
		delete(d.kids, name)
		d.nlink--
	case "link":
		_, _, n, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if n == nil {
			return syscall.ENOENT
		}
		if n.dir {
			return syscall.EPERM
		}
		d2, name2, n2, err := m.resolve(o.Q)
		if err != nil {
			return err
		}
		if n2 != nil || name2 == "" {
			return syscall.EEXIST
		}
		d2.kids[name2] = n
		n.nlink++
	case "rename":
		d1, n1, s, err := m.resolve(o.P)
		if err != nil {
			return err
		}
		if s == nil {
			return syscall.ENOENT
		}
		if n1 == "" {
			return syscall.EINVAL
		}
		d2, n2, t, err := m.resolve(o.Q)
		if err != nil {
			return err
		}
		if n2 == "" {
			return syscall.EINVAL
		}
		if t == s {
			return nil
		}
		if s.dir {
			for a := d2; ; a = a.parent {
				if a == s {
					return syscall.EINVAL
				}
				if a == m.root {
					break
				}
			}
		}
		if t != nil {
			switch {
			case s.dir && !t.dir:
				return syscall.ENOTDIR
			case !s.dir && t.dir:
				return syscall.EISDIR
			case t.dir:
				if len(t.kids) > 0 {
					return syscall.ENOTEMPTY
				}
				delete(d2.kids, n2)
				d2.nlink--
			default:
				m.unlinkNode(d2, n2, t)
			}
		}
		delete(d1.kids, n1)
		d2.kids[n2] = s
		if s.dir && d1 != d2 {
			s.parent = d2
			d1.nlink--
			d2.nlink++
		}
	case "fsync":
		if m.fds[o.FD] == nil {
			return syscall.EBADF
		}
	case "sync":
	default:
		return fmt.Errorf("model: unknown op %q", o.Kind)
	}
	return nil
}

// dump is the canonical visible state: path, type, mode, size, content
// digest, link group. Inode numbers and times are not compared.
func (m *fsModel) dump() string {
	var sb strings.Builder
	groups := map[*mNode]string{}
	var walk func(n *mNode, p string)
	walk = func(n *mNode, p string) {
		if n.dir {
			fmt.Fprintf(&sb, "d %s %o\n", p, n.mode)
			names := make([]string, 0, len(n.kids))
			for k := range n.kids {
				names = append(names, k)
			}
			sort.Strings(names)
			for _, k := range names {
				walk(n.kids[k], strings.TrimSuffix(p, "/")+"/"+k)
			}
			return
		}
		g, ok := groups[n]
		if !ok {
			g = p
			groups[n] = p
		}
		s := sha256.Sum256(n.data)
		fmt.Fprintf(&sb, "f %s %o %d %x %s\n", p, n.mode, len(n.data), s[:8], g)
	}
	walk(m.root, "/")
	return sb.String()
}

// dumpFS produces the same canonical form from the system under test.
func dumpFS(f *xfsFS) (string, error) {
	var sb strings.Builder
	groups := map[uint64]string{}
	var walk func(p string, ino uint64) error
	walk = func(p string, ino uint64) error {
		f.mu.Lock()
		in, err := f.inode(ino)
		f.mu.Unlock()
		if err != nil {
			return err
		}
		if in == nil {
			return fmt.Errorf("dump: missing inode %d at %s", ino, p)
		}
		if in.typ == xfsDir {
			fmt.Fprintf(&sb, "d %s %o\n", p, in.mode)
			f.mu.Lock()
			ents, err := f.readDirIno(ino)
			f.mu.Unlock()
			if err != nil {
				return err
			}
			sort.Slice(ents, func(i, j int) bool { return ents[i].Name < ents[j].Name })
			for _, e := range ents {
				if err := walk(strings.TrimSuffix(p, "/")+"/"+e.Name, e.Ino); err != nil {
					return err
				}
			}
			return nil
		}
		g, ok := groups[ino]
		if !ok {
			g = p
			groups[ino] = p
		}
		buf := make([]byte, in.size)
		if in.size > 0 {
			f.mu.Lock()
			d := f.data[ino]
			if d == nil {
				d = newXD(f.m, xdPolicy{})
				d.t = in.t
			}
			err := d.readAt(buf, 0)
			f.mu.Unlock()
			if err != nil {
				return err
			}
		}
		s := sha256.Sum256(buf)
		fmt.Fprintf(&sb, "f %s %o %d %x %s\n", p, in.mode, in.size, s[:8], g)
		return nil
	}
	err := walk("/", xfsRootIno)
	return sb.String(), err
}

// applyFS runs one op against the system under test with the workload's
// descriptor slots.
func applyFS(f *xfsFS, slots map[int]int, o fop) error {
	switch o.Kind {
	case "mkdir":
		return f.Mkdir(o.P, o.Mode)
	case "create":
		fd, err := f.Create(o.P, o.Mode, o.Excl, o.Trunc)
		if err == nil {
			slots[o.FD] = fd
		}
		return err
	case "open":
		fd, err := f.Open(o.P, o.W)
		if err == nil {
			slots[o.FD] = fd
		}
		return err
	case "write":
		fd, ok := slots[o.FD]
		if !ok {
			return syscall.EBADF
		}
		return f.Write(fd, bdata(o.Seed, o.Off, o.N), o.Off)
	case "trunc":
		fd, ok := slots[o.FD]
		if !ok {
			return syscall.EBADF
		}
		return f.Truncate(fd, o.Off)
	case "close":
		fd, ok := slots[o.FD]
		if !ok {
			return syscall.EBADF
		}
		delete(slots, o.FD)
		return f.Close(fd)
	case "chmod":
		return f.Chmod(o.P, o.Mode)
	case "unlink":
		return f.Unlink(o.P)
	case "rmdir":
		return f.Rmdir(o.P)
	case "link":
		return f.Link(o.P, o.Q)
	case "rename":
		return f.Rename(o.P, o.Q)
	case "fsync":
		fd, ok := slots[o.FD]
		if !ok {
			return syscall.EBADF
		}
		return f.Fsync(fd)
	case "sync":
		return f.Sync()
	}
	return fmt.Errorf("unknown op %q", o.Kind)
}

func errClass(err error) string {
	if err == nil {
		return "ok"
	}
	if e, ok := err.(syscall.Errno); ok {
		return e.Error()
	}
	return "other:" + err.Error()
}

// genFS produces a random POSIX workload over a small name space so that
// collisions, replacements, cross-directory renames and open-unlinked files
// all occur. Every 'syncEvery' ops (0: never) a sync point is placed.
func genFS(seed uint64, nops, syncEvery int) []fop {
	r := rand.New(rand.NewPCG(seed, 0xF5))
	names := []string{"a", "b", "c", "d"}
	gm := newFSModel() // the generator tracks state to pick existing paths often
	existing := func(wantDir int) string {
		var ps []string
		var walk func(n *mNode, p string)
		walk = func(n *mNode, p string) {
			for _, k := range sortedKids(n) {
				c := n.kids[k]
				cp := p + "/" + k
				if wantDir < 0 || (wantDir == 1) == c.dir {
					ps = append(ps, cp)
				}
				if c.dir {
					walk(c, cp)
				}
			}
		}
		walk(gm.root, "")
		if len(ps) == 0 {
			return ""
		}
		return ps[r.IntN(len(ps))]
	}
	rawPath := func() string {
		depth := 1 + r.IntN(3)
		var sb strings.Builder
		for i := 0; i < depth; i++ {
			sb.WriteString("/" + names[r.IntN(len(names))])
		}
		return sb.String()
	}
	path := func() string {
		if r.IntN(10) < 7 {
			if p := existing(-1); p != "" {
				return p
			}
		}
		return rawPath()
	}
	newPath := func() string {
		// a fresh name under an existing directory (or the root)
		d := ""
		if r.IntN(10) < 7 {
			d = existing(1)
		}
		return d + "/" + names[r.IntN(len(names))] + strconv.Itoa(r.IntN(3))
	}
	var ops []fop
	open := map[int]bool{}
	nextSlot := 0
	applied := 0
	anyOpen := func() int {
		if len(open) == 0 {
			return -1
		}
		ks := make([]int, 0, len(open))
		for k := range open {
			ks = append(ks, k)
		}
		sort.Ints(ks)
		return ks[r.IntN(len(ks))]
	}
	for i := 0; i < nops; i++ {
		x := r.IntN(100)
		switch {
		case x < 14:
			ops = append(ops, fop{Kind: "mkdir", P: pick(r, newPath, path), Mode: 0o755})
		case x < 30:
			s := nextSlot
			nextSlot++
			ops = append(ops, fop{Kind: "create", P: pick(r, newPath, path), Mode: 0o644, FD: s, Excl: r.IntN(4) == 0, Trunc: r.IntN(3) == 0})
			open[s] = true
		case x < 46:
			s := anyOpen()
			if s < 0 {
				continue
			}
			n := 1 + r.IntN(9000)
			if r.IntN(4) == 0 {
				n = 1 + r.IntN(200000)
			}
			ops = append(ops, fop{Kind: "write", FD: s, Off: uint64(r.IntN(70000)), N: n, Seed: r.Uint64()})
		case x < 50:
			s := anyOpen()
			if s < 0 {
				continue
			}
			ops = append(ops, fop{Kind: "trunc", FD: s, Off: uint64(r.IntN(80000))})
		case x < 58:
			s := anyOpen()
			if s < 0 {
				continue
			}
			ops = append(ops, fop{Kind: "close", FD: s})
			delete(open, s)
		case x < 66:
			ops = append(ops, fop{Kind: "unlink", P: path()})
		case x < 70:
			ops = append(ops, fop{Kind: "rmdir", P: path()})
		case x < 84:
			ops = append(ops, fop{Kind: "rename", P: path(), Q: pick(r, newPath, path)})
		case x < 90:
			ops = append(ops, fop{Kind: "link", P: path(), Q: pick(r, newPath, path)})
		case x < 93:
			ops = append(ops, fop{Kind: "chmod", P: path(), Mode: uint32(0o600 + r.IntN(0o177))})
		case x < 97:
			s := nextSlot
			nextSlot++
			ops = append(ops, fop{Kind: "open", P: path(), FD: s, W: r.IntN(2) == 0})
			open[s] = true
		default:
			s := anyOpen()
			if s < 0 {
				continue
			}
			ops = append(ops, fop{Kind: "fsync", FD: s})
		}
		if len(ops) > applied {
			gm.apply(ops[len(ops)-1], nil)
			applied = len(ops)
		}
		if syncEvery > 0 && i%syncEvery == syncEvery-1 {
			ops = append(ops, fop{Kind: "sync"})
			applied = len(ops)
		}
	}
	ops = append(ops, fop{Kind: "sync"})
	return ops
}

func pick(r *rand.Rand, a, b func() string) string {
	if r.IntN(2) == 0 {
		return a()
	}
	return b()
}

func sortedKids(n *mNode) []string {
	ks := make([]string, 0, len(n.kids))
	for k := range n.kids {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// isSync tells whether an op is a commit point of the system under test.
func isSync(o fop) bool { return o.Kind == "sync" || o.Kind == "fsync" }

// traceFS converts an strace -f log of a program working under dir into
// file-system ops (paths relative to dir; data synthetic with the recorded
// sizes). Unparsed or out-of-tree calls are skipped.
func traceFS(path, dir string) ([]fop, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rel := func(p string) (string, bool) {
		if !strings.HasPrefix(p, dir) {
			return "", false
		}
		r := strings.TrimPrefix(p, dir)
		if r == "" {
			r = "/"
		}
		if strings.Contains(r, "/./") || strings.Contains(r, "/../") || strings.HasSuffix(r, "/.") {
			return "", false
		}
		return r, true
	}
	type tfd struct {
		slot int
		pos  uint64
	}
	fdmap := map[string]*tfd{} // pid:fd
	cwd := map[string]string{}
	slot := 0
	var ops []fop
	var ds uint64 = 0xF5F5
	reLine := regexp.MustCompile(`^(\d+) +(.*)$`)
	// D matches a directory argument: AT_FDCWD, or a descriptor that strace -y
	// annotated with its path.
	const D = `(AT_FDCWD(?:<[^>]*>)?|\d+<[^>]*>)`
	reOpen := regexp.MustCompile(`^openat\(` + D + `, "([^"]*)", ([A-Z_|]+)(?:, (0\d*))?\)\s+=\s+(\d+)`)
	reW := regexp.MustCompile(`^(?:write|pwrite64)\((\d+)(?:<[^>]*>)?, .*?, (\d+)(?:, (\d+))?\)\s+=\s+(\d+)`)
	reClose := regexp.MustCompile(`^close\((\d+)(?:<[^>]*>)?\)\s+=\s+0`)
	reSync := regexp.MustCompile(`^f(?:data)?sync\((\d+)(?:<[^>]*>)?\)\s+=\s+0`)
	reTrunc := regexp.MustCompile(`^ftruncate\((\d+)(?:<[^>]*>)?, (\d+)\)\s+=\s+0`)
	reMkdir := regexp.MustCompile(`^mkdirat\(` + D + `, "([^"]*)", (0\d*)\)\s+=\s+0`)
	reMkdir2 := regexp.MustCompile(`^mkdir\("([^"]*)", (0\d*)\)\s+=\s+0`)
	reUnlinkat := regexp.MustCompile(`^unlinkat\(` + D + `, "([^"]*)", (0|AT_REMOVEDIR)\)\s+=\s+0`)
	reUnlink := regexp.MustCompile(`^(unlink|rmdir)\("([^"]*)"\)\s+=\s+0`)
	reRenameat := regexp.MustCompile(`^renameat2?\(` + D + `, "([^"]*)", ` + D + `, "([^"]*)"(?:, [A-Z_0|]+)?\)\s+=\s+0`)
	reRename := regexp.MustCompile(`^rename\("([^"]*)", "([^"]*)"\)\s+=\s+0`)
	reLinkat := regexp.MustCompile(`^linkat\(` + D + `, "([^"]*)", ` + D + `, "([^"]*)", 0\)\s+=\s+0`)
	reLink := regexp.MustCompile(`^link\("([^"]*)", "([^"]*)"\)\s+=\s+0`)
	reChmodat := regexp.MustCompile(`^fchmodat\(` + D + `, "([^"]*)", (0\d*)(?:, 0)?\)\s+=\s+0`)
	reChmod := regexp.MustCompile(`^chmod\("([^"]*)", (0\d*)\)\s+=\s+0`)
	reFchmod := regexp.MustCompile(`^fchmod\((\d+)(?:<[^>]*>)?, (0\d*)\)\s+=\s+0`)
	reChdir := regexp.MustCompile(`^chdir\("([^"]*)"\)\s+=\s+0`)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	abs := func(pid, p string) string {
		if strings.HasPrefix(p, "/") {
			return p
		}
		c := cwd[pid]
		if c == "" {
			c = dir
		}
		return strings.TrimSuffix(c, "/") + "/" + p
	}
	at := func(pid, d, p string) string {
		if strings.HasPrefix(p, "/") || strings.HasPrefix(d, "AT_FDCWD") {
			return abs(pid, p)
		}
		i := strings.IndexByte(d, '<')
		return strings.TrimSuffix(d[i+1:len(d)-1], "/") + "/" + p
	}
	mode := func(s string) uint32 {
		v, _ := strconv.ParseUint(s, 8, 32)
		return uint32(v)
	}
	slotPath := map[int]string{}
	for sc.Scan() {
		ln := sc.Text()
		pid := "0"
		if m := reLine.FindStringSubmatch(ln); m != nil {
			pid, ln = m[1], m[2]
		}
		key := func(fd string) string { return pid + ":" + fd }
		if m := reChdir.FindStringSubmatch(ln); m != nil {
			cwd[pid] = abs(pid, m[1])
			continue
		}
		if m := reOpen.FindStringSubmatch(ln); m != nil {
			p, ok := rel(at(pid, m[1], m[2]))
			if !ok || strings.Contains(m[3], "O_DIRECTORY") || strings.Contains(m[3], "O_PATH") {
				continue
			}
			md := uint32(0o644)
			if m[4] != "" {
				md = mode(m[4])
			}
			slot++
			s := slot
			if strings.Contains(m[3], "O_CREAT") {
				ops = append(ops, fop{Kind: "create", P: p, Mode: md, FD: s, Excl: strings.Contains(m[3], "O_EXCL"), Trunc: strings.Contains(m[3], "O_TRUNC")})
			} else {
				w := strings.Contains(m[3], "O_WRONLY") || strings.Contains(m[3], "O_RDWR")
				ops = append(ops, fop{Kind: "open", P: p, FD: s, W: w})
				if w && strings.Contains(m[3], "O_TRUNC") {
					ops = append(ops, fop{Kind: "trunc", FD: s, Off: 0})
				}
			}
			fdmap[key(m[5])] = &tfd{slot: s}
			slotPath[s] = p
			continue
		}
		if m := reW.FindStringSubmatch(ln); m != nil {
			t := fdmap[key(m[1])]
			if t == nil {
				continue
			}
			n, _ := strconv.Atoi(m[4])
			off := t.pos
			if m[3] != "" {
				off, _ = strconv.ParseUint(m[3], 10, 64)
			} else {
				t.pos += uint64(n)
			}
			if n > 0 {
				ds++
				ops = append(ops, fop{Kind: "write", FD: t.slot, Off: off, N: n, Seed: ds})
			}
			continue
		}
		if m := reClose.FindStringSubmatch(ln); m != nil {
			if t := fdmap[key(m[1])]; t != nil {
				ops = append(ops, fop{Kind: "close", FD: t.slot})
				delete(fdmap, key(m[1]))
			}
			continue
		}
		if m := reSync.FindStringSubmatch(ln); m != nil {
			if t := fdmap[key(m[1])]; t != nil {
				ops = append(ops, fop{Kind: "fsync", FD: t.slot})
			}
			continue
		}
		if m := reTrunc.FindStringSubmatch(ln); m != nil {
			if t := fdmap[key(m[1])]; t != nil {
				n, _ := strconv.ParseUint(m[2], 10, 64)
				ops = append(ops, fop{Kind: "trunc", FD: t.slot, Off: n})
			}
			continue
		}
		one := func(kind, full string, md uint32) {
			if rp, ok := rel(full); ok && rp != "/" {
				ops = append(ops, fop{Kind: kind, P: rp, Mode: md})
			}
		}
		two := func(kind, a, b string) {
			ra, ok1 := rel(a)
			rb, ok2 := rel(b)
			if ok1 && ok2 {
				ops = append(ops, fop{Kind: kind, P: ra, Q: rb})
			}
		}
		switch m := (func() []string { return nil })(); {
		case func() bool { m = reMkdir.FindStringSubmatch(ln); return m != nil }():
			one("mkdir", at(pid, m[1], m[2]), mode(m[3]))
		case func() bool { m = reMkdir2.FindStringSubmatch(ln); return m != nil }():
			one("mkdir", abs(pid, m[1]), mode(m[2]))
		case func() bool { m = reUnlinkat.FindStringSubmatch(ln); return m != nil }():
			k := "unlink"
			if m[3] == "AT_REMOVEDIR" {
				k = "rmdir"
			}
			one(k, at(pid, m[1], m[2]), 0)
		case func() bool { m = reUnlink.FindStringSubmatch(ln); return m != nil }():
			one(m[1], abs(pid, m[2]), 0)
		case func() bool { m = reRenameat.FindStringSubmatch(ln); return m != nil }():
			two("rename", at(pid, m[1], m[2]), at(pid, m[3], m[4]))
		case func() bool { m = reRename.FindStringSubmatch(ln); return m != nil }():
			two("rename", abs(pid, m[1]), abs(pid, m[2]))
		case func() bool { m = reLinkat.FindStringSubmatch(ln); return m != nil }():
			two("link", at(pid, m[1], m[2]), at(pid, m[3], m[4]))
		case func() bool { m = reLink.FindStringSubmatch(ln); return m != nil }():
			two("link", abs(pid, m[1]), abs(pid, m[2]))
		case func() bool { m = reChmodat.FindStringSubmatch(ln); return m != nil }():
			one("chmod", at(pid, m[1], m[2]), mode(m[3]))
		case func() bool { m = reChmod.FindStringSubmatch(ln); return m != nil }():
			one("chmod", abs(pid, m[1]), mode(m[2]))
		case func() bool { m = reFchmod.FindStringSubmatch(ln); return m != nil }():
			if t := fdmap[key(m[1])]; t != nil {
				ops = append(ops, fop{Kind: "chmod", P: slotPath[t.slot], Mode: mode(m[2])})
			}
		}
	}
	ops = append(ops, fop{Kind: "sync"})
	return ops, sc.Err()
}

var _ = io.EOF
