package main

import (
    "bytes"
    "crypto/sha256"
    "encoding/binary"
    "errors"
    "fmt"
    "os"
    "reflect"
    "runtime"
    "testing"
    "time"
)
func TestLR906NativeReplay(t *testing.T){
    defer lr906Peek.Store(false)
    defer lr906Limit.Store(0)
    useProductionLayout(t)
    df56Writer(t,true)
    width,rounds,samples:=384,5,28
    if os.Getenv("LR906_SHORT_LANE")=="1"{width,rounds,samples=64,1,2}
    keys:=make([]string,width)
    for i:=range keys{keys[i]=fmt.Sprintf("n/%03d",i)}
    dir,s:=pruneFixture(t,keys,5)
    mustOK(t,s.Close())
    data:=journalBytes(t,dir)
    if journalIsGrouped(bytes.NewReader(data)){t.Fatal("fixture did not use the contiguous legacy journal framing")}
    var useError=errors.New("modeled application callback failure")
    type measurement struct {sc journalScan; apply,readErr string; digest [32]byte;n int}
    scan:=func(b []byte,keep,stop bool)(m measurement){
        h:=sha256.New()
        var field [9]byte
        var a,e error
        m.sc,a,e=scanJournalRange(bytes.NewReader(b),0,int64(len(b)),0,keep,func(rec journalRecord)error{
            binary.LittleEndian.PutUint64(field[:],rec.seq)
            field[8]=rec.recType
            h.Write(field[:])
            h.Write(rec.payload)
            m.n++
            if stop&&m.n==7{return useError}
            return nil
        })
        m.apply,m.readErr=fmt.Sprint(a),fmt.Sprint(e)
        h.Sum(m.digest[:0])
        return m
    }
    for _,keep:=range []bool{false,true}{
        for _,stop:=range []bool{false,true}{
            for _,trim:=range []int{0,1,17}{
                input:=data[:len(data)-trim]
                lr906Peek.Store(false)
                stock:=scan(input,keep,stop)
                if trim==0&&(stock.sc.Damage!=nil||stock.readErr!="<nil>"||stock.n==0){
                    t.Fatal("invalid stock fixture",stock.readErr,stock.sc.Damage)
                }
                lr906Borrowed.Store(0)
                lr906Peek.Store(true)
                got:=scan(input,keep,stop)
                if !reflect.DeepEqual(stock,got)||keep&&lr906Borrowed.Load()!=0||!keep&&lr906Borrowed.Load()==0{
                    t.Fatal("scan boundary, callback failure or ownership changed",keep,stop,trim,lr906Borrowed.Load())
                }
            }
        }
    }
    lr906Limit.Store(4096)
    lr906Peek.Store(false)
    before:=scan(data,false,false)
    lr906Borrowed.Store(0)
    lr906Peek.Store(true)
    after:=scan(data,false,false)
    if !reflect.DeepEqual(before,after)||lr906Borrowed.Load()<=0||lr906Borrowed.Load()>=int64(after.sc.Frames){
        t.Fatal("did not preserve true buffer-crossing fallback",after.sc.Frames,lr906Borrowed.Load())
    }
    lr906Limit.Store(0)
    t.Log("LR906 exact 12 complete/truncated extents and genuine 4 KiB buffer crossing")
    for round:=range rounds{
        for arm:=range 3{
            lr906Peek.Store(arm==1)
            lr906Borrowed.Store(0)
            runtime.GC()
            var a,b runtime.MemStats
            runtime.ReadMemStats(&a)
            begin:=time.Now()
            for range samples{
                sc,a,e:=scanJournalRange(bytes.NewReader(data),0,int64(len(data)),0,false,nil)
                if sc.Damage!=nil||a!=nil||e!=nil||sc.Frames<width*6{
                    t.Fatal("incomplete priced scan",sc.Frames,a,e)
                }
            }
            ns:=time.Since(begin).Nanoseconds()
            runtime.ReadMemStats(&b)
            t.Logf("LR906 sample arm=%d round=%d bytes=%d repeats=%d peeked=%d ns=%d allocated=%d",arm,round,len(data),samples,lr906Borrowed.Load(),ns,b.TotalAlloc-a.TotalAlloc)
        }
    }
    lr906Peek.Store(false)
    baselineDir:=t.TempDir()
    copyTreeT(t,dir,baselineDir)
    base:=checkpointTestOpen(t,baselineDir,false)
    want:=nsDump(t,base)
    mustOK(t,base.Close())
    lr906Peek.Store(true)
    lr906Borrowed.Store(0)
    testedDir:=t.TempDir()
    copyTreeT(t,dir,testedDir)
    test:=checkpointTestOpen(t,testedDir,false)
    defer test.Close()
    if nsDump(t,test)!=want||lr906Borrowed.Load()==0{
        t.Fatal("store reopened differently or did not use buffered replay",lr906Borrowed.Load())
    }
    t.Logf("LR906 exact real owner full reopen history at %d borrowed frames",lr906Borrowed.Load())
}
