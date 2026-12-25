package main
import(
 "bytes"
 "compress/gzip"
 "fmt"
 "io/fs"
 "math/rand/v2"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestBacklogOpaqueFirstPass1519(t *testing.T){
 for _,c:=range []struct{name string;n int;age time.Duration;disabled,cap,real bool}{{"old",48,sketchAfter+time.Hour,false,false,false},{"young",48,sketchAfter-time.Hour,false,false,false},{"undersized",12,sketchAfter+time.Hour,false,false,false},{"disabled",48,sketchAfter+time.Hour,true,false,false},{"capped",48,sketchAfter+time.Hour,false,true,false},{"real-source-gzip",48,sketchAfter+time.Hour,false,false,true}}{
  t.Run(c.name,func(t *testing.T){
   root:=t.TempDir();s,e:=openStoreWith(root,true,true,true);if e!=nil{t.Fatal(e)};defer func(){s.Close()}()
   if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
   want:=map[string][]byte{"seed":bytes.Repeat([]byte("seed layout text\n"),128)}
   if _,e=s.PutObject("b","seed",want["seed"],"",nil);e!=nil{t.Fatal(e)}
   s.sealSegments()
   opt:=defaultMaintOptions();opt.Wait=20*time.Second
   for i:=0;i<3;i++{if _,e=s.maintainOnline(t.Context(),opt);e!=nil{t.Fatal(e)}}
   oldSeg,oldDirect:=smallObjectSegments,directPackMinBytes;smallObjectSegments,directPackMinBytes=false,0;defer func(){smallObjectSegments,directPackMinBytes=oldSeg,oldDirect}()
   var real []byte
   if c.real {src,e:=os.ReadFile("/tmp/zs-base195/zeros3.go");if e!=nil{t.Fatal(e)};var z bytes.Buffer;g:=gzip.NewWriter(&z);if _,e=g.Write(src);e!=nil{t.Fatal(e)};if e=g.Close();e!=nil{t.Fatal(e)};real=z.Bytes();if len(real)<c.n*(32<<10){t.Fatal("real compressed body too short",len(real))}}
   for i:=0;i<c.n;i++{r:=rand.New(rand.NewPCG(uint64(1950+i),1518));b:=make([]byte,32<<10);for j:=range b{b[j]=byte(r.Uint32())};if c.real{copy(b,real[i*(32<<10):(i+1)*(32<<10)])};k:=fmt.Sprintf("k%03d",i);want[k]=b;if _,e=s.PutObject("b",k,b,"",nil);e!=nil{t.Fatal(e)}}
   at:=time.Now().Add(-c.age)
   n:=0
   filepath.WalkDir(filepath.Join(root,"chunks"),func(p string,x fs.DirEntry,e error)error{if e==nil&&!x.IsDir(){if _,e:=decodeHexSHA256(x.Name());e==nil {if e=os.Chtimes(p,at,at);e!=nil{t.Fatal(e)};n++}};return nil})
   oldOpaque:=maintPackOpaqueOn;maintPackOpaqueOn=!c.disabled;defer func(){maintPackOpaqueOn=oldOpaque}();if c.cap{opt.TargetBytes=1<<20;opt.MaxSourcePacks=1}
   for i:=0;i<2;i++{
    r,e:=s.maintainOnline(t.Context(),opt);if e!=nil{t.Fatal(e)}
    known:=0;for _,ok:=range s.linv.compresses{if !ok{known++}}
    due:="none";if r.LooseDue!=nil{due=r.LooseDue.UTC().Format(time.RFC3339)}
    id:=s.maintIdleAt.Load();idleDue:="none";if id!=nil&&!id.due.IsZero(){idleDue=id.due.UTC().Format(time.RFC3339)}
    if i==0&&!c.real{
     switch c.name{case "old":if r.LoosePacked==0||s.maintIdle(){t.Fatal("old first pass must pack",r.LoosePacked)};case "young":if r.LoosePacked!=0||r.LooseDue==nil||id==nil||id.due.IsZero(){t.Fatal("young needs first-pass due",r.LoosePacked,r.LooseDue)};default:if r.LoosePacked!=0{t.Fatal("control packed",r.LoosePacked)}}
    }
    t.Logf("opaque1519 cohort=%s pass=%d loose-before=%d probed=%d known-opaque=%d packed=%d deferred=%d due=%s idle=%t idle-due=%s packs-written=%d",c.name,i,n,r.LooseProbed,known,r.LoosePacked,r.LooseDeferred,due,s.maintIdle(),idleDue,r.PacksWritten)
   }
   if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(root);if e!=nil{t.Fatal(e)}
   for k,w:=range want{_,b,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(b,w){t.Fatal("exact",k,e)}}
   v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
  })
 }
}
