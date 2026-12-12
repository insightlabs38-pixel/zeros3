//go:build f30lab

// F30 lab: a shared record/root/commit substrate (xr), a copy-on-write radix
// extent map of hashed nodes (xm), and a data object (xd) with an optional
// patch log, built on the engine's own CAS records, segments, manifests and
// journal publication. Research code: nothing here is a supported format.
package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
)

// ---------------------------------------------------------------------------
// xr: records, typed roots, commit

// xrBucket stands in for a typed-root key space. A production design needs a
// key space that S3 cannot name or list and a feature fence (README).
const xrBucket = "f30-xr"

const xrRootContentType = "application/x-zeros3-f30-root"

type xrStats struct {
	DataPut, DataBytes     atomic.Int64 // new data records written
	DataDedup, DedupBytes  atomic.Int64 // records found already present
	NodePut, NodeBytes     atomic.Int64 // new map/metadata node records
	LogPut, LogBytes       atomic.Int64 // patch-log records
	RootPut, RootBytes     atomic.Int64 // root record + its manifest record
	Commits                atomic.Int64
	Gets, GetBytes, Hits   atomic.Int64
	PreCommits             atomic.Int64
}

func (s *xrStats) snapshot() map[string]int64 {
	return map[string]int64{
		"data_put": s.DataPut.Load(), "data_bytes": s.DataBytes.Load(),
		"data_dedup": s.DataDedup.Load(), "dedup_bytes": s.DedupBytes.Load(),
		"node_put": s.NodePut.Load(), "node_bytes": s.NodeBytes.Load(),
		"log_put": s.LogPut.Load(), "log_bytes": s.LogBytes.Load(),
		"root_put": s.RootPut.Load(), "root_bytes": s.RootBytes.Load(),
		"commits": s.Commits.Load(), "gets": s.Gets.Load(), "get_bytes": s.GetBytes.Load(), "cache_hits": s.Hits.Load(),
	}
}

type xrStore struct {
	s      *Store
	bucket string
	st     xrStats

	cmu      sync.Mutex
	cache    map[[32]byte][]byte
	order    [][32]byte
	cacheB   int64
	cacheMax int64 // verified immutable records (nodes, logs; data when cacheData)
}

func newXR(s *Store, cacheMax int64) (*xrStore, error) {
	x := &xrStore{s: s, bucket: xrBucket, cache: map[[32]byte][]byte{}, cacheMax: cacheMax}
	if err := s.CreateBucket(xrBucket); err != nil {
		return nil, err
	}
	return x, nil
}

const (
	xrKindData = iota
	xrKindNode
	xrKindLog
)

// xrBatch collects the records of one commit.
type xrBatch struct {
	recs    []segRecord
	pending map[[32]byte]bool
	bytes   int
}

// put adds data as a record unless it is already stored or already in b.
func (x *xrStore) put(b *xrBatch, kind int, data []byte) [32]byte {
	sum := sha256.Sum256(data)
	if b.pending == nil {
		b.pending = map[[32]byte]bool{}
	}
	if b.pending[sum] {
		return sum
	}
	b.pending[sum] = true
	x.s.mpin(sum) // before the presence check (section 13d2)
	if _, err := x.s.casStat(sum); err == nil {
		if kind == xrKindData {
			x.st.DataDedup.Add(1)
			x.st.DedupBytes.Add(int64(len(data)))
		}
		return sum
	}
	b.recs = append(b.recs, segRecord{sum: sum, data: bytes.Clone(data)})
	b.bytes += len(data)
	switch kind {
	case xrKindData:
		x.st.DataPut.Add(1)
		x.st.DataBytes.Add(int64(len(data)))
	case xrKindNode:
		x.st.NodePut.Add(1)
		x.st.NodeBytes.Add(int64(len(data)))
		x.cachePut(sum, data)
	case xrKindLog:
		x.st.LogPut.Add(1)
		x.st.LogBytes.Add(int64(len(data)))
		x.cachePut(sum, data)
	}
	return sum
}

// preCommit makes the batch's records durable ahead of the root when the batch
// is large (a unit group is bounded by txnGroupMaxBytes and the segment cap).
// Records committed early are unreferenced until the root commit: a crash
// leaves them as ordinary garbage.
func (x *xrStore) preCommit(b *xrBatch, limit int) error {
	if b.bytes <= limit {
		return nil
	}
	var part []segRecord
	n := 0
	flush := func() error {
		if len(part) == 0 {
			return nil
		}
		x.st.PreCommits.Add(1)
		err := x.s.segs.commit(part)
		part, n = nil, 0
		return err
	}
	for _, r := range b.recs {
		part = append(part, r)
		n += len(r.data)
		if n >= 4<<20 {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	b.recs, b.bytes = nil, 0
	return nil
}

type xrRootUpdate struct {
	key   string
	root  []byte
	check func(cur *objectEntry, exists bool) error
}

// rootReq builds the object-root commit that publishes root under key: the
// root record is the one chunk of a small manifest, so journal, history,
// snapshots and the manifest proof are the engine's own.
func (x *xrStore) rootReq(u xrRootUpdate, recs []segRecord) (*rootCommitReq, []segRecord, error) {
	rsum := sha256.Sum256(u.root)
	md := md5.Sum(u.root)
	man := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(rsum[:]), Length: int64(len(u.root))}},
		int64(len(u.root)), rsum, hex.EncodeToString(md[:]), xrRootContentType, nil)
	data, err := x.s.marshalManifest(man)
	if err != nil {
		return nil, nil, err
	}
	msum := sha256.Sum256(data)
	x.s.mpin(rsum)
	x.s.mpinManifest(man.ManifestUUID, msum, man.ObjectSHA256)
	recs = append(recs, segRecord{sum: rsum, data: bytes.Clone(u.root)}, segRecord{sum: msum, data: data})
	x.st.RootPut.Add(1)
	x.st.RootBytes.Add(int64(len(u.root) + len(data)))
	return &rootCommitReq{bucket: x.bucket, key: u.key, manUUID: man.ManifestUUID, manSHA: msum, man: man, check: u.check, seg: recs}, recs, nil
}

