//go:build linux

package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "io"
 "math/rand/v2"
 "os"
 "errors"
 "path/filepath"
 "crypto/sha256"
 "runtime"
 "slices"
 "syscall"
 "testing"
)

func ma2308CPU() int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2308CapacityBoundCover(t *testing.T) {
 g1CDCSpecific(t,"layout")
 defer ma2308Mode.Store(0)
 type fixture struct {
  batch []compactCandidate
  data map[[32]byte][]byte
 }
 makeFixture:=func(family string, seed uint64) fixture {
  ops:=df83Workload(t,family,seed)
  f:=fixture{data:make(map[[32]byte][]byte)}
  for _,op:=range ops[:1024] {
   d:=sha256.Sum256(op.body)
   if _,ok:=f.data[d];ok{continue}
   f.data[d]=op.body
   f.batch=append(f.batch,compactCandidate{sum:d,size:int64(len(op.body))})
  }
  return f
 }
 fixtures:=[]fixture{makeFixture("json",2290),makeFixture("json",2291),makeFixture("json",2292)}
 archive,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz"));mustOK(t,e)
 gz,e:=gzip.NewReader(archive);mustOK(t,e)
 rd:=tar.NewReader(gz)
 actual:=fixture{data:make(map[[32]byte][]byte)}
 for len(actual.batch)<1024 {
  h,e:=rd.Next();if errors.Is(e,io.EOF){break};mustOK(t,e)
  if h.Size<96||h.Size>1024||h.Typeflag!=tar.TypeReg{continue}
  p,e:=io.ReadAll(rd);mustOK(t,e)
  d:=sha256.Sum256(p);if _,ok:=actual.data[d];ok{continue}
  actual.data[d]=p;actual.batch=append(actual.batch,compactCandidate{sum:d,size:int64(len(p))})
 }
 mustOK(t,gz.Close());mustOK(t,archive.Close())
 if len(actual.batch)<64{t.Fatal("not enough real TAR files",len(actual.batch))}
 random:=fixture{data:make(map[[32]byte][]byte)}
 rng:=rand.New(rand.NewPCG(2299,4))
 for range 128 {
  p:=make([]byte,1003);for j:=range p{p[j]=byte(rng.Uint64())}
  d:=sha256.Sum256(p)
  random.data[d]=p;random.batch=append(random.batch,compactCandidate{sum:d,size:int64(len(p))})
 }
 // Compare the pre-pricing dictionary itself, including workloads
 // later rejected by the admission test, to avoid nil/nil masking.
 for _,f:=range append(slices.Clone(fixtures),actual,random){
  var recs [][]byte
  for _,c:=range f.batch[:min(128,len(f.batch))]{recs=append(recs,f.data[c.sum])}
  for _,n:=range []int{0,1,19,len(recs)}{
   n=min(n,len(recs))
   want:=coverPackDict(recs[:n],smallContextBytes)
   for _,mode:=range []int32{1,2}{
    ma2308Mode.Store(mode)
    got:=ma2308Cover(recs[:n],smallContextBytes)
    if !bytes.Equal(got,want){t.Fatal("pre-pricing COVER bytes differ",n,mode)}
   }
  }
 }
 for _,lane:=range []string{"json-cold","json-warm","tar-smallfiles","unique-control"}{
  t.Run(lane,func(t *testing.T){
   var exact [][32]byte
   for rep:=range 8{
    for arm:=range 4{
     mode:=(rep+arm)%4;ma2308Mode.Store(int32(mode));ma2308Slots.Store(0);ma2308Distinct.Store(0);ma2308Grows.Store(0)
     c:=newPackCompressor()
     runtime.GC()
     var before,after,live runtime.MemStats; runtime.ReadMemStats(&before)
     n:=1
     if lane=="json-warm"{n=12}
     out:=make([][32]byte,n)
     var contexts int
     start:=ma2308CPU()
     for i:=range n{
      f:=fixtures[i%len(fixtures)]
 if lane=="tar-smallfiles"{f=actual};if lane=="unique-control"{f=random}
      data:=func(d [32]byte)([]byte,error){return f.data[d],nil}
      ctx:=chooseSmallRecordContext(f.batch,data,c)
      if ctx!=nil{out[i]=sha256.Sum256(ctx.data);contexts++}
     }
     cpu:=ma2308CPU()-start;runtime.ReadMemStats(&after)
     runtime.GC();runtime.ReadMemStats(&live)
     runtime.KeepAlive(c)
     if (lane=="json-cold"||lane=="json-warm")&&contexts==0{t.Fatal("no real context selected")}
     if (mode==1||mode==2)&&ma2308Slots.Load()==0{t.Fatal("sparse table not exercised",lane)}
     if rep==0&&arm==0{exact=out}
     for i:=range out{if out[i]!=exact[i]{t.Fatal("context changed across calls",lane,i)}}
     t.Logf("MA2308 row lane=%s rep=%d mode=%d contexts=%d alloc=%d cpu=%d retained=%d slots=%d distinct=%d grows=%d",lane,rep,mode,contexts,after.TotalAlloc-before.TotalAlloc,cpu,int64(live.HeapAlloc)-int64(before.HeapAlloc),ma2308Slots.Load(),ma2308Distinct.Load(),ma2308Grows.Load())
    }
   }
  })
 }
}
