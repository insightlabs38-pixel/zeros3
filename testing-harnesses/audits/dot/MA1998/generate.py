from pathlib import Path
import sys
root=Path(sys.argv[1])
p=root/"zeros3.go";s=p.read_text()
a=s.index('// remoteReadIndexes caches parsed read indexes');b=s.index('// readIndex returns',a)
na='''// remoteReadIndexes caches parsed read indexes by stub path and digest (LRU).
// A hit only moves its own node; it never scans or shifts other cache keys.
var remoteReadIndexes remoteReadIndexCache

type remoteReadIndexKey struct{ path, sha string }

type remoteReadIndexNode struct {
 key remoteReadIndexKey
 index *remoteReadIndex
 prev,next *remoteReadIndexNode
}
type remoteReadIndexCache struct {
 sync.Mutex
 root remoteReadIndexNode
 m map[remoteReadIndexKey]*remoteReadIndexNode
 used int64
}
func (c *remoteReadIndexCache) append(n *remoteReadIndexNode) {
 n.prev,n.next=c.root.prev,&c.root
 n.prev.next,c.root.prev=n,n
}
func (c *remoteReadIndexCache) unlink(n *remoteReadIndexNode) {
 n.prev.next,n.next.prev=n.next,n.prev
}
func (c *remoteReadIndexCache) get(k remoteReadIndexKey) *remoteReadIndex {
 c.Lock()
 defer c.Unlock()
 n:=c.m[k]
 if n==nil{return nil}
 if n.next!=&c.root {
  c.unlink(n)
  c.append(n)
 }
 return n.index
}
func (c *remoteReadIndexCache) insert(k remoteReadIndexKey,ri *remoteReadIndex) *remoteReadIndex {
 c.Lock()
 defer c.Unlock()
 if old:=c.m[k];old!=nil{return old.index}
 if c.m==nil{
  c.m=map[remoteReadIndexKey]*remoteReadIndexNode{}
  c.root.prev,c.root.next=&c.root,&c.root
 }
 n:=&remoteReadIndexNode{key:k,index:ri}
 c.m[k]=n
 c.append(n)
 c.used+=ri.bytes
 for c.used>remoteReadIndexCacheBytes&&len(c.m)>1 {
  v:=c.root.next
  c.unlink(v)
  c.used-=v.index.bytes
  delete(c.m,v.key)
 }
 return ri
}

'''
s=s[:a]+na+s[b:]
a=s.index('	c := &remoteReadIndexes',s.index('func (b *remoteBody) readIndex('))
b=s.index('	f, err := os.Open(path)',a)
s=s[:a]+'''	if ri:=remoteReadIndexes.get(k);ri!=nil {
	 return ri
	}
'''+s[b:]
a=s.index('	c.Lock()',s.index('ri, err := parseRemoteReadIndex',a))
b=s.index('\n}',a)
s=s[:a]+'''	return remoteReadIndexes.insert(k,ri)'''+s[b:]
p.write_text(s)
old='''	remoteReadIndexes.Lock()
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()'''
for file,count in [('zeros3_df23_test.go',2),('zeros3_df23_cold_linux_test.go',1)]:
 p=root/file;s=p.read_text();assert s.count(old)==count
 s=s.replace(old,'	resetRemoteReadIndexCacheForTest()')
 if count==2:
  s+='''
func resetRemoteReadIndexCacheForTest(){
 c:= &remoteReadIndexes
 c.Lock()
 defer c.Unlock()
 c.m=nil
 c.root=remoteReadIndexNode{}
 c.used=0
}
'''
 p.write_text(s)