// commit publishes one root with the batch's records behind one barrier.
func (x *xrStore) commit(b *xrBatch, u xrRootUpdate) error {
	if err := x.preCommit(b, 6<<20); err != nil {
		return err
	}
	r, _, err := x.rootReq(u, b.recs)
	if err != nil {
		return err
	}
	x.s.submitRootCommit(r)
	if r.err == nil {
		x.st.Commits.Add(1)
	}
	return r.err
}

// loadRoot reads the root record published under key (nil, nil: none).
func (x *xrStore) loadRoot(key string) ([]byte, error) {
	e, err := x.s.lookupObject(x.bucket, key)
	if err != nil {
		if errors.Is(err, errNoSuchKey) {
			return nil, nil
		}
		return nil, err
	}
	return x.rootOfEntry(e.manifestUUID, e.manifestSHA256)
}

func (x *xrStore) rootOfEntry(uuid string, msha [32]byte) ([]byte, error) {
	man, err := x.s.readVerifiedManifest(uuid, msha)
	if err != nil {
		return nil, err
	}
	if len(man.Chunks) != 1 || man.ContentType != xrRootContentType {
		return nil, fmt.Errorf("xr: %s is not a typed root", uuid)
	}
	sum, err := decodeHexSHA256(man.Chunks[0].SHA256)
	if err != nil {
		return nil, err
	}
	return x.s.casRead(sum)
}

func (x *xrStore) cachePut(sum [32]byte, data []byte) {
	if x.cacheMax <= 0 {
		return
	}
	x.cmu.Lock()
	defer x.cmu.Unlock()
	if _, ok := x.cache[sum]; ok {
		return
	}
	x.cache[sum] = data
	x.order = append(x.order, sum)
	x.cacheB += int64(len(data))
	for x.cacheB > x.cacheMax && len(x.order) > 0 {
		old := x.order[0]
		x.order = x.order[1:]
		x.cacheB -= int64(len(x.cache[old]))
		delete(x.cache, old)
	}
}

// get returns a verified record (casRead re-hashes what it reads).
func (x *xrStore) get(sum [32]byte, cache bool) ([]byte, error) {
	x.st.Gets.Add(1)
	x.cmu.Lock()
	d, ok := x.cache[sum]
	x.cmu.Unlock()
	if ok {
		x.st.Hits.Add(1)
		return d, nil
	}
	d, err := x.s.casRead(sum)
	if err != nil {
		return nil, err
	}
	x.st.GetBytes.Add(int64(len(d)))
	if cache {
		x.cachePut(sum, d)
	}
	return d, nil
}

func (x *xrStore) dropCache() {
	x.cmu.Lock()
	x.cache, x.order, x.cacheB = map[[32]byte][]byte{}, nil, 0
	x.cmu.Unlock()
}

// ---------------------------------------------------------------------------
// xm: copy-on-write radix map of hashed nodes, page index -> record

type xmParams struct {
	page int // bytes per page, power of two
	fan  int // entries per node, power of two
}

type xmEntry struct {
	idx uint32
	sum [32]byte
	n   uint64 // leaf: stored record length; interior: populated pages below
}

type xmNode struct {
	level int
	ents  []xmEntry // sorted by idx
}

const xmMagic = "XN1"

func xmEncode(n *xmNode) []byte {
	out := make([]byte, 0, 8+len(n.ents)*40)
	out = append(out, xmMagic...)
	out = append(out, byte(n.level))
	out = binary.AppendUvarint(out, uint64(len(n.ents)))
	prev := uint32(0)
	for i, e := range n.ents {
		d := e.idx
		if i > 0 {
			d = e.idx - prev - 1
		}
		prev = e.idx
		out = binary.AppendUvarint(out, uint64(d))
		out = append(out, e.sum[:]...)
		out = binary.AppendUvarint(out, e.n)
	}
	return out
}

var errXMCorrupt = errors.New("xm: malformed node")

