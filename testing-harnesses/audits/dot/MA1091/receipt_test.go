package main

import("testing";"bytes";"time";"runtime";"os";"sync/atomic";"syscall")
var ma1087Mode atomic.Int64
type ma1071Page struct{z []byte;want int64}
func ma1071Pages(t testing.TB,k string)(int,[]ma1071Page) {
 t.Helper()
 x,e:=os.ReadFile("../../ma863/source/testdata/p7/"+k+".parquet");if e!=nil{t.Fatal(e)}
 r:=bytes.NewReader(x);f,e:=repPQOpen(r,int64(len(x)),repPQLimits{});if e!=nil{t.Fatal(e)}
 var p []ma1071Page
 codec:=-1
 for _,g:=range f.RowGroups{
  for i:=range g.Chunks{
   c:=&g.Chunks[i]
   if c.Codec!=repPQCodecBrotli&&c.Codec!=repPQCodecLZ4Raw{continue}
   codec=c.Codec
   if e:=f.Pages(r,c,func(p0 *repPQPage,_ []byte)error{
    z,e:=repPQReadPayload(r,p0);if e!=nil{return e}
    n:=int64(p0.Uncomp)
    if p0.Type==repPQPageDataV2{
     if !p0.IsComp{return nil}
     a:=int(p0.DefLen+p0.RepLen);z=z[a:];n-=int64(a)
    }
    if n>0&&len(z)>0 {p=append(p,ma1071Page{z,n})}
    return nil
   });e!=nil{t.Fatal(e)}
  }
 }
 if len(p)<3 {t.Fatal("not enough real parquet pages")}
 return codec,p
}

func ma1087CPU() int64 {
 var ru syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&ru)!=nil{return 0}
 return int64(ru.Utime.Sec+ru.Stime.Sec)*1_000_000_000+int64(ru.Utime.Usec+ru.Stime.Usec)*1000
}

func TestMA1091WarmedTrace(t *testing.T) {
 if e:=hcBrotliEnsureDict();e!=nil{t.Fatal(e)}
 for _,file:=range []string{"pa_brotli","pa_brotli_q6"}{
  _,pages:=ma1071Pages(t,file)
  ma1087Mode.Store(0)
  var shapes [][2]int
  for _,p:=range pages{
   b,tr,e:=hcBrotliz3DecodeTrace(p.z,int(p.want));if e!=nil||int64(len(b))!=p.want{t.Fatal(e)}
   shapes=append(shapes,[2]int{len(tr.Blocks),len(tr.Cmds)})
  }
  for r,order:=range [][]int64{{0,1,2,4,5,0},{5,0,4,2,1,0},{0,2,5,1,0,4},{1,4,0,2,5,0},{0,5,4,2,1,0}}{
   for _,m:=range order{
    ma1087Mode.Store(m)
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();cpu0:=ma1087CPU()
    for range 5{
     for i,p:=range pages {
      x,tr,e:=hcBrotliz3DecodeTrace(p.z,int(p.want))
      if e!=nil||int64(len(x))!=p.want||len(tr.Blocks)!=shapes[i][0]||len(tr.Cmds)!=shapes[i][1]{t.Fatal("trace shape differs",file,i,m,e)}
     }
    }
    wall,cpu:=time.Since(start).Nanoseconds(),ma1087CPU()-cpu0
    runtime.ReadMemStats(&b)
    t.Logf("file=%s r=%d m=%d pages=%d ns=%d cpu=%d alloc=%d",file,r,m,len(pages)*5,wall,cpu,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
}
