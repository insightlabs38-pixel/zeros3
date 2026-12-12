//go:build f30lab

// F30 lab: a persistent file-system namespace on the shared record/root
// primitive. Metadata is a copy-on-write B+tree of hashed nodes; file data is
// an xm extent map per inode; one commit publishes one namespace root (or, in
// the partitioned variant, several per-inode roots in one engine submission).
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"syscall"
)

// ---------------------------------------------------------------------------
// xb: copy-on-write B+tree of hashed nodes

const xbMagic = "XB1"

type xbNode struct {
	leaf bool
	keys [][]byte
	vals [][]byte   // leaf
	kids [][32]byte // interior; keys[i] is the first key below kids[i]
}

func xbEncode(n *xbNode) []byte {
	out := []byte(xbMagic)
	if n.leaf {
		out = append(out, 0)
	} else {
		out = append(out, 1)
	}
	out = binary.AppendUvarint(out, uint64(len(n.keys)))
	for i, k := range n.keys {
		out = binary.AppendUvarint(out, uint64(len(k)))
		out = append(out, k...)
		if n.leaf {
			out = binary.AppendUvarint(out, uint64(len(n.vals[i])))
			out = append(out, n.vals[i]...)
		} else {
			out = append(out, n.kids[i][:]...)
		}
	}
	return out
}

var errXBCorrupt = errors.New("xb: malformed node")

func xbDecode(b []byte) (*xbNode, error) {
	if len(b) < 5 || string(b[:3]) != xbMagic || b[3] > 1 {
		return nil, errXBCorrupt
	}
	n := &xbNode{leaf: b[3] == 0}
	b = b[4:]
	cnt, k := binary.Uvarint(b)
	if k <= 0 || cnt > 1<<20 {
		return nil, errXBCorrupt
	}
	b = b[k:]
	var prev []byte
	for i := uint64(0); i < cnt; i++ {
		l, k := binary.Uvarint(b)
		if k <= 0 || uint64(len(b)-k) < l {
			return nil, errXBCorrupt
		}
		key := b[k : k+int(l) : k+int(l)]
		b = b[k+int(l):]
		if i > 0 && bytes.Compare(prev, key) >= 0 {
			return nil, errXBCorrupt
		}
		prev = key
		n.keys = append(n.keys, key)
		if n.leaf {
			l, k := binary.Uvarint(b)
			if k <= 0 || uint64(len(b)-k) < l || l == 0 {
				return nil, errXBCorrupt
			}
			n.vals = append(n.vals, b[k:k+int(l):k+int(l)])
			b = b[k+int(l):]
		} else {
			if len(b) < 32 {
				return nil, errXBCorrupt
			}
			n.kids = append(n.kids, [32]byte(b[:32]))
			b = b[32:]
		}
	}
	if len(b) != 0 || (!n.leaf && cnt == 0) {
		return nil, errXBCorrupt
	}
	return n, nil
}

type xbTree struct {
	x       *xrStore
	maxNode int
	mu      sync.Mutex
	nodes   map[[32]byte]*xbNode
}

func newXB(x *xrStore, maxNode int) *xbTree {
	return &xbTree{x: x, maxNode: maxNode, nodes: map[[32]byte]*xbNode{}}
}

func (t *xbTree) node(sum [32]byte) (*xbNode, error) {
	t.mu.Lock()
	n, ok := t.nodes[sum]
	t.mu.Unlock()
	if ok {
		return n, nil
	}
	raw, err := t.x.get(sum, true)
	if err != nil {
		return nil, err
	}
	if n, err = xbDecode(raw); err != nil {
		return nil, err
	}
	t.mu.Lock()
	if len(t.nodes) > 1<<16 {
		t.nodes = map[[32]byte]*xbNode{}
	}
	t.nodes[sum] = n
	t.mu.Unlock()
	return n, nil
}

func (t *xbTree) dropCache() {
	t.mu.Lock()
	t.nodes = map[[32]byte]*xbNode{}
	t.mu.Unlock()
}

func xbChild(n *xbNode, key []byte) int {
	i := sort.Search(len(n.keys), func(i int) bool { return bytes.Compare(n.keys[i], key) > 0 })
	if i == 0 {
		return 0
	}
	return i - 1
}

func (t *xbTree) get(root [32]byte, key []byte) ([]byte, error) {
	if root == ([32]byte{}) {
		return nil, nil
	}
	cur := root
	for {
		n, err := t.node(cur)
		if err != nil {
			return nil, err
		}
		if n.leaf {
			i := sort.Search(len(n.keys), func(i int) bool { return bytes.Compare(n.keys[i], key) >= 0 })
			if i < len(n.keys) && bytes.Equal(n.keys[i], key) {
				return n.vals[i], nil
			}
			return nil, nil
		}
		cur = n.kids[xbChild(n, key)]
	}
}

// scan calls fn for every key with the prefix, in order.
func (t *xbTree) scan(root [32]byte, prefix []byte, fn func(k, v []byte) error) error {
	if root == ([32]byte{}) {
		return nil
	}
	var rec func(sum [32]byte) (bool, error)
	rec = func(sum [32]byte) (bool, error) {
		n, err := t.node(sum)
		if err != nil {
			return false, err
		}
		if n.leaf {
			for i, k := range n.keys {
				if bytes.HasPrefix(k, prefix) {
					if err := fn(k, n.vals[i]); err != nil {
						return false, err
					}
				} else if bytes.Compare(k, prefix) > 0 {
					return true, nil
				}
			}
			return false, nil
		}
		start := xbChild(n, prefix)
		for i := start; i < len(n.kids); i++ {
			if i > start && bytes.Compare(n.keys[i], prefix) > 0 && !bytes.HasPrefix(n.keys[i], prefix) {
				return true, nil
			}
			done, err := rec(n.kids[i])
			if err != nil || done {
				return done, err
			}
		}
		return false, nil
	}
	_, err := rec(root)
	return err
}

type xbChange struct {
	key []byte
	val []byte // nil: delete
}

type xbOut struct {
	first []byte
	sum   [32]byte
	n     *xbNode
}

