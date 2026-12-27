import pathlib,difflib
base=pathlib.Path('/tmp/zs-base215/zeros3.go').read_text()
p=pathlib.Path(__file__).parent
a=base.index('// remoteReadIndexes caches parsed read indexes')
b=base.index('// spanReadable reports',a)
stock=base[a:b]
new=stock.replace('m     map[remoteReadIndexKey]*remoteReadIndex\n\torder []remoteReadIndexKey // least recently used first','m     map[remoteReadIndexKey]*list.Element\n\torder list.List // least recently used first').replace('}{m: map[remoteReadIndexKey]*remoteReadIndex{}}','}{m: map[remoteReadIndexKey]*list.Element{}}')
new=new.replace('type remoteReadIndexKey struct{ path, sha string }','type remoteReadIndexKey struct{ path, sha string }\n\ntype remoteReadIndexCacheEntry struct {\n key remoteReadIndexKey\n index *remoteReadIndex\n}')
old='''if ri := c.m[k]; ri != nil {
		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}
		c.Unlock()
		return ri
	}'''
rep='''if el := c.m[k]; el != nil {
        c.order.MoveToBack(el)
        ri := el.Value.(remoteReadIndexCacheEntry).index
        c.Unlock()
        return ri
    }'''
assert new.count(old)==1;new=new.replace(old,rep)
old='''if old := c.m[k]; old != nil {
		return old
	}
	c.m[k], c.order, c.used = ri, append(c.order, k), c.used+ri.bytes
	for c.used > remoteReadIndexCacheBytes && len(c.order) > 1 {
		v := c.order[0]
		c.order = c.order[1:]
		c.used -= c.m[v].bytes
		delete(c.m, v)
	}'''
rep='''if old := c.m[k]; old != nil {
        return old.Value.(remoteReadIndexCacheEntry).index
    }
    c.m[k] = c.order.PushBack(remoteReadIndexCacheEntry{k, ri})
    c.used += ri.bytes
    for c.used > remoteReadIndexCacheBytes && c.order.Len() > 1 {
        el := c.order.Front()
        v := el.Value.(remoteReadIndexCacheEntry)
        c.used -= v.index.bytes
        delete(c.m, v.key)
        c.order.Remove(el)
    }'''
assert new.count(old)==1;new=new.replace(old,rep)
assert 'slices.Index(c.order' not in new
out=base[:a]+new+base[b:]
# The patch is regenerated after gofmt by the source command.
(p/'working.go').write_text(out)
stock=stock.replace('remoteReadIndexes','stockReadIndexes2058').replace('type remoteReadIndexKey struct{ path, sha string }\n','').replace('func (b *remoteBody) readIndex(', 'func (b *remoteBody) readIndexStock2058(')
(p/'stock-oracle.txt').write_text(stock)
ref=pathlib.Path('/tmp/zs-resume/studies/2044/regression_test.go').read_text()
ref=ref.replace('"fmt"','"fmt"\n "log"')
start=ref.index('type lruNode2044 struct')
end=ref.index('func cpu2044()')
helpers='''type lru2044 struct{}
func (c *lru2044) read(b *remoteBody,path string)*remoteReadIndex{return b.readIndex(path)}
func (c *lru2044) snapshot()([]remoteReadIndexKey,int64){
 c2:=&remoteReadIndexes;c2.Lock();defer c2.Unlock()
 var a []remoteReadIndexKey
 for el:=c2.order.Front();el!=nil;el=el.Next(){a=append(a,el.Value.(remoteReadIndexCacheEntry).key)}
 return a,c2.used
}
func nativeReset2058(){
 c:=&remoteReadIndexes;c.Lock();defer c.Unlock()
 c.m=map[remoteReadIndexKey]*list.Element{};c.order.Init();c.used=0
}
func stockReset2044(){
 c:=&stockReadIndexes2058;c.Lock();defer c.Unlock()
 c.m=map[remoteReadIndexKey]*remoteReadIndex{};c.order=nil;c.used=0
}
func stockSnapshot2044()([]remoteReadIndexKey,int64){
 c:=&stockReadIndexes2058;c.Lock();defer c.Unlock();return slices.Clone(c.order),c.used
}
'''
ref=ref[:start]+stock+helpers+ref[end:]
ref=ref.replace('TestBacklogActualRemoteIndexLRU2044','TestBacklogNativeRemoteIndexLRU2058')
ref=ref.replace('x.b.readIndex(x.path)','x.b.readIndexStock2058(x.path)').replace('bad.readIndex(evict[0].path)','bad.readIndexStock2058(evict[0].path)')
ref=ref.replace('&lru2044{m: map[remoteReadIndexKey]*list.Element{}}','&lru2044{}')
ref=ref.replace('defer stockReset2044()','defer stockReset2044();defer nativeReset2058()')
ref=ref.replace('stockReset2044()\n\tc :=','stockReset2044();nativeReset2058()\n\tc :=')
ref=ref.replace('stockReset2044()\n\t\t\t\t\tc :=','stockReset2044();nativeReset2058()\n\t\t\t\t\tc :=')
anchor='''for _, x := range v {
						if arm == 0 {'''
assert ref.count(anchor)==1
ref=ref.replace(anchor,'''runtime.GC()
                    var fillA,fillB runtime.MemStats
                    runtime.ReadMemStats(&fillA)
                    fillCPU,fillWall:=cpu2044(),time.Now()
                    for _, x := range v {
						if arm == 0 {''')
anchor='''for _, shape := range []string{"tail", "rotating"} {'''
assert ref.count(anchor)==1
ref=ref.replace(anchor,'''runtime.ReadMemStats(&fillB)
                    t.Logf("cold fill stubs=%d pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d",n,pair,arm,cpu2044()-fillCPU,time.Since(fillWall).Nanoseconds(),fillB.TotalAlloc-fillA.TotalAlloc,fillB.Mallocs-fillA.Mallocs)
                    for _, shape := range []string{"tail", "rotating"} {''')
anchor='''stockReset2044()
	for _, n := range []int{16, 512, 4096} {'''
assert ref.count(anchor)==1
ref=ref.replace(anchor,'''stockReset2044();nativeReset2058()
    // Exact duplicate cold misses and racing verified hits, on owned local stubs.
    var wg sync.WaitGroup
    start:=make(chan struct{});got:=make([]*remoteReadIndex,16)
    for i:=range got{wg.Add(1);go func(i int){defer wg.Done();<-start;got[i]=evict[0].b.readIndex(evict[0].path)}(i)}
    close(start);wg.Wait()
    for _,p:=range got{if p==nil||p!=got[0]{t.Fatal("duplicate cold misses diverged")}}
    keys,charge:=(&lru2044{}).snapshot()
    if len(keys)!=1||charge!=got[0].bytes{t.Fatal("duplicate cold charge")}
    start=make(chan struct{})
    for i:=range 8{wg.Add(1);go func(i int){defer wg.Done();<-start;for j:=range 128{
      x:=evict[(i*37+j*13)%64];if p:=x.b.readIndex(x.path);!equal(p,got[0]){t.Error("concurrent verified hit mismatch");return}
    }}(i)}
    close(start);wg.Wait()
    keys,charge=(&lru2044{}).snapshot()
    seen:=map[remoteReadIndexKey]bool{}
    for _,k:=range keys{if seen[k]{t.Fatal("duplicate list node")};seen[k]=true}
    if charge!=int64(len(keys))*got[0].bytes{t.Fatal("concurrent charge")}
	for _, n := range []int{16, 512, 4096} {''')
(p/'regression_test.go').write_text(ref)
