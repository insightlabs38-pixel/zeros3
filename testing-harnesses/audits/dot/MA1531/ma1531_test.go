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

func TestMA1531CombinedOffloadPlanning(t *testing.T){
 g1CDCSpecific(t,"layout")
 root:=os.Getenv("MA1529_WORKSPACE")
 r:=newDF22Remote(t)
 release:=ma1529ArchiveStore(t,filepath.Join(root,"lr430/inputs/curl-8.14.1.tar.gz"))
 history,_:=df22Store(t,192,1_200_000)
 for _,x:=range []struct{ name, path string }{{"release",release},{"history",history}} {
  t.Run(x.name,func(t *testing.T){
   df22Init(t,x.path,r,"audit/planning/"+x.name)
   s,e:=OpenStore(x.path);mustOK(t,e)
   defer s.Close()
   defer func(){ma1529Plan=nil;ma1529BinaryUsage=false;ma1531Slab=false}()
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
    ma1529Plan=func(g [][]offloadMember,u []packUsage){have,current=g,u}
    var want *RemoteOffloadReport
    for pair:=range 4{for j:=range 4 {
     arm:=(pair+j)%4
     ma1529BinaryUsage=arm&1!=0;ma1531Slab=arm&2!=0;have=nil;current=nil
     var pre,post runtime.MemStats
     runtime.GC();runtime.ReadMemStats(&pre)
     st:=time.Now();rep,e:=s.remoteOffload(opt);wall:=time.Since(st)
     runtime.ReadMemStats(&post)
     mustOK(t,e)
     if rep.Packs==0||len(have)==0||len(current)==0{t.Fatal("dry run did not produce a plan",rep)}
     h:=usages(have,current)
     if want==nil {want=&rep;dig=h}
     if !reflect.DeepEqual(*want,rep)||h!=dig{t.Fatal("plan, usage, or report differs",rep,*want,h,dig)}
     t.Logf("MA1531 exact fixture=%s-%s pair=%d arm=%d picks=%d packs_total=%d protected_meta=%d pending=%d heap_bytes=%d wall_ns=%d digest=%x",
      x.name,y.name,pair,arm,rep.Packs,len(current),rep.KeptMetadata,rep.PendingPacks,post.TotalAlloc-pre.TotalAlloc,wall.Nanoseconds(),h)
    }}
   }
  })
 }
}