func xmDecode(b []byte, fan int) (*xmNode, error) {
	if len(b) < 5 || string(b[:3]) != xmMagic {
		return nil, errXMCorrupt
	}
	n := &xmNode{level: int(b[3])}
	b = b[4:]
	cnt, k := binary.Uvarint(b)
	if k <= 0 || cnt > uint64(fan) {
		return nil, errXMCorrupt
	}
	b = b[k:]
	n.ents = make([]xmEntry, cnt)
	prev := uint32(0)
	for i := range n.ents {
		d, k := binary.Uvarint(b)
		if k <= 0 || len(b) < k+32 {
			return nil, errXMCorrupt
		}
		idx := uint64(d)
		if i > 0 {
			idx += uint64(prev) + 1
		}
		if idx >= uint64(fan) {
			return nil, errXMCorrupt
		}
		b = b[k:]
		copy(n.ents[i].sum[:], b[:32])
		b = b[32:]
		v, k2 := binary.Uvarint(b)
		if k2 <= 0 {
			return nil, errXMCorrupt
		}
		b = b[k2:]
		n.ents[i].idx, n.ents[i].n = uint32(idx), v
		prev = uint32(idx)
	}
	if len(b) != 0 {
		return nil, errXMCorrupt
	}
	return n, nil
}

// xmTree is an immutable map version: depth 0 names page 0's record directly.
type xmTree struct {
	depth int
	root  [32]byte // zero: empty
	n     uint64   // depth 0: stored length; else populated pages
}

func (t xmTree) empty() bool { return t.root == [32]byte{} }

type xmMap struct {
	x *xrStore
	p xmParams
	// decoded node cache in front of the record cache
	nmu   sync.Mutex
	nodes map[[32]byte]*xmNode
	nlim  int
	reads atomic.Int64 // node loads (dependent reads on a lookup path)
}

func newXM(x *xrStore, p xmParams) *xmMap {
	return &xmMap{x: x, p: p, nodes: map[[32]byte]*xmNode{}, nlim: 1 << 16}
}

func (m *xmMap) capPages(depth int) uint64 {
	c := uint64(1)
	for i := 0; i < depth; i++ {
		c *= uint64(m.p.fan)
		if c > 1<<62 {
			return 1 << 62
		}
	}
	return c
}

func (m *xmMap) node(sum [32]byte) (*xmNode, error) {
	m.nmu.Lock()
	n, ok := m.nodes[sum]
	m.nmu.Unlock()
	if ok {
		return n, nil
	}
	m.reads.Add(1)
	b, err := m.x.get(sum, true)
	if err != nil {
		return nil, err
	}
	n, err = xmDecode(b, m.p.fan)
	if err != nil {
		return nil, err
	}
	m.nmu.Lock()
	if len(m.nodes) >= m.nlim {
		m.nodes = map[[32]byte]*xmNode{}
	}
	m.nodes[sum] = n
	m.nmu.Unlock()
	return n, nil
}

func (m *xmMap) dropCache() {
	m.nmu.Lock()
	m.nodes = map[[32]byte]*xmNode{}
	m.nmu.Unlock()
}

// lookup returns page pi's record (ok false: a hole).
func (m *xmMap) lookup(t xmTree, pi uint64) (sum [32]byte, n uint64, ok bool, err error) {
	if t.empty() || pi >= m.capPages(t.depth) {
		return sum, 0, false, nil
	}
	if t.depth == 0 {
		return t.root, t.n, true, nil
	}
	cur := t.root
	for level := t.depth; level >= 1; level-- {
		nd, err := m.node(cur)
		if err != nil {
			return sum, 0, false, err
		}
		if nd.level != level {
			return sum, 0, false, errXMCorrupt
		}
		span := m.capPages(level - 1)
		d := uint32((pi / span) % uint64(m.p.fan))
		i := sort.Search(len(nd.ents), func(i int) bool { return nd.ents[i].idx >= d })
		if i == len(nd.ents) || nd.ents[i].idx != d {
			return sum, 0, false, nil
		}
		if level == 1 {
			return nd.ents[i].sum, nd.ents[i].n, true, nil
		}
		cur = nd.ents[i].sum
	}
	return sum, 0, false, errXMCorrupt
}

// xmChange sets page pi to a record, or removes it (del).
type xmChange struct {
	pi  uint64
	sum [32]byte
	n   uint64
	del bool
}

// apply returns the map version with changes (sorted by pi, unique) applied,
// writing new nodes into b. Only nodes on touched paths are rewritten.
func (m *xmMap) apply(b *xrBatch, t xmTree, changes []xmChange) (xmTree, error) {
	if len(changes) == 0 {
		return t, nil
	}
	maxPi := changes[len(changes)-1].pi
	// depth 0 fast path: only page 0
	if t.depth == 0 && maxPi == 0 {
		c := changes[0]
		if c.del {
			return xmTree{}, nil
		}
		return xmTree{depth: 0, root: c.sum, n: c.n}, nil
	}
	depth := t.depth
	var top *xmNode
	if depth == 0 {
		depth = 1
		top = &xmNode{level: 1}
		if !t.empty() {
			top.ents = []xmEntry{{idx: 0, sum: t.root, n: t.n}}
		}
	}
	for maxPi >= m.capPages(depth) {
		// the old top becomes child 0 of a new level
		var child *xmNode
		if top != nil {
			child = top
		} else if !t.empty() {
			nd, err := m.node(t.root)
			if err != nil {
				return t, err
			}
			child = nd
		}
		nt := &xmNode{level: depth + 1}
		if child != nil && len(child.ents) > 0 {
			sum, cnt := m.persist(b, child)
			nt.ents = []xmEntry{{idx: 0, sum: sum, n: cnt}}
		}
		top = nt
		depth++
	}
	if top == nil {
		nd, err := m.node(t.root)
		if err != nil {
			return t, err
		}
		top = nd
	}
	nt, err := m.applyNode(b, top, depth, 0, changes)
	if err != nil {
		return t, err
	}
	if nt == nil {
		return xmTree{}, nil
	}
	sum, cnt := m.persist(b, nt)
	return xmTree{depth: depth, root: sum, n: cnt}, nil
}

