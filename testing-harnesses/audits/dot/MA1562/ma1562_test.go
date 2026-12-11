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

func ma1562ClearIndexes(dir string) {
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

func TestMA1562RemoteSharedBudget(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1562_WORKSPACE")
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
 dir:=df23Native(t,bodies)
 defer ma1562ClearIndexes(dir)
 origin:=newDF22Remote(t)
 st:=df23Offload(t,dir,origin,"")
 var indexBytes int64
 for _,p:=range st.packSnap().packs{if b:=remoteBodyAt(p.path);b!=nil{indexBytes+=b.side.ReadIndexBytes}}
 if indexBytes==0{t.Fatal("missing remote read indexes")}
 t.Logf("MA1562 all_index_wire_bytes=%d",indexBytes)
 mustOK(t,st.Close())
 const total=int64(512<<10)
 limits:=[]int64{16<<10,128<<10,256<<10}
 for pair:=range 2{for o:=range limits{
  meta:=limits[(o+pair)%len(limits)]
  remoteReadIndexCacheBytes,remoteCacheBytes=meta,total-meta
  for _,kind:=range []string{"cyclic","skew"}{
   closeRemoteStore(dir)
   ma1562ClearIndexes(dir)
   s,e:=OpenStore(dir);mustOK(t,e)
   rs,e:=remoteStoreFor(dir);mustOK(t,e)
   srv,signer:=newTestServerAndSignerFor(t,s)
   for pass:=range 2{
    before:=rs.snapshot();start:=time.Now()
    for i:=range 80 {
     k:=keys[i%len(keys)]
     if kind=="skew"&&i%5!=4{k=keys[i%2]}
     src:=bodies[k]
     width:=4096
     if i%7==4{width=65536}
     at:=(i*22571+911)%(len(src)-width)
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
    remoteReadIndexes.Lock()
    for k,v:=range remoteReadIndexes.m{if strings.HasPrefix(k.path,dir+string(os.PathSeparator)){cached+=v.bytes}}
    remoteReadIndexes.Unlock()
    t.Logf("MA1562 exact trace=%s pair=%d meta=%d data=%d pass=%d signed=80 gets=%d bytes=%d index_wire=%d cached_page_bytes=%d wall_ns=%d",
     kind,pair,meta,remoteCacheBytes,pass,d.Gets,d.GetBytes,cached,d.CacheBytes,elapsed.Nanoseconds())
   }
   mustOK(t,s.Close())
  }
 }}
}
