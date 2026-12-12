package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "testing"
 "time"
)
func TestLR577PreferLearnedProofUnderCachePressure(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 oldSeg:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=oldSeg;lr576Enabled=false;lr576Proofs=nil;lr577PreferProof=false}()
 var rev [3][]byte
 for i:=range rev{b,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d.zip",i));mustOK(t,e);rev[i]=b}
 for _,mib:=range []int{1,8}{
  t.Run(fmt.Sprint(mib),func(t *testing.T){
   t.Setenv("ZEROS3_CHUNK_CACHE_MIB",fmt.Sprint(mib))
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   for i,data:=range rev{
    _,e=s.PutObject("b",fmt.Sprintf("arch%d.zip",i),data,"application/zip",nil);mustOK(t,e)
   }
   rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if !rr.OK(){t.Fatal("fixture is not verified")}
   _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierHot,TargetBytes:1<<20,MinBytes:1,PackSmall:true});mustOK(t,e)
   mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 5{
    for step:=range 3{
     arm:=(pair+step)%3
     s.purgeReadCaches()
     lr576Enabled=arm!=0
     lr577PreferProof=arm==2
     lr576Proofs=map[lr576Key]lr576Proof{}
     lr576Charge=0
     for burst:=range 4{
      var ns,stored,calls int64
      for i:=range 72{
       j:=i%3
       data:=rev[j]
       const n=4096
       off:=int64(i*22753+9617)*(int64(len(data))-n)/1724721
       uri:=fmt.Sprintf("/b/arch%d.zip",j)
       req:=httptest.NewRequest(http.MethodGet,uri,nil)
       req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
       signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
       w:=httptest.NewRecorder()
       a,b:=lr564PackCalls.Load(),lr564PackBytes.Load()
       start:=time.Now();h.ServeHTTP(w,req);ns+=time.Since(start).Nanoseconds()
       calls+=lr564PackCalls.Load()-a;stored+=lr564PackBytes.Load()-b
       if w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[off:off+n]){t.Fatalf("signed read differs, status %d",w.Code)}
      }
      if arm!=0 && len(lr576Proofs)==0{t.Fatal("native verified-read learning hook was not exercised")}
      t.Logf("LR577 row mib=%d pair=%d arm=%d burst=%d ns=%d bytes=%d calls=%d proof_bytes=%d learned=%d signed=72",mib,pair,arm,burst,ns,stored,calls,lr576Charge,len(lr576Proofs))
     }
    }
   }
   lr576Enabled=false;lr576Proofs=nil
  })
 }
}