// apply returns the tree with the sorted, unique changes applied.
func (t *xbTree) apply(b *xrBatch, root [32]byte, ch []xbChange) ([32]byte, error) {
	if len(ch) == 0 {
		return root, nil
	}
	var outs []xbOut
	var err error
	if root == ([32]byte{}) {
		outs, err = t.applyNode(b, &xbNode{leaf: true}, ch)
	} else {
		var n *xbNode
		if n, err = t.node(root); err != nil {
			return root, err
		}
		outs, err = t.applyNode(b, n, ch)
	}
	if err != nil {
		return root, err
	}
	for len(outs) > 1 {
		in := &xbNode{}
		for _, o := range outs {
			in.keys = append(in.keys, o.first)
			in.kids = append(in.kids, o.sum)
		}
		outs = t.split(b, in)
	}
	if len(outs) == 0 {
		return [32]byte{}, nil
	}
	// collapse single-child interior roots
	r := outs[0]
	for !r.n.leaf && len(r.n.kids) == 1 {
		n, err := t.node(r.n.kids[0])
		if err != nil {
			return root, err
		}
		r = xbOut{sum: r.n.kids[0], n: n}
	}
	return r.sum, nil
}

func (t *xbTree) persist(b *xrBatch, n *xbNode) xbOut {
	sum := t.x.put(b, xrKindNode, xbEncode(n))
	t.mu.Lock()
	t.nodes[sum] = n
	t.mu.Unlock()
	return xbOut{first: n.keys[0], sum: sum, n: n}
}

func xbEntrySize(n *xbNode, i int) int {
	if n.leaf {
		return 4 + len(n.keys[i]) + len(n.vals[i])
	}
	return 2 + len(n.keys[i]) + 32
}

// split writes n as one or more nodes of at most maxNode encoded bytes.
func (t *xbTree) split(b *xrBatch, n *xbNode) []xbOut {
	total := 8
	for i := range n.keys {
		total += xbEntrySize(n, i)
	}
	parts := (total + t.maxNode - 1) / t.maxNode
	if parts < 1 {
		parts = 1
	}
	target := total / parts
	var outs []xbOut
	cur := &xbNode{leaf: n.leaf}
	sz := 8
	for i := range n.keys {
		es := xbEntrySize(n, i)
		if len(cur.keys) > 0 && (sz+es > t.maxNode || (sz >= target && len(outs) < parts-1)) {
			outs = append(outs, t.persist(b, cur))
			cur, sz = &xbNode{leaf: n.leaf}, 8
		}
		cur.keys = append(cur.keys, n.keys[i])
		if n.leaf {
			cur.vals = append(cur.vals, n.vals[i])
		} else {
			cur.kids = append(cur.kids, n.kids[i])
		}
		sz += es
	}
	if len(cur.keys) > 0 {
		outs = append(outs, t.persist(b, cur))
	}
	return outs
}

func xbSize(n *xbNode) int {
	s := 8
	for i := range n.keys {
		s += xbEntrySize(n, i)
	}
	return s
}

func (t *xbTree) applyNode(b *xrBatch, n *xbNode, ch []xbChange) ([]xbOut, error) {
	if n.leaf {
		m := &xbNode{leaf: true}
		i, j := 0, 0
		for i < len(n.keys) || j < len(ch) {
			switch {
			case j == len(ch) || (i < len(n.keys) && bytes.Compare(n.keys[i], ch[j].key) < 0):
				m.keys = append(m.keys, n.keys[i])
				m.vals = append(m.vals, n.vals[i])
				i++
			case i == len(n.keys) || bytes.Compare(n.keys[i], ch[j].key) > 0:
				if ch[j].val != nil {
					m.keys = append(m.keys, ch[j].key)
					m.vals = append(m.vals, ch[j].val)
				}
				j++
			default:
				if ch[j].val != nil {
					m.keys = append(m.keys, ch[j].key)
					m.vals = append(m.vals, ch[j].val)
				}
				i++
				j++
			}
		}
		if len(m.keys) == 0 {
			return nil, nil
		}
		return t.split(b, m), nil
	}
	// route changes to children
	type grp struct {
		ci     int
		lo, hi int
	}
	var groups []grp
	for j := 0; j < len(ch); {
		ci := xbChild(n, ch[j].key)
		k := j + 1
		for k < len(ch) && xbChild(n, ch[k].key) == ci {
			k++
		}
		groups = append(groups, grp{ci, j, k})
		j = k
	}
	type slot struct {
		first []byte
		sum   [32]byte
		n     *xbNode // non-nil: rewritten in this apply
	}
	var slots []slot
	gi := 0
	for ci := range n.kids {
		if gi < len(groups) && groups[gi].ci == ci {
			c, err := t.node(n.kids[ci])
			if err != nil {
				return nil, err
			}
			outs, err := t.applyNode(b, c, ch[groups[gi].lo:groups[gi].hi])
			if err != nil {
				return nil, err
			}
			for _, o := range outs {
				slots = append(slots, slot{o.first, o.sum, o.n})
			}
			gi++
			continue
		}
		slots = append(slots, slot{first: n.keys[ci], sum: n.kids[ci]})
	}
	// merge a small rewritten child into its neighbour (bounded occupancy)
	for i := 0; i < len(slots); i++ {
		s := slots[i]
		if s.n == nil || xbSize(s.n) >= t.maxNode/4 || len(slots) == 1 {
			continue
		}
		j := i + 1
		if j == len(slots) {
			j = i - 1
		}
		lo, hi := min(i, j), max(i, j)
		a, err := t.loadSlot(slots[lo].n, slots[lo].sum)
		if err != nil {
			return nil, err
		}
		c, err := t.loadSlot(slots[hi].n, slots[hi].sum)
		if err != nil {
			return nil, err
		}
		if a.leaf != c.leaf {
			continue
		}
		mg := &xbNode{leaf: a.leaf}
		mg.keys = append(append(mg.keys, a.keys...), c.keys...)
		if a.leaf {
			mg.vals = append(append(mg.vals, a.vals...), c.vals...)
		} else {
			mg.kids = append(append(mg.kids, a.kids...), c.kids...)
		}
		outs := t.split(b, mg)
		ns := make([]slot, 0, len(slots)+1)
		ns = append(ns, slots[:lo]...)
		for _, o := range outs {
			ns = append(ns, slot{o.first, o.sum, o.n})
		}
		ns = append(ns, slots[hi+1:]...)
		slots = ns
		i = lo
	}
	if len(slots) == 0 {
		return nil, nil
	}
	in := &xbNode{}
	for _, s := range slots {
		in.keys = append(in.keys, s.first)
		in.kids = append(in.kids, s.sum)
	}
	return t.split(b, in), nil
}

