package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "testing"
 "time"
)
func TestLR569LocalRawIndexRangeReads(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldRaw:=remoteRawBlockLog
 oldSeg:=smallObjectSegments
 smallObjectSegments=false
 defer func(){remoteRawBlockLog=oldRaw;smallObjectSegments=oldSeg;lr569Indexes=nil}()
 for _,rev:=range []int{0,2}{
  t.Run(fmt.Sprint(rev),func(t *testing.T){
   z,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d.zip",rev));mustOK(t,e)
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   _,e=s.PutObject("b","archive.zip",z,"application/zip",nil);mustOK(t,e)
   rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if !rr.OK(){t.Fatal("archive reachability changed")}
   _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierHot,TargetBytes:1<<20,MinBytes:1,PackSmall:true});mustOK(t,e)
   mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   h,signer:=newTestServerAndSignerFor(t,s)
   for _,log:=range []uint8{0,12,14}{
    lr569Indexes=nil
    var indexBytes,buildBytes int64
    num:=0
    if log!=0{
     remoteRawBlockLog=log
     lr569Indexes=map[string]*remoteReadIndex{}
     for _,p:=range s.packSnap().packs{
      if p.open{continue}
      f,e:=openPack(p.path);mustOK(t,e)
      before:=lr564PackBytes.Load()
      encoded,e:=buildRemoteReadIndex(f,p.size,p.id,0);mustOK(t,e)
      buildBytes+=lr564PackBytes.Load()-before
      mustOK(t,f.Close())
      if len(encoded)==0{continue}
      index,e:=parseRemoteReadIndex(encoded);mustOK(t,e)
      lr569Indexes[p.path]=index
      indexBytes+=int64(len(encoded))
      num+=len(index.entries)
     }
     if num==0{t.Fatal("native archive omitted local index controls")}
    }
    for _,n:=range []int64{4096,64<<10,512<<10}{
     var calls,stored int64
     for i:=range 18{
      off:=(int64(i)*12243+1177)*(int64(len(z))-n)/221330
      s.purgeReadCaches()
      uri:="/b/archive.zip"
      q:=httptest.NewRequest(http.MethodGet,uri,nil)
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
      signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      a,b:=lr564PackCalls.Load(),lr564PackBytes.Load()
      h.ServeHTTP(w,q)
      calls+=lr564PackCalls.Load()-a;stored+=lr564PackBytes.Load()-b
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),z[off:off+n]){t.Fatalf("archive bytes differ, status %d",w.Code)}
     }
     if calls==0||stored==0{t.Fatal("no local file evidence")}
     t.Logf("LR569 row rev=%d log=%d size=%d calls=%d bytes=%d index_entries=%d index_bytes=%d build_bytes=%d signed=18",rev,log,n,calls,stored,num,indexBytes,buildBytes)
    }
   }
   lr569Indexes=nil
  })
 }
}
