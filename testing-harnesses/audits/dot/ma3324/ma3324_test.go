package main

import (
    "bytes"
    "fmt"
    "math/rand/v2"
    "runtime"
    "testing"
    "time"
)

func ma3324Old(prev,frame []byte)[]byte{
    t:=append(append(prev[:0:0],prev...),frame...)
    return t[max(0,len(t)-txnTailBytes):]
}
func TestMA3324TailEquivalence(t *testing.T){
    rng:=rand.New(rand.NewPCG(31,117))
    for p:=0;p<=txnTailBytes*3;p++{
        for n:=0;n<=txnTailBytes*3;n++{
            prev,frame:=make([]byte,p),make([]byte,n)
            for i:=range prev{prev[i]=byte(rng.Uint32())}
            for i:=range frame{frame[i]=byte(rng.Uint32())}
            want:=ma3324Old(prev,frame)
            got:=txnNextTail(prev,frame)
            if !bytes.Equal(got,want) || cap(got)>txnTailBytes{t.Fatal("suffix mismatch",p,n)}
            clear(prev);clear(frame)
            if !bytes.Equal(got,want){t.Fatal("borrowed mutable input",p,n)}
        }
    }
    if txnNextTail(nil,nil)!=nil || txnNextTail(make([]byte,0),nil)==nil{
        t.Fatal("empty suffix presence changed")
    }
    t.Log("MA3324 exact 9409 boundary combinations; returned bytes independent")
}
var ma3324TailSink []byte
func TestMA3324TailScratchPrice(t *testing.T){
    defer func(){ma3324TailSink=nil}()
    for _,size:=range []int{73,16<<10,256<<10,2<<20}{
        frame:=bytes.Repeat([]byte{3},size)
        for r:=range 4{
            for arm:=range 3{
                runtime.GC()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a)
                begin:=time.Now()
                for range 40{
                    if arm==1{ma3324TailSink=txnNextTail(ma3324TailSink,frame)}else{
                        ma3324TailSink=ma3324Old(ma3324TailSink,frame)
                    }
                }
                elapsed:=time.Since(begin).Nanoseconds()
                runtime.ReadMemStats(&b)
                if !bytes.Equal(ma3324TailSink,frame[len(frame)-txnTailBytes:]){t.Fatal("wrong successor")}
                t.Logf("MA3324 sample size=%d round=%d arm=%d ns=%d bytes=%d",size,r,arm,elapsed,b.TotalAlloc-a.TotalAlloc)
            }
        }
    }
}
func TestMA3324NativeTailReadback(t *testing.T){
    useProductionLayout(t)
    df56Writer(t,true)
    dir:=t.TempDir()
    s,e:=OpenStore(dir)
    mustOK(t,e)
    defer func(){if s!=nil{mustOK(t,s.Close())}}()
    mustOK(t,s.CreateBucket("b"))
    rows:=map[string][]byte{}
    for i:=range 40 {
        key:=fmt.Sprintf("k/%02d",i%13)
        body:=bytes.Repeat([]byte{byte(i),0,byte(23+i)},256+i*29)
        rows[key]=body
        _,e=s.PutObject("b",key,body,"",nil)
        mustOK(t,e)
        if !s.txnOn(){t.Fatal("did not use transaction publication")}
        j:=s.journal
        j.mu.Lock()
        tailAt,end:=j.tailAt,j.writeOffset
        length,capacity:=len(j.prevTail),cap(j.prevTail)
        raw:=make([]byte,txnTailBytes)
        _,e=j.f.ReadAt(raw,end-txnTailBytes)
        exact:=bytes.Equal(raw,j.prevTail)
        j.mu.Unlock()
        if tailAt!=end || length!=txnTailBytes || capacity>txnTailBytes{
            t.Fatal("wrong publication tail extent",tailAt,end,length,capacity)
        }
        if e!=nil||!exact{t.Fatal("cached suffix differs from actual visibility prefix",e)}
    }
    mustOK(t,s.Close())
    s=nil
    again,e:=OpenStore(dir)
    mustOK(t,e)
    defer again.Close()
    for key,want:=range rows{
        _,got,err:=again.GetObject("b",key)
        if err!=nil||!bytes.Equal(want,got){t.Fatal("wrong reopened body",key,err)}
    }
    t.Log("MA3324 exact 40 real unit suffixes and 13 reopened current bodies")
}