func (t *xbTree) loadSlot(n *xbNode, sum [32]byte) (*xbNode, error) {
	if n != nil {
		return n, nil
	}
	return t.node(sum)
}

// walk visits every node record of the tree, and every value.
func (t *xbTree) walk(root [32]byte, fn func(sum [32]byte, n int64) error, val func(k, v []byte) error) error {
	if root == ([32]byte{}) {
		return nil
	}
	raw, err := t.x.get(root, false)
	if err != nil {
		return err
	}
	if err := fn(root, int64(len(raw))); err != nil {
		return err
	}
	n, err := xbDecode(raw)
	if err != nil {
		return err
	}
	if n.leaf {
		for i := range n.keys {
			if err := val(n.keys[i], n.vals[i]); err != nil {
				return err
			}
		}
		return nil
	}
	for _, k := range n.kids {
		if err := t.walk(k, fn, val); err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// xfs: namespace and inodes

const (
	xfsMagic   = "XRF1"
	xfsRootIno = 1
	xfsFile    = 1
	xfsDir     = 2
)

var (
	eNoEnt    = syscall.ENOENT
	eExist    = syscall.EEXIST
	eNotDir   = syscall.ENOTDIR
	eIsDir    = syscall.EISDIR
	eNotEmpty = syscall.ENOTEMPTY
	eInval    = syscall.EINVAL
	eBadF     = syscall.EBADF
	ePerm     = syscall.EPERM
	eIO       = syscall.EIO
)

type xfsInode struct {
	typ    byte
	mode   uint32
	nlink  uint32
	parent uint64 // directories
	size   uint64
	mtime  uint64
	ctime  uint64
	t      xmTree
}

func (in *xfsInode) enc() []byte {
	out := []byte{in.typ}
	out = binary.AppendUvarint(out, uint64(in.mode))
	out = binary.AppendUvarint(out, uint64(in.nlink))
	out = binary.AppendUvarint(out, in.parent)
	out = binary.AppendUvarint(out, in.size)
	out = binary.AppendUvarint(out, in.mtime)
	out = binary.AppendUvarint(out, in.ctime)
	out = binary.AppendUvarint(out, uint64(in.t.depth))
	if in.t.empty() {
		out = append(out, 0)
	} else {
		out = append(out, 1)
		out = append(out, in.t.root[:]...)
		out = binary.AppendUvarint(out, in.t.n)
	}
	return out
}

func decInode(b []byte) (*xfsInode, error) {
	bad := errors.New("xfs: malformed inode")
	if len(b) < 2 {
		return nil, bad
	}
	in := &xfsInode{typ: b[0]}
	b = b[1:]
	vals := make([]uint64, 7)
	for i := range vals {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			return nil, bad
		}
		vals[i], b = v, b[k:]
	}
	in.mode, in.nlink, in.parent, in.size, in.mtime, in.ctime = uint32(vals[0]), uint32(vals[1]), vals[2], vals[3], vals[4], vals[5]
	in.t.depth = int(vals[6])
	if len(b) < 1 {
		return nil, bad
	}
	if b[0] == 1 {
		if len(b) < 33 {
			return nil, bad
		}
		in.t.root = [32]byte(b[1:33])
		v, k := binary.Uvarint(b[33:])
		if k <= 0 || len(b) != 33+k {
			return nil, bad
		}
		in.t.n = v
	} else if len(b) != 1 {
		return nil, bad
	}
	if in.typ != xfsFile && in.typ != xfsDir {
		return nil, bad
	}
	return in, nil
}

func kIno(ino uint64) []byte { return binary.BigEndian.AppendUint64([]byte("I"), ino) }
func kOrphan(ino uint64) []byte {
	return binary.BigEndian.AppendUint64([]byte("O"), ino)
}
func kDir(parent uint64) []byte { return binary.BigEndian.AppendUint64([]byte("D"), parent) }
func kDirent(parent uint64, name string) []byte {
	return append(kDir(parent), name...)
}

// partition of a metadata key (partitioned variant): the inode it belongs to.
func xfsPartition(key []byte) uint64 {
	switch key[0] {
	case 'I', 'D':
		return binary.BigEndian.Uint64(key[1:9])
	}
	return 0 // orphans live with the superblock
}

type xfsOpts struct {
	page        xmParams // file data map
	maxNode     int      // B+tree node bytes
	partitioned bool     // per-inode roots committed in one multi-root submission
	recsOnFirst bool     // partitioned: carry all records on the first member (unsafe; T2 shows why)
}

type xfsFD struct {
	ino   uint64
	write bool
}

type xfsFS struct {
	x    *xrStore
	key  string
	o    xfsOpts
	bt   *xbTree
	m    *xmMap
	mu   sync.Mutex
	gen  uint64
	next uint64 // next inode number
	// committed state
	root  [32]byte            // single-root variant
	proot map[uint64][32]byte // partitioned variant: partition -> tree root (loaded lazily)
	pman  map[uint64]string   // manifest uuid last committed per root key (fencing)
	man   string
	// uncommitted state
	pend   map[string][]byte // nil value: deleted
	data   map[uint64]*xdObj
	opens  map[uint64]int
	fds    map[int]*xfsFD
	nextFD int
	clock  uint64
	failed error
	// counters
	Commits int64
	Ops     int64
}

func xfsRootRec(part uint64, gen, next uint64, root [32]byte, o xfsOpts) []byte {
	out := []byte(xfsMagic)
	out = binary.AppendUvarint(out, part)
	out = binary.AppendUvarint(out, gen)
	out = binary.AppendUvarint(out, next)
	out = binary.AppendUvarint(out, uint64(o.page.page))
	out = binary.AppendUvarint(out, uint64(o.page.fan))
	out = binary.AppendUvarint(out, uint64(o.maxNode))
	return append(out, root[:]...)
}

type xfsRootInfo struct {
	part, gen, next uint64
	p               xmParams
	maxNode         int
	root            [32]byte
}

func decXFSRoot(b []byte) (xfsRootInfo, error) {
	var r xfsRootInfo
	bad := errors.New("xfs: malformed root")
	if len(b) < 4+32 || string(b[:4]) != xfsMagic {
		return r, bad
	}
	b = b[4:]
	v := make([]uint64, 6)
	for i := range v {
		x, k := binary.Uvarint(b)
		if k <= 0 {
			return r, bad
		}
		v[i], b = x, b[k:]
	}
	if len(b) != 32 {
		return r, bad
	}
	r.part, r.gen, r.next = v[0], v[1], v[2]
	r.p = xmParams{page: int(v[3]), fan: int(v[4])}
	r.maxNode = int(v[5])
	r.root = [32]byte(b)
	return r, nil
}

func (f *xfsFS) partKey(p uint64) string {
	if !f.o.partitioned {
		return f.key
	}
	return fmt.Sprintf("%s/p/%016x", f.key, p)
}

func xfsNew(x *xrStore, key string, o xfsOpts) *xfsFS {
	return &xfsFS{x: x, key: key, o: o, bt: newXB(x, o.maxNode), m: newXM(x, o.page),
		proot: map[uint64][32]byte{}, pman: map[uint64]string{}, pend: map[string][]byte{},
		data: map[uint64]*xdObj{}, opens: map[uint64]int{}, fds: map[int]*xfsFD{}, nextFD: 3}
}

// mkfs publishes an empty file system with its root directory.
func mkfs(x *xrStore, key string, o xfsOpts) (*xfsFS, error) {
	f := xfsNew(x, key, o)
	f.next = xfsRootIno + 1
	f.putInode(xfsRootIno, &xfsInode{typ: xfsDir, mode: 0o755, nlink: 2, parent: xfsRootIno})
	if err := f.commitLocked(true); err != nil {
		return nil, err
	}
	return f, nil
}

// mount opens the committed file system and reclaims inodes that were
// unlinked while open (their last reference was a now-closed descriptor).
func mount(x *xrStore, key string, o xfsOpts) (*xfsFS, error) {
	f := xfsNew(x, key, o)
	raw, err := x.loadRoot(f.partKey(0))
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, eNoEnt
	}
	ri, err := decXFSRoot(raw)
	if err != nil {
		return nil, err
	}
	f.o.page, f.o.maxNode = ri.p, ri.maxNode
	f.bt, f.m = newXB(x, ri.maxNode), newXM(x, ri.p)
	f.gen, f.next = ri.gen, ri.next
	if e, err := x.s.lookupObject(x.bucket, f.partKey(0)); err == nil {
		f.pman[0] = e.manifestUUID
	}
	if o.partitioned {
		f.proot[0] = ri.root
	} else {
		f.root = ri.root
	}
	var orphans []uint64
	if err := f.scanMeta([]byte("O"), func(k, v []byte) error {
		orphans = append(orphans, binary.BigEndian.Uint64(k[1:9]))
		return nil
	}); err != nil {
		return nil, err
	}
	for _, ino := range orphans {
		in, err := f.inode(ino)
		if err != nil {
			return nil, err
		}
		if in != nil && in.nlink == 0 {
			f.pend[string(kIno(ino))] = nil
		}
		f.pend[string(kOrphan(ino))] = nil
	}
	if len(f.pend) > 0 {
		if err := f.commitLocked(false); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// treeRoot returns the committed tree holding key (loading a partition).
func (f *xfsFS) treeRoot(p uint64) ([32]byte, error) {
	if !f.o.partitioned {
		return f.root, nil
	}
	if r, ok := f.proot[p]; ok {
		return r, nil
	}
	raw, err := f.x.loadRoot(f.partKey(p))
	if err != nil {
		return [32]byte{}, err
	}
	var r [32]byte
	if raw != nil {
		ri, err := decXFSRoot(raw)
		if err != nil {
			return r, err
		}
		if ri.part != p {
			return r, errors.New("xfs: partition root mismatch")
		}
		r = ri.root
		if e, err := f.x.s.lookupObject(f.x.bucket, f.partKey(p)); err == nil {
			f.pman[p] = e.manifestUUID
		}
	}
	f.proot[p] = r
	return r, nil
}

func (f *xfsFS) getMeta(key []byte) ([]byte, error) {
	if v, ok := f.pend[string(key)]; ok {
		return v, nil
	}
	r, err := f.treeRoot(xfsPartition(key))
	if err != nil {
		return nil, err
	}
	return f.bt.get(r, key)
}

func (f *xfsFS) scanMeta(prefix []byte, fn func(k, v []byte) error) error {
	seen := map[string]bool{}
	var keys []string
	r, err := f.treeRoot(xfsPartition(append(prefix, make([]byte, 9)...)))
	if err != nil {
		return err
	}
	vals := map[string][]byte{}
	if err := f.bt.scan(r, prefix, func(k, v []byte) error {
		seen[string(k)] = true
		keys = append(keys, string(k))
		vals[string(k)] = v
		return nil
	}); err != nil {
		return err
	}
	for k, v := range f.pend {
		if strings.HasPrefix(k, string(prefix)) {
			if !seen[k] {
				keys = append(keys, k)
			}
			vals[k] = v
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		if v := vals[k]; v != nil {
			if err := fn([]byte(k), v); err != nil {
				return err
			}
		}
	}
	return nil
}

func (f *xfsFS) inode(ino uint64) (*xfsInode, error) {
	v, err := f.getMeta(kIno(ino))
	if err != nil || v == nil {
		return nil, err
	}
	return decInode(v)
}

func (f *xfsFS) putInode(ino uint64, in *xfsInode) { f.pend[string(kIno(ino))] = in.enc() }

func (f *xfsFS) tick() uint64 { f.clock++; return f.clock }

func splitPath(p string) ([]string, error) {
	if !strings.HasPrefix(p, "/") {
		return nil, eInval
	}
	var out []string
	for _, c := range strings.Split(p, "/") {
		if c == "" {
			continue
		}
		if c == "." || c == ".." || len(c) > 255 {
			return nil, eInval
		}
		out = append(out, c)
	}
	return out, nil
}

func (f *xfsFS) lookup(dir uint64, name string) (uint64, error) {
	v, err := f.getMeta(kDirent(dir, name))
	if err != nil || v == nil {
		return 0, err
	}
	if len(v) != 9 {
		return 0, errors.New("xfs: malformed dirent")
	}
	return binary.BigEndian.Uint64(v[1:]), nil
}

// resolve returns the parent directory and final component of p, and the
// final inode (0 if absent).
func (f *xfsFS) resolve(p string) (parent uint64, name string, ino uint64, err error) {
	cs, err := splitPath(p)
	if err != nil {
		return 0, "", 0, err
	}
	if len(cs) == 0 {
		return 0, "", xfsRootIno, nil
	}
	dir := uint64(xfsRootIno)
	for _, c := range cs[:len(cs)-1] {
		in, err := f.inode(dir)
		if err != nil {
			return 0, "", 0, err
		}
		if in == nil || in.typ != xfsDir {
			return 0, "", 0, eNotDir
		}
		nx, err := f.lookup(dir, c)
		if err != nil {
			return 0, "", 0, err
		}
		if nx == 0 {
			return 0, "", 0, eNoEnt
		}
		dir = nx
	}
	din, err := f.inode(dir)
	if err != nil {
		return 0, "", 0, err
	}
	if din == nil || din.typ != xfsDir {
		return 0, "", 0, eNotDir
	}
	name = cs[len(cs)-1]
	ino, err = f.lookup(dir, name)
	return dir, name, ino, err
}

func (f *xfsFS) ok() error {
	if f.failed != nil {
		return f.failed
	}
	f.Ops++
	return nil
}

func (f *xfsFS) setDirent(parent uint64, name string, ino uint64, typ byte) {
	v := append([]byte{typ}, binary.BigEndian.AppendUint64(nil, ino)...)
	f.pend[string(kDirent(parent, name))] = v
}

func (f *xfsFS) touchDir(dir uint64, dn int) error {
	in, err := f.inode(dir)
	if err != nil {
		return err
	}
	in.nlink = uint32(int(in.nlink) + dn)
	in.mtime, in.ctime = f.tick(), f.clock
	f.putInode(dir, in)
	return nil
}

func (f *xfsFS) Mkdir(p string, mode uint32) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	parent, name, ino, err := f.resolve(p)
	if err != nil {
		return err
	}
	if ino != 0 || name == "" {
		return eExist
	}
	ino = f.next
	f.next++
	f.putInode(ino, &xfsInode{typ: xfsDir, mode: mode, nlink: 2, parent: parent, mtime: f.tick(), ctime: f.clock})
	f.setDirent(parent, name, ino, xfsDir)
	return f.touchDir(parent, 1)
}

// Create opens p for writing, creating it if needed (O_CREAT, optional O_EXCL, O_TRUNC).
func (f *xfsFS) Create(p string, mode uint32, excl, trunc bool) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return -1, err
	}
	parent, name, ino, err := f.resolve(p)
	if err != nil {
		return -1, err
	}
	if name == "" {
		return -1, eIsDir
	}
	if ino != 0 {
		if excl {
			return -1, eExist
		}
		in, err := f.inode(ino)
		if err != nil {
			return -1, err
		}
		if in.typ == xfsDir {
			return -1, eIsDir
		}
		if trunc {
			if err := f.truncLocked(ino, in, 0); err != nil {
				return -1, err
			}
		}
	} else {
		ino = f.next
		f.next++
		f.putInode(ino, &xfsInode{typ: xfsFile, mode: mode, nlink: 1, mtime: f.tick(), ctime: f.clock})
		f.setDirent(parent, name, ino, xfsFile)
		if err := f.touchDir(parent, 0); err != nil {
			return -1, err
		}
	}
	return f.openIno(ino, true), nil
}

