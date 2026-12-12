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

type ma2251Fragment struct {r io.ReaderAt; max int}
func (r ma2251Fragment) ReadAt(b []byte,off int64)(int,error){
 if len(b)>r.max {b=b[:r.max]}
 return r.r.ReadAt(b,off)
}
type ma2251Value struct{
 bottom []uint64
 fingerprints []rsFeat
 level uint8
}
func ma2251Compute(r io.ReaderAt,n int,k int,both bool)(ma2251Value,error){
 var out ma2251Value
 var e error
 if both{out.bottom,out.fingerprints,out.level,e=rsDefaultParams().sketchFeaturesAt(r,int64(n),k)}else{out.bottom,e=authSketchAt(r,int64(n),k)}
 return out,e
}
func TestMA2251ExactSketchStreaming(t *testing.T){
 ma2248Direct.Store(true)
 defer ma2248Direct.Store(false)
 defer ma2251Fused.Store(false)
 for _,both:=range []bool{true}{
  for _,n:=range []int{0,1,15,16,17,31,32,33,105,1<<20-1,1<<20,1<<20+1,2<<20+15}{
   b:=b4Body(22600+n,n)
   if n>1<<20 {for i:=range b{b[i]=byte(i%7)}} // trigger the bounded dense-sampling escalation too
   for _,fragment:=range []int{17,257,1<<20}{
    if n>65_536&&fragment==17{continue}
    for _,k:=range []int{8,64}{
     base:=ma2251Fragment{bytes.NewReader(b),fragment}
     ma2251Fused.Store(false);a,e:=ma2251Compute(base,n,k,both);mustOK(t,e)
     ma2251Fused.Store(true);q,e:=ma2251Compute(base,n,k,both);mustOK(t,e)
     if a.level!=q.level||!slices.Equal(a.bottom,q.bottom)||!slices.Equal(a.fingerprints,q.fingerprints){
      t.Fatalf("rolling stream result changed: dual=%v, len=%d, fragment=%d, k=%d",both,n,fragment,k)
     }
    }
   }
  }
 }
}
func ma2251CPU() int64 {
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
func TestMA2251NativeReleaseSketchStreaming(t *testing.T){
 ma2248Direct.Store(true)
 defer ma2248Direct.Store(false)
 defer ma2251Fused.Store(false)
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
   for _,both:=range []bool{true}{
    var base [32]byte
    for rep:=range 5{
     for arm:=range 2{
      mode:=(rep+arm)%2
      ma2251Fused.Store(mode==1)
      runtime.GC()
      var pre,post runtime.MemStats
      runtime.ReadMemStats(&pre)
      start:=ma2251CPU()
      out:=make([]ma2251Value,len(files))
      for i,f:=range files{out[i],e=ma2251Compute(f,sz[i],64,both);mustOK(t,e)}
      cpu:=ma2251CPU()-start
      runtime.ReadMemStats(&post)
      dig:=sha256.Sum256(fmt.Append(nil,out))
      if rep==0&&arm==0{base=dig}
      if base!=dig{t.Fatal("full native sketch/fingerprint output changed",lane,both,rep,mode)}
      t.Logf("MA2251 row lane=%s dual=%t rep=%d mode=%d logical=%d cpu=%d alloc=%d digest=%x",lane,both,rep,mode,sz[0]+sz[1],cpu,post.TotalAlloc-pre.TotalAlloc,dig)
     }
    }
   }
  })
 }
}

func TestMA2251DenseLevelEscalation(t *testing.T){
 for _,tail:=range []int{0,15,16,31}{
  for _,mode:=range []int{0,1,2}{
   b:=b4Body(225100+tail+mode,513)
   if mode>0{for i:=range b{b[i]=byte(i%mode)}}
   av,bv:=uint8(0),uint8(0)
   a,bk:=authSketch{k:8},authSketch{k:8}
   a.addFullWindows(b[max(0,tail-(xdWindow-1)):])
   want:=rsScan(nil,b,0,len(b)-rsWindow+1,758912,&av,3)
   got:=ma2251FusedBlock(&bk,nil,b,tail,758912,&bv,3)
   if av==0||av!=bv||!slices.Equal(a.out,bk.out)||!slices.Equal(want,got){
    t.Fatal("dense run did not escalate identically",tail,mode,av,bv)
   }
  }
 }
}
