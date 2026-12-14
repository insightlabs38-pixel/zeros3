from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
needle="type remoteStore struct {"
assert s.count(needle)==1
s=s.replace(needle,needle+"""
    hedgeShareMu sync.Mutex
    hedgeShare map[ma3263HedgeKey]*ma3263HedgeFlight
""",1)
i=s.index("\tn := end - at",s.index("func (r *remoteStore) hedge("))
j=s.index("\n// hedgeDelay",i)
existing=s[i:j]
lead='''
    if !ma3263Share.Load() || len(pend)>5 {
        return r.ma3263FireHedge(key,size,at,end,ready)
    }
    k:=ma3263HedgeKey{object:key,size:size,at:at,end:end}
    copy(k.owner[:],pend)
    r.hedgeShareMu.Lock()
    if f:=r.hedgeShare[k];f!=nil{
        ma3263Joined.Add(1)
        r.hedgeShareMu.Unlock()
        select{
        case <-ready:
            return nil,0
        case <-f.done:
            return f.buf,f.at
        }
    }
    // The same slot bound also limits distinct registered flights.
    if len(r.hedgeShare)>=max(1,remoteDemandSlots){
        r.hedgeShareMu.Unlock()
        return nil,0
    }
    f:=&ma3263HedgeFlight{done:make(chan struct{})}
    if r.hedgeShare==nil{r.hedgeShare=make(map[ma3263HedgeKey]*ma3263HedgeFlight)}
    r.hedgeShare[k]=f
    r.hedgeShareMu.Unlock()
    f.buf,f.at=r.ma3263FireHedge(key,size,at,end,ready)
    r.hedgeShareMu.Lock()
    delete(r.hedgeShare,k)
    close(f.done)
    r.hedgeShareMu.Unlock()
    return f.buf,f.at
}

var ma3263Share atomic.Bool
var ma3263Joined atomic.Int64

type ma3263HedgeKey struct{
    object string
    size,at,end int64
    owner [5]*remotePage
}
type ma3263HedgeFlight struct{
    done chan struct{}
    buf []byte // read-only after done; never cached
    at int64
}

func(r *remoteStore) ma3263FireHedge(key string,size,at,end int64,ready <-chan struct{})([]byte,int64){
'''
b.write_text(s[:i]+lead+existing+s[j:])