func (f *xfsFS) openIno(ino uint64, w bool) int {
	fd := f.nextFD
	f.nextFD++
	f.fds[fd] = &xfsFD{ino: ino, write: w}
	f.opens[ino]++
	return fd
}

func (f *xfsFS) Open(p string, write bool) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return -1, err
	}
	_, _, ino, err := f.resolve(p)
	if err != nil {
		return -1, err
	}
	if ino == 0 {
		return -1, eNoEnt
	}
	in, err := f.inode(ino)
	if err != nil {
		return -1, err
	}
	if in.typ == xfsDir && write {
		return -1, eIsDir
	}
	return f.openIno(ino, write), nil
}

func (f *xfsFS) dataObj(ino uint64, in *xfsInode) *xdObj {
	d := f.data[ino]
	if d == nil {
		d = newXD(f.m, xdPolicy{mode: xdModeTree})
		d.t = in.t
		f.data[ino] = d
	}
	return d
}

func (f *xfsFS) fd(fd int) (*xfsFD, *xfsInode, error) {
	h := f.fds[fd]
	if h == nil {
		return nil, nil, eBadF
	}
	in, err := f.inode(h.ino)
	if err != nil {
		return nil, nil, err
	}
	if in == nil {
		return nil, nil, eIO
	}
	return h, in, nil
}

