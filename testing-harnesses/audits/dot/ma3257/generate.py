from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def swap(old,new,n=1):
    global s
    assert s.count(old)==n,(old,s.count(old))
    s=s.replace(old,new)
swap("\t_                               [64]byte","\tbgHits, bgMisses                atomic.Int64\n\t_                               [64]byte")
key="// repeat records a sighting of sum at the door"
i=s.index(key)
s=s[:i]+'''// Laboratory modes: bit 0 isolates feedback; bit 1 avoids marking CLOCK recency.
var ma3257Mode atomic.Uint32

func(c *chunkCache) ma3257Background(sum *[32]byte)([]byte,bool){
    mode:=ma3257Mode.Load()
    if mode==0{return c.get(sum)}
    if !c.enabled(){return nil,false}
    sh:=c.shard(sum)
    sh.mu.RLock()
    var e *clockEntry[[]byte]
    if mode&2!=0{e=sh.m[*sum]}else{e=sh.getLocked(*sum)}
    sh.mu.RUnlock()
    if e!=nil && e.expired(){
        sh.mu.Lock()
        if cur:=sh.m[*sum];cur==e{sh.removeLocked(e)}
        sh.mu.Unlock()
        sh.revalidations.Add(1)
        e=nil
    }
    if e==nil{
        if mode&1!=0{sh.bgMisses.Add(1)}else if sh.misses.Add(1)+sh.hits.Load()>=sh.snapLooks.Load()+chunkAdaptEvery{sh.adapt()}
        return nil,false
    }
    if mode&1!=0{sh.bgHits.Add(1)}else if sh.hits.Add(1)+sh.misses.Load()>=sh.snapLooks.Load()+chunkAdaptEvery{sh.adapt()}
    return e.val,true
}

'''+s[i:]
i=s.index("func (c *chunkCache) stats()")
j=s.index("// chunkCacheBytes",i)
bit=s[i:j]
for k in ("Hits","Misses"):
    q=f"st.{k} += sh.{k.lower()}.Load()"
    assert bit.count(q)==1
    bit=bit.replace(q,q+f" + sh.bg{k}.Load()")
s=s[:i]+bit+s[j:]
swap("r.admit = r.admit && !bg","r.admit = r.admit && !bg\n        r.ma3257Background=bg")
swap("admit bool        // this request may add chunks to the cache","admit bool        // this request may add chunks to the cache\n    ma3257Background bool")
swap("m.cc.get(&sum)","m.ma3257Cache(&sum)",2)
swap("c.cc.get(&p.SHA)","c.ma3257Cache(&p.SHA)",3)
s+='''
func(m *manifestReader) ma3257Cache(sum *[32]byte)([]byte,bool){
 if m.ma3257Background{return m.cc.ma3257Background(sum)}
 return m.cc.get(sum)
}

func(c *authCtx) ma3257Cache(sum *[32]byte)([]byte,bool){
 if c.probeOnly{return c.cc.ma3257Background(sum)}
 return c.cc.get(sum)
}
'''
b.write_text(s)
