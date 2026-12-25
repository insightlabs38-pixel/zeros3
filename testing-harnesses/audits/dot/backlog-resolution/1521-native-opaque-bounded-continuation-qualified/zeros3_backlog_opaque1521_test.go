package main
import(
 "bytes"
 "fmt"
 "io/fs"
 "math/rand/v2"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestBacklogOpaqueContinuation1521(t *testing.T){
 for _,c:=range []struct{name string;n int;age time.Duration;cap,disabled bool}{{"old-wide",256,sketchAfter+time.Hour,false,false},{"young-wide",256,sketchAfter-time.Hour,false,false},{"old-under",96,sketchAfter+time.Hour,false,false},{"old-capped",256,sketchAfter+time.Hour,true,false},{"old-disabled",256,sketchAfter+time.Hour,false,true},{"old-bounded",2048,sketchAfter+time.Hour,false,false}}{
  t.Run(c.name,func(t *testing.T){
   root:=t.TempDir();s,e:=openStoreWith(root,true,true,true);if e!=nil{t.Fatal(e)};defer func(){s.Close()}()
   if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
   want:=map[string][]byte{"seed":bytes.Repeat([]byte("seed layout text\n"),128)}
   if _,e=s.PutObject("b","seed",want["seed"],"",nil);e!=nil{t.Fatal(e)}
   s.sealSegments()
   opt:=defaultMaintOptions();opt.Wait=20*time.Second
   for i:=0;i<3;i++{if _,e=s.maintainOnline(t.Context(),opt);e!=nil{t.Fatal(e)}}
   oldSeg,oldDirect:=smallObjectSegments,directPackMinBytes;smallObjectSegments,directPackMinBytes=false,0;defer func(){smallObjectSegments,directPackMinBytes=oldSeg,oldDirect}()
   for i:=0;i<c.n;i++{r:=rand.New(rand.NewPCG(uint64(1950+i),1518));b:=make([]byte,8<<10);for j:=range b{b[j]=byte(r.Uint32())};k:=fmt.Sprintf("k%03d",i);want[k]=b;if _,e=s.PutObject("b",k,b,"",nil);e!=nil{t.Fatal(e)}}
   at:=time.Now().Add(-c.age)
   n:=0
   filepath.WalkDir(filepath.Join(root,"chunks"),func(p string,x fs.DirEntry,e error)error{if e==nil&&!x.IsDir(){if _,e:=decodeHexSHA256(x.Name());e==nil {if e=os.Chtimes(p,at,at);e!=nil{t.Fatal(e)};n++}};return nil})
   oldOpaque:=maintPackOpaqueOn;maintPackOpaqueOn=!c.disabled;defer func(){maintPackOpaqueOn=oldOpaque}();if c.cap{opt.TargetBytes=1<<20;opt.MaxSourcePacks=1}
   for i:=0;i<5;i++{
    r,e:=s.maintainOnline(t.Context(),opt);if e!=nil{t.Fatal(e)}
    known:=0;var kb int64;for h,ok:=range s.linv.compresses{if !ok{known++;if fi,e:=os.Stat(s.chunkPath(h));e==nil{kb+=fi.Size()}}}
    due:="none";if r.LooseDue!=nil{due=r.LooseDue.UTC().Format(time.RFC3339)}
    id:=s.maintIdleAt.Load();idleDue:="none";if id!=nil&&!id.due.IsZero(){idleDue=id.due.UTC().Format(time.RFC3339)}
    if i==0{
     switch c.name{
      case "old-wide":if r.LoosePacked!=256||r.LooseProbed!=256{t.Fatal("wide must pack first",r.LoosePacked,r.LooseProbed)}
      case "young-wide":if r.LoosePacked!=0||r.LooseDue==nil||r.LooseProbed!=256{t.Fatal("wide young due first",r.LoosePacked,r.LooseDue,r.LooseProbed)}
      case "old-bounded":if r.LooseProbed!=512||r.LoosePacked!=512||r.LooseDeferred==0{t.Fatal("bounded probe",r.LooseProbed,r.LoosePacked,r.LooseDeferred)}
      default:if r.LoosePacked!=0||r.LooseProbed!=64{t.Fatal("original short probe control",r.LoosePacked,r.LooseProbed)}
     }
    }
    t.Logf("opaque1521 cohort=%s pass=%d loose-before=%d probed=%d known-opaque=%d known-bytes=%d packed=%d deferred=%d due=%s idle=%t idle-due=%s packs-written=%d",c.name,i,n,r.LooseProbed,known,kb,r.LoosePacked,r.LooseDeferred,due,s.maintIdle(),idleDue,r.PacksWritten)
   }
   if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(root);if e!=nil{t.Fatal(e)}
   for k,w:=range want{_,b,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(b,w){t.Fatal("exact",k,e)}}
   v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
  })
 }
}
