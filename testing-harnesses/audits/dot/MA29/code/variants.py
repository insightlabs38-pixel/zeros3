#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
flags=set(sys.argv[3].split(',')) if len(sys.argv)>3 else set()
def rep(old,new,count=1):
 global a
 assert a.count(old)==count,(a.count(old),old[:140])
 a=a.replace(old,new)
if 'varint' in flags:
 rep('''func (r *repWireReader) uv(max uint64) uint64 {
	if r.err != nil {
		return 0
	}
	v, n := binary.Uvarint(r.b[r.pos:])''','''func (r *repWireReader) uv(max uint64) uint64 {
	if r.err != nil {
		return 0
	}
	if r.pos < len(r.b) && r.b[r.pos] < 128 {
		v := uint64(r.b[r.pos])
		if v > max {
			r.fail("value %d above %d at %d",v,max,r.pos)
			return 0
		}
		r.pos++
		return v
	}
	v, n := binary.Uvarint(r.b[r.pos:])''')
if 'index' in flags:
 rep('''	per := max(int64(1), (64<<10)/w)
	buf := make([]byte, per*w)
	h := sha256.New()
	var prev []byte''','''	per := min(x.Count, max(int64(1), (64<<10)/w))
	buf := make([]byte, per*w)
	h := sha256.New()
	var prevBuf [repMaxKeyWidth]byte
	var prev []byte''')
 rep('''			prev = append(prev[:0], key...)
			var t [32]byte''','''			prev = prevBuf[:x.KeyWidth]
			copy(prev,key)
			var t [32]byte''')
if 'owners' in flags:
 rep('''func (c *repCatalog) owners(domain string, key []byte) []repOwner {
	var out []repOwner
	for _, e := range c.idx[domain+"\\x00"+string(key)] {
		o := repOwner{Section: e.sec, Target: e.target}
		for r := range c.secs[e.sec].reps {
			o.Reps = append(o.Reps, r)
		}
		sort.Slice(o.Reps, func(i, j int) bool { return bytes.Compare(o.Reps[i][:], o.Reps[j][:]) < 0 })
		out = append(out, o)
	}
	return out
}''','''func (c *repCatalog) owners(domain string, key []byte) []repOwner {
	rows := c.idx[domain+"\\x00"+string(key)]
	if len(rows)==0{return nil}
	out:=make([]repOwner,0,len(rows))
	for _, e := range rows {
		o := repOwner{Section: e.sec, Target: e.target}
		reps:=c.secs[e.sec].reps
		if len(reps)!=0{o.Reps=make([][32]byte,0,len(reps))}
		for r := range reps {
			o.Reps = append(o.Reps, r)
		}
		slices.SortFunc(o.Reps,func(x,y [32]byte)int{return bytes.Compare(x[:],y[:])})
		out = append(out, o)
	}
	return out
}''')
if 'rootcodec' in flags:
 i=a.index("func sortedSHAKeys[")
 j=a.index("\n}",i)
 q=a[i:j]
 assert "sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })" in q
 a=a[:i]+q.replace("sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })","slices.SortFunc(ids, func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })")+a[j:]
 rep("""r := &repRoot{ManifestUUID: string(body[pos : pos+int(ulen)]), Descs: map[[32]byte]*repDesc{}}""","""r := &repRoot{ManifestUUID: string(body[pos : pos+int(ulen)])}""")
 rep("""	var prev [32]byte
	for i := uint64(0); i < nd; i++ {""","""	// Use a bounded hint after validating the enclosing bytes. The map may
	// still grow normally for a larger valid root.
	r.Descs = make(map[[32]byte]*repDesc, min(nd, 4096))
	var prev [32]byte
	for i := uint64(0); i < nd; i++ {""")
 i=a.index("func repMinUvarint(")
 j=a.index("\n}",i)
 q=a[i:j]
 assert "n != len(binary.AppendUvarint(nil, v))" in q
 a=a[:i]+q.replace("n != len(binary.AppendUvarint(nil, v))","n != (bits.Len64(v|1)+6)/7")+a[j:]
if 'rootbuf' in flags:
 rep("""	// Bound the read too: a damaged file may grow after Stat.
	data, err := io.ReadAll(io.LimitReader(f, repMaxRootSize+1))
	if err != nil {
		return nil, err
	}
	r, err := unmarshalRepRoot(data)""","""	// A published root is immutable. Size the buffer from this open file,
	// but preserve the read-to-EOF semantics for an unexpected size change.
	data := make([]byte, int(info.Size()))
	n, readErr := io.ReadFull(f, data)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return nil, readErr
	}
	data = data[:n]
	if readErr == nil {
		var next [1]byte
		n, readErr := f.Read(next[:])
		if readErr != nil && readErr != io.EOF {
			return nil, readErr
		}
		if n != 0 {
			data = append(data, next[0])
			more, err := io.ReadAll(io.LimitReader(f, int64(repMaxRootSize+1-len(data))))
			if err != nil {
				return nil, err
			}
			data = append(data, more...)
		}
	}
	r, err := unmarshalRepRoot(data)""")
