package main

import (
    "fmt"
    "reflect"
    "runtime"
    "slices"
    "testing"
    "time"
)
func TestMA3330NearSortedFallback(t *testing.T){
    for _,n:=range []int{8,64,180000}{
        data:=make([]historyVersionEntry,n)
        for i:=range data{data[i].seq=uint64(i+1)}
        for _,shape:=range []string{"sorted","first inversion","last inversion","all protected"}{
            in:=make([]*historyVersionEntry,n)
            keep:=new(5)
            for i:=range data{in[i]=&data[i]}
            switch shape{
            case "first inversion":in[0],in[1]=in[1],in[0]
            case "last inversion":in[n-1],in[n-2]=in[n-2],in[n-1]
            case "all protected":keep=new(n)
            }
            before:=slices.Clone(in)
            want:=selectPruneVersions(in,keep,nil)
            for r:=range 3{
                for arm:=range int32(4){
                    runtime.GC()
                    var a,b runtime.MemStats
                    runtime.ReadMemStats(&a)
                    t0:=time.Now()
                    got:=ma3330Select(in,keep,nil,arm)
                    ns:=time.Since(t0).Nanoseconds()
                    runtime.ReadMemStats(&b)
                    if !slices.Equal(want,got)||!slices.Equal(in,before)||(want==nil)!=(got==nil){
                        t.Fatal("selection order differs",n,shape,arm)
                    }
                    t.Logf("MA3330 sample n=%d shape=%q round=%d arm=%d ns=%d allocation=%d",n,shape,r,arm,ns,b.TotalAlloc-a.TotalAlloc)
                }
            }
        }
    }
    t.Log("MA3330 exact near-sorted fallback, tiny and all-protected rows")
}
func TestMA3330NativeNoHistorySelected(t *testing.T){
    defer ma3330Arm.Store(0)
    keys:=make([]string,192)
    for i:=range keys{keys[i]=fmt.Sprintf("k/%03d",i)}
    _,s:=pruneFixture(t,keys,4)
    defer s.Close()
    for _,opt:=range []historyPruneOptions{
        {Bucket:"b",KeepLast:new(4)},
        {Bucket:"b",KeepLast:new(10),OlderThan:time.Hour,Now:time.Now().Add(2*time.Hour)},
        {Bucket:"b",KeepLast:new(2)},
    }{
        ma3330Arm.Store(0)
        want:=mustPrunePlan(t,s,opt)
        for r:=range 3{
            for arm:=range int32(4){
                ma3330Arm.Store(arm)
                runtime.GC()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a)
                t0:=time.Now()
                got:=mustPrunePlan(t,s,opt)
                ns:=time.Since(t0).Nanoseconds()
                runtime.ReadMemStats(&b)
                if !reflect.DeepEqual(got,want){t.Fatal("native plan changed",arm,r)}
                t.Logf("MA3330 native round=%d arm=%d selected=%d ns=%d allocation=%d",r,arm,got.HistoricalSelected,ns,b.TotalAlloc-a.TotalAlloc)
            }
        }
    }
    t.Log("MA3330 exact native protected plain and age plans plus selected control")
}
