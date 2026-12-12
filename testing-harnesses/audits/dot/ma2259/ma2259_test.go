//go:build linux

package main

import(
 "archive/tar"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
)

type ma2259Output struct { b []uint64; f []rsFeat; l uint8}
func ma2259Summarize(data []byte,stock bool) ma2259Output{
 if stock{
  b:=ma2259StockBottom(data,16);f,l:=ma2259StockRegion(rsDefaultParams(),data)
  return ma2259Output{b,f,l}
 }
 b:=authFeatures(data,16)
 f,l:=rsDefaultParams().features(data)
 return ma2259Output{b,f,l}
}
func TestMA2259ExactSinglePartFeatures(t *testing.T){
 for _,n:=range []int{0,1,15,16,17,31,32,33,128,4096,65536,4<<20,4<<20+15,4<<20+16,4<<20+31,4<<20+32,8<<20+16}{
  data:=b4Body(22590+n,n)
  a:=ma2259Summarize(data,true)
  b:=ma2259Summarize(data,false)
  if a.l!=b.l||!slices.Equal(a.b,b.b)||!slices.Equal(a.f,b.f){t.Fatalf("parallel partition edge differs: %d",n)}
 }
}
func ma2259CPU() int64{
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
func TestMA2259ReleaseMemberFeatures(t *testing.T){
 for _,lane:=range []string{"nginx","zstd","curl"}{
  t.Run(lane,func(t *testing.T){
   sources,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"));mustOK(t,e)
   slices.Sort(sources)
   if len(sources)<4{t.Fatal("pinned release data unavailable")}
   var members [][]byte
   var logical int
   for _,p:=range sources[len(sources)-2:]{
    f,e:=os.Open(p);mustOK(t,e)
    gz,e:=gzip.NewReader(f);mustOK(t,e)
    tr:=tar.NewReader(gz)
    counts:=[3]int{}
    for{
     h,e:=tr.Next()
     if e==io.EOF{break};mustOK(t,e)
     if h.Typeflag!=tar.TypeReg||h.Size<32||h.Size>524288{continue}
     band:=0
     if h.Size>=4096{band=1}
     if h.Size>=32768{band=2}
     if counts[band]>=24{continue}
     body,e:=io.ReadAll(tr);mustOK(t,e)
     counts[band]++;members=append(members,body);logical+=len(body)
    }
    mustOK(t,gz.Close());mustOK(t,f.Close())
   }
   if len(members)<48{t.Fatal("missing diverse real files",len(members))}
   var base [32]byte
   for rep:=range 5{
    for arm:=range 2{
     mode:=(rep+arm)%2
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);start:=ma2259CPU()
     outputs:=make([]ma2259Output,len(members))
     for i,d:=range members{outputs[i]=ma2259Summarize(d,mode==0)}
     cpu:=ma2259CPU()-start;runtime.ReadMemStats(&b)
     hash:=sha256.Sum256(fmt.Append(nil,outputs))
     if rep==0&&arm==0{base=hash}
     if base!=hash{t.Fatal("release member feature identity changed",lane)}
     t.Logf("MA2259 row lane=%s rep=%d mode=%d members=%d logical=%d cpu=%d alloc=%d allocs=%d digest=%x",lane,rep,mode,len(members),logical,cpu,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,hash)
    }
   }
  })
 }
}