func (f *xfsFS) Write(fd int, data []byte, off uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	h, in, err := f.fd(fd)
	if err != nil {
		return err
	}
	if !h.write {
		return eBadF
	}
	if in.typ != xfsFile {
		return eIsDir
	}
	if len(data) == 0 {
		return nil
	}
	if err := f.dataObj(h.ino, in).writeAt(data, off, false, 0); err != nil {
		return err
	}
	in.size = max(in.size, off+uint64(len(data)))
	in.mtime, in.ctime = f.tick(), f.clock
	f.putInode(h.ino, in)
	return nil
}

func (f *xfsFS) Read(fd int, p []byte, off uint64) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return 0, err
	}
	h, in, err := f.fd(fd)
	if err != nil {
		return 0, err
	}
	if in.typ != xfsFile {
		return 0, eIsDir
	}
	if off >= in.size {
		return 0, nil
	}
	n := int(min(uint64(len(p)), in.size-off))
	d := f.data[h.ino]
	if d == nil {
		d = newXD(f.m, xdPolicy{mode: xdModeTree})
		d.t = in.t
	}
	return n, d.readAt(p[:n], off)
}

func (f *xfsFS) truncLocked(ino uint64, in *xfsInode, size uint64) error {
	if size < in.size {
		d := f.dataObj(ino, in)
		P := uint64(f.m.p.page)
		if size%P != 0 {
			end := min(in.size, (size/P+1)*P)
			if err := d.writeAt(nil, size, true, int(end-size)); err != nil {
				return err
			}
		}
		first := (size + P - 1) / P
		last := (in.size + P - 1) / P
		var pis []uint64
		for pi := first; pi < last; pi++ {
			pis = append(pis, pi)
		}
		d.dropPages(pis)
	}
	in.size = size
	in.mtime, in.ctime = f.tick(), f.clock
	f.putInode(ino, in)
	return nil
}

