//go:build linux

package main

import (
 "compress/gzip"
 "crypto/sha256"
 "io"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "sync"
 "syscall"
 "testing"
)

func ma2289CPU() int64 {
 var r syscall.Rusage
 if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil{panic(err)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2289WindowInputLifetime(t *testing.T){
 g1CDCSpecific(t,"layout")
 if maintWorkers()<2 {t.Fatal("need real parallel staging")}
 defer ma2289Slim.Store(false)
 defer func(){stageCompressors=sync.Pool{}}()
 for _, archive:=range []string{"nginx-1.28.3.tar.gz","curl-8.17.0.tar.gz"}{
  t.Run(archive,func(t *testing.T){
   compressed,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),archive));mustOK(t,e)
   g,e:=gzip.NewReader(compressed);mustOK(t,e)
   source,e:=os.CreateTemp(t.TempDir(),"source-tar-");mustOK(t,e);defer source.Close()
   n,e:=io.Copy(source,g);mustOK(t,e);mustOK(t,g.Close());mustOK(t,compressed.Close())
   const length,step,desired=32768,23999,192
   if n<step*desired+length{t.Fatal("actual tar too short",n)}
   offsets:=map[[32]byte]int64{}
   batch:=make([]compactCandidate,0,desired)
   buf:=make([]byte,length)
   for i:=range desired{
    o:=int64(i*step);_,e:=source.ReadAt(buf,o);mustOK(t,e);d:=sha256.Sum256(buf)
    if _,ok:=offsets[d];ok{continue};offsets[d]=o;batch=append(batch,compactCandidate{sum:d,size:length})
   }
   if len(batch)<128{t.Fatal("stager would not be parallel",len(batch))}
   read:=func(d [32]byte)([]byte,error){
    p:=make([]byte,length)
    _,err:=source.ReadAt(p,offsets[d])
    if err==nil&&sha256.Sum256(p)!=d{return nil, fmt.Errorf("fixture content did not match descriptor")}
    return p,err
   }
   skip:=func(_ compactCandidate,e error)error{return e}
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   mustOK(t,s.prepareTier(tierHot))
   for _, arm:=range []string{"compressed-live","raw-live","compressed-normal"}{
    t.Run(arm,func(t *testing.T){
     var want [32]byte
     var wantEntries []packEntry
     for rep:=range 6{
      for label:=range 3{
       mode:=(rep+label)%3
       ma2289Slim.Store(mode==1);stageCompressors=sync.Pool{}
       var comp *packCompressor
       if arm!="raw-live"{comp=newPackCompressor();comp.noAutoPreset=true}
       runtime.GC()
       var before,end,live runtime.MemStats;runtime.ReadMemStats(&before)
       var checkpoints int
       var check func()error
       if arm!="compressed-normal"{
        check=func()error{
         if checkpoints==0{runtime.GC();runtime.ReadMemStats(&live)}
         checkpoints++;return nil
        }
       }
       start:=ma2289CPU()
       path, rows, err:=s.stagePackWithin(tierHot,batch,read,skip,comp,-1,check,nil)
       cpu:=ma2289CPU()-start;runtime.ReadMemStats(&end);mustOK(t,err)
       if check!=nil&&checkpoints<2 {t.Fatal("missing first real window checkpoint")}
       data,e:=os.ReadFile(path);mustOK(t,e);mustOK(t,os.Remove(path));digest:=sha256.Sum256(data)
       if rep==0&&label==0{want,wantEntries=digest,slices.Clone(rows)}
       if digest!=want||!slices.Equal(rows,wantEntries){t.Fatal("changed pack bytes or records")}
       compressed:=0
       for _,r:=range rows{if r.codec==packCodecDeflate{compressed++}}
       if (arm=="raw-live"&&compressed!=0)||(arm!="raw-live"&&compressed<128){t.Fatal("missing codec control",arm,compressed)}
       retained:=int64(0)
       if check!=nil{retained=int64(live.HeapAlloc)-int64(before.HeapAlloc)}
       t.Logf("MA2289 row fixture=%s lane=%s rep=%d mode=%d alloc=%d heap=%d cpu=%d deflate=%d sha=%x",archive,arm,rep,mode,end.TotalAlloc-before.TotalAlloc,retained,cpu,compressed,digest)
      }
     }
    })
   }
  })
 }
}
