package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestMA1681PrivateCompressedListScratch(t *testing.T){
 for _,mode:=range []string{"on","off"}{
  t.Run(mode,func(t *testing.T){
   t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
   t.Setenv("ZEROS3_MANIFEST_BINARY",mode)
   df56Writer(t,true)
   root:=t.TempDir()
   s,e:=OpenStore(root);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   const n=263
   body:=[]byte("verified aligned manifest proof")
   key:=func(i int)string{return fmt.Sprintf("a/item-%04d",i)}
   for i:=range n{
    _,e=s.PutObject("b",key(i),body,"application/octet-stream",map[string]string{"annotation":strings.Repeat("recompress-",117)});mustOK(t,e)
    if i%49==48{s.sealSegments()}
   }
   s.sealSegments()
   rr,e:=s.computeReachability(false);mustOK(t,e)
   if !rr.OK(){t.Fatal("invalid compressed fixture reachability")}
   rep,e:=s.repack(rr,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
   if !rep.LiveSetOK||rep.PacksRewritten==0{t.Fatal("fixture did not recompress")}
   mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
   s,e=openStore(root,false,true);mustOK(t,e);defer s.Close()
   var scratch,decoded []byte
   h:=&packHandles{fds:&s.fds,listRecordScratch:&scratch,listDecodeScratch:&decoded}
   for _,i:=range []int{183,8,147,4,262}{
    e,er:=s.lookupObject("b",key(i));mustOK(t,er)
    loc,ok:=s.packLookup(e.manifestSHA256);if !ok||loc.codec==packCodecRaw{t.Fatal("required compressed manifest control",i)}
    t0,er:=s.manifestCreatedAt(e,h);mustOK(t,er)
    exact,er:=s.readVerifiedManifest(e.manifestUUID,e.manifestSHA256);mustOK(t,er)
    if !t0.Equal(exact.CreatedAt){t.Fatal("packed timestamp changed",i)}
   }
   h.close()
   if len(scratch)==0||cap(scratch)>64<<10||len(decoded)==0||cap(decoded)>64<<10{t.Fatal("unexpected request-owned scratch",cap(scratch),cap(decoded))}
   if &scratch[0]==&decoded[0]{t.Fatal("stored and decoded ranges alias")}
   server,signer:=newTestServerAndSignerFor(t,s)
   const list="/b?list-type=2&max-keys=263"
   get:="/b/"+key(n-1)
   request:=func(path string)*httptest.ResponseRecorder{
    q:=httptest.NewRequest(http.MethodGet,path,nil)
    p,raw,_:=strings.Cut(path,"?")
    signTestRequest(t,q,signer,p,raw,nil,time.Now(),nil)
    w:=httptest.NewRecorder();server.ServeHTTP(w,q)
    return w
   }
   baseline:=request(list)
   if baseline.Code!=200||!bytes.Contains(baseline.Body.Bytes(),[]byte(key(n-1))){t.Fatal("signed control missing")}
   proof:=sha256.Sum256(baseline.Body.Bytes())
   var wg sync.WaitGroup
   var failures [6]int
   for j:=range failures{
    wg.Go(func(){
     for i:=range 12{
      if i%3==0{
       w:=request(get)
       if w.Code!=200||!bytes.Equal(w.Body.Bytes(),body){failures[j]++}
      }else{
       w:=request(list)
       if w.Code!=200||sha256.Sum256(w.Body.Bytes())!=proof{failures[j]++}
      }
     }
    })
   }
   wg.Wait()
   for j,n:=range failures{if n!=0{t.Fatal("request-local signed outputs changed",j,n)}}
   t.Logf("MA1681 exact: mode=%s scratch=%d signed=73 proof=%x",mode,cap(scratch),proof)
  })
 }
}
