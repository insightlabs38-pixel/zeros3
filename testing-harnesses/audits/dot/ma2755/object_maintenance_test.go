package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "maps"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "slices"
 "strings"
 "testing"
 "time"
)

type ma2755Want struct{ Key string; N int; SHA [32]byte }

func ma2755Archive(t *testing.T, path string)map[string][]byte{
 t.Helper()
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 z,e:=gzip.NewReader(f);mustOK(t,e);defer z.Close();a:=tar.NewReader(z)
 out:=map[string][]byte{}
 for {
  h,e:=a.Next();if e==io.EOF{break};mustOK(t,e)
  _,name,ok:=strings.Cut(h.Name,"/")
  if !ok||!strings.HasPrefix(name,"libarchive/")||!strings.HasSuffix(name,".c")||h.Typeflag!=tar.TypeReg||h.Size<6<<10||h.Size>90<<10{continue}
  v,e:=io.ReadAll(a);mustOK(t,e);out[name]=v
 }
 return out
}

func TestMA2755BuildObjectFixture(t *testing.T){
 root,shape:=os.Getenv("MA2755_BUILD"),os.Getenv("MA2755_SHAPE")
 if root==""{t.Skip("native frozen fixture launcher only")}
 g1CDCSpecific(t,"authority migration from the CDC baseline")
 b9Grouped(t,8<<10)
 l:=&authLab{t:t,dir:filepath.Join(root,"store"),want:map[string][]byte{}}
 l.open();defer l.close()
 mustOK(t,l.s.CreateBucket("b"))
 switch shape{
 case "history":
  b9SmallHistory(l,2755,72,4)
 case "release":
  base:=os.Getenv("MA2755_ARCHIVE")
  var versions []map[string][]byte
  for _,v:=range []string{"3.8.7","3.8.8","3.8.9"}{
   versions=append(versions,ma2755Archive(t,filepath.Join(base,"libarchive-"+v+".tar.gz")))
  }
  var kept int
  for _,k:=range slices.Sorted(maps.Keys(versions[0])){
   if kept==72{break}
   if versions[1][k]==nil||versions[2][k]==nil{continue}
   for j,v:=range versions{l.put(fmt.Sprintf("%s#%d",k,j),v[k])}
   kept++
  }
  if kept<60{t.Fatal("not enough real versioned members",kept)}
 default:t.Fatal("unknown fixture",shape)
 }
 l.reclaim()
 rep:=l.migrate(AuthPolicy{MinSaving:0.01,MaxDepth:2})
 if rep.Admitted<15||len(b9Groups(t,l.dir))<4{t.Fatal("not enough authority groups",rep.Admitted,len(b9Groups(t,l.dir)))}
 l.verifyOK("seed")
 var w []ma2755Want
 for _,k:=range slices.Sorted(maps.Keys(l.want)){
  d:=l.want[k];w=append(w,ma2755Want{k,len(d),sha256.Sum256(d)})
 }
 data,e:=json.Marshal(w);mustOK(t,e);mustOK(t,os.WriteFile(filepath.Join(root,"expected.json"),data,0600))
 l.close()
 t.Logf("MA2755 seed shape=%s objects=%d groups=%d admitted=%d",shape,len(w),len(b9Groups(t,l.dir)),rep.Admitted)
}

func TestMA2755ObjectMaintenance(t *testing.T){
 fixture,shape:=os.Getenv("MA2755_FIXTURE"),os.Getenv("MA2755_SHAPE")
 if fixture==""{t.Skip("paired release/history replay only")}
 b9Grouped(t,8<<10)
 raw,e:=os.ReadFile(filepath.Join(fixture,"expected.json"));mustOK(t,e)
 var w []ma2755Want;mustOK(t,json.Unmarshal(raw,&w))
 dir:=filepath.Join(t.TempDir(),"store")
 mustOK(t,exec.Command("cp","-a",filepath.Join(fixture,"store"),dir).Run())
 s:=b4OpenMaint(t,dir);defer s.Close()
 var kept []ma2755Want
 for i,k:=range w{
  if i%4!=0{kept=append(kept,k);continue}
  mustOK(t,s.DeleteObject("b",k.Key))
 }
 b4Prune(t,s)
 opts:=b4Opts();opts.Repack=false;opts.RecompressRaw=false;opts.MaxRewriteBytes=0
 runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
 c0,start:=df72CPU(),time.Now()
 var copied int64;var compacted,noWork int
 for i:=0;i<3;i++{
  rep,e:=s.maintainOnline(context.Background(),opts);mustOK(t,e)
  if rep.Deferred!=""{t.Fatal("unexpected live fixture deferral",rep.Deferred)}
  if g:=rep.RecordGroups;g!=nil{copied+=g.BytesCopied;compacted+=g.Compacted}else{noWork++}
 }
 dt,cpu:=time.Since(start),df72CPU()-c0;runtime.ReadMemStats(&b)
 mustOK(t,s.Close())
 re,e:=OpenStore(dir);mustOK(t,e);defer re.Close()
 actual,e:=re.Verify(true);mustOK(t,e);if !actual.OK(){t.Fatal("deep verify issue",actual.Issues)}
 hash:=sha256.New()
 for _,k:=range kept{
  _,d,e:=re.GetObject("b",k.Key)
  if e!=nil||len(d)!=k.N||sha256.Sum256(d)!=k.SHA{t.Fatal("whole object differed",k.Key,e)}
  off:=int64(len(d)/3);hi:=min(int64(len(d)-1),off+4095)
  _,_,r,e:=re.GetObjectRange("b",k.Key,byteRange{off,hi})
  if e!=nil||!bytes.Equal(r,d[off:hi+1]){t.Fatal("range differed",k.Key,e)}
  io.WriteString(hash,k.Key);hash.Write(k.SHA[:])
 }
 files:=b9Groups(t,dir);var physical int64
 for _,f:=range files{v,e:=os.Stat(f);mustOK(t,e);physical+=v.Size()}
 t.Logf("MA2755 shape=%s arm=%s pair=%s retained=%d elapsed_ns=%d cpu_ns=%d alloc=%d ag_copied=%d ag_compacted=%d no_group_work=%d groups=%d group_file_bytes=%d sha256=%x",
  shape,os.Getenv("MA2755_ARM"),os.Getenv("MA2755_PAIR"),len(kept),dt.Nanoseconds(),cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,copied,compacted,noWork,len(files),physical,hash.Sum(nil))
}
