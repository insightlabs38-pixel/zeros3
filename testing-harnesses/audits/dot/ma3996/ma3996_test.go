package main

import (
 "bytes"
 "context"
 "fmt"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)

var ma3996Mode int
var ma3996Loops,ma3996Adds atomic.Int64

func TestMA3996ZN7DirectoryWork(t *testing.T){
 defer func(){ma3996Mode=0}()
 input:=zn7Versions(4051,1)[0]
 ctx:=context.Background()
 lay,e:=authZN7Layout(bytes.NewReader(input),int64(len(input)));mustOK(t,e)
 for _,win:=range []int64{256,1<<16}{
  t.Run(fmt.Sprint(win),func(t *testing.T){
   var stream bytes.Buffer
   ma3996Mode=0
   _,e:=ncNumcoreEncode(ctx,&stream,bytes.NewReader(input),lay,nil,nil,nil,ncNumcoreEncOpts{Window:win,Workers:2});mustOK(t,e)
   var objs [4]*ncNumcoreObject
   var anchors [4]int
   for mode:=range 4{
    ma3996Mode=mode
    o,e:=ncNumcoreOpenObject(bytes.NewReader(stream.Bytes()),int64(stream.Len()));mustOK(t,e)
    objs[mode]=o
    for _,v:=range o.T{anchors[mode]+=8*len(v.ma3996Anchors)}
   }
   reps:=5;if testRace{reps=1}
   for j:=range reps{
    var wantPayload,wantWindows int64
    for ord:=range 4{
     m:=(ord+j)%4;ma3996Mode=m
     ma3996Loops.Store(0);ma3996Adds.Store(0)
     var before,after runtime.MemStats
     var payload,decoded int64
     runtime.ReadMemStats(&before);start:=time.Now()
     for k:=range 48{
       off:=int64((k*176233+4441)%(len(input)-4096))
       v,st,e:=objs[m].ReadRange(ctx,off,4096,nil,ncNumcoreDecOpts{Workers:1});mustOK(t,e)
       if !bytes.Equal(v,input[off:off+4096]){t.Fatal("different exact range")}
       payload+=st.PayloadBytes;decoded+=st.Windows
     }
     ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&after)
     if ord==0{wantPayload,wantWindows=payload,decoded}else if payload!=wantPayload||decoded!=wantWindows{t.Fatal("window or payload reads changed")}
     t.Logf("MA3996 price window=%d round=%d arm=%d slots=%d adds=%d payload=%d decoded=%d anchors=%d ns=%d alloc=%d",win,j,m,ma3996Loops.Load(),ma3996Adds.Load(),payload,decoded,anchors[m],ns,after.TotalAlloc-before.TotalAlloc)
    }
   }
   t.Logf("MA3996 exact: %d-element windows, decoded coverage and bits",win)
  })
 }
}
