//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestMA2317VerifiedSpanLifecycle(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","")
 oldCache,oldDisk,oldSmall:=chunkCacheDefaultBytes,remoteDiskCacheBytes,smallObjectSegments
 chunkCacheDefaultBytes,remoteDiskCacheBytes,smallObjectSegments=2<<20,0,false
 defer func(){chunkCacheDefaultBytes,remoteDiskCacheBytes,smallObjectSegments=oldCache,oldDisk,oldSmall}()
 af,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz"));mustOK(t,e)
 g,e:=gzip.NewReader(af);mustOK(t,e)
 all,e:=io.ReadAll(g);mustOK(t,e);mustOK(t,g.Close());mustOK(t,af.Close())
 dir:=t.TempDir()
 local,e:=OpenStore(dir);mustOK(t,e)
 if local.ccache.budget!=2<<20||local.ccache.spanBudget!=0{t.Fatal("ordinary local-only store budget changed")}
 mustOK(t,local.CreateBucket("b"))
 payloads:=make([][]byte,32)
 for i:=range payloads{
  a:=i*(len(all)-(260<<10))/31
  payloads[i]=all[a:a+(260<<10)]
  _,e:=local.PutObject("b",fmt.Sprintf("k%02d",i),payloads[i],"application/octet-stream",nil);mustOK(t,e)
 }
 local.sealSegments();mustOK(t,local.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 res,e:=repackStore(dir,repackOptions{TargetBytes:2<<20,MaxLivePercent:100,Compress:true,Recompress:true,Tier:"cold"});mustOK(t,e)
 if res.PacksRewritten==0{t.Fatal("fixture did not create native cold packs")}
 remote:=newDF22Remote(t)
 tmp:=df23Offload(t,dir,remote,"");mustOK(t,tmp.Close())
 if v,ok:=remoteStores.LoadAndDelete(filepath.Clean(dir));ok{v.(*remoteStore).http.CloseIdleConnections()}
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 if s.ccache.spanBudget!=256<<10||s.ccache.budget+s.ccache.spanBudget!=2<<20{t.Fatal("remote Store did not keep total decoded budget",s.ccache.budget,s.ccache.spanBudget)}
 if s.ccache.spans.bytes!=0{t.Fatal("fresh Store inherited cached spans")}
 rs,e:=remoteStoreFor(dir);mustOK(t,e)
 creds:=Credentials{AccessKeyID:"AKIA2317LOOPBACKONLY",SecretAccessKey:"MA2317SyntheticSigningKeyLocalOnly001"}
 signer:=testSigner{accessKey:creds.AccessKeyID,secretKey:creds.SecretAccessKey,region:"us-east-1"}
 hs:=httptest.NewServer(NewServer(s,creds,"us-east-1"));defer hs.Close()
 c:=hs.Client()
 read:=func(i int){
  idx:=i*13%len(payloads)
  v:=payloads[idx]
  lo:=i*19661%(len(v)-4096)
  req:=mustSignedRequest(t,signer,http.MethodGet,hs.URL+fmt.Sprintf("/b/k%02d",idx),nil)
  req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095))
  resp,e:=c.Do(req);mustOK(t,e)
  data,e:=io.ReadAll(resp.Body);mustOK(t,e);mustOK(t,resp.Body.Close())
  if resp.StatusCode!=http.StatusPartialContent||!bytes.Equal(data,v[lo:lo+4096]){t.Fatal("signed 4KiB response changed",idx,resp.StatusCode)}
 }
 wave:=func(){
  for i:=range 48{read(i)}
  until:=time.Now().Add(3*time.Second)
  for rs.ahead.Load()>0&&time.Now().Before(until){time.Sleep(time.Millisecond)}
  if rs.ahead.Load()>0{t.Fatal("prefetch did not settle")}
 }
 wave()
 sh:=&s.ccache.spans
 sh.mu.Lock()
 if sh.bytes==0||sh.bytes>s.ccache.spanBudget{t.Fatal("missing/bad cache charge",sh.bytes)}
 var tag,key [32]byte
 for k,entry:=range sh.m{key=k;tag=entry.tag;break}
 // CDC readers can be untagged; epoch fencing applies to both.
 sh.mu.Unlock()
 n0:=rs.snapshot().Gets
 wave()
 if delta:=rs.snapshot().Gets-n0;delta!=0{t.Fatalf("warm wave fetched %d GETs",delta)}
 sh.mu.Lock()
 if entry:=sh.m[key];entry!=nil{entry.born=cacheNow()-int64(cacheRevalidateAfter)-1}else{t.Fatal("fixture entry evicted too early")}
 sh.mu.Unlock()
 m:=&manifestReader{s:s,cc:s.ccache,m:&servedManifest{sha:tag},epoch:s.ccache.epoch.Load(),agen:s.auth.gen.Load()}
 if got:=m.getShortSpan(key);got!=nil{t.Fatal("expired exact slice still served")}
 s.purgeReadCaches()
 sh.mu.Lock()
 if sh.bytes!=0{t.Fatal("global read cache purge left narrow data",sh.bytes)}
 sh.mu.Unlock()
 wave()
 sh.mu.Lock()
 if sh.bytes==0{t.Fatal("post-purge real reads did not refill spans")}
 sh.mu.Unlock()
 if tag!=([32]byte{}){s.retired.note(tag)}
 s.purgeServingCaches()
 sh.mu.Lock()
 if sh.bytes!=0{t.Fatal("precise serving purge left narrow data",sh.bytes)}
 sh.mu.Unlock()
 if got:=m.getShortSpan(key);got!=nil{t.Fatal("old reader epoch could use previous copied slice")}
 // Exercise the tagged refusal as well as the real reader's epoch purge.
 tagged:=&manifestReader{s:s,cc:s.ccache,m:&servedManifest{sha:sha256.Sum256([]byte("MA2317 synthetic retired manifest tag"))},epoch:s.ccache.epoch.Load(),agen:s.auth.gen.Load()}
 taggedKey:=sha256.Sum256([]byte("MA2317 synthetic narrow key for the already-verified first 4096 bytes"))
 tagged.putShortSpan(taggedKey,payloads[0][:4096])
 if !bytes.Equal(tagged.getShortSpan(taggedKey),payloads[0][:4096]){t.Fatal("tagged cache control failed")}
 s.purgeServingCaches()
 fresh:=&manifestReader{s:s,cc:s.ccache,m:tagged.m,epoch:s.ccache.epoch.Load(),agen:s.auth.gen.Load()}
 fresh.putShortSpan(taggedKey,payloads[0][:4096])
 if tagged.getShortSpan(taggedKey)!=nil || !bytes.Equal(fresh.getShortSpan(taggedKey),payloads[0][:4096]){t.Fatal("epoch fence failed with a present key")}
 s.retired.note(tagged.m.sha)
 if fresh.getShortSpan(taggedKey)!=nil{t.Fatal("retired tagged slice still eligible")}
 s.purgeServingCaches()
 // A fresh current object with the same key must not reuse the old range.
 payloads[0]=bytes.Repeat([]byte("replacement after verified partial cache"),2000)
 _,e=s.PutObject("b","k00",payloads[0],"application/octet-stream",nil);mustOK(t,e)
 read(0)
}
