import sys
from pathlib import Path
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index("type repReadCache struct")
hi=s.index("// repCache returns",lo)
p=s[lo:hi]
def pc(a,b):
    global p
    assert p.count(a)==1,a
    p=p.replace(a,b,1)
pc("order   []repCacheKey // insertion order: oldest first","order   []repCacheKey // insertion order: oldest first\n\trootTicket uint64")
pc("sig  repFileSignature\n}","sig  repFileSignature\n\tticket uint64\n}")
pc('''	c.roots[r.ManifestUUID] = repCacheRoot{r, cost, sig}
	c.cost += cost
	c.order = append(c.order, repCacheKey{uuid: r.ManifestUUID, id: [32]byte{1}})
	c.evictLocked()''','''	ticket:=uint64(0)
	id:=[32]byte{1}
	if ma3722On {
		c.rootTicket++
		ticket=c.rootTicket
		binary.LittleEndian.PutUint64(id[:8],ticket)
	}
	c.roots[r.ManifestUUID] = repCacheRoot{r, cost, sig,ticket}
	c.cost += cost
	c.order = append(c.order, repCacheKey{uuid: r.ManifestUUID, id:id})
	c.evictLocked()
	if ma3722On {c.compactRootTickets()}''')
pc('''		delete(c.roots, uuid)
	}
}

func (c *repReadCache) purge()''','''		delete(c.roots, uuid)
		if ma3722On {c.compactRootTickets()}
	}
}

func (c *repReadCache) compactRootTickets() {
	live:=len(c.roots)+len(c.reps)+len(c.derived)
	if len(c.order)<=2*live+256 {return}
	q:=make([]repCacheKey,0,live+64)
	for _,k:=range c.order{
		if k.uuid!=""{
			e,ok:=c.roots[k.uuid]
			if !ok||e.ticket!=binary.LittleEndian.Uint64(k.id[:8]){continue}
		}
		q=append(q,k)
	}
	c.order=q
}

func (c *repReadCache) purge()''')
pc('''	c.reps, c.derived, c.roots, c.order, c.cost = map[[32]byte]repCacheRep{}, map[[32]byte]repCacheDerived{}, map[string]repCacheRoot{}, nil, 0''','''	c.reps, c.derived, c.roots, c.order, c.cost = map[[32]byte]repCacheRep{}, map[[32]byte]repCacheDerived{}, map[string]repCacheRoot{}, nil, 0
	c.rootTicket=0''')
pc('''		k := c.order[0]
		c.order = c.order[1:]''','''		k := c.order[0]
		if ma3722On {c.order[0]=repCacheKey{}}
		c.order = c.order[1:]''')
pc('''			if e, ok := c.roots[k.uuid]; ok {''','''			if e, ok := c.roots[k.uuid]; ok && (!ma3722On||e.ticket==binary.LittleEndian.Uint64(k.id[:8])) {''')
b.write_text(s[:lo]+p+s[hi:])
