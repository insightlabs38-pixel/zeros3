//go:build linux

package main

import(
 "bytes"
 "fmt"
 "io"
 "math/rand/v2"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestMA2224OffloadResumesInlineAndPagedMultipart(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 g1CDCSpecific(t,"layout")
 r:=newDF22Remote(t)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 mustOK(t,s.enableMultipartPages())
 svc,signer:=newTestServerAndSignerFor(t,s)
 srv:=httptest.NewServer(svc)
 type item struct{key,id string;data []byte;paged bool}
 var all []item
 for i,n:=range []int{1200<<10,16<<20}{
  key:=fmt.Sprintf("active-%d",i)
  upload,e:=s.CreateMultipartUpload("b",key,"application/octet-stream",nil);mustOK(t,e)
  data:=make([]byte,n)
  rng:=rand.New(rand.NewPCG(2224,uint64(i+1)))
  for j:=range data{data[j]=byte(rng.Uint32())}
  path:=fmt.Sprintf("/b/%s?partNumber=1&uploadId=%s",key,upload)
  rsp:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodPut,path,data,nil)
  rsp.Body.Close()
  if rsp.StatusCode!=http.StatusOK{t.Fatal("expected uploaded candidate part",i,rsp.StatusCode)}
  all=append(all,item{key,upload,data,i==1})
 }
 srv.Close();mustOK(t,s.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
 s,e=OpenStore(dir);mustOK(t,e)
 opt:=DefaultRemoteOffloadOptions();opt.Apply=true
 rep,e:=s.remoteOffload(opt);mustOK(t,e)
 if rep.Packs<1||rep.VerifyBytes!=rep.ObjectBytes{t.Fatal("active part storage did not offload and verify",rep)}
 mustOK(t,s.Close())
 s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 rs,e:=remoteStoreFor(dir);mustOK(t,e)
 begin:=rs.snapshot()
 for _,x:=range all{
  parts,e:=s.ListParts("b",x.key,x.id);mustOK(t,e)
  if len(parts)!=1||(parts[0].pages!="")!=x.paged{t.Fatal("inline versus paged part not exercised",x.key,len(parts),x.paged)}
  _,_,e=s.CompleteMultipartUpload("b",x.key,x.id,[]completedPart{{PartNumber:1,ETag:parts[0].etag}});mustOK(t,e)
 }
 svc,signer=newTestServerAndSignerFor(t,s)
 srv=httptest.NewServer(svc);defer srv.Close()
 for _,x:=range all{
  rsp:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodGet,"/b/"+x.key,nil,nil)
  buf,e:=io.ReadAll(rsp.Body);rsp.Body.Close()
  if e!=nil||rsp.StatusCode!=http.StatusOK||!bytes.Equal(buf,x.data){t.Fatal("exact resumed signed object",x.key,e)}
 }
 got:=remoteStatsDelta(rs.snapshot(),begin)
 if got.GetBytes==0{t.Fatal("resumed objects did not touch the origin")}
 t.Logf("MA2224 exact signed=2 offloaded_packs=%d verified_bytes=%d origin_gets=%d origin_bytes=%d",rep.Packs,rep.VerifyBytes,got.Gets,got.GetBytes)
}
