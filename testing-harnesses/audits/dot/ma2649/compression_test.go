package main

import (
 "bytes"
 "compress/gzip"
 "encoding/json"
 "fmt"
 "io"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2649RosterOrHTTPCompression(t *testing.T){
 a,b,c,d:=ma48Refs(t,"cmake5"),ma48Refs(t,"cmake6"),ma48Refs(t,"curl23"),ma48Refs(t,"curl24")
 readAs:=func(lists [][]ma48Chunk)ma48Packet{
  p:=ma48Packet{Version:3}
  for i,list:=range lists{
   p.Items=append(p.Items,ma48Row{Key:fmt.Sprintf("pack/object-%03d",i),Version:fmt.Sprint(100+i),
    Metadata:map[string]string{"type":"application/octet-stream"},Chunks:list})
  }
  return p
 }
 var repeated,partial,tiny,collision [][]ma48Chunk
 for range 12 {repeated=append(repeated,slices.Clone(b))}
 for i:=range 4 {partial=append(partial,b[i*8:420+i*8])}
 for i:=range 200{tiny=append(tiny,[]ma48Chunk{{fmt.Sprintf("%064x",i*97),4096}})}
 for i:=range 32{
  v:=slices.Clone(b);v[1].SHA=fmt.Sprintf("%064x",i)
  collision=append(collision,v)
 }
 cases:=[]struct{key string;p ma48Packet}{
  {"distinct",readAs([][]ma48Chunk{a,b,c,d})},{"aliases",readAs(repeated)},
  {"mixed",readAs([][]ma48Chunk{a,b,c,d,a,b,c,d})},
  {"partial_overlap",readAs(partial)},{"unique_small",readAs(tiny)},{"same_sample",readAs(collision)},
 }
 pooled,e:=gzip.NewWriterLevel(io.Discard,gzip.BestSpeed);if e!=nil{t.Fatal(e)}
 for _,z:=range cases{
  for rep:=range 7{for j:=range 6{
   arm:=(rep+j)%6
   var before,after runtime.MemStats
   runtime.ReadMemStats(&before)
   start:=time.Now()
   var plain []byte;var e error
   if arm==2||arm==5{plain,_,_,e=ma48Group(z.p)}else{plain,e=json.Marshal(z.p)}
   if e!=nil{t.Fatal(e)}
   frame:=plain
   if arm>=3{
    var dst bytes.Buffer
    w:=pooled
    if arm==3{w,e=gzip.NewWriterLevel(&dst,gzip.BestSpeed);if e!=nil{t.Fatal(e)}}else{w.Reset(&dst)}
    if _,e=w.Write(plain);e!=nil{t.Fatal(e)}
    if e=w.Close();e!=nil{t.Fatal(e)}
    frame=dst.Bytes()
   }
   encodeTime:=time.Since(start).Nanoseconds()
   runtime.ReadMemStats(&after)
   decodeStart:=time.Now()
   data:=frame
   if arm>=3{
    r,e:=gzip.NewReader(bytes.NewReader(frame));if e!=nil{t.Fatal(e)}
    data,e=io.ReadAll(r);r.Close()
    if e!=nil||!bytes.Equal(data,plain){t.Fatal("gzip integrity mismatch",e)}
   }
   ungzip:=time.Since(decodeStart).Nanoseconds()
   var got ma48Packet
   if e=json.Unmarshal(data,&got);e!=nil{t.Fatal(e)}
   for i:=range got.Items{
    x:=&got.Items[i]
    if x.Roster<0||x.Roster>len(got.Rosters){t.Fatal("roster beyond model table")}
    if x.Roster!=0{x.Chunks,x.Roster=got.Rosters[x.Roster-1],0}
   }
   got.Rosters=nil
   if !reflect.DeepEqual(got,z.p){t.Fatal("normal decoded semantics changed",z.key,arm)}
   t.Logf("MA2649 cohort=%s rep=%d arm=%d wire=%d encoder_alloc=%d encoder_ns=%d ungzip_ns=%d",z.key,rep,arm,len(frame),after.TotalAlloc-before.TotalAlloc,encodeTime,ungzip)
  }}
 }
}
