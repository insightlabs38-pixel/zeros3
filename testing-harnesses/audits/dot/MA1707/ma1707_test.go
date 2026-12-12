package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "testing"
 "time"
)
func TestMA1707MaintenanceBoundary(t *testing.T){
 orig:=smallObjectSegments
 defer func(){smallObjectSegments=orig}()
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,packed:=range []bool{false,true}{
  t.Run(fmt.Sprint(packed),func(t *testing.T){
   smallObjectSegments=packed
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   const n=57
   data:=func(i int)[]byte{return b4Body(i+27119,32768+i)}
   for i:=range n{
    _,e=s.PutObject("b",fmt.Sprintf("k-%03d",i),data(i),"application/octet-stream",nil);mustOK(t,e)
   }
   s.sealSegments()
   full,e:=s.computeReachability(false);mustOK(t,e)
   raw,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if !full.OK()||!raw.OK(){t.Fatal("invalid liveness")}
   want,e:=s.scanChunkFiles(full.ReferencedChunks);mustOK(t,e)
   usage:=s.packUsages(full.live())
   r,e:=s.tierStatus(raw);mustOK(t,e)
   if r.LooseChunks!=want.totalCount||r.LooseBytes!=want.totalBytes||len(r.Tiers)!=int(numTiers){t.Fatal("status totals changed")}
   for i,one:=range r.Tiers{
    var expected []packUsage
    for _,u:=range usage{if int(u.tier)==i{expected=append(expected,u)}}
    if !reflect.DeepEqual(one.PackSummary,summarizePacks(expected)){t.Fatal("tier report changed",one.Tier)}
   }
   if !packed{
    opt:=compactOptions{TargetBytes:1<<20,MinBytes:1,Layout:layoutLocality,PackSmall:true}
    c,e:=s.compactLive(raw.liveSet(),opt);mustOK(t,e)
    if c.LocalityRanked<n{t.Fatal("locality sweep not exercised",c.LocalityRanked)}
   }
   mustOK(t,s.Close())
   s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   h,signer:=newTestServerAndSignerFor(t,s)
   for _,i:=range []int{0,28,n-1}{
    uri:=fmt.Sprintf("/b/k-%03d",i)
    q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    w:=httptest.NewRecorder();h.ServeHTTP(w,q)
    if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data(i)){t.Fatal("signed reopened survivor changed",i,w.Code)}
   }
  })
 }
}
