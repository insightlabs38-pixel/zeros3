package main

import (
    "bytes"
    "fmt"
    "math/rand/v2"
    "os"
    "path/filepath"
    "sync"
    "testing"
    "time"
)

func TestMA3107BoundedUnits(t *testing.T){
    df56Writer(t,true)
    s,dir:=newBucketStore(t)
    if !s.txnOn(){t.Fatal("expected fenced txn publication")}
    prior:=txnGroupMaxBytes
    txnGroupMaxBytes=8<<10
    defer func(){txnGroupMaxBytes=prior}()
    const n=18
    want:=map[string][]byte{}
    for i:=0;i<n;i++{want[fmt.Sprintf("roster/%d",i)]=df56Body(rand.New(rand.NewPCG(3096,uint64(i+1))),2300+i*31)}
    withTestHook(t,arrivalBarrier(n,hookAfterManifestPublished))
    var wg sync.WaitGroup
    for k,v:=range want{
        wg.Go(func(){
            if _,e:=s.PutObject("b",k,v,"application/octet-stream",nil);e!=nil{t.Error("fenced write",e)}
        })
    }
    withTimeout(t,20*time.Second,"fenced record group",wg.Wait)
    units,e:=txnUnitsOf(dir,s.formatSnapshot(),true,&segScanMemo{});if e!=nil{t.Fatal(e)}
    f,e:=os.Open(filepath.Join(dir,"journal","visibility.log"));if e!=nil{t.Fatal(e)};defer f.Close()
    var total,largest uint32
    for _,u:=range units{
        b:=make([]byte,len(u.frames))
        if _,e:=f.ReadAt(b,u.off);e!=nil||!bytes.Equal(b,u.frames){t.Fatal("authenticated unit did not match written frames",e)}
        total+=u.n
        if u.n>largest{largest=u.n}
    }
    if total!=n||largest<2||largest>4||len(units)<4{t.Fatalf("didn't exercise a real group: total=%d largest=%d",total,largest)}
    if _,e:=s.segs.rotate(func(uint64,[]packEntry,int64)bool{return true});e!=nil{t.Fatal(e)}
    if e:=s.Close();e!=nil{t.Fatal(e)}
    re:=df56Check(t,dir,want);defer re.Close()
    t.Logf("MA3107 exact bounded authenticated members=18 largest-group=%d after verified seal and reopen",largest)
}
