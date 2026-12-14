from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
p=s.index("func (t *nsTable) page(i int) ([]byte, error) {")
q=s.index("\n// readPage reads",p)
old=s[p:q]
assert old.count("g.cache.get(ck)") == 1
trial="""
type ma3079Fill struct {
    done chan struct{}
    data []byte
}
type ma3079Control struct {
    cache *nsPageCache
    mode int
    delay time.Duration
    fail atomic.Bool
    reads atomic.Int64
    stripes [64]sync.Mutex
    mu sync.Mutex
    in map[nsPageKey]*ma3079Fill
}
var ma3079Probe atomic.Pointer[ma3079Control]
func ma3079Stripe(k nsPageKey) uint64 {
    h:=k.gen*0x9e3779b97f4a7c15+uint64(k.page)*0xff51afd7ed558ccd
    if k.hist{h^=0xc4ceb9fe1a85ec53}
    h=(h^(h>>30))*0xbf58476d1ce4e5b9
    return (h^(h>>27))>>58
}

func (t *nsTable) page(i int) ([]byte,error) {
    g:=t.g
    k:=nsPageKey{g.id,uint32(i),t.hist}
    if b:=g.cache.get(k);b!=nil{return b,nil}
    trial:=ma3079Probe.Load()
    if trial!=nil&&trial.cache!=g.cache{trial=nil}
    try:=func()([]byte,error){
        if trial!=nil {
            trial.reads.Add(1)
            if trial.delay!=0 {time.Sleep(trial.delay)}
            if trial.fail.CompareAndSwap(true,false){return nil,errors.New("audit injected first fill failure")}
        }
        data,err:=t.readPage(i,nil)
        if err!=nil{return nil,err}
        g.reads.Add(1)
        g.cache.put(k,data)
        return data,nil
    }
    if trial==nil || trial.mode<2 || int64(t.dir.Len[i])>g.cache.limit{return try()}
    if trial.mode==2 {
        mu:=&trial.stripes[ma3079Stripe(k)];mu.Lock();defer mu.Unlock()
        if b:=g.cache.get(k);b!=nil{return b,nil}
        return try()
    }
    trial.mu.Lock()
    if p:=trial.in[k];p!=nil{
        trial.mu.Unlock()
        <-p.done
        if p.data!=nil{return p.data,nil}
        return try()
    }
    if len(trial.in)>=64{trial.mu.Unlock();return try()}
    if b:=g.cache.get(k);b!=nil{trial.mu.Unlock();return b,nil}
    if trial.in==nil{trial.in=make(map[nsPageKey]*ma3079Fill)}
    p:=&ma3079Fill{done:make(chan struct{})}
    trial.in[k]=p
    trial.mu.Unlock()
    data,err:=try()
    trial.mu.Lock()
    p.data=data
    delete(trial.in,k)
    close(p.done)
    trial.mu.Unlock()
    return data,err
}
"""
Path(sys.argv[2]).write_text(s[:p]+trial+s[q:])
