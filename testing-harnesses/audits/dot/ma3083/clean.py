from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1])
b=p.read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=Path(sys.argv[2]).read_text()
# The input is the deterministic unstamped MA3075 candidate, not its stamped patch.
assert "capture.open(from)" in s and "ma3069" not in s
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
a="// readPage reads page i into buf (reallocated when short) and verifies its CRC"
once(a,"""// firstListPage shares only a checked first-page fill. All other iterator
// fills keep the ordinary page path. The caller pins this generation.
func (t *nsTable) firstListPage(i int) ([]byte,error) {
    g:=t.g
    c:=g.cache
    if int64(t.dir.Len[i])>c.limit {return t.page(i)}
    k:=nsPageKey{g.id,uint32(i),t.hist}
    data,f,leader:=c.beginFill(k)
    if data!=nil{return data,nil}
    if f==nil{return t.page(i)}
    if !leader {
        <-f.done
        if f.data!=nil{return f.data,nil}
        // A failed fill is not shared: the caller still gets its own read.
        return t.page(i)
    }
    // Do not strand waiters even if a reader panics.
    var verified []byte
    defer func(){c.finishFill(k,f,verified)}()
    data,err:=t.readPage(i,nil)
    if err!=nil{return nil,err}
    g.reads.Add(1)
    c.put(k,data)
    verified=data
    return data,nil
}

"""+a)
once("""func (t *nsTable) iter(from string) *nsTableIter {
	it := &nsTableIter{t: t}""","""func (t *nsTable) iter(from string) *nsTableIter { return t.iterFirst(from,false) }

func (t *nsTable) iterFirst(from string,share bool) *nsTableIter {
	it := &nsTableIter{t: t}""")
once("""it.pg = t.pageFor(from)
	if !it.load() {""","""it.pg = t.pageFor(from)
	if !it.loadPage(share) {""")
once("""func (it *nsTableIter) load() bool {
	b, err := it.t.page(it.pg)""","""func (it *nsTableIter) load() bool { return it.loadPage(false) }

func (it *nsTableIter) loadPage(share bool) bool {
    var b []byte
    var err error
    if share {b,err=it.t.firstListPage(it.pg)} else {b,err=it.t.page(it.pg)}""")
a="""func newNSView[V any](t *nsTable, from string, dead func(V) bool, dec func([]byte) (V, error), layers ...[][]nsKV[V]) *nsView[V] {
	v := &nsView[V]{base: t.iter(from), dead: dead, dec: dec}"""
b="""func newNSView[V any](t *nsTable, from string, dead func(V) bool, dec func([]byte) (V, error), layers ...[][]nsKV[V]) *nsView[V] {
    return newNSViewAt(t.iter(from),from,dead,dec,layers...)
}

func newNSViewAt[V any](base *nsTableIter, from string, dead func(V) bool, dec func([]byte) (V,error), layers ...[][]nsKV[V]) *nsView[V] {
	v := &nsView[V]{base: base, dead: dead, dec: dec}"""
once(a,b)
once("""type nsPageShard struct {
""","""type nsPageFill struct {
    done chan struct{}
    data []byte
}
type nsPageShard struct {
    filling map[nsPageKey]*nsPageFill
""")
a="func (c *nsPageCache) put(k nsPageKey, data []byte) {"
once(a,"""// Each shard admits at most four active fills. A full shard simply
// falls back to the existing independent checked-read path.
func (c *nsPageCache) beginFill(k nsPageKey) ([]byte,*nsPageFill,bool) {
    sh:=c.shard(k)
    sh.mu.Lock()
    defer sh.mu.Unlock()
    if el:=sh.m[k];el!=nil{
        sh.lru.MoveToFront(el)
        return el.Value.(*nsCacheEntry).data,nil,false
    }
    if f:=sh.filling[k];f!=nil{return nil,f,false}
    if len(sh.filling)>=4{return nil,nil,false}
    if sh.filling==nil{sh.filling=make(map[nsPageKey]*nsPageFill)}
    f:=&nsPageFill{done:make(chan struct{})}
    sh.filling[k]=f
    return nil,f,true
}

func (c *nsPageCache) finishFill(k nsPageKey,f *nsPageFill,data []byte) {
    sh:=c.shard(k)
    sh.mu.Lock()
    f.data=data
    delete(sh.filling,k)
    close(f.done)
    sh.mu.Unlock()
}

"""+a)
a="func (c *nsObjectRead) open(lo string) (*nsView[*objectEntry], func()) {"
once(a,"""func (c *nsObjectRead) open(lo string) (*nsView[*objectEntry],func()) {return c.openFirst(lo,false)}
func (c *nsObjectRead) openFirst(lo string, share bool) (*nsView[*objectEntry], func()) {""")
once("return newNSView(c.table, lo, nsObjDead, decode, c.layers[:c.n]...), release",
     "return newNSViewAt(c.table.iterFirst(lo,share), lo, nsObjDead, decode, c.layers[:c.n]...), release")
once("capture.open(from)", "capture.openFirst(from,true)")
Path(sys.argv[3]).write_text(s)