if 'stream' in flags:
 rep("""	if c.scratch == nil && size > 0 {
		c.scratch = make([]byte, 64<<10)
	}
	verified := repAlreadyVerified(c.env.Src, m.SHA)""","""	// Small recipe members often fit in one short read. Grow geometrically
	// for mixed member sizes while preserving the same 64 KiB block cap.
	need := int(min(size, 64<<10))
	if len(c.scratch) < need {
		c.scratch = make([]byte, min(64<<10, max(need, 2*len(c.scratch))))
	}
	verified := repAlreadyVerified(c.env.Src, m.SHA)""")
if 'path' in flags:
 rep('''	path     [][32]byte // ancestors including ID
	declared map''','''	path     [][32]byte // ancestors including ID
	shortPath [2][32]byte
	declared map''')
 rep('''	p := make([][32]byte, len(path)+1)
	copy(p, path)
	p[len(path)] = id
	return &repCall{Rep: rep, ID: id, W: w, env: e, depth: depth, path: p}''','''	c := &repCall{Rep: rep, ID: id, W: w, env: e, depth: depth}
	n:=len(path)+1
	if n<=len(c.shortPath){c.path=c.shortPath[:n:n]}else{c.path=make([][32]byte,n)}
	copy(c.path,path)
	c.path[n-1]=id
	return c''')
if 'rw' in flags:
 rep('''type repReadCache struct {
	mu      sync.Mutex''','''type repReadCache struct {
	mu      sync.RWMutex''')
 for name in ['getRep','getDerived','getRoot']:
  i=a.index('func (c *repReadCache) '+name+'(')
  j=a.index('\n}',i)
  q=a[i:j];assert '\tc.mu.Lock()\n\tdefer c.mu.Unlock()' in q
  a=a[:i]+q.replace('c.mu.Lock()','c.mu.RLock()').replace('c.mu.Unlock()','c.mu.RUnlock()')+a[j:]
if 'fifo' in flags:
 rep('''	order   []repCacheKey // insertion order: oldest first
	hits''','''	order   []repCacheKey // insertion order: oldest first
	rootGeneration uint64
	orderHead int
	hits''')
 rep('''	derived bool
}

type repCacheDerived struct''','''	derived bool
	rootGeneration uint64
}

type repCacheDerived struct''')
 rep('''type repCacheRoot struct {
	root *repRoot
	cost int64
	sig  repFileSignature
}''','''type repCacheRoot struct {
	root *repRoot
	cost int64
	sig  repFileSignature
	generation uint64
}''')
 rep('''	c.roots[r.ManifestUUID] = repCacheRoot{r, cost, sig}
	c.cost += cost
	c.order = append(c.order, repCacheKey{uuid: r.ManifestUUID, id: [32]byte{1}})
	c.evictLocked()''','''	c.rootGeneration++
	c.roots[r.ManifestUUID] = repCacheRoot{r, cost, sig, c.rootGeneration}
	c.cost += cost
	c.order = append(c.order, repCacheKey{uuid: r.ManifestUUID, rootGeneration:c.rootGeneration})
	c.evictLocked()''')
 x='''		delete(c.roots, uuid)
	}
}

func (c *repReadCache) purge()'''
 rep(x,'''		delete(c.roots, uuid)
		c.compactOrderLocked()
	}
}

// Replacement and retirement can leave obsolete root queue records even at a
// low accounted cache cost. Keep queue work amortized and only evict the
// incarnation named by that insertion record.
func (c *repReadCache) compactOrderLocked() {
	live:=len(c.roots)+len(c.reps)+len(c.derived)
	if live==0 {c.order=nil;c.orderHead=0;return}
	if len(c.order)<=2*live+256 && cap(c.order)<=4*live+512{return}
	out:=c.order[:0]
	for _,k:=range c.order[c.orderHead:]{
		if k.uuid!="" {if x,ok:=c.roots[k.uuid];!ok||x.generation!=k.rootGeneration{continue}}
		out=append(out,k)
	}
	clear(c.order[len(out):])
	c.order=out
	c.orderHead=0
	if cap(c.order)>4*live+512{c.order=slices.Clone(c.order)}
}

func (c *repReadCache) purge()''')
 rep('''
	c.reps, c.derived, c.roots, c.order, c.cost =''','''
	c.orderHead=0
	c.reps, c.derived, c.roots, c.order, c.cost =''')
 rep('''	for c.cost > c.max && len(c.order) > 0 {
		k := c.order[0]
		c.order = c.order[1:]
		if k.uuid != "" {
			if e, ok := c.roots[k.uuid]; ok {''','''	for c.cost > c.max && c.orderHead < len(c.order) {
		k := c.order[c.orderHead]
		c.order[c.orderHead]=repCacheKey{}
		c.orderHead++
		if k.uuid != "" {
			if e, ok := c.roots[k.uuid]; ok && e.generation==k.rootGeneration {''')
 rep('''
	}
}

// repCache returns''','''
	}
	c.compactOrderLocked()
}

// repCache returns''')
if 'fifo-keep' in flags:
 rep('''	if live==0 {c.order=nil;c.orderHead=0;return}''','''	if live==0 {
		if cap(c.order) > 256 {
			c.order = nil
		} else {
			clear(c.order)
			c.order = c.order[:0]
		}
		c.orderHead = 0
		return
	}''')
Path(sys.argv[2]).write_text(a)
