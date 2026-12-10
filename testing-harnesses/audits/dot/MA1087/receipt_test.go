package main

import("testing";"bytes";"time";"runtime";"os";"reflect";"sync/atomic";"math/rand";"syscall")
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

func TestMA1087RealPages(t *testing.T){
 for _,file:=range []string{"pa_brotli","pa_brotli_q6"}{
  codec,pg:=ma1071Pages(t,file)
  type row struct{body []byte;rec repPQCompRec}
  var want []row
  for r,order:=range [][]int64{{0,1,2,4,7,0},{7,0,2,0,1,4},{0,4,2,1,7,0}}{
   for _,m:=range order{
    ma1087Mode.Store(m)
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    c:=repPQNewCompressor(codec,repPQLimits{})
    out:=make([]row,len(pg));now:=time.Now();cpu0:=ma1087CPU()
    for i,p:=range pg{
     v,rec,e:=c.Analyze(p.z,p.want);if e!=nil{t.Fatal(e)}
     out[i]=row{v,rec}
    }
    dt:=time.Since(now);cpu:=ma1087CPU()-cpu0;runtime.ReadMemStats(&b)
    if want==nil{want=out}
    if !reflect.DeepEqual(want,out){t.Fatal("native compressed page recipe changed",file,m)}
    for i,x:=range out{
     z,e:=c.Replay(x.rec,x.body)
     if e!=nil||!bytes.Equal(z,pg[i].z){t.Fatal("page bytes differ",file,m,i,e)}
    }
    t.Logf("file=%s r=%d m=%d ns=%d cpu=%d alloc=%d pages=%d",file,r,m,dt.Nanoseconds(),cpu,b.TotalAlloc-a.TotalAlloc,len(pg))
   }
  }
 }
}
func TestMA1087FiveShapes(t *testing.T){
 if e:=hcBrotliEnsureDict();e!=nil{t.Fatal(e)}
 for _,size:=range []int{0,7,31,1024,32768,272727}{
  for shape:=0;shape<5;shape++{
   body:=make([]byte,size)
   random:=rand.New(rand.NewSource(8224))
   _,_=random.Read(body)
   for i:=range body{
    switch shape{case 0:body[i]=byte(i%7);case 1:body[i]=byte(i%133);case 2:if i%64<32{body[i]=byte(i%13)};case 3:if i>size/2{body[i]=body[i-size/2]}}
   }
   for _,quality:=range []int{5,8,9}{
    z,e:=hcBrotliz3Encode(body,quality,22);if e!=nil{t.Fatal(e)}
    ma1087Mode.Store(0)
    old,tr,e:=hcBrotliz3DecodeTrace(z,len(body));if e!=nil||!bytes.Equal(old,body){t.Fatal("stock test shape",shape,quality,e)}
    for _,m:=range []int64{1,2,4,7}{
     ma1087Mode.Store(m)
     v,tt,e:=hcBrotliz3DecodeTrace(z,len(body));if e!=nil||!bytes.Equal(v,old)||!reflect.DeepEqual(tt,tr){t.Fatal("trace differs",shape,quality,m,e)}
    }
   }
  }
 }
}

func ma1087CPU() int64 {
 var ru syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&ru)!=nil{return 0}
 return int64(ru.Utime.Sec+ru.Stime.Sec)*1_000_000_000+int64(ru.Utime.Usec+ru.Stime.Usec)*1000
}
