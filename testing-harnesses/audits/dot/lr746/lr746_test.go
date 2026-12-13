package main
import(
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "syscall"
 "time"
 "testing"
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


type lr746Range struct{ a,b int64 }
func lr746DeadRuns(entries []packEntry, live *liveSet, size int64)([]lr746Range,int,int64){
 sort.Slice(entries,func(i,j int)bool{return entries[i].off<entries[j].off})
 spans:=[]lr746Range{}
 count:=0
 var length int64
 for _,e:=range entries{
  if live.has(e.sha)||isPackDict(e.codec){continue}
  a,b:=int64(e.off)-e.recHdr(),int64(e.off)+int64(e.stored)
  if a<0||b<a||b>size{panic("invalid pack range in fixture")}
  count++;length+=b-a
  if len(spans)>0&&spans[len(spans)-1].b==a{spans[len(spans)-1].b=b}else{spans=append(spans,lr746Range{a,b})}
 }
 return spans,count,length
}
func lr746Allocated(t *testing.T,p string)int64{
 st,e:=os.Stat(p);mustOK(t,e)
 return st.Sys().(*syscall.Stat_t).Blocks*512
}
func lr746Shadow(t *testing.T,source string,dead []lr746Range)(ideal,actual int64){
 t.Helper()
 const block int64=4096
 var spans []lr746Range
 for _,r:=range dead{
  a,b:=(r.a+block-1)/block*block,r.b/block*block
  if b>a{spans=append(spans,lr746Range{a,b});ideal+=b-a}
 }
 if ideal==0{return 0,0}
 orig,e:=os.ReadFile(source);mustOK(t,e)
 scratch:=filepath.Join(t.TempDir(),"shadow-bytes")
 mustOK(t,os.WriteFile(scratch,orig,0o600))
 f,e:=os.OpenFile(scratch,os.O_RDWR,0);mustOK(t,e)
 mustOK(t,f.Sync())
 before:=lr746Allocated(t,scratch)
 for _,r:=range spans{mustOK(t,punchHole(f,r.a,r.b-r.a))}
 mustOK(t,f.Sync());mustOK(t,f.Close())
 after:=lr746Allocated(t,scratch)
 changed,e:=os.ReadFile(scratch);mustOK(t,e)
 // Every omitted block must be zero. Everything outside these aligned spans,
 // including the pack header, surviving records and index bytes, is exact.
 if len(orig)!=len(changed){t.Fatal("shadow length changed")}
 var pos int64
 for _,r:=range spans{
  if !bytes.Equal(orig[pos:r.a],changed[pos:r.a])||!bytes.Equal(changed[r.a:r.b],make([]byte,r.b-r.a)){t.Fatal("shadow changed outside extents")}
  pos=r.b
 }
 if !bytes.Equal(orig[pos:],changed[pos:]){t.Fatal("index or live tail changed")}
 return ideal,before-after
}
func TestLR746DigestLayoutSnapshotGuard(t *testing.T){
 if testing.Short()&&os.Getenv("LR746_CORPUS")==""{t.Skip("requires pinned release corpus")}
 oldSegments:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=oldSegments}()
 for _,lane:=range []struct{family,old,new string}{
  {"curl","curl-8.23.0","curl-8.24.0"},
  {"cmake","cmake-4.3.5","cmake-4.3.6"},
 }{
  t.Run(lane.family,func(t *testing.T){
   old:=ma2512ReleaseFiles(t,filepath.Join(os.Getenv("LR746_CORPUS"),lane.old+".tar.gz"))
   current:=ma2512ReleaseFiles(t,filepath.Join(os.Getenv("LR746_CORPUS"),lane.new+".tar.gz"))
   for _,compress:=range []bool{false,true}{
    dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    snapshot:=newUUIDv7()
    for step,data:=range []map[string][]byte{old,current}{
     keys:=make([]string,0,len(data));for k:=range data{keys=append(keys,k)};sort.Strings(keys)
     for _,k:=range keys{
      _,e=s.PutObject("b",k,data[k],"application/octet-stream",nil);mustOK(t,e)
     }
     if step==0{
      rows,e:=s.captureSnapshotEntries("b","");mustOK(t,e)
      if len(rows)!=len(old){t.Fatal("snapshot has wrong row count")}
      mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:snapshot,
       CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:rows}))
     }
    }
    for k:=range old{if _,ok:=current[k];!ok{mustOK(t,s.DeleteObject("b",k))}}
    mustOK(t,s.Close())
    opt:=defaultCompactOptions();opt.TargetBytes,opt.MinBytes,opt.Compress,opt.Layout=512<<10,1,compress,layoutDigest
    _,e=compactStore(dir,opt);mustOK(t,e)
    s,e=OpenStore(dir);mustOK(t,e)
    keep:=0
    for _,pinned:=range []bool{true,false}{
     if !pinned{mustOK(t,s.deleteSnapshot(snapshot))}
     prune,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
     mustOK(t,s.ApplyHistoryPrune(&prune))
     rr,e:=s.computeReachability(false);mustOK(t,e)
     live:=rr.liveSet()
     var dead,partial,full,ideal,released int64
     var whole,partialPacks int
     for _,p:=range s.packSnap().packs{
      if p.open{continue}
      info,entries,e:=statPackFile(p.path);mustOK(t,e)
      spans,n,nbytes:=lr746DeadRuns(entries,live,info.size)
      dead+=nbytes
      switch{
      case n==len(entries)&&n>0:
       full+=lr746Allocated(t,p.path);whole++
      case n>0:
       partial+=nbytes;partialPacks++
       i,a:=lr746Shadow(t,p.path,spans);ideal+=i;released+=a
      }
     }
     if ideal>partial||released>partial||len(s.packSnap().packs)==0{t.Fatal("invalid reclaim bound")}
     if pinned&&dead!=0{t.Fatal("snapshot did not keep every old record")}
     if !pinned{
      b4Check(t,s,current)
      vr,e:=s.Verify(true);mustOK(t,e);if !vr.OK(){t.Fatalf("original store not intact: %+v",vr.Issues)}
     }
     t.Logf("LR746 lane=%s compress=%t snapshot-pinned=%t partial-packs=%d full-packs=%d dead=%d partial-record-bytes=%d fully-dead-allocated=%d partial-aligned-ceiling=%d shadow-reclaimed=%d",lane.family,compress,pinned,partialPacks,whole,dead,partial,full,ideal,released)
    }
    mustOK(t,s.Close())
   }
  })
 }
}
