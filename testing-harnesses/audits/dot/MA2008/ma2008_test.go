package main

import (
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
)

func ma2008Seed(t *testing.T, body []byte,native bool)string{
 t.Helper()
 dir:=t.TempDir()
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 if _,e=s.PutObject("b","source",body,"application/x-tar",nil);e!=nil{t.Fatal(e)}
 if e=s.Close();e!=nil{t.Fatal(e)}
 if native{
  if _,e=tierPolicySet(dir,tierPolicyRule{Scope:"current",Bucket:"b",Tier:"cold"});e!=nil{t.Fatal(e)}
  if r,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:4<<20});e!=nil||!r.LiveSetOK{t.Fatalf("native cold fixture: %v",e)}
 }else{
  b5Repack(t,dir,repackOptions{BlockLog:14})
 }
 return dir
}
func TestMA2008DiscardUnusedIndexBuildBlockTables(t *testing.T){
 root,e:=os.MkdirTemp(os.Getenv("MA2008_EXT4"),"native-index-hold-");if e!=nil{t.Fatal(e)}
 defer os.RemoveAll(root)
 var sf syscall.Statfs_t
 if e=syscall.Statfs(root,&sf);e!=nil||sf.Type!=0xef53{t.Fatalf("ext4 required %#x %v",sf.Type,e)}
 for _,lane:=range []struct{name,path string;off int}{
  {"ssa",os.Getenv("MA2008_SSA"),81131},
  {"net-http",os.Getenv("MA2008_HTTP"),17377},
  {"stdlib-extra",os.Getenv("MA2008_EXTRA"),43711},
 }{
  raw,e:=os.ReadFile(lane.path);if e!=nil||len(raw)<lane.off+(2<<20){t.Fatal(e,len(raw))}
  data:=raw[lane.off:lane.off+(2<<20)]
  for _,native:=range []bool{false,true}{
   name:=fmt.Sprintf("%s-native%t",lane.name,native)
   t.Run(name,func(t *testing.T){
    old:=smallObjectSegments;smallObjectSegments=false
    defer func(){smallObjectSegments=old}()
    dir:=ma2008Seed(t,data,native)
    s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
    defer s.Close()
    _,got,e:=s.GetObject("b","source");if e!=nil||!bytes.Equal(got,data){t.Fatal("exact source replay",e)}
    var n int
    for _,p:=range s.packSnap().packs{
     if p.open||p.size<1<<14||p.size>8<<20{continue}
     _,es,e:=loadPackFile(p.path);if e!=nil{t.Fatal(e)}
     if !slices.ContainsFunc(es,func(x packEntry)bool{
      if native{return x.codec==packCodecNative}
      return x.codec==packCodecBlocked
     }){continue}
     var blocked,dict int
     for _,x:=range es{
      if isBlockedCodec(x.codec){blocked++}
      if x.codec==packCodecDict||x.codec==packCodecNativeDict{dict++}
     }
     bb,e:=os.ReadFile(p.path);if e!=nil{t.Fatal(e)}
     path:=filepath.Join(root,p.id+packFileSuffix)
     if e=os.WriteFile(path,bb,0600);e!=nil{t.Fatal(e)}
     f,e:=os.Open(path);if e!=nil{t.Fatal(e)}
     for _,off:=range []int64{0,remotePageBytes-137}{
      ref,e:=buildRemoteReadIndex(f,p.size,p.id,off);if e!=nil||len(ref)==0{t.Fatal("valid remote index",e)}
      for rep:=range 4{for step:=range 2{
       next:=(rep+step)%2!=0
       r:=&ma2005ReadAt{r:f}
       var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
       start:=ma2005CPU()
       var out []byte
       if next{out,e=ma2008BuildRemoteReadIndex(r,p.size,p.id,off)}else{out,e=ma2005BuildRemoteReadIndex(r,p.size,p.id,off)}
       cpu:=ma2005CPU()-start;runtime.ReadMemStats(&b)
       if e!=nil||!bytes.Equal(out,ref){t.Fatal("exact derived index",e)}
       t.Logf("MA2008 row %s offset=%d rep=%d next=%t blocked=%d dict=%d pack=%d read_calls=%d read_bytes=%d alloc=%d cpu_ns=%d",
        name,off,rep,next,blocked,dict,p.size,r.calls,r.bytes,b.TotalAlloc-a.TotalAlloc,cpu.Nanoseconds())
      }}
     }
     if e=f.Close();e!=nil{t.Fatal(e)}
     n++;break
    }
    if n==0{t.Fatal("required actual format not found",name)}
   })
  }
 }
}
