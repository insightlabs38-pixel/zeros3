from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
s=s.replace('"testing"','"testing"\n "sync"',1).replace('TestMA4528RealRootReplacement','TestMA4530ConcurrentRootReplacement')
i=s.index('const count = 252')
j=s.index('v, e := s.Verify(true)',i)
s=s[:i]+'''const workers=4
    const reads=80
    start:=make(chan struct{})
    errs:=make(chan error,workers*reads)
    var wg sync.WaitGroup
    before:=s.rep.rangeReads.Load()
    ok4528(t,s.publishRepRoot(roots[0]))
    for w:=0;w<workers;w++{
        wg.Add(1)
        go func(w int){
            defer wg.Done();<-start
            for i:=0;i<reads;i++{
                a:=(w*26221+i*1097)%(len(raw)-127)
                res,p,e:=c.signAndDo(t.Context(),http.MethodGet,u,nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",a,a+127)})
                if e==nil&&(res.StatusCode!=206||!bytes.Equal(raw[a:a+128],p)){
                    e=fmt.Errorf("signed reader %d phase %d differs",w,i)
                }
                if e!=nil{errs<-e}
            }
        }(w)
    }
    close(start)
    for j:=0;j<96;j++{ok4528(t,s.publishRepRoot(roots[j&1]))}
    wg.Wait();close(errs)
    for e:=range errs{ok4528(t,e)}
    now:=s.rep.rangeReads.Load()-before
    cache.mu.Lock();q:=len(cache.order);r:=len(cache.roots);charge:=cache.cost;stale:=cache.staleRootOrder;cache.mu.Unlock()
    if q>132||r>1||charge>cache.max||stale<0||stale>q{t.Fatal("concurrent bounded state",q,r,charge,stale)}
    t.Logf("MA4530 signed_exact=%d native=%d publications=96 queued=%d stale=%d charged=%d",workers*reads,now,q,stale,charge)
    '''+s[j:]
s="\n".join(line for line in s.split("\n") if 't.Logf("MA4528 published=' not in line)
b.write_text(s)
