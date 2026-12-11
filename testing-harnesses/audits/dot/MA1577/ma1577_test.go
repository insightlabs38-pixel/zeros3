package main

import(
 "bytes"
 "compress/gzip"
 "debug/elf"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma1577CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1577ReadIndexBuilder(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1577_WORKSPACE")
 old:=remoteCacheBytes
 defer func(){remoteCacheBytes=old}()
 read:=func(name string,expand bool,n int64)[]byte{
  f,e:=os.Open(filepath.Join(root,name));mustOK(t,e);defer f.Close()
  var rd io.Reader=f
  if expand{g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close();rd=g}
  b,e:=io.ReadAll(io.LimitReader(rd,n));mustOK(t,e)
  if len(b)<1<<20{t.Fatal("short fixture",name,len(b))}
  return b
 }
 ef,e:=elf.Open(filepath.Join(runtime.GOROOT(),"pkg/tool",runtime.GOOS+"_"+runtime.GOARCH,"compile"));mustOK(t,e)
 elfData:=make([]byte,2<<20)
 _,e=ef.Section(".text").ReadAt(elfData,2<<20);mustOK(t,e)
 mustOK(t,ef.Close())
 bodies:=map[string][]byte{
  "libpng":read("lr442/inputs/libpng-1.6.51.tar.gz",true,4<<20),
  "jq":read("lr442/inputs/jq-1.8.1.tar.gz",true,4<<20),
  "compiler":elfData,
  "raw-archive":read("ma1510/corpus/ffmpeg-7.1.6.tar.xz",false,2<<20),
 }

 for _,log:=range []uint8{16,14}{
  dir:=t.TempDir()
  s,e:=OpenStore(dir);mustOK(t,e)
  b5PutAll(t,s,bodies);mustOK(t,s.Close())
  _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  b5Repack(t,dir,repackOptions{Tier:"cold",BlockLog:log})
  s,e=OpenStore(dir);mustOK(t,e)
  var logical,physical int64
  native:=0
  var packs []packInfo
  for _,p:=range s.packSnap().packs{
   if p.tier!=tierCold{continue}
   packs=append(packs,p)
   logical+=p.size;physical+=allocatedBytes(p.path)
   _,rows,e:=loadPackFile(p.path);mustOK(t,e)
   f,e:=openPackScan(p.path);mustOK(t,e)
   for _,row:=range rows{
    if row.codec!=packCodecNative{continue}
    var b [1]byte
    _,e=f.ReadAt(b[:],int64(row.off));mustOK(t,e)
    if b[0]!=log{t.Fatal("unexpected packed block log",b[0],log)}
    native++
   }
   mustOK(t,f.Close())
  }
  if native==0{t.Fatal("native path not exercised",log)}
  t.Logf("MA1577 pack log=%d logical=%d physical=%d native=%d",log,logical,physical,native)
  mustOK(t,s.Close())

  mustOK(t,os.RemoveAll(filepath.Join(dir,remoteDiskCacheDir)))
  for _,pi:=range packs {
   f,e:=os.Open(pi.path);mustOK(t,e)
   for _,off:=range []int64{0,10019}{
    golden,e:=buildRemoteReadIndex(f,pi.size,pi.id,off);mustOK(t,e)
    if len(golden)==0 {continue}
    for pair:=range 5{
     for k:=range 3{
      arm:=(pair+k)%3
      counted:=&ma1577Reader{f:f}
      var mem0,mem1 runtime.MemStats
      runtime.ReadMemStats(&mem0)
      cpu:=ma1577CPU(t)
      started:=time.Now()
      for range 8{
       var got []byte;var err error
       if arm==0 {got,err=buildRemoteReadIndex(counted,pi.size,pi.id,off)
       } else {got,err=ma1577Build(counted,pi.size,pi.id,off,arm==2)}
       mustOK(t,err)
       if !bytes.Equal(got,golden){t.Fatal("sidecar changed",log,off,arm)}
      }
      wall:=time.Since(started).Nanoseconds();used:=ma1577CPU(t)-cpu
      runtime.ReadMemStats(&mem1)
      t.Logf("MA1577 exact log=%d align=%d pair=%d arm=%d side=%d calls=%d bytes=%d cpu_ns=%d wall_ns=%d alloc=%d nalloc=%d",log,off,pair,arm,len(golden),counted.calls,counted.n,used,wall,mem1.TotalAlloc-mem0.TotalAlloc,mem1.Mallocs-mem0.Mallocs)
     }
    }
   }
   mustOK(t,f.Close())
  }
 }
}
type ma1577Reader struct{ f io.ReaderAt; calls,n int64 }
func (r *ma1577Reader)ReadAt(p []byte,off int64)(int,error){ n,e:=r.f.ReadAt(p,off);r.calls++;r.n+=int64(n);return n,e }