func (f *xfsFS) Truncate(fd int, size uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	h, in, err := f.fd(fd)
	if err != nil {
		return err
	}
	if !h.write || in.typ != xfsFile {
		return eInval
	}
	return f.truncLocked(h.ino, in, size)
}

func (f *xfsFS) Chmod(p string, mode uint32) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	_, _, ino, err := f.resolve(p)
	if err != nil {
		return err
	}
	if ino == 0 {
		return eNoEnt
	}
	in, err := f.inode(ino)
	if err != nil {
		return err
	}
	in.mode, in.ctime = mode, f.tick()
	f.putInode(ino, in)
	return nil
}

// dropLink removes one link to ino; an inode with no link and no open
// descriptor is deleted, one still open is recorded as an orphan.
func (f *xfsFS) dropLink(ino uint64, in *xfsInode) {
	in.nlink--
	in.ctime = f.tick()
	if in.nlink > 0 {
		f.putInode(ino, in)
		return
	}
	if f.opens[ino] > 0 {
		f.putInode(ino, in)
		f.pend[string(kOrphan(ino))] = []byte{1}
		return
	}
	f.pend[string(kIno(ino))] = nil
	delete(f.data, ino)
}

func (f *xfsFS) Unlink(p string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	parent, name, ino, err := f.resolve(p)
	if err != nil {
		return err
	}
	if ino == 0 {
		return eNoEnt
	}
	if name == "" {
		return eIsDir
	}
	in, err := f.inode(ino)
	if err != nil {
		return err
	}
	if in.typ == xfsDir {
		return eIsDir
	}
	f.pend[string(kDirent(parent, name))] = nil
	f.dropLink(ino, in)
	return f.touchDir(parent, 0)
}

func (f *xfsFS) dirEmpty(ino uint64) (bool, error) {
	empty := true
	err := f.scanMeta(kDir(ino), func(k, v []byte) error { empty = false; return errStopScan })
	if errors.Is(err, errStopScan) {
		err = nil
	}
	return empty, err
}

var errStopScan = errors.New("stop")

func (f *xfsFS) Rmdir(p string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	parent, name, ino, err := f.resolve(p)
	if err != nil {
		return err
	}
	if name == "" {
		return ePerm
	}
	if ino == 0 {
		return eNoEnt
	}
	in, err := f.inode(ino)
	if err != nil {
		return err
	}
	if in.typ != xfsDir {
		return eNotDir
	}
	if e, err := f.dirEmpty(ino); err != nil {
		return err
	} else if !e {
		return eNotEmpty
	}
	f.pend[string(kDirent(parent, name))] = nil
	f.removeDirInode(ino, in)
	return f.touchDir(parent, -1)
}

// removeDirInode deletes an empty directory's inode, or keeps it as an orphan
// while a descriptor still names it.
func (f *xfsFS) removeDirInode(ino uint64, in *xfsInode) {
	if f.opens[ino] > 0 {
		in.nlink = 0
		in.ctime = f.tick()
		f.putInode(ino, in)
		f.pend[string(kOrphan(ino))] = []byte{1}
		return
	}
	f.pend[string(kIno(ino))] = nil
}

func (f *xfsFS) Link(oldp, newp string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	_, _, ino, err := f.resolve(oldp)
	if err != nil {
		return err
	}
	if ino == 0 {
		return eNoEnt
	}
	in, err := f.inode(ino)
	if err != nil {
		return err
	}
	if in.typ == xfsDir {
		return ePerm
	}
	np, nn, nino, err := f.resolve(newp)
	if err != nil {
		return err
	}
	if nino != 0 || nn == "" {
		return eExist
	}
	in.nlink++
	in.ctime = f.tick()
	f.putInode(ino, in)
	f.setDirent(np, nn, ino, xfsFile)
	return f.touchDir(np, 0)
}

// Rename follows rename(2): an existing target is replaced atomically.
func (f *xfsFS) Rename(oldp, newp string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ok(); err != nil {
		return err
	}
	op, on, oino, err := f.resolve(oldp)
	if err != nil {
		return err
	}
	if oino == 0 {
		return eNoEnt
	}
	if on == "" {
		return eInval
	}
	np, nn, nino, err := f.resolve(newp)
	if err != nil {
		return err
	}
	if nn == "" {
		return eInval
	}
	oin, err := f.inode(oino)
	if err != nil {
		return err
	}
	if nino == oino {
		return nil // same inode: nothing happens
	}
	if oin.typ == xfsDir {
		// the target directory may not be inside the source
		for d := np; ; {
			if d == oino {
				return eInval
			}
			if d == xfsRootIno {
				break
			}
			din, err := f.inode(d)
			if err != nil {
				return err
			}
			d = din.parent
		}
	}
	if nino != 0 {
		nin, err := f.inode(nino)
		if err != nil {
			return err
		}
		switch {
		case oin.typ == xfsDir && nin.typ != xfsDir:
			return eNotDir
		case oin.typ != xfsDir && nin.typ == xfsDir:
			return eIsDir
		case nin.typ == xfsDir:
			if e, err := f.dirEmpty(nino); err != nil {
				return err
			} else if !e {
				return eNotEmpty
			}
			f.removeDirInode(nino, nin)
			if err := f.touchDir(np, -1); err != nil {
				return err
			}
		default:
			f.dropLink(nino, nin)
		}
	}
	f.pend[string(kDirent(op, on))] = nil
	f.setDirent(np, nn, oino, oin.typ)
	oin.ctime = f.tick()
	if oin.typ == xfsDir && op != np {
		oin.parent = np
		f.putInode(oino, oin)
		if err := f.touchDir(op, -1); err != nil {
			return err
		}
		return f.touchDir(np, 1)
	}
	f.putInode(oino, oin)
	if err := f.touchDir(op, 0); err != nil {
		return err
	}
	if np != op {
		return f.touchDir(np, 0)
	}
	return nil
}

