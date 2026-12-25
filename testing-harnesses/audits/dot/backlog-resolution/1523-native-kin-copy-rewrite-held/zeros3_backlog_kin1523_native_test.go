package main
import("bytes";"crypto/sha256";"fmt";"os";"path/filepath";"testing")
func TestBacklogKinLifecycle1523(t *testing.T){
 root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
 defer func(){s.Close()}()
 if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 want:=map[string][]byte{};path:=filepath.Join(root,rgPlanCacheDir,kinFile)
 p:=defaultServeOptimizePolicy();p.lean=true
 count:=func()(int,map[[32]byte]bool){b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};h:=map[[32]byte]bool{};n:=0;if !kinEach(b,func(k kinSketch,_ []byte){n++;h[k.sha]=true}){t.Fatal("invalid native kin catalog")};return n,h}
 put:=func(i int){
  name:=fmt.Sprintf("p/%c/f",'a'+i);b:=b5Text(uint64(1523+i),100<<10)
  if _,e=s.PutObject("b",name,b,"",nil);e!=nil{t.Fatal(e)};want[name]=b
  p.scopes=[]optScope{{Bucket:"b",Prefix:fmt.Sprintf("p/%c/",'a'+i)}}
  r,e:=s.AuthorityOptimize(t.Context(),p);if e!=nil||r.Failed!=0{t.Fatal("native scoped optimize",e,r.Failed)}
  _,h:=count();if !h[sha256.Sum256(b)]{t.Fatal("missing actual native arrival sketch",name)}
 }
 for i:=0;i<4;i++{put(i)}
 n,_:=count();if n!=4{t.Fatalf("initial native sketches %d",n)}
 old,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};put(4);n,_=count();fresh,e:=os.ReadFile(path);if e!=nil||n!=5||!bytes.HasPrefix(fresh,old){t.Fatal("actual native exact append",n,e)}
 if e=os.WriteFile(path,append(fresh,0xff,0xff,0xff,0x7f,0),0644);e!=nil{t.Fatal(e)}
 put(5);n,_=count();if n!=6{t.Fatal("native corrupt-tail recovery",n)}
 gone:=sha256.Sum256(want["p/a/f"]);if e=s.DeleteObject("b","p/a/f");e!=nil{t.Fatal(e)};delete(want,"p/a/f");s.maintPruneHistory(0)
 p.scopes=nil;r,e:=s.AuthorityOptimize(t.Context(),p);if e!=nil||r.Failed!=0{t.Fatal(e,r.Failed)};_,h:=count();if h[gone]{t.Fatal("whole prune retained removed sketch")}
 oldCap:=kinBytes;kinBytes=4<<10;defer func(){kinBytes=oldCap}()
 for i:=6;i<20;i++{put(i);fi,e:=os.Stat(path);if e!=nil||fi.Size()>kinBytes{t.Fatal("native cap",e,fi.Size())}}
 if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(root);if e!=nil{t.Fatal(e)}
 for k,b:=range want{_,got,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(got,b){t.Fatal("exact native body",k,e)}}
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
}
