package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"sync"
)

func (r *remoteStore) readAtMA20(key string, size int64, p []byte, off int64, cached bool) error {
	if len(p) == 0 {
		return nil
	}
	if off < 0 || off+int64(len(p)) > size {
		return fmt.Errorf("remote: read %d+%d outside %s", off, len(p), key)
	}
	if !cached || remoteCacheBytes <= 0 {
		for done := int64(0); done < int64(len(p)); {
			n := min(int64(len(p))-done, remoteMaxGetBytes)
			if err := r.getInto(context.Background(), key, size, off+done, [][]byte{p[done : done+n]}, nil); err != nil {
				return err
			}
			done += n
		}
		return nil
	}
	first, last := off/remotePageBytes, (off+int64(len(p))-1)/remotePageBytes
	if first == last {
		start := first * remotePageBytes
		if r.copyReadyRemotePage(key, first, off-start, p) {
			return nil
		}
	}
	pages, owned := r.acquire(key, first, last)
	if len(owned) > 0 {
		r.fill(key, size, pages, owned, first)
	}
	for _, pg := range pages {
		<-pg.ready
		if pg.err != nil {
			return pg.err
		}
		start := pg.k.idx * remotePageBytes
		lo, hi := max(off, start), min(off+int64(len(p)), start+int64(len(pg.data)))
		copy(p[lo-off:hi-off], pg.data[lo-start:hi-start])
	}
	return nil
}

// copyReadyRemotePage is the single-page cache hit, not a new read path.
// Page bytes and their backing storage are immutable after publication.
func (r *remoteStore) copyReadyRemotePage(key string, idx, offset int64, out []byte) bool {
	r.mu.Lock()
	p := r.pages[remotePageKey{key, idx}]
	if p == nil || p.prev == nil || offset < 0 || int64(len(out)) > int64(len(p.data))-offset {
		r.mu.Unlock()
		return false
	}
	if p.prev != &r.lru {
		r.lruUnlink(p)
		r.lruFront(p)
	}
	r.stats.PageHits.Add(1)
	data := p.data
	r.mu.Unlock()
	copy(out, data[offset:offset+int64(len(out))])
	return true
}

func (r *remoteStore) prefetchMA20(key string, size int64, ranges [][2]int64) {
	if remoteCacheBytes <= 0 || len(ranges) == 0 {
		return
	}
	slices.SortFunc(ranges, func(a, b [2]int64) int { return cmp.Compare(a[0], b[0]) })
	gap := r.gapBytes()
	merged := ranges[:1]
	for _, x := range ranges[1:] {
		if m := &merged[len(merged)-1]; x[0] <= m[1]+gap {
			m[1] = max(m[1], x[1])
		} else {
			merged = append(merged, x)
		}
	}
	for _, x := range merged {
		lo, hi := max(0, x[0]), min(size, x[1])
		if lo >= hi {
			continue
		}
		first, last := lo/remotePageBytes, (hi-1)/remotePageBytes
		bytes := (last - first + 1) * remotePageBytes
		if r.ahead.Add(bytes) > remoteCacheBytes/2 {
			r.ahead.Add(-bytes)
			return
		}
		pages, owned := r.acquire(key, first, last)
		if len(owned) == 0 {
			r.ahead.Add(-bytes)
			continue
		}
		r.stats.PrefetchPages.Add(int64(len(owned)))
		go func() {
			defer r.ahead.Add(-bytes)
			r.fill(key, size, pages, owned, first)
		}()
	}
}

func remoteDiskNameMA20(root, key, objectSHA string) string {
	var storage [256]byte
	data := append(storage[:0], root...)
	data = append(data, 0)
	data = append(data, key...)
	data = append(data, 0)
	data = append(data, objectSHA...)
	data = append(data, 0)
	data = strconv.AppendInt(data, remotePageBytes, 10)
	h := sha256.Sum256(data)
	var name [36]byte
	hex.Encode(name[:32], h[:16])
	copy(name[32:], ".rpc")
	return string(name[:])
}

const remoteDiskWriteScratchCap = 32 << 10

var remoteDiskWriteScratch sync.Pool

