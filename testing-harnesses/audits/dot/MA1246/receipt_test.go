package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)
type ma1246At struct{ io.ReaderAt; n atomic.Int64 }
func(a *ma1246At)ReadAt(b []byte,off int64)(int,error){n,e:=a.ReaderAt.ReadAt(b,off);a.n.Add(int64(n));return n,e}
type ma1246Transport struct{base http.RoundTripper; calls,size atomic.Int64}
func(tr *ma1246Transport)RoundTrip(req *http.Request)(*http.Response,error){
 if req.Method==http.MethodPut{tr.calls.Add(1);tr.size.Add(req.ContentLength)}
 return tr.base.RoundTrip(req)
}
func TestMA1246SinglePackUpload(t *testing.T){
 src,e:=os.ReadFile("../../lr430/inputs/nginx-1.28.0.tar.gz");mustOK(t,e)
 for _,count:=range []int{7,40,127}{t.Run(fmt.Sprint(count),func(t *testing.T){
  local,e:=OpenStore(t.TempDir());mustOK(t,e);defer local.Close()
  builder,e:=local.newPackBuilder(tierCold,nil,count);mustOK(t,e)
  block:=make([]byte,128<<10)
  for i:=range count{
   off:=i*175733%(len(src)-len(block))
   copy(block,src[off:]);binary.LittleEndian.PutUint64(block,uint64(count*4096+i))
   builder.Add(sha256.Sum256(block),block)
  }
  path,records,e:=builder.Finish();mustOK(t,e)
  sealed:=filepath.Join(t.TempDir(),fmt.Sprintf("%x%s",builder.sum,packFileSuffix))
  mustOK(t,os.Rename(path,sealed));path=sealed
  _,parsed,e:=loadPackFile(path);mustOK(t,e)
  if len(parsed)!=len(records)||len(records)!=count{t.Fatal("invalid native pack fixture")}
  f,e:=os.Open(path);mustOK(t,e);defer f.Close()
  info,e:=f.Stat();mustOK(t,e);n:=info.Size()
  if n>=remotePartBytes||n<512<<10{t.Fatal("single upload range not covered",n)}
  key:=fmt.Sprintf("packs/%x%s",builder.sum,packFileSuffix)
  for pair:=range 5{for arm:=range 2{mode:=(pair+arm)%2;t.Run(fmt.Sprintf("%d/%d",pair,mode),func(t *testing.T){
   backend:=newDF22Remote(t);root:=t.TempDir();df22Init(t,root,backend,"ma1246")
   rs,e:=remoteStoreFor(root);mustOK(t,e);defer closeRemoteStore(root)
   tr:=&ma1246Transport{base:rs.http.Transport};if tr.base==nil{tr.base=http.DefaultTransport}
   orig:=rs.http;copyClient:=*orig;copyClient.Transport=tr;copyClient.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
   rs.http=&copyClient;defer func(){rs.http=orig}()
   ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
   source:=&ma1246At{ReaderAt:f};var view ma1232View;view.add(source,n)
   // Both offload forms must establish the whole-object proof before uploading.
   h:=sha256.New();_,e=io.Copy(h,io.NewSectionReader(&view,0,n));mustOK(t,e)
   want:=h.Sum(nil)
   var a,z runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
   start:=time.Now()
   if mode==0{
    mustOK(t,rs.upload(ctx,key,io.NewSectionReader(&view,0,n),n))
   }else{ma1232PutPart(t,ctx,rs,key,"",&view,0,n,hex.EncodeToString(want))}
   wall:=time.Since(start);runtime.ReadMemStats(&z)
   got,e:=rs.head(ctx,key);mustOK(t,e);if n!=got{t.Fatal("signed HEAD differs",n,got)}
   out:=sha256.New();mustOK(t,rs.stream(ctx,key,n,func()io.Writer{return out}))
   if !bytes.Equal(want,out.Sum(nil))||tr.calls.Load()!=1||tr.size.Load()!=n||source.n.Load()!=2*n{t.Fatal("transfer accounting or digest differs")}
   t.Logf("records=%d pair=%d mode=%d bytes=%d requests=1 source=%d alloc=%d wall_ns=%d sha=%x",count,pair,mode,n,source.n.Load(),z.TotalAlloc-a.TotalAlloc,wall.Nanoseconds(),want)
  })}}
 })}
}
