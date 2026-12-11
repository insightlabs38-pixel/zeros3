package main

import(
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
 "time"
)

func ma1563ClearIndexes(dir string) {
 c:=&remoteReadIndexes
 c.Lock()
 defer c.Unlock()
 for k,v:=range c.m {
  if strings.HasPrefix(k.path,dir+string(os.PathSeparator)){
   c.used-=v.bytes
   delete(c.m,k)
  }
 }
 c.order=slices.DeleteFunc(c.order,func(k remoteReadIndexKey)bool{return strings.HasPrefix(k.path,dir+string(os.PathSeparator))})
}

func TestMA1563RemoteSharedBudget(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1563_WORKSPACE")
 oldMeta,oldData:=remoteReadIndexCacheBytes,remoteCacheBytes
 defer func(){remoteReadIndexCacheBytes,remoteCacheBytes=oldMeta,oldData}()
 load:=func(name string,expand bool)[]byte{
  f,e:=os.Open(filepath.Join(root,name));mustOK(t,e);defer f.Close()
  var rd io.Reader=f
  if expand {g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close();rd=g}
  out,e:=io.ReadAll(rd);mustOK(t,e)
  return out
 }
 bodies:=map[string][]byte{
  "a-nginx":load("lr430/inputs/nginx-1.28.0.tar.gz",true),
  "b-jq":load("lr442/inputs/jq-1.8.1.tar.gz",true),
  "c-git":load("ma1510/corpus/git-2.51.3.tar.xz",false),
  "d-ffmpeg":load("ma1510/corpus/ffmpeg-7.1.6.tar.xz",false),
 }
 keys:=[]string{"a-nginx","b-jq","c-git","d-ffmpeg"}
 dir:=t.TempDir()
 target,segments:=directPackTarget,smallObjectSegments
 directPackTarget,smallObjectSegments=512<<10,false
 defer func(){directPackTarget,smallObjectSegments=target,segments}()
 s,e:=OpenStore(dir);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 for _,k:=range keys {
  _,e:=s.PutObject("b",k,bodies[k],"application/octet-stream",nil);mustOK(t,e)
 }
 mustOK(t,s.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)

 defer ma1563ClearIndexes(dir)
 origin:=newDF22Remote(t)
 st:=df23Offload(t,dir,origin,"")
 var indexBytes int64
 nIndex:=0
 for _,p:=range st.packSnap().packs{if b:=remoteBodyAt(p.path);b!=nil{indexBytes+=b.side.ReadIndexBytes;if b.side.ReadIndexBytes>0{nIndex++}}}
 if indexBytes==0||nIndex<12{t.Fatal("missing remote read indexes")}
 t.Logf("MA1563 all_index_wire_bytes=%d distinct=%d",indexBytes,nIndex)
 mustOK(t,st.Close())
 const total=int64(512<<10)
 limits:=[]int64{8<<10,32<<10,128<<10}
 for pair:=range 2{for o:=range limits{
  meta:=limits[(o+pair)%len(limits)]
  remoteReadIndexCacheBytes,remoteCacheBytes=meta,total-meta
  for _,kind:=range []string{"cyclic","skew"}{
   closeRemoteStore(dir)
   ma1563ClearIndexes(dir)
   s,e:=OpenStore(dir);mustOK(t,e)
   rs,e:=remoteStoreFor(dir);mustOK(t,e)
   srv,signer:=newTestServerAndSignerFor(t,s)
   for pass:=range 2{
    before:=rs.snapshot();seenBefore:=ma1563IndexLoads.Load();start:=time.Now()
    for i:=range 80 {
     k:=keys[i%len(keys)]
     if kind=="skew"&&i%5!=4{k=keys[i%2]}
     src:=bodies[k]
     width:=4096
     if i%7==4{width=65536}
     at:=(i*301517+911)%(len(src)-width)
     uri:="/b/"+k
     req:=httptest.NewRequest(http.MethodGet,uri,nil)
     req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",at,at+width-1))
     signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
     got:=httptest.NewRecorder();srv.ServeHTTP(got,req)
     if got.Code!=http.StatusPartialContent||!bytes.Equal(got.Body.Bytes(),src[at:at+width]){t.Fatal("request body differs",meta,kind,pass,i)}
    }
    elapsed:=time.Since(start)
    max:=time.Now().Add(5*time.Second)
    for rs.ahead.Load()!=0&&time.Now().Before(max){time.Sleep(time.Millisecond)}
    if rs.ahead.Load()!=0{t.Fatal("background prefetch did not drain")}
    d:=remoteStatsDelta(rs.snapshot(),before)
    cached:=int64(0)
    entries:=0
    remoteReadIndexes.Lock()
    for k,v:=range remoteReadIndexes.m{if strings.HasPrefix(k.path,dir+string(os.PathSeparator)){cached+=v.bytes;entries++}}
    remoteReadIndexes.Unlock()
    t.Logf("MA1563 exact trace=%s pair=%d meta=%d data=%d pass=%d signed=80 gets=%d bytes=%d index_wire=%d index_entries=%d index_loads=%d cached_page_bytes=%d wall_ns=%d",
     kind,pair,meta,remoteCacheBytes,pass,d.Gets,d.GetBytes,cached,entries,ma1563IndexLoads.Load()-seenBefore,d.CacheBytes,elapsed.Nanoseconds())
   }
   mustOK(t,s.Close())
  }
 }}
}