func (c *remoteDiskCache) putMA20(name string, idx int64, data []byte) {
	f, fh := c.file(name, true)
	if f == nil {
		return
	}
	c.mu.Lock()
	full := c.used+c.slot() > c.limit
	c.mu.Unlock()
	if full {
		c.evict(name)
		c.mu.Lock()
		full = c.used+c.slot() > c.limit
		c.mu.Unlock()
		if full {
			return // nothing else left to evict: the bound wins over this page
		}
	}
	if !cacheSpare(c.dir, c.slot()) {
		// The filesystem is short of space: give back half of the cache and
		// skip the page unless that made room.
		c.mu.Lock()
		c.evictTo(name, c.used/2)
		c.mu.Unlock()
		if !cacheSpare(c.dir, c.slot()) {
			c.stats.DiskSkips.Add(1)
			return
		}
	}
	var buf []byte
	need := len(data) + 8
	if need <= remoteDiskWriteScratchCap {
		scratch, ok := remoteDiskWriteScratch.Get().(*[remoteDiskWriteScratchCap]byte)
		if !ok {
			scratch = new([remoteDiskWriteScratchCap]byte)
		}
		defer remoteDiskWriteScratch.Put(scratch)
		buf = scratch[:need]
	} else {
		buf = make([]byte, need)
	}
	copy(buf, data)
	copy(buf[len(data):], remoteDiskMagic)
	binary.LittleEndian.PutUint32(buf[len(data)+4:], remoteDiskCRC(idx, data))
	if _, err := fh.WriteAt(buf, idx*c.slot()); err != nil {
		return
	}
	c.stats.DiskWrites.Add(1)
	c.mu.Lock()
	if !f.slots[idx] {
		f.slots[idx] = true
		c.used += c.slot()
	}
	c.mu.Unlock()
	c.evict(name)
}

func buildRemoteReadIndexMA20(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {
	entries, bodySHA, err := readPackLayout(f, size)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, 0, size-packFooterSize)); err != nil {
		return nil, err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != hex.EncodeToString(bodySHA[:]) || got != id {
		return nil, fmt.Errorf("remote: pack %s does not hash to its id; nothing was published", id)
	}
	rawLog := remoteRawBlockLog
	bs := uint32(1) << rawLog
	align := (-objectOffset) & int64(bs-1) // pack offsets on the object's page grid
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, rawLog, 0, 0, 0, 0, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(align))
	var data, buf []byte
	count := 0
	for _, e := range entries {
		var kind byte
		start := len(data)
		switch {
		case e.codec == packCodecRaw && e.logical > bs:
			buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
			if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
				return nil, err
			}
			if sha256.Sum256(buf) != e.sha {
				return nil, fmt.Errorf("remote: pack %s record %x is corrupt", id, e.sha[:6])
			}
			g1, n := rawGrid(int64(e.off), int64(e.logical), align, rawLog)
			for k := range n {
				lo, hi := int64(0), g1-int64(e.off)
				if k > 0 {
					lo, hi = hi+(k-1)<<rawLog, hi+k<<rawLog
				}
				sum := sha256.Sum256(buf[lo:min(int64(e.logical), hi)])
				data = append(data, sum[:]...)
			}
			kind = remoteReadRaw
		case isBlockedCodec(e.codec):
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))
			tableLen := packBlockHeader + n*packBlockEntry
			if tableLen > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			data = slices.Grow(data, tableLen)[:start+tableLen]
			tbl := data[start:]
			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {
				return nil, err
			}
			if _, err := parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical); err != nil {
				return nil, fmt.Errorf("remote: pack %s record %x: %w", id, e.sha[:6], err)
			}
			kind = remoteReadTable
		case e.codec == packCodecDict || e.codec == packCodecNativeDict:
			data = slices.Grow(data, int(e.stored))[:start+int(e.stored)]
			if _, err := f.ReadAt(data[start:], int64(e.off)); err != nil {
				return nil, err
			}
			kind = remoteReadRecord
		default:
			continue
		}
		head = binary.LittleEndian.AppendUint64(head, e.off)
		head = append(head, kind, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(len(data)-start))
		count++
	}
	if count == 0 {
		return nil, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(count))
	return append(head, data...), nil
}

type remoteReadIndexMA20 struct {
	rawLog   uint8
	align    int64
	packed   []byte
	payloads []int
	bytes    int64
}

func (ri *remoteReadIndexMA20) entryOff(i int) uint64 {
	p := remoteReadIndexHeader + i*remoteReadIndexEntry
	return binary.LittleEndian.Uint64(ri.packed[p:])
}

func (ri *remoteReadIndexMA20) entryAt(i int) remoteReadEntry {
	p := remoteReadIndexHeader + i*remoteReadIndexEntry
	lo, hi := ri.payloads[i], len(ri.packed)
	if i+1 < len(ri.payloads) {
		hi = ri.payloads[i+1]
	}
	return remoteReadEntry{off: ri.entryOff(i), kind: ri.packed[p+8], data: ri.packed[lo:hi:hi]}
}