func (m *xmMap) persist(b *xrBatch, n *xmNode) ([32]byte, uint64) {
	enc := xmEncode(n)
	sum := m.x.put(b, xrKindNode, enc)
	m.nmu.Lock()
	m.nodes[sum] = n
	m.nmu.Unlock()
	var cnt uint64
	for _, e := range n.ents {
		if n.level == 1 {
			cnt++
		} else {
			cnt += e.n
		}
	}
	return sum, cnt
}

// applyNode returns the new version of node nd (level, covering pages from
// base), or nil when it becomes empty. It does not persist nd itself.
func (m *xmMap) applyNode(b *xrBatch, nd *xmNode, level int, base uint64, changes []xmChange) (*xmNode, error) {
	span := m.capPages(level - 1)
	out := &xmNode{level: level, ents: make([]xmEntry, 0, len(nd.ents)+len(changes))}
	i := 0
	for ci := 0; ci < len(changes); {
		d := uint32((changes[ci].pi - base) / span)
		cj := ci + 1
		for cj < len(changes) && uint32((changes[cj].pi-base)/span) == d {
			cj++
		}
		for i < len(nd.ents) && nd.ents[i].idx < d {
			out.ents = append(out.ents, nd.ents[i])
			i++
		}
		var old *xmEntry
		if i < len(nd.ents) && nd.ents[i].idx == d {
			old = &nd.ents[i]
			i++
		}
		if level == 1 {
			c := changes[ci]
			if !c.del {
				out.ents = append(out.ents, xmEntry{idx: d, sum: c.sum, n: c.n})
			}
		} else {
			child := &xmNode{level: level - 1}
			if old != nil {
				var err error
				if child, err = m.node(old.sum); err != nil {
					return nil, err
				}
			}
			nc, err := m.applyNode(b, child, level-1, base+uint64(d)*span, changes[ci:cj])
			if err != nil {
				return nil, err
			}
			if nc != nil {
				sum, cnt := m.persist(b, nc)
				out.ents = append(out.ents, xmEntry{idx: d, sum: sum, n: cnt})
			}
		}
		ci = cj
	}
	out.ents = append(out.ents, nd.ents[i:]...)
	if len(out.ents) == 0 {
		return nil, nil
	}
	return out, nil
}

// walk calls fn for every node and page record of t (closure for GC).
func (m *xmMap) walk(t xmTree, fn func(sum [32]byte, n int64, node bool) error) error {
	if t.empty() {
		return nil
	}
	if t.depth == 0 {
		return fn(t.root, int64(t.n), false)
	}
	var rec func(sum [32]byte, level int) error
	rec = func(sum [32]byte, level int) error {
		raw, err := m.x.get(sum, false)
		if err != nil {
			return err
		}
		if err := fn(sum, int64(len(raw)), true); err != nil {
			return err
		}
		nd, err := xmDecode(raw, m.p.fan)
		if err != nil {
			return err
		}
		if nd.level != level {
			return errXMCorrupt
		}
		for _, e := range nd.ents {
			if level == 1 {
				if err := fn(e.sum, int64(e.n), false); err != nil {
					return err
				}
			} else if err := rec(e.sum, level-1); err != nil {
				return err
			}
		}
		return nil
	}
	return rec(t.root, t.depth)
}

// ---------------------------------------------------------------------------
// xd: a byte-addressed data object over xm, with uncommitted page images and
// an optional committed patch log (overlay variant).

const (
	xdModeTree = 0 // every committed page goes into the map (copy-on-write path)
	xdModeLog  = 1 // partial pages go to a patch log first; seal folds it into the map
)

type xdPolicy struct {
	mode      int
	sealBytes int // log bytes that trigger a seal (log mode)
	directMin int // log mode: dirty bytes in a page at which it goes straight to the map
}

type xdLogEnt struct {
	off, n uint32 // within the page
	zero   bool
	data   []byte // nil when zero
}

type xdObj struct {
	m   *xmMap
	pol xdPolicy
	t   xmTree // committed map
	// committed patch log
	logs    [][32]byte
	logB    int
	logIdx  map[uint64][]xdLogEnt
	pend    map[uint64][]byte   // uncommitted page images
	pendRng map[uint64][][2]int // dirty ranges per pending page
	pendB   int
}

func newXD(m *xmMap, pol xdPolicy) *xdObj {
	return &xdObj{m: m, pol: pol, logIdx: map[uint64][]xdLogEnt{}, pend: map[uint64][]byte{}, pendRng: map[uint64][][2]int{}}
}

