//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strconv"
 "strings"
 "testing"
 "time"
)

func ma2382Authentic(t *testing.T)*authLab{
 t.Helper()
 old:=[3]int64{authWindowMin,authWindowSize,authSegmentSize}
 t.Cleanup(func(){authWindowMin,authWindowSize,authSegmentSize=old[0],old[1],old[2]})
 authWindowMin,authWindowSize,authSegmentSize=1<<20,256<<10,32<<10
 f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-1.5.7.tar.gz"));mustOK(t,e)
 z,e:=gzip.NewReader(f);mustOK(t,e)
 base,e:=io.ReadAll(io.LimitReader(z,5<<20));mustOK(t,e);mustOK(t,z.Close());mustOK(t,f.Close())
 if len(base)<4<<20{t.Fatal("not enough source")};v1:=bytes.Clone(base)
 for i:=4093;i<len(v1);i+=127237{v1[i]^=17}
 v2:=make([]byte,0,len(v1)+13_709);v2=append(v2,v1[:len(v1)/3]...);v2=append(v2,genRandomBytes(2382,13709)...);v2=append(v2,v1[len(v1)/3:]...)
 v3:=bytes.Clone(v2);copy(v3[128<<10:],v2[192<<10:256<<10])
 l:=newAuthLab(t)
 for i,v:=range [][]byte{base,v1,v2,v3}{l.put(fmt.Sprintf("src/v%d",i),v)}
 return l
}

func TestMA2382WindowedWorker(t *testing.T){
 if os.Getenv("MA2382_WORKER")==""{t.Skip("subprocess only")}
 mode,e:=strconv.Atoi(os.Getenv("MA2382_WORKER"));mustOK(t,e);ma2382Mode.Store(uint32(mode))
 var l *authLab
 family:=os.Getenv("MA2382_FAMILY")
 if family=="generated"{l,_=df84History(t)}else{l=ma2382Authentic(t)}
 var before,after runtime.MemStats
 baseRSS:=df10RSS()
 var peak int64
 stop:=make(chan struct{});done:=make(chan struct{})
 go func(){
  defer close(done)
  peak=baseRSS
  q:=time.NewTicker(7*time.Millisecond);defer q.Stop()
  for{
   select{
   case <-stop:peak=max(peak,df10RSS());return
   case <-q.C:peak=max(peak,df10RSS())
   }
  }
 }()
 runtime.ReadMemStats(&before);cpu:=df72CPU();wall:=time.Now()
 pol:=defaultServeOptimizePolicy();pol.Workers=2
 rep:=l.optimize(pol)
 elapsed:=time.Since(wall)
 cpu=df72CPU()-cpu;runtime.ReadMemStats(&after)
 close(stop);<-done
 st:=rep.Windowed
 if rep.Failed!=0||rep.Applied==0||st==nil||ma2382Calls.Load()<2{t.Fatalf("did not exercise windowed pairs: %+v calls=%d",rep,ma2382Calls.Load())}
 l.exact(family);l.verifyOK(family)
 h:=sha256.New()
 for _,b:=range df84Records(t,l.s){h.Write(binary.AppendUvarint(nil,uint64(len(b))));h.Write(b)}
 t.Logf("MA2382 receipt family=%s mode=%d limit=%s sha=%x pairs=%d forced=%d gc=%d forcetotal=%d alloc=%d baseRSS=%d peakRSS=%d cpu=%d wall=%d pooled=%d applied=%d",
  family,mode,os.Getenv("GOMEMLIMIT"),h.Sum(nil),ma2382Calls.Load(),ma2382Forced.Load(),after.NumGC-before.NumGC,after.NumForcedGC-before.NumForcedGC,after.TotalAlloc-before.TotalAlloc,baseRSS,peak,cpu,elapsed.Nanoseconds(),st.PeakBytes,rep.Applied)
}

func TestMA2382WindowedCollectPacing(t *testing.T){
 self,e:=os.Executable();mustOK(t,e)
 for _,family:=range []string{"generated","zstd-source"}{
  for _,limit:=range []string{"160MiB","768MiB"}{
   t.Run(family+"/"+limit,func(t *testing.T){
    var proof string
    for rep:=range 3{
     for arm:=range 4{
      mode:=(rep+arm)%4
      c:=exec.Command(self,"-test.run=^TestMA2382WindowedWorker$","-test.v","-test.timeout","90s")
      for _,v:=range os.Environ(){if !strings.HasPrefix(v,"GOMEMLIMIT="){c.Env=append(c.Env,v)}}
      c.Env=append(c.Env,"MA2382_WORKER="+strconv.Itoa(mode),"MA2382_FAMILY="+family,"GOMEMLIMIT="+limit)
      b,e:=c.CombinedOutput()
      if e!=nil{t.Fatalf("worker failed: %v\n%s",e,b)}
      found:=false
      for _,line:=range strings.Split(string(b),"\n"){
       _,fields,ok:=strings.Cut(line,"MA2382 receipt ");if !ok{continue}
       found=true
       sha:=""
       for _,x:=range strings.Fields(fields){if strings.HasPrefix(x,"sha="){sha=x}}
       if sha==""{t.Fatal("worker's authority record proof missing")}
       if proof==""{proof=sha}else if proof!=sha{t.Fatal("collection timing changed authority bytes",proof,sha)}
       t.Logf("MA2382 row rep=%d %s",rep,fields)
      }
      if !found{t.Fatalf("worker did not output receipt:\n%s",b)}
     }
    }
   })
  }
 }
}
