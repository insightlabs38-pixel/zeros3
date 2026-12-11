package main
import("bytes";"crypto/md5";"crypto/sha256";"encoding/hex";"fmt";"net/http";"net/http/httptest";"sync/atomic";"testing";"time")
func TestMA1602MultipartReopen(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 // Use another release-like byte cohort and more parts than MA1600.
 block:=fb10AlignedPart(7001)
 final:=b4Body(7002,1<<20)
 want:=append(bytes.Repeat(block,11),final...)
 for _,proof:=range []bool{false,true}{
  dir:=t.TempDir();opts:=storeResearch{binary:true,multipartAdopt:proof,multipartPages:proof}
  s,e:=openStoreWithFeatures(dir,true,true,false,false,false,opts);mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  srv,signer:=newTestServerAndSignerFor(t,s)
  ts:=httptest.NewServer(srv)
  id,e:=s.CreateMultipartUpload("b","object","application/octet-stream",nil);mustOK(t,e)
  var parts []completedPart
  h:=md5.New()
  for i:=range 12{
   body:=block;if i==11{body=final}
   eTag:=fb10UploadPartHTTP(t,ts,signer,"object",id,i+1,body,nil)
   parts=append(parts,completedPart{i+1,eTag})
   part:=md5.Sum(body);h.Write(part[:])
  }
  wantTag:=hex.EncodeToString(h.Sum(nil))+"-12"
  ts.Close();mustOK(t,s.Close())
  s,e=openStoreWithFeatures(dir,true,true,false,false,false,opts);mustOK(t,e)
  var reads atomic.Int64
  old:=testHook;testHook=func(p string){if p==hookMultipartSourcePayload{reads.Add(1)}}
  _,m,e:=s.CompleteMultipartUpload("b","object",id,parts)
  testHook=old;mustOK(t,e)
  if m.ETag!=wantTag||m.TotalLength!=int64(len(want))||m.ObjectSHA256!=fmt.Sprintf("%x",sha256.Sum256(want))||proof!=(reads.Load()==0){
   t.Fatalf("multipart proof=%v tag=%s count=%d bytes=%d",proof,m.ETag,reads.Load(),m.TotalLength)
  }
  srv,signer=newTestServerAndSignerFor(t,s)
  for _,lo:=range []int{len(block)-1300,2*len(block)-97,11*len(block)-2300}{
   uri:="/b/object";q:=httptest.NewRequest(http.MethodGet,uri,nil)
   q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095));signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
   got:=httptest.NewRecorder();srv.ServeHTTP(got,q)
   if got.Code!=http.StatusPartialContent||!bytes.Equal(got.Body.Bytes(),want[lo:lo+4096]){t.Fatal("signed span changed",proof,lo)}
  }
  t.Logf("MA1602 exact proof=%t uploads=12 signed=3 chunks=%d bytes=%d completion_reads=%d",proof,len(m.Chunks),len(want),reads.Load())
  mustOK(t,s.Close())
 }
}
