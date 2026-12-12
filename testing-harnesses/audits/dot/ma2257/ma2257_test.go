//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
)

type ma2257Fragment struct {r io.ReaderAt; max int}
func (r ma2257Fragment) ReadAt(b []byte,off int64)(int,error){
 if len(b)>r.max {b=b[:r.max]}
 return r.r.ReadAt(b,off)
}
type ma2257Value struct{
 bottom []uint64
 fingerprints []rsFeat
 level uint8
}
func ma2257Compute(r io.ReaderAt,n int,k int,both bool)(ma2257Value,error){
 var out ma2257Value
 var e error
 if both{out.bottom,out.fingerprints,out.level,e=rsDefaultParams().sketchFeaturesAt(r,int64(n),k)}else{out.bottom,e=authSketchAt(r,int64(n),k)}
 return out,e
}
func TestMA2257ExactSketchStreaming(t *testing.T){
 ma2248Direct.Store(true)
 defer ma2248Direct.Store(false)
 defer ma2257Enabled.Store(false)
 for _,both:=range []bool{false,true}{
  for _,n:=range []int{0,1,15,16,17,31,32,33,105,1<<20-1,1<<20,1<<20+1,2<<20+15}{
   b:=b4Body(22600+n,n)
   if n>=65_536 { clear(b[3001:n-1003]) }
   for _,fragment:=range []int{17,257,1<<20}{
    if n>65_536&&fragment==17{continue}
    for _,k:=range []int{8,64}{
     base:=ma2257Fragment{bytes.NewReader(b),fragment}
     ma2257Enabled.Store(false);a,e:=ma2257Compute(base,n,k,both);mustOK(t,e)
     ma2257Enabled.Store(true);q,e:=ma2257Compute(base,n,k,both);mustOK(t,e)
     if a.level!=q.level||!slices.Equal(a.bottom,q.bottom)||!slices.Equal(a.fingerprints,q.fingerprints){
      t.Fatalf("rolling stream result changed: dual=%v, len=%d, fragment=%d, k=%d",both,n,fragment,k)
     }
    }
   }
  }
 }
}
func ma2257CPU() int64 {
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
func TestMA2257NativeReleaseSketchStreaming(t *testing.T){
 ma2248Direct.Store(true)
 defer ma2248Direct.Store(false)
 defer ma2257Enabled.Store(false)
 for _,lane:=range []string{"nginx","zstd","curl","binary","sparse"}{
  t.Run(lane,func(t *testing.T){
   globs,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"));mustOK(t,e)
   slices.Sort(globs);if lane!="sparse"&&lane!="binary"&&len(globs)<4{t.Fatal("pinned archive lane missing",lane)}
   files:=make([]*os.File,0,2)
   var sz []int
   if lane=="sparse" {
    for variant:=range 2{
     f,e:=os.Create(filepath.Join(t.TempDir(),"native.sparse"));mustOK(t,e);defer f.Close()
     const n=16<<20
     mustOK(t,f.Truncate(n))
     for i:=0;i<n;i+=16<<10{
      b:=b4Body(2257000+variant+i,3072)
      _,e=f.WriteAt(b,int64(i+variant*127));mustOK(t,e)
     }
     files=append(files,f);sz=append(sz,n)
    }
   }else if lane=="binary"{
    goTool,e:=exec.LookPath("go");mustOK(t,e)
    for _,path:=range []string{"/usr/bin/git",goTool}{
     f,e:=os.Open(path);mustOK(t,e);defer f.Close()
     info,e:=f.Stat();mustOK(t,e)
     h:=sha256.New()
     n,e:=io.Copy(h,f);mustOK(t,e)
     if n!=info.Size()||n<=0||n>64<<20{t.Fatal("native executable out of fixture bounds",n)}
     t.Logf("MA2257 binary file=%s logical=%d sha256=%x",filepath.Base(path),n,h.Sum(nil))
     files=append(files,f);sz=append(sz,int(n))
    }
   }else{
   for _,p:=range globs[len(globs)-2:] {
    f,e:=os.Open(p);mustOK(t,e)
    z,e:=gzip.NewReader(f);mustOK(t,e)
    g,e:=os.Create(filepath.Join(t.TempDir(),"native.tar"));mustOK(t,e);defer g.Close()
    n,e:=io.Copy(g,z);mustOK(t,e);mustOK(t,z.Close());mustOK(t,f.Close())
    files=append(files,g);sz=append(sz,int(n))
   }
   }
   for _,both:=range []bool{false,true}{
    var base [32]byte
    for rep:=range 5{
     for arm:=range 2{
      mode:=(rep+arm)%2
      ma2257Enabled.Store(mode==1);ma2257Elided.Store(0)
      runtime.GC()
      var pre,post runtime.MemStats
      runtime.ReadMemStats(&pre)
      start:=ma2257CPU()
      out:=make([]ma2257Value,len(files))
      for i,f:=range files{out[i],e=ma2257Compute(f,sz[i],64,both);mustOK(t,e)}
      cpu:=ma2257CPU()-start
      runtime.ReadMemStats(&post)
      dig:=sha256.Sum256(fmt.Append(nil,out))
      if rep==0&&arm==0{base=dig}
      if base!=dig{t.Fatal("full native sketch/fingerprint output changed",lane,both,rep,mode)}
      t.Logf("MA2257 row lane=%s dual=%t rep=%d mode=%d logical=%d cpu=%d alloc=%d elided=%d digest=%x",lane,both,rep,mode,sz[0]+sz[1],cpu,post.TotalAlloc-pre.TotalAlloc,ma2257Elided.Load(),dig)
     }
    }
   }
  })
 }
}
