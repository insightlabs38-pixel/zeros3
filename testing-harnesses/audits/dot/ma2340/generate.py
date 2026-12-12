from pathlib import Path
import sys
d=Path(sys.argv[1]); p=d/'zeros3.go'; s=p.read_text()
a=s.index('type remoteReadIndex struct {'); z=s.index('// spanReadable reports',a)
q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('type remoteReadIndex struct {','''type remoteReadIndex struct {
 // The directory is immutable to readers. These fields are owned by the cache lock.
 lruPrev,lruNext *remoteReadIndex
 lruKey remoteReadIndexKey''')
repl('''var remoteReadIndexes = struct {
	sync.Mutex
	m     map[remoteReadIndexKey]*remoteReadIndex
	order []remoteReadIndexKey // least recently used first
	used  int64
}{m: map[remoteReadIndexKey]*remoteReadIndex{}}''','''type remoteReadIndexCacheState struct {
 sync.Mutex
 m map[remoteReadIndexKey]*remoteReadIndex
 head,tail *remoteReadIndex
 used int64
}

var remoteReadIndexes = remoteReadIndexCacheState{m: map[remoteReadIndexKey]*remoteReadIndex{}}

// linkRecent and unlink are called under the cache lock.
func (c *remoteReadIndexCacheState) linkRecent(r *remoteReadIndex) {
 r.lruPrev,r.lruNext=c.tail,nil
 if c.tail!=nil{c.tail.lruNext=r}else{c.head=r}
 c.tail=r
}
func (c *remoteReadIndexCacheState) unlink(r *remoteReadIndex) {
 if r.lruPrev!=nil{r.lruPrev.lruNext=r.lruNext}else{c.head=r.lruNext}
 if r.lruNext!=nil{r.lruNext.lruPrev=r.lruPrev}else{c.tail=r.lruPrev}
 r.lruPrev,r.lruNext=nil,nil
}
''')
repl('''		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}''','''  if c.tail!=ri {
    c.unlink(ri)
    c.linkRecent(ri)
  }''')
repl('''	c.m[k], c.order, c.used = ri, append(c.order, k), c.used+ri.bytes
	for c.used > remoteReadIndexCacheBytes && len(c.order) > 1 {
		v := c.order[0]
		c.order = c.order[1:]
		c.used -= c.m[v].bytes
		delete(c.m, v)
	}''',''' ri.lruKey=k
 c.m[k],c.used=ri,c.used+ri.bytes
 c.linkRecent(ri)
 for c.used>remoteReadIndexCacheBytes&&len(c.m)>1{
  victim:=c.head
  c.unlink(victim)
  c.used-=victim.bytes
  delete(c.m,victim.lruKey)
 }''')
p.write_text(s[:a]+q+s[z:])
for file,n in (('zeros3_df23_test.go',2),('zeros3_df23_cold_linux_test.go',1)):
 p=d/file; s=p.read_text()
 old='remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0'
 assert s.count(old)==n
 p.write_text(s.replace(old,'remoteReadIndexes.m, remoteReadIndexes.head, remoteReadIndexes.tail, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, nil, 0'))
