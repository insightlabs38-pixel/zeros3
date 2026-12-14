package main

import(
    "fmt"
    "testing"
)

func TestMA3104ExactGraph(t *testing.T){
    g1CDCSpecific(t,"cdcbaseline")
    df49Verify(t)
    oldCap:=graphLogCap
    defer func(){graphLogCap=oldCap;ma3104Adjacent.Store(false)}()
    exact:=0
    for _,shape:=range []string{"same","alternate","unique"}{
        for _,compact:=range []bool{false,true}{
            t.Run(fmt.Sprintf("%s/dedup=%t",shape,compact),func(t *testing.T){
                graphLogCap=oldCap
                ma3104Adjacent.Store(compact)
                s,_:=df48Store(t)
                defer s.Close()
                for i:=0;i<96;i++{
                    _,e:=s.PutObject("b",fmt.Sprintf("k%03d",i),b4Body(i+7,500),"application/octet-stream",nil)
                    mustOK(t,e)
                }
                df49Mark(t,s,true)
                if _,rep:=df49Mark(t,s,true);rep.GraphMark!="delta"{t.Fatal("graph fixture didn't establish reuse",rep.GraphMark)}
                for epoch:=0;epoch<2;epoch++{
                    graphLogCap=8
                    for i:=0;i<28;i++{
                        k:=3
                        if shape=="alternate"{k=3+i%2}
                        if shape=="unique"{k=3+i}
                        key:=fmt.Sprintf("k%03d",k)
                        if i%7==0{mustOK(t,s.DeleteObject("b",key))}
                        _,e:=s.PutObject("b",key,b4Body(1000+epoch*100+i,501+i),"application/octet-stream",nil)
                        mustOK(t,e)
                    }
                    s.mu.RLock()
                    nObj,nHist,over:=len(s.ns.dirtyObj),len(s.ns.dirtyHist),s.ns.dirtyOver
                    s.mu.RUnlock()
                    rr,rep:=df49Mark(t,s,true)
                    expect:="rebuild: namespace log incomplete"
                    if shape=="same"&&compact {expect="delta"}
                    if rep.GraphMark!=expect{t.Fatalf("mark=%q expected=%q",rep.GraphMark,expect)}
                    if expect=="delta"&&(over||nObj!=1||nHist!=1){t.Fatalf("dirty epoch state differs: %d %d %t",nObj,nHist,over)}
                    df49Check(t,s,"after captured adjacent/control epoch",rr)
                    t.Logf("MA3104_EPOCH shape=%s compact=%t epoch=%d obj=%d hist=%d over=%t mark=%q",shape,compact,epoch,nObj,nHist,over,rep.GraphMark)
                    exact++
                }
            })
        }
    }
    t.Logf("MA3104 exact live graph epochs=%d",exact)
}