func (d *xdObj) dirty() bool { return len(d.pend) > 0 }

// committedPage returns the committed image of page pi (nil: all zero).
func (d *xdObj) committedPage(pi uint64) ([]byte, error) {
	P := d.m.p.page
	sum, n, ok, err := d.m.lookup(d.t, pi)
	if err != nil {
		return nil, err
	}
	var img []byte
	if ok {
		raw, err := d.m.x.get(sum, false)
		if err != nil {
			return nil, err
		}
		if uint64(len(raw)) != n || len(raw) > P {
			return nil, errXMCorrupt
		}
		img = make([]byte, P)
		copy(img, raw)
	}
	if ents := d.logIdx[pi]; len(ents) > 0 {
		if img == nil {
			img = make([]byte, P)
		}
		for _, e := range ents {
			if e.zero {
				clear(img[e.off : e.off+e.n])
			} else {
				copy(img[e.off:e.off+e.n], e.data)
			}
		}
	}
	return img, nil
}

func (d *xdObj) page(pi uint64) ([]byte, error) {
	if img, ok := d.pend[pi]; ok {
		return img, nil
	}
	return d.committedPage(pi)
}

// readAt fills p from offset off (holes read as zero).
func (d *xdObj) readAt(p []byte, off uint64) error {
	P := uint64(d.m.p.page)
	for len(p) > 0 {
		pi, po := off/P, off%P
		n := min(uint64(len(p)), P-po)
		img, err := d.page(pi)
		if err != nil {
			return err
		}
		if img == nil {
			clear(p[:n])
		} else {
			copy(p[:n], img[po:po+n])
		}
		p, off = p[n:], off+n
	}
	return nil
}

// writeAt applies data (zero: write zeroes of length n) at off.
func (d *xdObj) writeAt(data []byte, off uint64, zero bool, n int) error {
	P := uint64(d.m.p.page)
	if !zero {
		n = len(data)
	}
	for n > 0 {
		pi, po := off/P, off%P
		k := int(min(uint64(n), P-po))
		img, ok := d.pend[pi]
		if !ok {
			if po == 0 && k == int(P) {
				img = make([]byte, P) // a full-page write needs no read
			} else {
				c, err := d.committedPage(pi)
				if err != nil {
					return err
				}
				img = make([]byte, P)
				if c != nil {
					copy(img, c)
				}
			}
			d.pend[pi] = img
			d.pendB += int(P)
		}
		if zero {
			clear(img[po : po+uint64(k)])
		} else {
			copy(img[po:], data[:k])
			data = data[k:]
		}
		d.pendRng[pi] = append(d.pendRng[pi], [2]int{int(po), k})
		off += uint64(k)
		n -= k
	}
	return nil
}

func xAllZero(b []byte) bool {
	for len(b) >= 8 {
		if binary.LittleEndian.Uint64(b) != 0 {
			return false
		}
		b = b[8:]
	}
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

func xTrimZeros(b []byte) []byte {
	i := len(b)
	for i >= 8 && binary.LittleEndian.Uint64(b[i-8:i]) == 0 {
		i -= 8
	}
	for i > 0 && b[i-1] == 0 {
		i--
	}
	return b[:i]
}

// truncatePages drops pages at or beyond firstPage (file truncate, trim).
func (d *xdObj) dropPages(pis []uint64) {
	P := d.m.p.page
	for _, pi := range pis {
		img, ok := d.pend[pi]
		if !ok {
			img = make([]byte, P)
			d.pend[pi] = img
			d.pendB += P
		} else {
			clear(img)
		}
		d.pendRng[pi] = append(d.pendRng[pi], [2]int{0, P})
	}
}

func mergedCoverage(r [][2]int) int {
	if len(r) == 0 {
		return 0
	}
	s := slices2(r)
	sort.Slice(s, func(i, j int) bool { return s[i][0] < s[j][0] })
	tot, cs, ce := 0, s[0][0], s[0][0]+s[0][1]
	for _, x := range s[1:] {
		if x[0] > ce {
			tot += ce - cs
			cs, ce = x[0], x[0]+x[1]
		} else if x[0]+x[1] > ce {
			ce = x[0] + x[1]
		}
	}
	return tot + ce - cs
}

func slices2(r [][2]int) [][2]int { return append([][2]int(nil), r...) }

// mergeRanges returns the written ranges of a page as sorted disjoint
// [off,len] pairs (the page image already holds the newest bytes).
func mergeRanges(r [][2]int) [][2]int {
	if len(r) == 0 {
		return nil
	}
	s := slices2(r)
	sort.Slice(s, func(i, j int) bool { return s[i][0] < s[j][0] })
	out := [][2]int{s[0]}
	for _, x := range s[1:] {
		l := &out[len(out)-1]
		if x[0] <= l[0]+l[1] {
			if e := x[0] + x[1]; e > l[0]+l[1] {
				l[1] = e - l[0]
			}
		} else {
			out = append(out, x)
		}
	}
	return out
}

const xlMagic = "XL1"

// encodeLog serialises patch entries: page, off, len, flag, bytes.
func encodeLog(pages []uint64, ents [][]xdLogEnt) []byte {
	var out []byte
	out = append(out, xlMagic...)
	out = binary.AppendUvarint(out, uint64(len(pages)))
	for i, pi := range pages {
		out = binary.AppendUvarint(out, pi)
		out = binary.AppendUvarint(out, uint64(len(ents[i])))
		for _, e := range ents[i] {
			out = binary.AppendUvarint(out, uint64(e.off))
			out = binary.AppendUvarint(out, uint64(e.n))
			if e.zero {
				out = append(out, 1)
			} else {
				out = append(out, 0)
				out = append(out, e.data...)
			}
		}
	}
	return out
}

func decodeLog(b []byte, page int) (pages []uint64, ents [][]xdLogEnt, err error) {
	bad := errors.New("xl: malformed log record")
	if len(b) < 4 || string(b[:3]) != xlMagic {
		return nil, nil, bad
	}
	b = b[3:]
	rd := func() (uint64, bool) {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, false
		}
		b = b[k:]
		return v, true
	}
	np, ok := rd()
	if !ok || np > 1<<24 {
		return nil, nil, bad
	}
	for i := uint64(0); i < np; i++ {
		pi, ok1 := rd()
		ne, ok2 := rd()
		if !ok1 || !ok2 || ne > 1<<20 {
			return nil, nil, bad
		}
		var es []xdLogEnt
		for j := uint64(0); j < ne; j++ {
			off, ok1 := rd()
			n, ok2 := rd()
			if !ok1 || !ok2 || off+n > uint64(page) || len(b) < 1 {
				return nil, nil, bad
			}
			z := b[0] == 1
			b = b[1:]
			e := xdLogEnt{off: uint32(off), n: uint32(n), zero: z}
			if !z {
				if uint64(len(b)) < n {
					return nil, nil, bad
				}
				e.data = b[:n:n]
				b = b[n:]
			}
			es = append(es, e)
		}
		pages = append(pages, pi)
		ents = append(ents, es)
	}
	if len(b) != 0 {
		return nil, nil, bad
	}
	return pages, ents, nil
}