func (f *xfsFS) Close(fd int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	h := f.fds[fd]
	if h == nil {
		return eBadF
	}
	delete(f.fds, fd)
	f.opens[h.ino]--
	if f.opens[h.ino] > 0 {
		return nil
	}
	delete(f.opens, h.ino)
	in, err := f.inode(h.ino)
	if err != nil {
		return err
	}
	if in != nil && in.nlink == 0 {
		f.pend[string(kIno(h.ino))] = nil
		f.pend[string(kOrphan(h.ino))] = nil
		delete(f.data, h.ino)
	}
	return nil
}

type xfsDirEnt struct {
	Name string
	Ino  uint64
	Typ  byte
}

func (f *xfsFS) ReadDir(p string) ([]xfsDirEnt, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, _, ino, err := f.resolve(p)
	if err != nil {
		return nil, err
	}
	if ino == 0 {
		return nil, eNoEnt
	}
	return f.readDirIno(ino)
}

func (f *xfsFS) readDirIno(ino uint64) ([]xfsDirEnt, error) {
	in, err := f.inode(ino)
	if err != nil {
		return nil, err
	}
	if in == nil || in.typ != xfsDir {
		return nil, eNotDir
	}
	var out []xfsDirEnt
	pre := kDir(ino)
	err = f.scanMeta(pre, func(k, v []byte) error {
		out = append(out, xfsDirEnt{Name: string(k[len(pre):]), Typ: v[0], Ino: binary.BigEndian.Uint64(v[1:])})
		return nil
	})
	return out, err
}

func (f *xfsFS) Stat(p string) (*xfsInode, uint64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, _, ino, err := f.resolve(p)
	if err != nil {
		return nil, 0, err
	}
	if ino == 0 {
		return nil, 0, eNoEnt
	}
	in, err := f.inode(ino)
	return in, ino, err
}

// Fsync, Fdatasync and SyncDir commit every pending change (one namespace
// root; a stronger guarantee than POSIX asks, and the one the oracle checks).
func (f *xfsFS) Fsync(fd int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fds[fd] == nil {
		return eBadF
	}
	return f.commitLocked(false)
}

func (f *xfsFS) Sync() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.commitLocked(false)
}

// commitLocked writes dirty file data, applies the metadata overlay and
// publishes the new namespace root(s).
func (f *xfsFS) commitLocked(create bool) error {
	if f.failed != nil {
		return f.failed
	}
	if len(f.pend) == 0 && len(f.dirtyData()) == 0 && !create {
		return nil
	}
	var b xrBatch
	next := map[uint64]xdNext{}
	for _, ino := range f.dirtyData() {
		d := f.data[ino]
		v, err := f.getMeta(kIno(ino))
		if err != nil {
			return f.fail(err)
		}
		if v == nil {
			continue // deleted inode: its pending data is dropped
		}
		in, err := decInode(v)
		if err != nil {
			return f.fail(err)
		}
		nx, err := d.prepare(&b, false)
		if err != nil {
			return f.fail(err)
		}
		next[ino] = nx
		in.t = nx.t
		f.putInode(ino, in)
	}
	// group the overlay by tree
	byPart := map[uint64][]xbChange{}
	for k, v := range f.pend {
		p := uint64(0)
		if f.o.partitioned {
			p = xfsPartition([]byte(k))
		}
		byPart[p] = append(byPart[p], xbChange{key: []byte(k), val: v})
	}
	if create {
		if _, ok := byPart[0]; !ok {
			byPart[0] = nil
		}
	}
	gen := f.gen + 1
	if create {
		gen = 0
	}
	newRoots := map[uint64][32]byte{}
	parts := make([]uint64, 0, len(byPart))
	for p := range byPart {
		parts = append(parts, p)
	}
	if f.o.partitioned {
		if _, ok := byPart[0]; !ok {
			parts = append(parts, 0) // the superblock carries gen and the inode counter
		}
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i] < parts[j] })
	for _, p := range parts {
		ch := byPart[p]
		sort.Slice(ch, func(i, j int) bool { return bytes.Compare(ch[i].key, ch[j].key) < 0 })
		old, err := f.treeRoot(p)
		if err != nil {
			return f.fail(err)
		}
		nr, err := f.bt.apply(&b, old, ch)
		if err != nil {
			return f.fail(err)
		}
		newRoots[p] = nr
	}
	var us []xrRootUpdate
	for _, p := range parts {
		want := f.pman[p]
		isCreate := create
		us = append(us, xrRootUpdate{key: f.partKey(p), root: xfsRootRec(p, gen, f.next, newRoots[p], f.o),
			check: func(cur *objectEntry, exists bool) error {
				if isCreate && p == 0 {
					if exists {
						return eExist
					}
					return nil
				}
				if want == "" {
					if exists {
						return errors.New("xfs: root changed underneath (fenced)")
					}
					return nil
				}
				if !exists || cur.manifestUUID != want {
					return errors.New("xfs: root changed underneath (fenced)")
				}
				return nil
			}})
	}
	limit := 6 << 20
	if len(us) > 1 && !f.o.recsOnFirst {
		// A multi-root submission validates members one by one and writes
		// only the records of members that pass: records shared by several
		// roots are made durable first (one more barrier).
		limit = 0
	}
	if err := f.x.preCommit(&b, limit); err != nil {
		return f.fail(err)
	}
	reqs, errs := f.x.commitRoots(&b, us)
	for i, err := range errs {
		if err != nil {
			// some members may have been published (see T2): the in-memory
			// state is no longer trustworthy
			return f.fail(fmt.Errorf("root %s: %w", us[i].key, err))
		}
	}
	for i, p := range parts {
		f.pman[p] = reqs[i].manUUID
		if f.o.partitioned {
			f.proot[p] = newRoots[p]
		} else {
			f.root = newRoots[p]
		}
	}
	for ino, nx := range next {
		f.data[ino].finish(nx)
		if f.opens[ino] == 0 {
			delete(f.data, ino)
		}
	}
	f.pend = map[string][]byte{}
	f.gen = gen
	f.Commits++
	return nil
}

