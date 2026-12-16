from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('type repReadCache struct')
j=s.index('// repCache returns',i)
x=s[i:j]
def replace(a,b):
 global x
 assert x.count(a)==1,a
 x=x.replace(a,b,1)
replace('hits    atomic.Int64','rootSerial uint64\n\tstaleRootOrder int\n\thits    atomic.Int64')
replace('sig  repFileSignature','sig  repFileSignature\n\tgen uint64')
replace('''	if old, ok := c.roots[r.ManifestUUID]; ok {
		c.cost -= old.cost
		delete(c.roots, r.ManifestUUID)
	}
	c.roots[r.ManifestUUID] = repCacheRoot{r, cost, sig}
	c.cost += cost
	c.order = append(c.order, repCacheKey{uuid: r.ManifestUUID, id: [32]byte{1}})
	c.evictLocked()''','''	if old, ok := c.roots[r.ManifestUUID]; ok {
		if old.sig==sig{return}
		c.cost -= old.cost
		c.staleRootOrder++
	}
	c.rootSerial++
	c.roots[r.ManifestUUID] = repCacheRoot{r, cost, sig,c.rootSerial}
	c.cost += cost
	k:=repCacheKey{uuid:r.ManifestUUID}
	binary.LittleEndian.PutUint64(k.id[:8],c.rootSerial)
	c.order = append(c.order,k)
	c.evictLocked()
	c.compactRootOrderLocked()''')
replace('''	if e, ok := c.roots[uuid]; ok {
		c.cost -= e.cost
		delete(c.roots, uuid)
	}
}''','''	if e, ok := c.roots[uuid]; ok {
		c.cost -= e.cost
		delete(c.roots, uuid)
		c.staleRootOrder++
		c.compactRootOrderLocked()
	}
}

// A closed or republished root leaves behind its FIFO position until the
// cache next evicts. Bound the dead positions even when data cost stays low.
func (c *repReadCache) compactRootOrderLocked(){
	if c.staleRootOrder<128||c.staleRootOrder<len(c.order)-c.staleRootOrder{return}
	keep:=c.order[:0]
	for _,k:=range c.order{
		if k.uuid!="" {
			e,ok:=c.roots[k.uuid]
			if !ok||e.gen!=binary.LittleEndian.Uint64(k.id[:8]){continue}
		}
		keep=append(keep,k)
	}
	clear(c.order[len(keep):])
	c.order=keep
	c.staleRootOrder=0
}''')
replace('''nil, 0
}''','''nil, 0
	c.staleRootOrder=0
}''')
replace('''		k := c.order[0]
		c.order = c.order[1:]
		if k.uuid != "" {
			if e, ok := c.roots[k.uuid]; ok {
				c.cost -= e.cost
				delete(c.roots, k.uuid)
			}''','''		k := c.order[0]
		c.order[0]=repCacheKey{}
		c.order = c.order[1:]
		if k.uuid != "" {
			if e, ok := c.roots[k.uuid]; ok && e.gen==binary.LittleEndian.Uint64(k.id[:8]) {
				c.cost -= e.cost
				delete(c.roots, k.uuid)
			} else {
				c.staleRootOrder--
			}''')
b.write_text(s[:i]+x+s[j:])
