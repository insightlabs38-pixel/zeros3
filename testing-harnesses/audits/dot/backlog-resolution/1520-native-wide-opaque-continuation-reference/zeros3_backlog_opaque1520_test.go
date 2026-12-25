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
func TestBacklogOpaqueContinuation1520(t *testing.T){
 for _,c:=range []struct{name string;n int;age time.Duration}{{"old-wide",256,sketchAfter+time.Hour},{"young-wide",256,sketchAfter-time.Hour},{"old-under",96,sketchAfter+time.Hour}}{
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
   for i:=0;i<5;i++{
    r,e:=s.maintainOnline(t.Context(),opt);if e!=nil{t.Fatal(e)}
    known:=0;var kb int64;for h,ok:=range s.linv.compresses{if !ok{known++;if fi,e:=os.Stat(s.chunkPath(h));e==nil{kb+=fi.Size()}}}
    due:="none";if r.LooseDue!=nil{due=r.LooseDue.UTC().Format(time.RFC3339)}
    id:=s.maintIdleAt.Load();idleDue:="none";if id!=nil&&!id.due.IsZero(){idleDue=id.due.UTC().Format(time.RFC3339)}
    t.Logf("opaque1520 cohort=%s pass=%d loose-before=%d probed=%d known-opaque=%d known-bytes=%d packed=%d deferred=%d due=%s idle=%t idle-due=%s packs-written=%d",c.name,i,n,r.LooseProbed,known,kb,r.LoosePacked,r.LooseDeferred,due,s.maintIdle(),idleDue,r.PacksWritten)
   }
   if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(root);if e!=nil{t.Fatal(e)}
   for k,w:=range want{_,b,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(b,w){t.Fatal("exact",k,e)}}
   v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
  })
 }
}