func (f *xfsFS) dirtyData() []uint64 {
	var out []uint64
	for ino, d := range f.data {
		if d.dirty() {
			out = append(out, ino)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (f *xfsFS) fail(err error) error {
	f.failed = fmt.Errorf("xfs: failed until remount: %w", err)
	return err
}

// commitRoots publishes the updates in one engine submission; the batch's
// records travel with the first member.
func (x *xrStore) commitRoots(b *xrBatch, us []xrRootUpdate) ([]*rootCommitReq, []error) {
	reqs := make([]*rootCommitReq, len(us))
	errs := make([]error, len(us))
	for i, u := range us {
		var recs []segRecord
		if i == 0 {
			recs = b.recs
		}
		r, _, err := x.rootReq(u, recs)
		if err != nil {
			for j := range errs {
				errs[j] = err
			}
			return reqs, errs
		}
		reqs[i] = r
	}
	// One submission's unit carries every member's frame and must fit one
	// record (maxPackedChunkBytes): larger groups are split, each part its
	// own unit -- atomicity holds per part only (README, T2c).
	for lo := 0; lo < len(reqs); lo += xrMaxRootsPerUnit {
		hi := min(lo+xrMaxRootsPerUnit, len(reqs))
		x.s.submitRootCommits(reqs[lo:hi])
		x.st.Commits.Add(1)
	}
	for i, r := range reqs {
		errs[i] = r.err
	}
	return reqs, errs
}

const xrMaxRootsPerUnit = 512

// xfsClosure walks a published namespace root: tree nodes, and the data map of
// every inode in it.
func xfsClosure(x *xrStore, raw []byte, fn func(sum [32]byte, n int64, node bool) error) error {
	ri, err := decXFSRoot(raw)
	if err != nil {
		return err
	}
	bt := newXB(x, ri.maxNode)
	m := newXM(x, ri.p)
	return bt.walk(ri.root, func(sum [32]byte, n int64) error { return fn(sum, n, true) }, func(k, v []byte) error {
		if k[0] != 'I' {
			return nil
		}
		in, err := decInode(v)
		if err != nil {
			return err
		}
		return m.walk(in.t, fn)
	})
}

// fsck checks structural invariants of the mounted, synced namespace: every
// inode is reachable, link counts match, directory parents are right, file
// sizes cover their data.
func (f *xfsFS) fsck() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	links := map[uint64]int{}
	subdirs := map[uint64]int{}
	seen := map[uint64]bool{xfsRootIno: true}
	var walk func(dir uint64) error
	walk = func(dir uint64) error {
		ents, err := f.readDirIno(dir)
		if err != nil {
			return err
		}
		for _, e := range ents {
			in, err := f.inode(e.Ino)
			if err != nil {
				return err
			}
			if in == nil {
				return fmt.Errorf("fsck: dirent %q in %d names missing inode %d", e.Name, dir, e.Ino)
			}
			if in.typ != e.Typ {
				return fmt.Errorf("fsck: dirent type mismatch for %d", e.Ino)
			}
			links[e.Ino]++
			if in.typ == xfsDir {
				subdirs[dir]++
				if seen[e.Ino] {
					return fmt.Errorf("fsck: directory %d linked twice", e.Ino)
				}
				if in.parent != dir {
					return fmt.Errorf("fsck: directory %d parent %d, found in %d", e.Ino, in.parent, dir)
				}
				seen[e.Ino] = true
				if err := walk(e.Ino); err != nil {
					return err
				}
			}
			seen[e.Ino] = true
		}
		return nil
	}
	if err := walk(xfsRootIno); err != nil {
		return err
	}
	all := map[uint64]*xfsInode{}
	if err := f.scanAllInodes(func(ino uint64, in *xfsInode) { all[ino] = in }); err != nil {
		return err
	}
	for ino, in := range all {
		if !seen[ino] {
			if v, _ := f.getMeta(kOrphan(ino)); v != nil && f.opens[ino] > 0 {
				continue
			}
			return fmt.Errorf("fsck: inode %d unreachable (nlink %d)", ino, in.nlink)
		}
		if in.typ == xfsFile && int(in.nlink) != links[ino] {
			return fmt.Errorf("fsck: inode %d nlink %d, %d links", ino, in.nlink, links[ino])
		}
		if in.typ == xfsDir && int(in.nlink) != 2+subdirs[ino] {
			return fmt.Errorf("fsck: dir %d nlink %d, %d subdirs", ino, in.nlink, subdirs[ino])
		}
	}
	return nil
}

func (f *xfsFS) scanAllInodes(fn func(ino uint64, in *xfsInode)) error {
	if !f.o.partitioned {
		return f.scanMeta([]byte("I"), func(k, v []byte) error {
			in, err := decInode(v)
			if err != nil {
				return err
			}
			fn(binary.BigEndian.Uint64(k[1:9]), in)
			return nil
		})
	}
	// partitioned: inodes are found by walking directories (a partition per inode)
	var walk func(ino uint64) error
	seen := map[uint64]bool{}
	walk = func(ino uint64) error {
		if seen[ino] {
			return nil
		}
		seen[ino] = true
		in, err := f.inode(ino)
		if err != nil || in == nil {
			return err
		}
		fn(ino, in)
		if in.typ != xfsDir {
			return nil
		}
		ents, err := f.readDirIno(ino)
		if err != nil {
			return err
		}
		for _, e := range ents {
			if err := walk(e.Ino); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(xfsRootIno)
}
