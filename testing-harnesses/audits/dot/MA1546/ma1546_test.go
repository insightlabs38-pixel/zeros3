package main

import(
 "archive/tar"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func ma1529ArchiveStore(t *testing.T,path string)string{
 t.Helper()
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close()
 a:=tar.NewReader(g)
 root:=t.TempDir()
 s,e:=OpenStore(root);mustOK(t,e)
 mustOK(t,s.CreateBucket("release"))
 n:=0
 for {
  h,e:=a.Next();if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<4096||h.Size>1<<20{continue}
  b,e:=io.ReadAll(a);mustOK(t,e)
  _,e=s.PutObject("release",h.Name,b,"application/octet-stream",nil);mustOK(t,e)
  n++
 }
 if n<64{t.Fatal("too few release members",n)}
 archive,e:=os.ReadFile(path);mustOK(t,e)
 _,e=s.PutObject("release","full-release.tar.gz",archive,"application/octet-stream",nil);mustOK(t,e)
 mustOK(t,s.Close())
 _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 return root
}

func TestMA1546CompactOffloadCohorts(t *testing.T){
 g1CDCSpecific(t,"layout")
 root:=os.Getenv("MA1529_WORKSPACE")
 r:=newDF22Remote(t)
 release:=ma1529ArchiveStore(t,filepath.Join(root,"lr430/inputs/curl-8.14.1.tar.gz"))
 history,_:=df22Store(t,192,1_200_000)
 hs,e:=OpenStore(history);mustOK(t,e)
 entries,e:=hs.captureSnapshotEntries("b","");mustOK(t,e)
 mustOK(t,hs.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),
  CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}))
 up,e:=hs.CreateMultipartUpload("b","audit-multipart","application/octet-stream",nil);mustOK(t,e)
 _,e=hs.UploadPart("b","audit-multipart",up,1,b4Body(1532,6<<20));mustOK(t,e)
 rr,e:=hs.reachabilityScan(false,nil);mustOK(t,e)
 if !rr.OK()||rr.CurrentRootCount==0||rr.HistoricalRootCount==0||rr.SnapshotRootCount==0||rr.MultipartRootCount==0 {
  t.Fatal("four live root families must be present")
 }
 mustOK(t,hs.Close())
 _,e=tierMove(history,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 for _,x:=range []struct{ name, path string }{{"release",release},{"history",history}} {
  t.Run(x.name,func(t *testing.T){
   df22Init(t,x.path,r,"audit/planning/"+x.name)
   s,e:=OpenStore(x.path);mustOK(t,e)
   defer s.Close()
   defer func(){ma1546Observe=nil;ma1546Compact=false}()
   usages:=func(groups [][]offloadMember,u []packUsage) [32]byte {
    h:=sha256.New()
    for _,g:=range groups{
     fmt.Fprintln(h,"group",len(g))
     for _,m:=range g{fmt.Fprintf(h,"%s %d %s\n",m.info.id,m.info.size,m.cohort)}
    }
    for _,p:=range u {fmt.Fprintf(h,"%#v\n",p)}
    return [32]byte(h.Sum(nil))
   }
   for _,y:=range []struct{name string; below, max int64}{
    {"standalone",0,0}, {"bundles",4<<20,9<<20},
   }{
    opt:=DefaultRemoteOffloadOptions()
    opt.BundleBelow,opt.BundleTarget,opt.maxBytes=y.below,8<<20,y.max
    var dig [32]byte
    var have [][]offloadMember
    var current []packUsage
    ma1546Observe=func(g [][]offloadMember,u []packUsage){have,current=g,u}
    var want *RemoteOffloadReport
    for pair:=range 4{for j:=range 2 {
     arm:=(pair+j)%2
     ma1546Compact=arm==1;have=nil;current=nil
     var pre,post runtime.MemStats
     runtime.GC();runtime.ReadMemStats(&pre)
     st:=time.Now();rep,e:=s.remoteOffload(opt);wall:=time.Since(st)
     runtime.ReadMemStats(&post)
     mustOK(t,e)
     if rep.Packs==0||len(have)==0||len(current)==0{t.Fatal("dry run did not produce a plan",rep)}
     h:=usages(have,current)
     if want==nil {want=&rep;dig=h}
     if !reflect.DeepEqual(*want,rep)||h!=dig{t.Fatal("plan, usage, or report differs",rep,*want,h,dig)}
     t.Logf("MA1546 exact fixture=%s-%s pair=%d arm=%d picks=%d packs_total=%d protected_meta=%d pending=%d heap_bytes=%d wall_ns=%d digest=%x",
      x.name,y.name,pair,arm,rep.Packs,len(current),rep.KeptMetadata,rep.PendingPacks,post.TotalAlloc-pre.TotalAlloc,wall.Nanoseconds(),h)
    }}
   }
  })
 }
}

func TestMA1546ExactCohortLimit(t *testing.T){
 wide:=map[string]struct{}{}
 compact:=map[int32]ma1546RootSet{}
 for i:=range 130{
  if i>0{
   r:=fmt.Sprintf("history\x00bucket\x00%03d",i/2)
   if len(wide)<=remoteCohortKeys{wide[r]=struct{}{}}
   ma1546Add(compact,0,r)
  }
  for _,ignore:=range []bool{false,true}{
   if compact[0].cohort(ignore)!=remoteCohort(wide,ignore){
    t.Fatal("owner-set projection changed",i)
   }
  }
 }
}
