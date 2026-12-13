package main
import(
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "sort"
 "strings"
 "sync"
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

func TestMA2512OwnerHintsRelease(t *testing.T){
 for _,lane:=range []string{"curl-8.24.0","cmake-4.3.6"} {
  t.Run(lane,func(t *testing.T){
   files:=ma2512ReleaseFiles(t,filepath.Join(os.Getenv("MA2512_CORPUS"),lane+".tar.gz"))
   root:=t.TempDir();writeDirSyncTree(t,root,files)
   var prior syncStats
   var priorWire int64
   for rep:=0;rep<3;rep++ {
    for _,arm:=range [3][3]int{{0,1,2},{1,2,0},{2,0,1}}[rep] {
     p:=newDF86Peer(t,"b")
     cfg:=p.cfg()
     paths,skip,e:=discoverSyncFiles(root);mustOK(t,e)
     if len(skip)!=0||len(paths)!=len(files){t.Fatal("fixture walk differs")}
     j:=make([]dirSyncJob,len(paths))
     for i,path:=range paths {
      j[i].cfg=cfg
      j[i].cfg.Key=path
      j[i].cfg.Bucket="b"
      j[i].cfg.LocalPath=filepath.Join(root,filepath.FromSlash(path))
      j[i].before,e=os.Stat(j[i].cfg.LocalPath);mustOK(t,e)
      chunks,total,e:=scanLocalFileForSync(j[i].cfg.LocalPath);mustOK(t,e);j[i].plan=buildSyncPlan(chunks,total)
     }
     disc,e:=discoverZeroS3Sync(cfg);mustOK(t,e);caps,ok:=bulkCapsOf(disc);if !ok {t.Fatal("bulk disabled")}
     w:=&dirSyncWindow{}
     for i:=range j{w.jobs=append(w.jobs,&j[i])}
     mustOK(t,planDirSyncWindow(w,caps))
     var a,b runtime.MemStats
     runtime.GC();runtime.ReadMemStats(&a)
     start:=time.Now();delivered:=runDirSyncWindowOwnerHints(w,caps,nil,arm==2);ns:=time.Since(start).Nanoseconds()
     runtime.ReadMemStats(&b)
     var stats syncStats
     for i:=range j{
      job:=&j[i];mustOK(t,job.err);if !job.done{t.Fatal("missing commit")}
      stats.LogicalBytes+=job.stats.LogicalBytes
      stats.TotalChunks+=job.stats.TotalChunks
      stats.UniqueChunksUploaded+=job.stats.UniqueChunksUploaded
      stats.UploadedBytes+=job.stats.UploadedBytes
      stats.ChunksReused+=job.stats.ChunksReused
     }
     if rep==0&&arm==0 {prior,priorWire=stats,p.uploaded}
     if stats!=prior||p.uploaded!=priorWire||len(delivered)!=stats.UniqueChunksUploaded||p.count(http.MethodPost+" "+nativeBatchCommit)!=1{t.Fatalf("accounting differs: %+v %+v",stats,prior)}
     df86CheckTree(t,p,"b",files)
     t.Logf("MA2512 lane=%s files=%d wants=%d rep=%d arm=%d ns=%d bytes=%d wire=%d",lane,len(j),len(delivered),rep,arm,ns,b.TotalAlloc-a.TotalAlloc,p.uploaded)
    }
   }
  })
 }
}

func TestMA2512OwnerHintMutationFallsThrough(t *testing.T) {
 files:=df86Tree(44)
 shared:=genRandomBytes(9287,16000)
 files["000-first.bin"],files["001-survivor.bin"]=shared,shared
 root:=t.TempDir()
 writeDirSyncTree(t,root,files)
 p:=newDF86Peer(t,"b")
 var once sync.Once
 p.intercept=func(_ http.ResponseWriter,r *http.Request)bool {
  if r.URL.Path==zeros3BulkNegotiatePath{
   once.Do(func(){bad:=bytes.Clone(shared);bad[0]^=1;mustOK(t,os.WriteFile(filepath.Join(root,"000-first.bin"),bad,0o644))})
  };return false
 }
 result,e:=syncDirectory(root,"b","",p.cfg());mustOK(t,e)
 if result.Failed!=1||result.Synced!=len(files)-1||filepath.Base(result.Failures[0].LocalPath)!="000-first.bin" {t.Fatalf("unexpected mutation result: %+v",result)}
 if getSyncObjectStatus(t,p.ts,p.creds,p.region,"b","000-first.bin")!=http.StatusNotFound{t.Fatal("mutated file committed")}
 delete(files,"000-first.bin");df86CheckTree(t,p,"b",files)
}
