package main
import("cmp";"encoding/xml";"fmt";"net/http";"net/http/httptest";"net/url";"slices";"testing";"time")
func TestMA1617FlatPagesAfterRestart(t *testing.T){
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 type row struct{k,id string}
 var all []row
 for i:=range 420{
  key:=fmt.Sprintf("prefix-µ-%03d/x",(i*247)%89)
  id,e:=s.CreateMultipartUpload("b",key,"application/octet-stream",nil);mustOK(t,e)
  all=append(all,row{key,id})
 }
 mustOK(t,s.Close())
 s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 slices.SortFunc(all,func(a,b row)int{if x:=cmp.Compare(a.k,b.k);x!=0{return x};return cmp.Compare(a.id,b.id)})
 handler,signer:=newTestServerAndSignerFor(t,s)
 var key,id string
 done,pages:=0,0
 for {
  p:=url.Values{"uploads":{""},"max-uploads":{"17"}}
  if key!=""{p.Set("key-marker",key);p.Set("upload-id-marker",id)}
  query:=p.Encode();q:=httptest.NewRequest(http.MethodGet,"/b?"+query,nil)
  signTestRequest(t,q,signer,"/b",query,nil,time.Now(),nil)
  got:=httptest.NewRecorder();handler.ServeHTTP(got,q)
  if got.Code!=http.StatusOK{t.Fatal("signed list failed",got.Code,got.Body.String())}
  var d listMultipartUploadsResult
  mustOK(t,xml.Unmarshal(got.Body.Bytes(),&d))
  if len(d.Upload)==0||len(d.Upload)>17||len(d.CommonPrefixes)!=0||done+len(d.Upload)>len(all){t.Fatal("incorrect flat page size")}
  for _,u:=range d.Upload{
   if u.Key!=all[done].k||u.UploadId!=all[done].id{t.Fatal("flat order changed",done,u)}
   done++
  }
  pages++
  if !d.IsTruncated {break}
  if d.NextKeyMarker!=all[done-1].k||d.NextUploadIdMarker!=all[done-1].id{t.Fatal("compound marker changed",done)}
  key,id=d.NextKeyMarker,d.NextUploadIdMarker
 }
 if done!=len(all){t.Fatalf("traversal stopped at %d of %d",done,len(all))}
 t.Logf("MA1617 exact signed=%d uploads=%d",pages,done)
}