func (ri *remoteReadIndexMA20) find(off uint64) (remoteReadEntry, bool) {
	i := sort.Search(len(ri.payloads), func(i int) bool { return ri.entryOff(i) >= off })
	if i < len(ri.payloads) && ri.entryOff(i) == off {
		return ri.entryAt(i), true
	}
	return remoteReadEntry{}, false
}

func parseRemoteReadIndexMA20(b []byte) (*remoteReadIndexMA20, error) {
	bad := func(why string) (*remoteReadIndexMA20, error) { return nil, fmt.Errorf("read index: %s", why) }
	if len(b) < remoteReadIndexHeader || string(b[:4]) != remoteReadIndexMagic || b[4] != remoteReadIndexVersion {
		return bad("bad header")
	}
	ri := &remoteReadIndexMA20{rawLog: b[5], bytes: int64(len(b)), align: int64(binary.LittleEndian.Uint32(b[12:16]))}
	if ri.rawLog < packBlockMinLog || ri.rawLog > packBlockMaxLog || b[6] != 0 || b[7] != 0 || ri.align >= 1<<ri.rawLog {
		return bad("bad raw block size")
	}
	count := uint64(binary.LittleEndian.Uint32(b[8:12]))
	if count == 0 || count > uint64(len(b)-remoteReadIndexHeader)/remoteReadIndexEntry {
		return bad("bad entry count")
	}
	at := remoteReadIndexHeader + int(count)*remoteReadIndexEntry
	ri.payloads = make([]int, count)
	ri.packed = b
	var prev uint64
	for i := range ri.payloads {
		e := b[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		off, kind, n := binary.LittleEndian.Uint64(e), e[8], int(binary.LittleEndian.Uint32(e[12:16]))
		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= prev || n > len(b)-at {
			return bad(fmt.Sprintf("bad entry %d", i))
		}
		ri.payloads[i], prev = at, off
		at += n
	}
	if at != len(b) {
		return bad("entries do not tile the index")
	}
	return ri, nil
}

type remoteIndexNode struct {
	key        remoteReadIndexKeyMA20
	value      *remoteReadIndex
	prev, next *remoteIndexNode
}
type remoteIndexCache struct {
	sync.Mutex
	m        map[remoteReadIndexKeyMA20]*remoteIndexNode
	old, new *remoteIndexNode
	used     int64
}

var remoteReadIndexesMA20 remoteIndexCache

type remoteReadIndexKeyMA20 struct{ path, sha string }

// All linked-list methods run while the enclosing mutex is held.
func (c *remoteIndexCache) unlink(n *remoteIndexNode) {
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		c.old = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		c.new = n.prev
	}
	n.prev, n.next = nil, nil
}
func (c *remoteIndexCache) push(n *remoteIndexNode) {
	n.prev = c.new
	if c.new != nil {
		c.new.next = n
	} else {
		c.old = n
	}
	c.new = n
}
func (c *remoteIndexCache) hit(k remoteReadIndexKeyMA20) *remoteReadIndex {
	n := c.m[k]
	if n == nil {
		return nil
	}
	if n != c.new {
		c.unlink(n)
		c.push(n)
	}
	return n.value
}
func (c *remoteIndexCache) store(k remoteReadIndexKeyMA20, ri *remoteReadIndex, limit int64) {
	if c.m == nil {
		c.m = make(map[remoteReadIndexKeyMA20]*remoteIndexNode)
	}
	n := &remoteIndexNode{key: k, value: ri}
	c.m[k] = n
	c.push(n)
	c.used += ri.bytes
	for c.used > limit && c.old != c.new {
		v := c.old
		c.unlink(v)
		c.used -= v.value.bytes
		delete(c.m, v.key)
	}
}
func (c *remoteIndexCache) resetLocked() {
	c.m = nil
	c.old, c.new = nil, nil
	c.used = 0
}

func remoteCohortMA20(roots map[string]struct{}, ignore bool) string {
	switch {
	case ignore:
		return ""
	case len(roots) > remoteCohortKeys:
		return "shared"
	}
	var space [remoteCohortKeys]string
	ordered := space[:0]
	for r := range roots {
		ordered = append(ordered, r)
	}
	slices.Sort(ordered)
	h := sha256.New()
	for _, r := range ordered {
		h.Write([]byte(r))
		h.Write([]byte{0xff})
	}
	var sum [sha256.Size]byte
	var repr [2 * sha256.Size]byte
	h.Sum(sum[:0])
	hex.Encode(repr[:], sum[:])
	return string(repr[:])
}
