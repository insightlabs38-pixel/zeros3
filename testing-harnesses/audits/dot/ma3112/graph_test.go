package main

import(
    "fmt"
    "testing"
)

func TestMA3112ExactSharedEpochs(t *testing.T){
    g1CDCSpecific(t,"cdcbaseline")
    df49Verify(t)
    // These exact public report counts came from the unchanged arm.
    want:=map[int][3]int{128:{257,194,134},512:{1025,770,518}}
    exact:=0
    for _,width:=range []int{128,512}{
        t.Run(fmt.Sprint(width),func(t *testing.T){
            s,_:=df48Store(t)
            defer s.Close()
            put:=func(key string,id int){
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
                    p,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
                    mustOK(t,s.ApplyHistoryPrune(&p))
                }
                if ix==2{mustOK(t,s.DeleteObject("b","hot"));put("hot",7000)}
                rr,r:=df49Mark(t,s,true)
                if r.GraphMark!="delta"||r.GraphRoots!=want[width][ix]{
                    t.Fatalf("report changed width=%d stage=%d mode=%q roots=%d",width,ix,r.GraphMark,r.GraphRoots)
                }
                df49Check(t,s,"checked shared-prefix delta",rr)
                exact++
            }
        })
    }
    t.Logf("MA3112 exact history marks and unchanged report roots=%d",exact)
}