// loadLogs rebuilds the patch index from committed log records (at open).
func (d *xdObj) loadLogs(logs [][32]byte) error {
	d.logs, d.logB, d.logIdx = logs, 0, map[uint64][]xdLogEnt{}
	for _, s := range logs {
		raw, err := d.m.x.get(s, true)
		if err != nil {
			return err
		}
		d.logB += len(raw)
		pages, ents, err := decodeLog(raw, d.m.p.page)
		if err != nil {
			return err
		}
		for i, pi := range pages {
			d.logIdx[pi] = append(d.logIdx[pi], ents[i]...)
		}
	}
	return nil
}

// prepare writes the records of the pending pages into b and returns the new
// committed state (applied by finish after the root commit succeeds).
type xdNext struct {
	t      xmTree
	logs   [][32]byte
	logB   int
	logIdx map[uint64][]xdLogEnt
	sealed bool
}

// xdLogRecMax bounds one log record: the store refuses records over 256 KiB
// (cdcMaxChunkSize); one more page of entries may follow the threshold.
const xdLogRecMax = 128 << 10

func (d *xdObj) prepare(b *xrBatch, forceSeal bool) (xdNext, error) {
	P := d.m.p.page
	pis := make([]uint64, 0, len(d.pend))
	for pi := range d.pend {
		pis = append(pis, pi)
	}
	sort.Slice(pis, func(i, j int) bool { return pis[i] < pis[j] })
	nx := xdNext{t: d.t, logs: d.logs, logB: d.logB, logIdx: d.logIdx}
	var direct []uint64
	var logPages []uint64
	var logEnts [][]xdLogEnt
	if d.pol.mode == xdModeLog && !forceSeal {
		for _, pi := range pis {
			cov := mergedCoverage(d.pendRng[pi])
			if len(d.logIdx[pi]) == 0 && cov >= d.pol.directMin {
				direct = append(direct, pi)
				continue
			}
			img := d.pend[pi]
			var es []xdLogEnt
			for _, r := range mergeRanges(d.pendRng[pi]) {
				seg := img[r[0] : r[0]+r[1]]
				if xAllZero(seg) {
					es = append(es, xdLogEnt{off: uint32(r[0]), n: uint32(r[1]), zero: true})
				} else {
					es = append(es, xdLogEnt{off: uint32(r[0]), n: uint32(r[1]), data: bytes.Clone(seg)})
				}
			}
			logPages = append(logPages, pi)
			logEnts = append(logEnts, es)
		}
	} else {
		direct = pis
	}
	pageChange := func(pi uint64, img []byte) xmChange {
		t := xTrimZeros(img)
		if len(t) == 0 {
			return xmChange{pi: pi, del: true}
		}
		sum := d.m.x.put(b, xrKindData, t)
		return xmChange{pi: pi, sum: sum, n: uint64(len(t))}
	}
	var changes []xmChange
	if len(logPages) > 0 {
		// one or more log records, each kept well under the pack record limit
		nx.logs = append([][32]byte(nil), d.logs...)
		for i := 0; i < len(logPages); {
			j, sz := i, 0
			for j < len(logPages) && (j == i || sz < xdLogRecMax) {
				for _, e := range logEnts[j] {
					sz += int(e.n) + 16
				}
				j++
			}
			rec := encodeLog(logPages[i:j], logEnts[i:j])
			nx.logs = append(nx.logs, d.m.x.put(b, xrKindLog, rec))
			nx.logB += len(rec)
			i = j
		}
		nx.logIdx = make(map[uint64][]xdLogEnt, len(d.logIdx)+len(logPages))
		for k, v := range d.logIdx {
			nx.logIdx[k] = v
		}
		for i, pi := range logPages {
			nx.logIdx[pi] = append(append([]xdLogEnt(nil), nx.logIdx[pi]...), logEnts[i]...)
		}
	}
	seal := forceSeal || (d.pol.mode == xdModeLog && nx.logB > d.pol.sealBytes)
	if seal && len(nx.logIdx) > 0 {
		// fold every logged page (pending images win) into the map
		all := map[uint64]bool{}
		for pi := range nx.logIdx {
			all[pi] = true
		}
		for _, pi := range direct {
			all[pi] = true
		}
		keys := make([]uint64, 0, len(all))
		for pi := range all {
			keys = append(keys, pi)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		for _, pi := range keys {
			img, ok := d.pend[pi]
			if !ok {
				// committed image with the new log applied
				save := d.logIdx
				d.logIdx = nx.logIdx
				c, err := d.committedPage(pi)
				d.logIdx = save
				if err != nil {
					return nx, err
				}
				if c == nil {
					c = make([]byte, P)
				}
				img = c
			}
			changes = append(changes, pageChange(pi, img))
		}
		nx.logs, nx.logB, nx.logIdx, nx.sealed = nil, 0, map[uint64][]xdLogEnt{}, true
	} else {
		for _, pi := range direct {
			changes = append(changes, pageChange(pi, d.pend[pi]))
		}
	}
	t, err := d.m.apply(b, d.t, changes)
	if err != nil {
		return nx, err
	}
	nx.t = t
	return nx, nil
}

func (d *xdObj) finish(nx xdNext) {
	d.t, d.logs, d.logB, d.logIdx = nx.t, nx.logs, nx.logB, nx.logIdx
	d.pend, d.pendRng, d.pendB = map[uint64][]byte{}, map[uint64][][2]int{}, 0
}

// closure lists every record the committed object references.
func (d *xdObj) closure(fn func(sum [32]byte, n int64, node bool) error) error {
	for _, s := range d.logs {
		raw, err := d.m.x.get(s, false)
		if err != nil {
			return err
		}
		if err := fn(s, int64(len(raw)), true); err != nil {
			return err
		}
	}
	return d.m.walk(d.t, fn)
}

// ---------------------------------------------------------------------------
// xv: a virtual block volume (typed root kind 1)

const (
	xvMagic     = "XRV1"
	xvSector    = 512
	xvRootKind  = 1
	xfsRootKind = 2
)

var (
	errXVRange   = errors.New("xv: request outside the volume")
	errXVAlign   = errors.New("xv: request not aligned to the 512-byte sector")
	errXVUnsupp  = errors.New("xv: unsupported request")
	errXVClosed  = errors.New("xv: volume is failed until reopen")
)

type xvVolume struct {
	x   *xrStore
	m   *xmMap
	key string
	cap uint64
	gen uint64

	mu     sync.Mutex
	d      *xdObj
	failed error
	// counters
	Flushes, Writes, ReadsN atomic.Int64
}

func encodeXVRoot(kind byte, cap, gen uint64, p xmParams, t xmTree, logs [][32]byte) []byte {
	out := []byte(xvMagic)
	out = append(out, kind)
	out = binary.AppendUvarint(out, cap)
	out = binary.AppendUvarint(out, gen)
	out = binary.AppendUvarint(out, uint64(p.page))
	out = binary.AppendUvarint(out, uint64(p.fan))
	out = binary.AppendUvarint(out, uint64(t.depth))
	out = append(out, t.root[:]...)
	out = binary.AppendUvarint(out, t.n)
	out = binary.AppendUvarint(out, uint64(len(logs)))
	for _, l := range logs {
		out = append(out, l[:]...)
	}
	return out
}

type xvRoot struct {
	kind byte
	cap  uint64
	gen  uint64
	p    xmParams
	t    xmTree
	logs [][32]byte
}

func decodeXVRoot(b []byte) (xvRoot, error) {
	var r xvRoot
	bad := errors.New("xv: malformed root")
	if len(b) < 5 || string(b[:4]) != xvMagic {
		return r, bad
	}
	r.kind = b[4]
	b = b[5:]
	rd := func() uint64 {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			b = nil
			return 0
		}
		b = b[k:]
		return v
	}
	r.cap, r.gen = rd(), rd()
	r.p.page, r.p.fan = int(rd()), int(rd())
	r.t.depth = int(rd())
	if len(b) < 32 {
		return r, bad
	}
	copy(r.t.root[:], b[:32])
	b = b[32:]
	r.t.n = rd()
	nl := rd()
	if b == nil || uint64(len(b)) != nl*32 || r.p.page <= 0 || r.p.fan <= 1 {
		return r, bad
	}
	for i := uint64(0); i < nl; i++ {
		var s [32]byte
		copy(s[:], b[i*32:])
		r.logs = append(r.logs, s)
	}
	return r, nil
}

