//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "io/fs"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestMA2315WholeRepackFinalization(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer func(){ma2303Batched.Store(false);ma2307UseVerified.Store(false);ma2311RoomMode.Store(0)}()
 defer func(){stageCompressors=sync.Pool{}}()
 json:=df83Workload(t,"json",2292)
 fixture:=func(archive string)[]df72Obj{
  if archive=="small-only"||archive=="raw-reclaim"{return json[:1280]}
  f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),archive));mustOK(t,e)
  g,e:=gzip.NewReader(f);mustOK(t,e)
  b,e:=io.ReadAll(g);mustOK(t,e);mustOK(t,g.Close());mustOK(t,f.Close())
  all:=slices.Clone(json[:1280])
  for i:=range 160{
   a:=i*31889
   if a+32768>len(b){t.Fatal("pinned TAR fixture too small",archive)}
   all=append(all,df72Obj{key:fmt.Sprintf("release/%04d",i),body:b[a:a+32768]})
  }
  return all
 }
 type proof struct {
  hashes string
  writes, preset, deflate int
  bytes int64
 }
 for _,lane:=range []string{"small-only","raw-reclaim","nginx-1.28.3.tar.gz","curl-8.17.0.tar.gz"}{
  t.Run(lane,func(t *testing.T){
   data:=fixture(lane)
   base:=t.TempDir()
   source,e:=openStoreWith(base,true,false,false);mustOK(t,e);mustOK(t,source.CreateBucket("bench"))
   for _,o:=range data{_,e:=source.PutObject("bench",o.key,o.body,"application/octet-stream",nil);mustOK(t,e)}
   if lane=="raw-reclaim"{
    for i:=0;i<len(data);i+=5{mustOK(t,source.DeleteObject("bench",data[i].key))}
   }
   source.sealSegments();source.Close()
   if lane=="raw-reclaim"{
    zero:=0
    _,e:=pruneHistoryStore(base,historyPruneOptions{Bucket:"bench",KeepLast:&zero},true);mustOK(t,e)
    live:=make([]df72Obj,0,len(data))
    for i,o:=range data{if i%5!=0{live=append(live,o)}}
    data=live
   }
   var want proof
   for rep:=range 6{
    for arm:=range 3{
     mode:=(rep+arm)%3
     next:=filepath.Join(t.TempDir(),"copy")
     df83Copy(t,base,next)
     ma2303Batched.Store(mode==1);ma2307UseVerified.Store(mode==1);ma2311RoomMode.Store(0);if mode==1{ma2311RoomMode.Store(2)}
     stageCompressors=sync.Pool{}
     runtime.GC()
     var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     cpuStart,wallStart:=df72CPU(),time.Now()
     o:=repackOptions{TargetBytes:1<<20,MaxLivePercent:100,Compress:true,Recompress:true,Tier:"all"}
     if lane=="raw-reclaim"{o.Compress,o.Recompress,o.VerifiedRaw=false,false,true}
     r,e:=repackStore(next,o)
     ns,wall:=df72CPU()-cpuStart,time.Since(wallStart);runtime.ReadMemStats(&after)
     mustOK(t,e)
     if r.PacksRewritten==0||!r.LiveSetOK{t.Fatal("no actual live repack",r)}
     p:=proof{writes:r.PacksRewritten}
     var hashes []string
     e=filepath.WalkDir(next,func(path string,d fs.DirEntry,err error)error{
      if err!=nil{return err}
      if d.IsDir()||!strings.HasSuffix(path,".pack"){return nil}
      _,rows,e:=loadPackFile(path);if e!=nil{return e}
      for _,rec:=range rows{if rec.codec==packCodecPreset{p.preset++};if rec.codec==packCodecDeflate{p.deflate++}}
      b,e:=os.ReadFile(path);if e!=nil{return e};p.bytes+=int64(len(b));hashes=append(hashes,fmt.Sprintf("%x",sha256.Sum256(b)))
      return nil
     });mustOK(t,e)
     if len(hashes)==0{t.Fatal("no packed output")}
     slices.Sort(hashes);p.hashes=strings.Join(hashes,",")
     if rep==0&&arm==0{want=p}
     if want!=p{t.Fatal("whole repack changed output",p,want)}
     if lane!="raw-reclaim"&&p.preset==0{t.Fatal("preset compressor absent in production repack",p)}
     if lane=="raw-reclaim"&&r.RawCarrySealSHABytes==0{t.Fatal("staged proof was not used for raw carry")}
     if lane!="small-only"&&lane!="raw-reclaim"&&p.deflate==0{t.Fatal("ordinary compressor absent in mixed repack",p)}
     reopened,e:=OpenStore(next);mustOK(t,e)
     for i:=0;i<len(data);i+=23{
      _,got,e:=reopened.GetObject("bench",data[i].key);mustOK(t,e)
      if !bytes.Equal(got,data[i].body){t.Fatal("reopened content mismatch",data[i].key)}
     }
     reopened.Close();mustOK(t,os.RemoveAll(next))
     t.Logf("MA2315 row lane=%s rep=%d mode=%d cpu=%d wall=%d alloc=%d rawproof=%d preset=%d deflate=%d bytes=%d packs=%d",lane,rep,mode,ns,wall,after.TotalAlloc-before.TotalAlloc,r.RawCarrySealSHABytes,p.preset,p.deflate,p.bytes,len(hashes))
    }
   }
  })
 }
}
