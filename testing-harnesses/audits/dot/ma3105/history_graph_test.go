package main

import(
    "fmt"
    "runtime"
    "testing"
    "time"
)

func TestMA3105ArchiveGraph(t *testing.T){
    g1CDCSpecific(t,"cdcbaseline")
    df49Verify(t)
    defer ma3105Mode.Store(0)
    exact,hit:=0,uint64(0)
    for _,width:=range []int{128,512}{
        for _,arm:=range []uint32{0,1,2}{
            t.Run(fmt.Sprintf("versions=%d/arm=%d",width,arm),func(t *testing.T){
                ma3105Mode.Store(arm)
                s,_:=df48Store(t)
                defer s.Close()
                put:=func(key string,id int) {
                    _,e:=s.PutObject("b",key,b4Body(id,530+id%40),"application/octet-stream",nil)
                    mustOK(t,e)
                }
                for i:=0;i<width;i++{put("hot",i)}
                for i:=0;i<48;i++{put(fmt.Sprintf("control/%d",i),1000+i)}
                df49Mark(t,s,true)
                if _,r:=df49Mark(t,s,true);r.GraphMark!="delta"{t.Fatal("no baseline delta",r.GraphMark)}
                for ix,changes:=range []int{1,48,3}{
                    for j:=0;j<changes;j++{put("hot",5000+ix*100+j)}
                    if ix==1{
                        keep:=width/2
                        plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
                        mustOK(t,s.ApplyHistoryPrune(&plan))
                    }
                    if ix==2{mustOK(t,s.DeleteObject("b","hot"));put("hot",7000)}
                    ma3105Skipped.Store(0)
                    var before,after runtime.MemStats
                    runtime.ReadMemStats(&before)
                    tm:=time.Now()
                    rr,rep:=df49Mark(t,s,true)
                    elapsed:=time.Since(tm)
                    runtime.ReadMemStats(&after)
                    if rep.GraphMark!="delta"{t.Fatalf("mark %d fell back: %q",ix,rep.GraphMark)}
                    df49Check(t,s,"history delta",rr)
                    n:=ma3105Skipped.Load()
                    if arm==0 && n!=0{t.Fatal("baseline skipped roots")}
                    if arm!=0{hit+=n}
                    t.Logf("MA3105_MARK width=%d arm=%d stage=%d skipped=%d roots=%d ns=%d bytes=%d",width,arm,ix,n,rep.GraphRoots,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc)
                    exact++
                }
            })
        }
    }
    if hit==0{t.Fatal("retained versions never shared an exact prefix")}
    t.Logf("MA3105 exact native history marks=%d skipped-pairs=%d",exact,hit)
}
