from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *remoteBody) readIndex(');b=s.index('// spanReadable',a);v=s[a:b]
v=v.replace('func (b *remoteBody) readIndex(path string) *remoteReadIndex {','func (b *remoteBody) ma1997ReadIndex(path string,c *ma1997IndexCache) *remoteReadIndex {',1)
start=v.index('	c := &remoteReadIndexes');end=v.index('	f, err := os.Open(path)',start)
v=v[:start]+''' if cached:=c.get(k);cached!=nil{return cached}
'''+v[end:]
start=v.index('	c.Lock()',v.index('ri, err := parseRemoteReadIndex'))
v=v[:start]+''' return c.insert(k,ri)
}

'''
v+='''
type ma1997ParsedNode struct {
 key remoteReadIndexKey
 value *remoteReadIndex
 prev,next *ma1997ParsedNode
}
type ma1997IndexCache struct {
 sync.Mutex
 root ma1997ParsedNode
 used int64
 nodes map[remoteReadIndexKey]*ma1997ParsedNode
}
func (c *ma1997IndexCache) unlink(n *ma1997ParsedNode){
 n.prev.next,n.next.prev=n.next,n.prev
}
func (c *ma1997IndexCache) append(n *ma1997ParsedNode){
 n.prev,n.next=c.root.prev,&c.root
 n.prev.next,c.root.prev=n,n
}
func (c *ma1997IndexCache) get(k remoteReadIndexKey)*remoteReadIndex{
 c.Lock();defer c.Unlock()
 n:=c.nodes[k]
 if n==nil{return nil}
 if n.next!=&c.root{c.unlink(n);c.append(n)}
 return n.value
}
func (c *ma1997IndexCache) insert(k remoteReadIndexKey,ri *remoteReadIndex)*remoteReadIndex{
 c.Lock();defer c.Unlock()
 if c.nodes==nil{c.nodes=map[remoteReadIndexKey]*ma1997ParsedNode{};c.root.prev,c.root.next=&c.root,&c.root}
 if old:=c.nodes[k];old!=nil{return old.value}
 n:=&ma1997ParsedNode{key:k,value:ri}
 c.nodes[k]=n;c.append(n);c.used+=ri.bytes
 for c.used>remoteReadIndexCacheBytes&&len(c.nodes)>1{
  v:=c.root.next
  c.unlink(v)
  delete(c.nodes,v.key)
  c.used-=v.value.bytes
 }
 return ri
}
'''
p.write_text(s[:b]+v+s[b:])
