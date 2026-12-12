package main

import (
 "bytes"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

type ma2005ReadAt struct{r io.ReaderAt;calls,bytes int64}
func (r *ma2005ReadAt) ReadAt(p []byte,off int64)(int,error){
 k,e:=r.r.ReadAt(p,off);r.calls++;r.bytes+=int64(k);return k,e
}
func ma2005CPU()time.Duration{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)};return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestMA2005RemoteIndexHeaderReuse(t *testing.T){
 root,e:=os.MkdirTemp(os.Getenv("MA2005_EXT4"),"read-index-geometry-");if e!=nil{t.Fatal(e)}
 defer os.RemoveAll(root)
 var fs syscall.Statfs_t
 if e=syscall.Statfs(root,&fs);e!=nil||fs.Type!=0xef53{t.Fatalf("ext4 required %#x %v",fs.Type,e)}
 rawDir,_:=df38Store(t,5)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 blockedDir:=t.TempDir()
 s,e:=OpenStore(blockedDir);if e!=nil{t.Fatal(e)}
 b5PutAll(t,s,map[string][]byte{"a":b5Text(31,3<<20),"b":b5Text(32,1<<20)})
 if e=s.Close();e!=nil{t.Fatal(e)}
 b5Repack(t,blockedDir,repackOptions{BlockLog:14})
 for _,lane:=range []struct{name,dir string}{{"raw",rawDir},{"blocked",blockedDir}}{
  t.Run(lane.name,func(t *testing.T){
   s,e:=OpenStore(lane.dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   var tested int
   for _,p:=range s.packSnap().packs{
    if p.open||p.size<1<<16||p.size>8<<20{continue}
    _,es,e:=loadPackFile(p.path);if e!=nil{t.Fatal(e)}
    if lane.name=="blocked"&&!slices.ContainsFunc(es,func(x packEntry)bool{return isBlockedCodec(x.codec)}){continue}
    var blocked,dictionaries int
    for _,x:=range es {
     if isBlockedCodec(x.codec){blocked++}
     if x.codec==packCodecDict||x.codec==packCodecNativeDict{dictionaries++}
    }
    t.Logf("MA2005 geometry %s pack=%d blocked=%d dictionaries=%d",lane.name,p.size,blocked,dictionaries)
    name:=filepath.Join(root,p.id+packFileSuffix)
    blob,e:=os.ReadFile(p.path);if e!=nil{t.Fatal(e)}
    if e=os.WriteFile(name,blob,0600);e!=nil{t.Fatal(e)}
    f,e:=os.Open(name);if e!=nil{t.Fatal(e)}
    offsets:=[]int64{0,37,remotePageBytes-233}
    for _,offset:=range offsets{
     want,e:=buildRemoteReadIndex(f,p.size,p.id,offset);if e!=nil{t.Fatal(e)}
     if len(want)==0{continue}
     for rep:=range 4{for step:=range 3{
      mode:=(rep+step)%3
      reader:=&ma2005ReadAt{r:f}
      var a,b runtime.MemStats
      runtime.GC();runtime.ReadMemStats(&a);start:=ma2005CPU()
      var v []byte;var err error
      switch mode{
      case 0:v,err=buildRemoteReadIndex(reader,p.size,p.id,offset)
      case 1:v,err=ma2002BuildRemoteReadIndex(reader,p.size,p.id,offset)
      case 2:v,err=ma2005BuildRemoteReadIndex(reader,p.size,p.id,offset)
      }
      cpu:=ma2005CPU()-start;runtime.ReadMemStats(&b)
      if err!=nil||!bytes.Equal(v,want){t.Fatalf("exact index mismatch mode=%d %v",mode,err)}
      t.Logf("MA2005 row %s file=%d offset=%d mode=%d rep=%d pack_size=%d index_size=%d read_calls=%d read_bytes=%d cpu_ns=%d alloc=%d",
       lane.name,tested,offset,mode,rep,p.size,len(want),reader.calls,reader.bytes,cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
     }}
    }
    if e=f.Close();e!=nil{t.Fatal(e)}
    tested++
    if tested==2{break}
   }
   if tested==0{t.Fatal("need at least one valid ordinary pack")}
  })
 }
}
