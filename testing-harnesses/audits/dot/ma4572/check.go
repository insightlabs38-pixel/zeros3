package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
 "time"
)

const ma4572Route="/_zeros3/audit/manifest-demo"
const ma4572MaxRows=32
const ma4572FrameMax=8<<20
const ma4572TotalMax=16<<20
type ma4572Key struct{UUID,SHA string}

func ma4572Server(s *Server,w http.ResponseWriter,r *http.Request){
 raw,q:=splitRawRequestURI(r.RequestURI)
 if raw!=ma4572Route{s.ServeHTTP(w,r);return}
 payload,e:=s.authenticate(r,raw,q)
 if e!=nil||r.Method!=http.MethodPost{w.WriteHeader(http.StatusForbidden);return}
 check,e:=parsePayloadCheck(r,payload.sha256)
 if e!=nil||!check.signed||check.bindPayload(r,payload)!=nil{w.WriteHeader(http.StatusForbidden);return}
 b,ok:=readBufferedBodyLimit(w,r,raw,check,8<<10)
 if !ok{return}
 var keys []ma4572Key
 if json.Unmarshal(b,&keys)!=nil||len(keys)==0||len(keys)>ma4572MaxRows{
  w.WriteHeader(http.StatusBadRequest);return
 }
 sums:=make([][32]byte,len(keys))
 for i,k:=range keys{
  sums[i],e=decodeHexSHA256(k.SHA)
  if e!=nil||!validSnapshotID(k.UUID){w.WriteHeader(http.StatusBadRequest);return}
 }
 w.Header().Set("Content-Type","application/octet-stream")
 // Header gives a stable version and exact roster size even for absent rows.
 if _,e=w.Write(append([]byte("MA57"),byte(len(keys))));e!=nil{return}
 left:=ma4572TotalMax
 h:=&packHandles{fds:&s.store.fds};defer h.close()
 for i,k:=range keys{
  v,proof,e:=s.store.loadManifestBytesV(k.UUID,sums[i],h)
  if e!=nil||len(v)>ma4572FrameMax||len(v)>left||(!proof&&sha256.Sum256(v)!=sums[i]){v=nil}
  var prefix [4]byte
  binary.LittleEndian.PutUint32(prefix[:],uint32(len(v)))
  if _,e=w.Write(prefix[:]);e!=nil{return}
  if len(v)>0{
   if _,e=w.Write(v);e!=nil{return}
   left-=len(v)
  }
 }
}

func ma4572Fetch(t *testing.T,cfg syncClientConfig,keys []ma4572Key)([][]byte,error){
 req,e:=json.Marshal(keys);if e!=nil{return nil,e}
 resp,e:=cfg.signAndDoStream(t.Context(),http.MethodPost,ma4572Route,req,nil)
 if e!=nil{return nil,e}
 defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return nil,fmt.Errorf("batch status %d",resp.StatusCode)}
 var head [5]byte
 if _,e=io.ReadFull(resp.Body,head[:]);e!=nil||string(head[:4])!="MA57"||int(head[4])!=len(keys){
  return nil,fmt.Errorf("batch header")
 }
 left:=ma4572TotalMax
 out:=make([][]byte,len(keys))
 for i,k:=range keys{
  var prefix [4]byte
  if _,e=io.ReadFull(resp.Body,prefix[:]);e!=nil{return nil,e}
  n:=uint64(binary.LittleEndian.Uint32(prefix[:]))
  if n==0{continue}
  if n>ma4572FrameMax||n>uint64(left){return nil,fmt.Errorf("batch frame limit")}
  v:=make([]byte,int(n))
  if _,e=io.ReadFull(resp.Body,v);e!=nil{return nil,e}
  sum:=sha256.Sum256(v)
  var m manifestV1
  if hex.EncodeToString(sum[:])!=k.SHA||unmarshalManifest(v,&m)!=nil||m.ManifestUUID!=k.UUID{
   return nil,fmt.Errorf("unverified manifest result")
  }
  out[i]=v;left-=len(v)
 }
 var extra [1]byte
 if _,e=io.ReadFull(resp.Body,extra[:]);e!=io.EOF{return nil,fmt.Errorf("batch tail did not end exactly")}
 return out,nil
}

func TestMA4572BatchManifestPrototype(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 dir:=t.TempDir()
 s,e:=OpenStore(dir);must(e);defer s.Close()
 creds:=Credentials{AccessKeyID:"MA4572",SecretAccessKey:"loopback-only"}
 var keys []ma4572Key
 var oracle [][]byte
 empty:=sha256.Sum256(nil)
 for i:=1;i<=384;i++{
  id:=fmt.Sprintf("%08x-0058-4ff0-9000-%012x",i,i)
  n:=16+(39*i)%211
  if i==200 {n=240000} // one legitimate large row is served by the point fallback
  m:=manifestV1{ManifestFormatVersion:manifestFormatVersion,CDCFormatVersion:cdcFormatVersion,
   HashAlgorithm:"sha256",ManifestUUID:id,TotalLength:int64(n)*32768,
   ObjectSHA256:fmt.Sprintf("%x",empty),CreatedAt:time.Unix(0,0).UTC(),Chunks:make([]chunkRef,n)}
  for j:=range m.Chunks {m.Chunks[j]=chunkRef{SHA256:m.ObjectSHA256,Length:32768}}
  var body []byte
  if i%17==0 {body,e=json.Marshal(m)} else {body,e=encodeBinaryManifest(m)}
  must(e)
  if i%97!=0 {
   must(os.WriteFile(filepath.Join(dir,"manifests",id+".json"),body,0600))
   oracle=append(oracle,body)
  }else{
   oracle=append(oracle,nil)
  }
  keys=append(keys,ma4572Key{id,fmt.Sprintf("%x",sha256.Sum256(body))})
 }
 native:=NewServer(s,creds,"us-east-1")
 var requests atomic.Int64
 r:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  requests.Add(1)
  time.Sleep(time.Millisecond)
  ma4572Server(native,w,r)
 }))
 defer r.Close()
 cfg:=syncClientConfig{Endpoint:r.URL,Creds:creds,Region:"us-east-1",HTTPClient:r.Client()}
 verify:=func(i int,x []byte){
  t.Helper()
  if !bytes.Equal(x,oracle[i]){t.Fatal("nonexact manifest",i)}
 }
 point:=func(i int)[]byte{
  t.Helper()
  k:=keys[i];sum,e:=decodeHexSHA256(k.SHA);must(e)
  x,e:=fetchRepairManifest(t.Context(),cfg,k.UUID,sum)
  if e!=nil&&oracle[i]!=nil{t.Fatal("point failure",i,e)}
  return x
 }
 for alt:=0;alt<2;alt++{
  before:=requests.Load()
  start:=time.Now()
  fallback:=0
  if alt==0{
   for i:=range keys{verify(i,point(i))}
  }else{
   for off:=0;off<len(keys);off+=ma4572MaxRows{
    x,e:=ma4572Fetch(t,cfg,keys[off:min(off+ma4572MaxRows,len(keys))]);must(e)
    for i,b:=range x{
     if b==nil{fallback++;b=point(off+i)}
     verify(off+i,b)
    }
   }
   if fallback!=4{t.Fatal("lost per-manifest outcome",fallback)}
  }
  t.Logf("MA4572 batch=%t requests=%d exact=%d fallback=%d paced_loopback_ms=%d",alt!=0,requests.Load()-before,len(keys),fallback,time.Since(start).Milliseconds())
 }
}
