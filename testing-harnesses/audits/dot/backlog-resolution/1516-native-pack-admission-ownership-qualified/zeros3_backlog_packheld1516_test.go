package main
import(
 "bytes"
 "fmt"
 "slices"
 "testing"
 "time"
)
func TestBacklogNativePackHeld1516(t *testing.T) {
 root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
 if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 objs:=df194Collection(12,80)
 near:=b5Text(1952,120<<10)
 for i:=0;i<12;i++ { v:=slices.Clone(near); copy(v[32<<10+i*32:],[]byte(fmt.Sprintf("version %03d %s",i,"small distinct line")));objs[fmt.Sprintf("near/%03d",i)]=v }
 base:=b5Text(195,240<<10)
 for i:=0;i<8;i++{
  v:=slices.Clone(base)
  for j:=i%3;j*4096+4096<=len(v);j+=3{copy(v[j*4096:],b5Text(uint64(195000+i*1000+j),4096))}
  objs[fmt.Sprintf("far/%03d",i)]=v
 }
 keys:=make([]string,0,len(objs));for k:=range objs{keys=append(keys,k)};slices.Sort(keys)
 for _,k:=range keys{if _,e=s.PutObject("b",k,objs[k],"",nil);e!=nil{t.Fatal(e)}}
 s.sealSegments()
 calls,held:=0,0
 probePackHeld1516=func(n,m,h int,a,b time.Duration){calls++;held+=h;t.Logf("native packHeld eligible=%d planned=%d held=%d stock_us=%d candidate_us=%d",n,m,h,a.Microseconds(),b.Microseconds())}
 defer func(){probePackHeld1516=nil}()
 p:=defaultServeOptimizePolicy();p.lean=true
 r,e:=s.AuthorityOptimize(t.Context(),p);if e!=nil||r.Failed!=0{t.Fatal("native optimize",e,r.Failed)}
 t.Logf("native outcome changes=%d packHeld=%d calls=%d",len(r.Changes),r.PackHeld,calls)
 if calls==0||held==0{t.Fatal("fixture did not exercise native held records")}
 if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close()
 for _,k:=range keys{_,b,e:=s.GetObject("b",k);if e!=nil||!bytes.Equal(b,objs[k]){t.Fatal("exact whole object",k,e)}}
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep exact",e,v.Issues)}
}
