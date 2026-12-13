package main
import("bytes";"context";"runtime";"testing";"time")
func TestMA2563NativeFill(t *testing.T){
 dc,ra:=remoteDiskCacheBytes,remoteReadahead
 remoteDiskCacheBytes,remoteReadahead=0,false
 t.Cleanup(func(){remoteDiskCacheBytes,remoteReadahead=dc,ra})
 s,_,_,_,rs:=df55Offloaded(t,4,1150000)
 var b *remoteBody
 for _,p:=range s.packSnap().packs{
  if body:=remoteBodyAt(p.path);body!=nil&&body.side.ObjectSize>=12*remotePageBytes{b=body;break}
 }
 if b==nil{t.Fatal("no actual remote pack")}
 name,size:=b.side.Key,b.side.ObjectSize
 expected:=make([]byte,3*remotePageBytes)
 mustOK(t,rs.readAt(name,size,expected,remotePageBytes,false))
 prepared:=make([]byte,len(expected))
 reads:=64
 if testing.Short(){reads=24}
 for _,split:=range []bool{false,true}{
  for rep:=range 3{
   for j:=range 3{
    arm:=(rep+j)%3
    var a,z runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&a); start:=time.Now()
    ranges,amount:=int64(0),int64(0)
    for range reads{
     rs.invalidate(name,remotePageBytes,3*remotePageBytes)
     if split{rs.seed(name,size,2*remotePageBytes,expected[remotePageBytes:2*remotePageBytes])}
     pre:=rs.snapshot()
     ps,owned:=rs.acquire(name,1,3)
     n:=3;if split{n=2}
     if len(owned)!=n{t.Fatal("incorrect signed fill fixture",len(owned),split)}
     if arm<2{rs.ma2563StockFill(context.Background(),name,size,ps,owned,1)}else{rs.fill(context.Background(),name,size,ps,owned,1)}
     for i,p:=range ps{
      <-p.ready
      if p.err!=nil{t.Fatal(p.err)}
      copy(prepared[int64(i)*remotePageBytes:],p.data)
     }
     if !bytes.Equal(prepared,expected){t.Fatal("remote bytes differ")}
     d:=remoteStatsDelta(rs.snapshot(),pre)
     want:=int64(1);if split{want=2}
     if d.Gets!=want||d.GetBytes!=int64(n)*remotePageBytes{t.Fatalf("network shape split=%v: got %d/%d",split,d.Gets,d.GetBytes)}
     ranges+=d.Gets;amount+=d.GetBytes
    }
    elapsed:=time.Since(start);runtime.ReadMemStats(&z)
    t.Logf("MA2563 split=%v rep=%d arm=%d reads=%d gets=%d returned=%d ns=%d bytes=%d allocs=%d",split,rep,arm,reads,ranges,amount,elapsed.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
   }
  }
 }
}
