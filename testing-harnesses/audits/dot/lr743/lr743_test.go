package main
import(
 "archive/tar"
 "compress/gzip"
 "crypto/sha256"
 "encoding/json"
 "net/http/httptest"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "testing"
 "time"
)

func ma2512ReleaseFiles(t *testing.T,path string) map[string][]byte {
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 gz,e:=gzip.NewReader(f);mustOK(t,e);defer gz.Close()
 tr:=tar.NewReader(gz)
 out:=map[string][]byte{}
 for {
  h,e:=tr.Next()
  if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<250||h.Size>32768{continue}
  _,base,ok:=strings.Cut(h.Name,"/")
  if !ok || !filepath.IsLocal(filepath.FromSlash(base)) {continue}
  // Deterministic natural content mix, rather than selecting easy matches.
  tag:=sha256.Sum256([]byte(base))
  if tag[0]>64 {continue}
  data,e:=io.ReadAll(io.LimitReader(tr,32769));mustOK(t,e)
  if len(data)!=int(h.Size){t.Fatal("fixture truncated")}
  out[base]=data
 }
 if len(out)<180 { t.Fatalf("fixture too small: %d",len(out)) }
 keys:=make([]string,0,len(out));for k:=range out {keys=append(keys,k)};sort.Strings(keys)
 for _,k:=range keys[min(560,len(keys)):] {delete(out,k)}
 return out
}


func TestLR743WidthVsControlDelay(t *testing.T){
 for _,release:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(release,func(t *testing.T){
   files:=ma2512ReleaseFiles(t,filepath.Join(os.Getenv("LR743_CORPUS"),release+".tar.gz"))
   root:=t.TempDir();writeDirSyncTree(t,root,files)
   var reference syncStats
   for di,delay:=range []time.Duration{0,7*time.Millisecond}{
    for rep:=range 2{
     for _,width:=range [2][3]int{{32,128,512},{512,128,32}}[rep]{
      p:=newDF86Peer(t,"b")
      p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
       switch r.URL.Path {
       case zeros3SyncInfoPath:
        rec:=httptest.NewRecorder()
        p.srv.ServeHTTP(rec,r)
        var d syncDiscoveryResponse
        mustOK(t,json.Unmarshal(rec.Body.Bytes(),&d))
        d.MaxBatchObjects=width
        writeSyncJSON(w,http.StatusOK,d)
        return true
       case nativeBatchDescribe,zeros3BulkNegotiatePath,zeros3BulkUploadPath,nativeBatchCommit:
        if delay!=0 {time.Sleep(delay)}
       }
       return false
      }
      start:=time.Now()
      result,e:=syncDirectory(root,"b","",p.cfg());elapsed:=time.Since(start)
      mustOK(t,e)
      if di==0&&rep==0&&width==32 {reference=result.Stats}
      if result.Stats!=reference||!result.OK()||result.Synced!=len(files){t.Fatalf("unexpected result: %+v expected %+v",result,reference)}
      df86CheckTree(t,p,"b",files)
      t.Logf("LR743 release=%s delay=%d rep=%d width=%d files=%d ms=%.3f describes=%d negotiates=%d uploads=%d commits=%d wire=%d",
       release,delay.Milliseconds(),rep,width,len(files),float64(elapsed.Nanoseconds())/1e6,p.count(http.MethodPost+" "+nativeBatchDescribe),
       p.count(http.MethodPost+" "+zeros3BulkNegotiatePath),p.count(http.MethodPost+" "+zeros3BulkUploadPath),p.count(http.MethodPost+" "+nativeBatchCommit),p.uploaded)
     }
    }
   }
  })
 }
}
