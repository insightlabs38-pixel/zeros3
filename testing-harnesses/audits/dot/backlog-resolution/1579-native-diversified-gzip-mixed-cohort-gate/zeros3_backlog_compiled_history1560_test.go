package main
import("bytes";"context";"fmt";"os";"strings";"slices";"testing";"time")
func TestBacklogCompiledHistory1560(t *testing.T){
 rows:=controlled1555(t)
 slices.SortFunc(rows,func(a,b kcase1555)int{return strings.Compare(a.name,b.name)})
 want:=map[string][][]byte{}
 root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)};if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 for _,r:=range rows{key:=r.family+".gz";if r.family=="owner-source"{key=fmt.Sprintf("owner/source-%s.gz",r.name[strings.LastIndex(r.name,"-")+1:])}
  if _,e=s.PutObject("b",key,r.raw,"",nil);e!=nil{t.Fatal(e)};want[key]=append(want[key],r.raw)}
 verify:=func(s *Store){
  n:=0
  for k,a:=range want{hist,cur,e:=s.ListVersions("b",k);if e!=nil||cur==nil||len(hist)!=len(a)-1{t.Fatal("exact native history count",k,len(hist),len(a),e)}
    for i,v:=range hist{_,m,e:=s.headReplicaVersion("b",k,v.versionID);if e!=nil{t.Fatal(e)};p,e:=s.readManifestRange(m,byteRange{start:0,end:m.TotalLength-1});if e!=nil||!bytes.Equal(p,a[i]){t.Fatal("exact historic original",k,i,e)};n++}
    _,p,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(p,a[len(a)-1]){t.Fatal("exact current",k,e)};n++
  }
  if v,e:=s.Verify(true);e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)};t.Logf("history1560 verified=%d",n)
 }
 verify(s);s.sealSegments()
 pol:=defaultServeOptimizePolicy();pol.Profile="archive";pol.CompiledTransforms=true;pol.Candidates=2;pol.Apply=false;pol.WorkBudget=1<<30
 a,e:=s.AuthorityOptimize(context.Background(),pol);if e!=nil{t.Fatal(e)}
 t.Logf("history1560 arm=%s budgeted planned=%d current=%d options=%d encodes=%d failed=%d",os.Getenv("ZEROS3_1560_ARM"),a.Planned.Bytes,a.Current.Bytes,a.Options,a.Encodes,a.Failed)
 pol.WorkBudget=0;st:=time.Now();b,e:=s.AuthorityOptimize(context.Background(),pol);if e!=nil{t.Fatal(e)}
 c,e:=s.AuthorityOptimize(context.Background(),pol);if e!=nil||b.Planned.Bytes!=c.Planned.Bytes||b.Options!=c.Options{t.Fatal("warm exact plan",b.Planned.Bytes,c.Planned.Bytes,b.Options,c.Options,e)}
 t.Logf("history1560 arm=%s unbudgeted planned=%d current=%d options=%d first_encodes=%d repeat_encodes=%d elapsed_ns=%d",os.Getenv("ZEROS3_1560_ARM"),b.Planned.Bytes,b.Current.Bytes,b.Options,b.Encodes,c.Encodes,time.Since(st).Nanoseconds())
 pol.Apply=true;r,e:=s.AuthorityOptimize(context.Background(),pol);if e!=nil||r.Failed!=0{t.Fatal("same key apply",e,r.Failed)}
 t.Logf("history1560 arm=%s apply planned=%d applied=%d waiting=%d failed=%d",os.Getenv("ZEROS3_1560_ARM"),r.Planned.Bytes,r.Applied,r.Waiting,r.Failed)
 verify(s);if e=s.Close();e!=nil{t.Fatal(e)}
 if _,e=gcCollect(root,true);e!=nil{t.Fatal(e)};if _,e=compactStore(root,defaultCompactOptions());e!=nil{t.Fatal(e)}
 if _,e=repackStore(root,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});e!=nil{t.Fatal(e)};if _,e=gcCollect(root,true);e!=nil{t.Fatal(e)}
 s,e=OpenStore(root);if e!=nil{t.Fatal(e)};verify(s);if e=s.Close();e!=nil{t.Fatal(e)}
 lo,al,ca:=physical1555(t,root);t.Logf("history1560 arm=%s settled logical=%d allocated=%d cache_alloc=%d",os.Getenv("ZEROS3_1560_ARM"),lo,al,ca)
}
