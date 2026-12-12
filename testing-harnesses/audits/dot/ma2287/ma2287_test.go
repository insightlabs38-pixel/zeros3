//go:build linux

package main

import (
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "sync"
 "syscall"
 "testing"
)

func ma2287CPU() int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}

func TestMA2287NativeLazyDeflateWriterStages(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2283Lazy.Store(false)
 defer func(){stageCompressors=sync.Pool{}}()
 for _,name:=range []string{"nginx-1.28.3.tar.gz","curl-8.17.0.tar.gz"}{t.Run(name,func(t *testing.T){
 src:=filepath.Join(os.Getenv("LR631_CORPUS"),name)
 f,e:=os.Open(src);mustOK(t,e)
 g,e:=gzip.NewReader(f);mustOK(t,e)
 whole,e:=io.ReadAll(g);mustOK(t,e);mustOK(t,g.Close());mustOK(t,f.Close())
 for _,lane:=range []string{"cold-native","mixed"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   tierUnderTest:=tierHot
   if lane=="cold-native"{tierUnderTest=tierCold}
   mustOK(t,s.prepareTier(tierUnderTest))
   var rows []compactCandidate
   data:=map[[32]byte][]byte{}
   add:=func(d []byte){
    sha:=sha256.Sum256(d)
    if _,ok:=data[sha];ok{return}
    data[sha]=d;rows=append(rows,compactCandidate{sum:sha,size:int64(len(d))})
   }
   if lane=="small-context"||lane=="mixed"{
    ops:=df83Workload(t,"json",2283)
    for i:=range 768{add(ops[i].body)}
   }
   if lane=="large-only"||lane=="mixed"{
    for i:=0;i+32768<=len(whole)&&i<192*31737;i+=31737{add(whole[i:i+32768])}
   }
   if lane=="serial-large"{for i:=range 32{a:=i*31737;add(whole[a:a+32768])}}
   if lane=="cold-native"{for i:=range 32{a:=i*7687;add(whole[a:a+8192])}}
   if len(rows)<128&&lane!="serial-large"&&lane!="cold-native"{t.Fatal("missing real parallel stager shape",len(rows))}
   if len(rows)!=32&&(lane=="serial-large"||lane=="cold-native"){t.Fatal("missing serial fixture",lane,len(rows))}
   read:=func(k [32]byte)([]byte,error){return data[k],nil}
   skip:=func(_ compactCandidate,e error)error{return e}
   var exact [32]byte
   var exactCodecs [16]int
   for rep:=range 12{
    for arm:=range 3{
     mode:=(rep+arm)%3;ma2283Lazy.Store(mode==1);ma2283Writers.Store(0)
     stageCompressors=sync.Pool{}
     runtime.GC()
     warmPath,_,e:=s.stagePack(tierUnderTest,rows,read,skip,newPackCompressor());mustOK(t,e)
     warmBytes,e:=os.ReadFile(warmPath);mustOK(t,e);mustOK(t,os.Remove(warmPath))
     warmDigest:=sha256.Sum256(warmBytes)
     ma2283Writers.Store(0)
     var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     start:=ma2287CPU()
     comp:=newPackCompressor()
     out,records,e:=s.stagePack(tierUnderTest,rows,read,skip,comp);mustOK(t,e)
     cpu:=ma2287CPU()-start;runtime.ReadMemStats(&after)
     b,e:=os.ReadFile(out);mustOK(t,e)
     digest:=sha256.Sum256(b)
     var codecs [16]int
     for _,r:=range records{
      if int(r.codec)>=len(codecs){t.Fatal("missing test classification for codec",r.codec)}
      codecs[r.codec]++
     }
     if rep==0&&arm==0{exact,exactCodecs=digest,codecs}
     if digest!=exact||digest!=warmDigest||codecs!=exactCodecs{t.Fatal("native staged pack or codec decisions changed",lane,rep,mode)}
     if lane=="cold-native"&&codecs[packCodecNative]==0{t.Fatal("actual preset pack path not exercised",slices.Clone(codecs[:]))}
     t.Logf("MA2287 row lane=%s rep=%d mode=%d fixture=%s records=%d stored=%d preset=%d deflate=%d native=%d fw=%d cpu=%d alloc=%d allocs=%d digest=%x",lane,rep,mode,name,len(records),len(b),codecs[packCodecPreset],codecs[packCodecDeflate],codecs[packCodecNative],ma2283Writers.Load(),cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,digest)
     mustOK(t,os.Remove(out))
    }
   }
  })
 }
 })}
}
