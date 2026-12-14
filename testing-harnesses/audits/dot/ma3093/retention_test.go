package retention

import (
    "fmt"
    "runtime"
    "testing"
    "weak"
)

type queued struct{
    requestID int
    payload []byte
}
type witness struct {
    seen []weak.Pointer[queued]
    remaining []*queued
}

//go:noinline
func fixture(n,m int,shape string) witness{
    batch:=make([]*queued,n+m)
    watch:=make([]weak.Pointer[queued],n)
    for i:=range batch{
        q:=&queued{i,make([]byte,64<<10)}
        q.payload[0],q.payload[len(q.payload)-1]=byte(i),byte(i>>8)
        batch[i]=q
        if i<n{watch[i]=weak.Make(q)}
    }
    prefix,tail:=batch[:n:n],batch[n:]
    switch shape{
    case "stock":
    case "clear": clear(prefix)
    case "reallocated":tail=append(tail,&queued{requestID:-1})
    default:panic("unknown witness")
    }
    return witness{watch,tail}
}

func TestMA3093HiddenPrefix(t *testing.T){
    for _,n:=range []int{1,16,255}{
        for _,m:=range []int{1,17,160}{
           for _,v:=range []string{"stock","clear","reallocated"}{
             t.Run(fmt.Sprintf("%d/%d/%s",n,m,v),func(t *testing.T){
                w:=fixture(n,m,v)
                runtime.GC();runtime.GC()
                held:=0
                for _,p:=range w.seen {
                    if q:=p.Value();q!=nil{
                       if len(q.payload)!=64<<10||q.payload[0]!=byte(q.requestID){
                          t.Fatal("retained descriptor payload changed")
                       }
                       held++
                    }
                }
                for i:=0;i<m;i++{
                    if w.remaining[i]==nil||w.remaining[i].requestID!=n+i{t.Fatal("queue tail changed",i)}
                }
                runtime.KeepAlive(w.remaining)
                want:=0;if v=="stock"{want=n}
                if held!=want{t.Fatalf("%s retained %d of %d, want %d",v,held,n,want)}
                t.Logf("MA3093_CASE prefix=%d tail=%d shape=%s held=%d charged=%d",n,m,v,held,held*(64<<10))
             })
           }
        }
    }
    t.Log("MA3093 exact queue-tail retention controls=27")
}