// createVolume publishes generation 0 of an empty volume.
func createVolume(x *xrStore, key string, cap uint64, p xmParams, pol xdPolicy) (*xvVolume, error) {
	v := &xvVolume{x: x, m: newXM(x, p), key: key, cap: cap}
	v.d = newXD(v.m, pol)
	var b xrBatch
	if err := x.commit(&b, xrRootUpdate{key: key, root: encodeXVRoot(xvRootKind, cap, 0, p, xmTree{}, nil),
		check: func(_ *objectEntry, exists bool) error {
			if exists {
				return errors.New("xv: volume exists")
			}
			return nil
		}}); err != nil {
		return nil, err
	}
	return v, nil
}

func openVolume(x *xrStore, key string, pol xdPolicy) (*xvVolume, error) {
	raw, err := x.loadRoot(key)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errNoSuchKey
	}
	r, err := decodeXVRoot(raw)
	if err != nil {
		return nil, err
	}
	if r.kind != xvRootKind {
		return nil, errors.New("xv: not a volume root")
	}
	v := &xvVolume{x: x, m: newXM(x, r.p), key: key, cap: r.cap, gen: r.gen}
	v.d = newXD(v.m, pol)
	v.d.t = r.t
	if err := v.d.loadLogs(r.logs); err != nil {
		return nil, err
	}
	return v, nil
}

