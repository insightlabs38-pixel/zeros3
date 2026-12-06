#!/usr/bin/env python3
"""Two exact recency candidates; no changes to stub authentication or contents."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
assert mode in ("tail","list")
a=s.index("// remoteReadIndexes caches");b=s.index("// spanReadable reports",a)
x=s[a:b]
old='''		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}'''
assert x.count(old)==1
if mode=="tail":
 x=x.replace(old,'''        if len(c.order)>0 && c.order[len(c.order)-1]!=k {
            if i:=slices.Index(c.order,k);i>=0 {
                c.order=append(slices.Delete(c.order,i,i+1),k)
            }
        }''')
else:
 a0=x.index("var remoteReadIndexes")
 b0=x.index("// readIndex returns",a0)
 x=x[:a0]+'''type remoteReadIndexKey struct{path,sha string}

// Cache links live in private nodes rather than in the returned immutable
// index; a range read retaining an evicted index cannot retain its neighbors.
type remoteIndexNode149 struct {
    key remoteReadIndexKey
    index *remoteReadIndex
    older,newer *remoteIndexNode149
}
type remoteIndexCache149 struct {
    sync.Mutex
    m map[remoteReadIndexKey]*remoteIndexNode149
    oldest,newest *remoteIndexNode149
    used int64
}
var remoteReadIndexes=remoteIndexCache149{m:map[remoteReadIndexKey]*remoteIndexNode149{}}

func (c *remoteIndexCache149) unlink(n *remoteIndexNode149) {
    if n.older==nil {c.oldest=n.newer} else {n.older.newer=n.newer}
    if n.newer==nil {c.newest=n.older} else {n.newer.older=n.older}
    n.older,n.newer=nil,nil
}
func (c *remoteIndexCache149) recent(n *remoteIndexNode149) {
    n.older=c.newest
    if c.newest==nil {c.oldest=n} else {c.newest.newer=n}
    c.newest=n
}
func (c *remoteIndexCache149) getLocked(k remoteReadIndexKey) *remoteReadIndex {
    n:=c.m[k]
    if n==nil {return nil}
    if n!=c.newest {c.unlink(n);c.recent(n)}
    return n.index
}

'''+x[b0:]
 x=x.replace("""	if ri := c.m[k]; ri != nil {
"""+old,"""	if ri:=c.getLocked(k);ri!=nil {""",1)
 a0=x.index("if old := c.m[k];");b0=x.index("return ri",a0)
 x=x[:a0]+'''if old:=c.m[k];old!=nil {
        return old.index // a concurrent loser of a load does not promote the winner
    }
    n:=&remoteIndexNode149{key:k,index:ri}
    c.m[k],c.used=n,c.used+ri.bytes
    c.recent(n)
    for c.used>remoteReadIndexCacheBytes && c.oldest!=c.newest {
        victim:=c.oldest
        c.unlink(victim)
        delete(c.m,victim.key)
        c.used-=victim.index.bytes
    }
    '''+x[b0:]
s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
