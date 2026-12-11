package main

import(
 "bytes"
 "compress/gzip"
 "debug/elf"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestMA1571NativeFramesPhysical(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 old:=remoteCacheBytes
 defer func(){remoteCacheBytes=old}()
 root:=os.Getenv("MA1571_WORKSPACE")
 read:=func(name string,expand bool,n int64)[]byte{
  f,e:=os.Open(filepath.Join(root,name));mustOK(t,e);defer f.Close()
  var rd io.Reader=f
  if expand{g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close();rd=g}
  b,e:=io.ReadAll(io.LimitReader(rd,n));mustOK(t,e)
  if int64(len(b))!=n{t.Fatal("short fixture",name,len(b),n)}
  return b
 }
 x,e:=os.Executable();mustOK(t,e)
 ef,e:=elf.Open(x);mustOK(t,e)
 elfData:=make([]byte,1<<20)
 _,e=ef.Section(".text").ReadAt(elfData,1<<20);mustOK(t,e)
 mustOK(t,ef.Close())
 bodies:=map[string][]byte{
  "nginx":read("lr430/inputs/nginx-1.28.0.tar.gz",true,4<<20),
  "curl":read("lr430/inputs/curl-8.14.1.tar.gz",true,4<<20),
  "elf":elfData,
  "raw-archive":read("ma1510/corpus/git-2.51.3.tar.xz",false,2<<20),
 }
 keys:=[]string{"curl","nginx","elf","raw-archive"}
 for _,log:=range []uint8{16,17,14}{
  t.Run(fmt.Sprint(log),func(t *testing.T){
   remoteCacheBytes=0
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   b5PutAll(t,s,bodies)
   mustOK(t,s.Close())
   _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   st:=time.Now()
   b5Repack(t,dir,repackOptions{Tier:"cold",BlockLog:log})
   repackNs:=time.Since(st).Nanoseconds()
   s,e=OpenStore(dir);mustOK(t,e)
   var logical,physical int64
   var native,dictionaries int
   for _,p:=range s.packSnap().packs{
    if p.tier!=tierCold{continue}
    logical+=p.size;physical+=allocatedBytes(p.path)
    _,rows,e:=loadPackFile(p.path);mustOK(t,e)
    f,e:=openPackScan(p.path);mustOK(t,e)
    for _,row:=range rows{
     if row.codec==packCodecNativeDict{dictionaries++}
     if row.codec!=packCodecNative{continue}
     var b [1]byte
     _,e=f.ReadAt(b[:],int64(row.off));mustOK(t,e)
     if b[0]!=log{t.Fatal("native fixture used other width",log,b[0])}
     native++
    }
    mustOK(t,f.Close())
   }
   if logical==0||physical==0{t.Fatal("no cold pack bytes")}
   t.Logf("MA1571 pack log=%d logical=%d physical=%d native=%d dictionary_copies=%d repack_ns=%d",log,logical,physical,native,dictionaries,repackNs)
   mustOK(t,s.Close())
   origin:=newDF22Remote(t)
   s=df23Offload(t,dir,origin,"")
   defer s.Close()
   rs,e:=remoteStoreFor(dir);mustOK(t,e)
   srv,signer:=newTestServerAndSignerFor(t,s)
   for _,lane:=range []struct{name string;width,n int}{
    {"sparse",4096,80},{"wide",65536,40},{"whole",0,4},
   }{
    before:=rs.snapshot()
    st:=time.Now()
    for i:=range lane.n{
     key:=keys[i%len(keys)]
     data:=bodies[key]
     uri:="/b/"+key
     req:=httptest.NewRequest(http.MethodGet,uri,nil)
     lo,hi:=0,len(data)
     code:=http.StatusOK
     if lane.width>0{
      lo=(i*297139+3717)%(len(data)-lane.width)
      hi=lo+lane.width
      code=http.StatusPartialContent
      req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,hi-1))
     }
     signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
     out:=httptest.NewRecorder()
     srv.ServeHTTP(out,req)
     if out.Code!=code||!bytes.Equal(data[lo:hi],out.Body.Bytes()){t.Fatal("signed response differs",log,lane.name,i,out.Code)}
    }
    d:=remoteStatsDelta(rs.snapshot(),before)
    if d.Gets==0{t.Fatal("expected remote data",log,lane.name)}
    t.Logf("MA1571 exact log=%d lane=%s signed=%d get_calls=%d wire=%d wall_ns=%d",log,lane.name,lane.n,d.Gets,d.GetBytes,time.Since(st).Nanoseconds())
   }
  })
 }
}
