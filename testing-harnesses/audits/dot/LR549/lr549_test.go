package main
import(
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestLR549VerifiedListingTrace(t *testing.T){
 defer func(){lr549Probe=nil}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 for i:=range 4096{
  if i>0 && i%128==0{s.sealSegments()}
  _,e=s.PutObject("b",fmt.Sprintf("group-%02d/item-%04d",i/256,i),[]byte("trace object fixture"),"application/octet-stream",nil);mustOK(t,e)
 }
 mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
 s,e=openStore(root,false,true);mustOK(t,e);defer s.Close()
 h,signer:=newTestServerAndSignerFor(t,s)
 seen:=map[[32]byte]int{}
 want:=map[string][32]byte{}
 for _,l:=range []string{"repeat","sweep","interleave"}{
  s.purgeReadCaches()
  var ids []string
  for r:=range 32{
   ids=ids[:0]
   lr549Probe=func(sum [32]byte,hit bool){
    id,ok:=seen[sum]
    if !ok{id=len(seen);seen[sum]=id}
    if hit {ids=append(ids,fmt.Sprintf("%d:h",id))}else{ids=append(ids,fmt.Sprint(id))}
   }
   grp:=0
   if l=="sweep"{grp=r%16}
   if l=="interleave" && r%3!=0 {grp=1+(r*7)%15}
   uri:=fmt.Sprintf("/b?list-type=2&max-keys=256&prefix=group-%02d%%2F",grp)
   req:=httptest.NewRequest(http.MethodGet,uri,nil)
   p,q,_:=strings.Cut(uri,"?")
   signTestRequest(t,req,signer,p,q,nil,time.Now(),nil)
   w:=httptest.NewRecorder();h.ServeHTTP(w,req)
   if w.Code!=200||len(ids)!=256{t.Fatal("invalid signed list trace",l,r,w.Code,len(ids))}
   checksum:=sha256.Sum256(w.Body.Bytes())
   if prior,ok:=want[uri];ok&&prior!=checksum{t.Fatal("identical signed request has different result",l,r)}else{want[uri]=checksum}
   // Identity ordinals refer to complete digests, not truncated hashes.
   t.Logf("LR549 row lane=%s request=%d group=%d proof=%x trace=%s",l,r,grp,checksum,strings.Join(ids,","))
  }
 }
}
