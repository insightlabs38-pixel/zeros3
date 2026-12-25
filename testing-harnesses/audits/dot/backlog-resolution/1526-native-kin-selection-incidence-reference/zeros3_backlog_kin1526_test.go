package main
import("bytes";"fmt";"os";"path/filepath";"runtime";"slices";"testing")
func TestBacklogKinIncidence1526(t *testing.T){
 for _,stale:=range []bool{false,true}{
  t.Run(fmt.Sprintf("stale-%t",stale),func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)};defer func(){s.Close()}()
   if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
   want:=map[string][]byte{};put:=func(k string,b []byte){if _,e=s.PutObject("b",k,b,"",nil);e!=nil{t.Fatal(e)};want[k]=b}
   prior,e:=os.ReadFile("/tmp/zs-base191/zeros3.go");if e!=nil{t.Fatal(e)}
   current,e:=os.ReadFile("/tmp/zs-base195/zeros3.go");if e!=nil{t.Fatal(e)}
   put("engine/old-release/zeros3.go",prior)
   var keys []string
   for _,dir:=range []string{"src/runtime","src/net/http","src/encoding/json","src/crypto/tls","src/go/types"}{
    es,e:=os.ReadDir(filepath.Join(runtime.GOROOT(),dir));if e!=nil{t.Fatal(e)}
    for _,x:=range es{if x.IsDir()||filepath.Ext(x.Name())!=".go"{continue};b,e:=os.ReadFile(filepath.Join(runtime.GOROOT(),dir,x.Name()));if e!=nil{t.Fatal(e)};if len(b)<kinMin||len(b)>512<<10{continue};k:=fmt.Sprintf("library/digest-%03d/%s",len(keys),x.Name());put(k,b);keys=append(keys,k);if len(keys)==32{break}}
    if len(keys)==32{break}
   }
   p:=defaultServeOptimizePolicy();p.lean=true
   // Store the real forward sketches; the whole pass is only fixture setup.
   r,e:=s.AuthorityOptimize(t.Context(),p);if e!=nil||r.Failed!=0{t.Fatal("initial plan",e,r.Failed)}
   path:=filepath.Join(dir,rgPlanCacheDir,kinFile);b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};count:=0;if !kinEach(b,func(kinSketch,[]byte){count++})||count<10{t.Fatal("native kin catalog",count)}
   if stale{for i,k:=range keys{if i%5!=0{if e=s.DeleteObject("b",k);e!=nil{t.Fatal(e)};delete(want,k)}};s.maintPruneHistory(0)}
   put("engine/new-unrelated-name/zeros3-current.go",current)
   p.scopes=[]optScope{{Bucket:"b",Prefix:"engine/new-unrelated-name/"}}
   calls:=0;probeKinNominate1526=func(n,scanned,selected,nominated int){calls++;t.Logf("kin1526 stale=%t bytes=%d scanned=%d selected=%d gone=%d nominated=%d",stale,n,scanned,selected,scanned-selected,nominated)}
   r,e=s.AuthorityOptimize(t.Context(),p);probeKinNominate1526=nil
   if e!=nil||r.Failed!=0||calls==0{t.Fatal("actual native nomination",e,r.Failed,calls)}
   t.Logf("kin1526 actual report stale=%t initial-sketches=%d nominated=%d changes=%d",stale,count,r.Nominated,len(r.Changes))
   if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
   keys=keys[:0];for k:=range want{keys=append(keys,k)};slices.Sort(keys)
   for _,k:=range keys{_,b,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(b,want[k]){t.Fatal("exact native body",k,e)}}
   v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
  })
 }
}
