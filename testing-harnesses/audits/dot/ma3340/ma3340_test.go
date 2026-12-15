package main

import (
    "bytes"
    "math/rand/v2"
    "math/bits"
    "runtime"
    "testing"
    "time"
)

func ma3340Corpus()[][]byte{
    r:=rand.New(rand.NewPCG(102,3340))
    out:=make([][]byte,384)
    for i:=range out{
        n:=[]int{64,128,256,512,1024,4096}[i%6]
        switch (i/6)%4 {
        case 0:out[i]=df102JSON(r,n)
        case 1:out[i]=df44Text(r,n)
        case 2:out[i]=bytes.Repeat([]byte("adab\x00\x00aa"),n/8)
        default:out[i]=genRandomBytes(int64(i+1),n)
        }
    }
    return out
}

func TestMA3340ExactFixedTables(t *testing.T){
    defer ma3340Arm.Store(0)
    for i,lenCode:=range ma3340FixedLL{
        var width int
        var code uint16
        switch{
        case i<144: width,code=8,uint16(48+i)
        case i<256: width,code=9,uint16(400+i-144)
        case i<280: width,code=7,uint16(i-256)
        default: width,code=8,uint16(192+i-280)
        }
        if int(lenCode)!=width||ma3340FixedLC[i]!=bits.Reverse16(code)>>uint(16-width){
            t.Fatal("fixed literal code disagrees with RFC ranges",i,lenCode,ma3340FixedLC[i])
        }
    }
    for i,n:=range ma3340FixedDL{
        if n!=5||ma3340FixedDC[i]!=bits.Reverse16(uint16(i))>>11{
            t.Fatal("fixed distance code differs",i,n,ma3340FixedDC[i])
        }
    }
    r:=rand.New(rand.NewPCG(201,3310))
    dict:=df102JSON(r,16<<10)
    shared:=newPDContext(dict)
    var enc [3]pdEncoder
    trials,fixed,dyn:=0,0,0
    for i,rec:=range ma3340Corpus(){
        dd:=dict
        ctx:=shared
        if i%2==0{ctx=nil;dd=nil}
        for _,bias:=range []int{0,1<<30,-1<<30}{
            for j:=range enc{enc[j].fixedBias=bias}
            ma3340Arm.Store(0)
            want,ok:=enc[0].Encode(nil,ctx,rec,len(rec)+300)
            if !ok{t.Fatal("ample limit rejected",i,bias)}
            if want[0]>>1&3==1{fixed++}else if want[0]>>1&3==2{dyn++}
            for arm:=1;arm<=2;arm++{
                ma3340Arm.Store(int32(arm))
                got,ok:=enc[arm].Encode(nil,ctx,rec,len(want))
                if !ok||!bytes.Equal(want,got)||!bytes.Equal(rec,df44Inflate(t,got,dd,len(rec))){t.Fatal("changed packed bytes, body or exact fit",i,bias,arm)}
                if _,ok:=enc[arm].Encode(nil,ctx,rec,len(want)-1);ok{t.Fatal("accepted one byte short",i,bias,arm)}
                trials++
            }
        }
    }
    if fixed<350 || dyn<350 || trials!=2304{t.Fatal(fixed,dyn,trials)}
    t.Logf("MA3340 exact forced/natural mixed dictionary records comparisons=%d fixed=%d dynamic=%d",trials,fixed,dyn)
}

func TestMA3340FixedScratchPrice(t *testing.T){
    defer ma3340Arm.Store(0)
    corp:=ma3340Corpus()
    for _,mode:=range []struct{name string; bias int}{{"native",0},{"fixed",1<<30},{"dynamic",-1<<30}}{
        for round:=range 4{
            for arm:=range int32(4){
                var e pdEncoder
                e.fixedBias=mode.bias
                dst:=make([]byte,0,8192)
                ma3340Arm.Store(arm)
                for _,rec:=range corp{_,_=e.Encode(dst[:0],nil,rec,len(rec)+300)}
                runtime.GC()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a)
                n,fixed:=0,0
                now:=time.Now()
                for range 8{
                    for _,rec:=range corp{
                        out,ok:=e.Encode(dst[:0],nil,rec,len(rec)+300)
                        if !ok{t.Fatal("fixture rejected")}
                        n+=len(out)
                        if out[0]>>1&3==1{fixed++}
                    }
                }
                ns:=time.Since(now).Nanoseconds()
                runtime.ReadMemStats(&b)
                t.Logf("MA3340 sample mode=%s round=%d arm=%d outputs=%d bytes=%d fixed=%d ns=%d alloc=%d",mode.name,round,arm,len(corp)*8,n,fixed,ns,b.TotalAlloc-a.TotalAlloc)
            }
        }
    }
}