func (v *xvVolume) check(off uint64, n int) error {
	if off%xvSector != 0 || uint64(n)%xvSector != 0 {
		return errXVAlign
	}
	if off > v.cap || uint64(n) > v.cap-off {
		return errXVRange
	}
	return nil
}

func (v *xvVolume) Read(p []byte, off uint64) error {
	if err := v.check(off, len(p)); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.ReadsN.Add(1)
	return v.d.readAt(p, off)
}

func (v *xvVolume) Write(p []byte, off uint64, fua bool) error {
	if err := v.check(off, len(p)); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.failed != nil {
		return v.failed
	}
	v.Writes.Add(1)
	if err := v.d.writeAt(p, off, false, 0); err != nil {
		return err
	}
	if fua {
		return v.flushLocked(false)
	}
	return nil
}

// WriteZeroes: reads return zero afterwards (whole pages become holes).
func (v *xvVolume) WriteZeroes(off uint64, n int, fua bool) error {
	if err := v.check(off, n); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.failed != nil {
		return v.failed
	}
	if err := v.d.writeAt(nil, off, true, n); err != nil {
		return err
	}
	if fua {
		return v.flushLocked(false)
	}
	return nil
}

// Trim: the page-aligned part becomes holes (reads zero); partial pages at
// the edges are left unchanged (a trim is a hint; contents there are
// unspecified by NBD, this prototype defines them as unchanged).
func (v *xvVolume) Trim(off uint64, n int) error {
	if err := v.check(off, n); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.failed != nil {
		return v.failed
	}
	P := uint64(v.m.p.page)
	first := (off + P - 1) / P
	end := (off + uint64(n)) / P
	var pis []uint64
	for pi := first; pi < end; pi++ {
		pis = append(pis, pi)
	}
	v.d.dropPages(pis)
	return nil
}

func (v *xvVolume) Flush() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.flushLocked(false)
}

func (v *xvVolume) Seal() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.flushLocked(true)
}

// flushLocked commits every pending write as one new root generation. A
// failed commit leaves the volume failed until reopen: what is durable is
// then decided by the store's own recovery, never guessed in memory.
func (v *xvVolume) flushLocked(seal bool) error {
	if v.failed != nil {
		return v.failed
	}
	if !v.d.dirty() && !(seal && len(v.d.logs) > 0) {
		return nil
	}
	var b xrBatch
	nx, err := v.d.prepare(&b, seal)
	if err != nil {
		return err
	}
	gen := v.gen + 1
	if err := v.x.commit(&b, xrRootUpdate{key: v.key, root: encodeXVRoot(xvRootKind, v.cap, gen, v.m.p, nx.t, nx.logs)}); err != nil {
		v.failed = fmt.Errorf("%w: %v", errXVClosed, err)
		return err
	}
	v.gen = gen
	v.d.finish(nx)
	v.Flushes.Add(1)
	return nil
}

// closureOfRoot walks a published typed root (volume or file system).
func closureOfRoot(x *xrStore, raw []byte, fn func(sum [32]byte, n int64, node bool) error) error {
	if len(raw) >= 4 && string(raw[:4]) == xvMagic {
		r, err := decodeXVRoot(raw)
		if err != nil {
			return err
		}
		m := newXM(x, r.p)
		d := newXD(m, xdPolicy{})
		d.t, d.logs = r.t, r.logs
		return d.closure(fn)
	}
	if len(raw) >= 4 && string(raw[:4]) == xfsMagic {
		return xfsClosure(x, raw, fn)
	}
	return errors.New("xr: unknown root kind")
}
