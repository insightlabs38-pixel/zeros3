from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type remoteReadIndex struct {');z=s.index('// spanReadable reports',a)
q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('type remoteReadIndex struct {','''type remoteReadIndex struct {
 ma2331Prev,ma2331Next *remoteReadIndex
 ma2331Key remoteReadIndexKey''')
repl('var remoteReadIndexes = struct {','''var ma2331Ordering atomic.Uint32
type ma2331ReadIndexCache struct {
 head,tail *remoteReadIndex''')
repl('}{m: map[remoteReadIndexKey]*remoteReadIndex{}}','''}
var remoteReadIndexes = ma2331ReadIndexCache{m: map[remoteReadIndexKey]*remoteReadIndex{}}

func (c *ma2331ReadIndexCache) addTail(r *remoteReadIndex) {
 r.ma2331Prev,r.ma2331Next=c.tail,nil
 if c.tail!=nil{c.tail.ma2331Next=r}else{c.head=r}
 c.tail=r
}
func (c *ma2331ReadIndexCache) unlink(r *remoteReadIndex){
 if r.ma2331Prev!=nil{r.ma2331Prev.ma2331Next=r.ma2331Next}else{c.head=r.ma2331Next}
 if r.ma2331Next!=nil{r.ma2331Next.ma2331Prev=r.ma2331Prev}else{c.tail=r.ma2331Prev}
 r.ma2331Next,r.ma2331Prev=nil,nil
}
func (c *ma2331ReadIndexCache) recent(k remoteReadIndexKey,r *remoteReadIndex,m uint32) {
 if m==3{
  if c.tail!=r{c.unlink(r);c.addTail(r)}
  return
 }
 if m==1 && len(c.order)>0 && c.order[len(c.order)-1]==k{return}
 if i:=slices.Index(c.order,k);i>=0{
  c.order=append(slices.Delete(c.order,i,i+1),k)
 }
}
func (c *ma2331ReadIndexCache) insert(k remoteReadIndexKey,r *remoteReadIndex,m uint32){
 c.m[k],c.used=r,c.used+r.bytes
 if m==3{
  r.ma2331Key=k
  c.addTail(r)
 }else{
  c.order=append(c.order,k)
 }
 for c.used>remoteReadIndexCacheBytes&&len(c.m)>1{
  var v remoteReadIndexKey
  if m==3{
   head:=c.head;v=head.ma2331Key;c.unlink(head)
  }else{
   v=c.order[0];c.order=c.order[1:]
  }
  c.used-=c.m[v].bytes
  delete(c.m,v)
 }
}
''')
repl('''	if ri := c.m[k]; ri != nil {
		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}''','''	mode:=ma2331Ordering.Load()
	if ri := c.m[k]; ri != nil {
		c.recent(k,ri,mode)''')
x=q.index('\tc.m[k], c.order, c.used = ri,')
y=q.index('\n\treturn ri',x)
q=q[:x]+ '\tc.insert(k,ri,mode)' +q[y:]
p.write_text(s[:a]+q+s[z:])
