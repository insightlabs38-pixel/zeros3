//go:build linux

package main

import (
 "bytes"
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

type ma2249Fragment struct {r io.ReaderAt; max int}
func (r ma2249Fragment) ReadAt(b []byte,off int64)(int,error){
 if len(b)>r.max {b=b[:r.max]}
 return r.r.ReadAt(b,off)
}
type ma2249Value struct{
 bottom []uint64
 fingerprints []rsFeat
 level uint8
}
func ma2249Compute(r io.ReaderAt,n int,k int,both,stock bool)(ma2249Value,error){
 var out ma2249Value
 var e error
 if both {if stock{out.bottom,out.fingerprints,out.level,e=ma2249StockCombined(rsDefaultParams(),r,int64(n),k)}else{out.bottom,out.fingerprints,out.level,e=rsDefaultParams().sketchFeaturesAt(r,int64(n),k)}} else{if stock{out.bottom,e=ma2249StockSketchAt(r,int64(n),k)}else{out.bottom,e=authSketchAt(r,int64(n),k)}}
 return out,e
}
func TestMA2249ExactSketchStreaming(t *testing.T){
 for _,both:=range []bool{false,true}{
  for _,n:=range []int{0,1,15,16,17,31,32,33,105,1<<20-1,1<<20,1<<20+1,2<<20+15}{
   b:=b4Body(22600+n,n)
   for _,fragment:=range []int{17,257,1<<20}{
    if n>65_536&&fragment==17{continue}
    for _,k:=range []int{8,64}{
     base:=ma2249Fragment{bytes.NewReader(b),fragment}
     a,e:=ma2249Compute(base,n,k,both,true);mustOK(t,e)
     q,e:=ma2249Compute(base,n,k,both,false);mustOK(t,e)
     if a.level!=q.level||!slices.Equal(a.bottom,q.bottom)||!slices.Equal(a.fingerprints,q.fingerprints){
      t.Fatalf("rolling stream result changed: dual=%v, len=%d, fragment=%d, k=%d",both,n,fragment,k)
     }
    }
   }
  }
 }
}
func ma2249CPU() int64 {
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
func TestMA2249NativeReleaseSketchStreaming(t *testing.T){
 for _,lane:=range []string{"nginx","zstd","curl"}{
  t.Run(lane,func(t *testing.T){
   globs,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"));mustOK(t,e)
   slices.Sort(globs);if len(globs)<4{t.Fatal("pinned archive lane missing",lane)}
   files:=make([]*os.File,0,2)
   var sz []int
   for _,p:=range globs[len(globs)-2:] {
    f,e:=os.Open(p);mustOK(t,e)
    z,e:=gzip.NewReader(f);mustOK(t,e)
    g,e:=os.Create(filepath.Join(t.TempDir(),"native.tar"));mustOK(t,e);defer g.Close()
    n,e:=io.Copy(g,z);mustOK(t,e);mustOK(t,z.Close());mustOK(t,f.Close())
    files=append(files,g);sz=append(sz,int(n))
   }
   for _,both:=range []bool{false,true}{
    var base [32]byte
    for rep:=range 5{
     for arm:=range 2{
      mode:=(rep+arm)%2
      runtime.GC()
      var pre,post runtime.MemStats
      runtime.ReadMemStats(&pre)
      start:=ma2249CPU()
      out:=make([]ma2249Value,len(files))
      for i,f:=range files{out[i],e=ma2249Compute(f,sz[i],64,both,mode==0);mustOK(t,e)}
      cpu:=ma2249CPU()-start
      runtime.ReadMemStats(&post)
      dig:=sha256.Sum256(fmt.Append(nil,out))
      if rep==0&&arm==0{base=dig}
      if base!=dig{t.Fatal("full native sketch/fingerprint output changed",lane,both,rep,mode)}
      t.Logf("MA2249 row lane=%s dual=%t rep=%d mode=%d logical=%d cpu=%d alloc=%d digest=%x",lane,both,rep,mode,sz[0]+sz[1],cpu,post.TotalAlloc-pre.TotalAlloc,dig)
     }
    }
   }
  })
 }
}
