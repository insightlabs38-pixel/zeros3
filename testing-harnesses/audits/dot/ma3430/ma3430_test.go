package main
import(
 "bytes"
 "fmt"
 "net/http/httptest"
 "os"
 "path/filepath"
 "slices"
 "testing"
)
func TestMA3430TwoSegmentRoster(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 old:=segTargetBytes;segTargetBytes=64<<20;defer func(){segTargetBytes=old}()
 d:=t.TempDir();s,e:=OpenStore(d);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 const n=512
 val:=func(i int)string{return fmt.Sprintf("live signed body %04d",i)}
 for i:=0;i<n;i++{
   _,e:=s.PutObject("b",fmt.Sprintf("k/%04d",i),[]byte(val(i)),"text/plain",nil);mustOK(t,e)
 }
 format:=s.formatSnapshot();want:=nsDump(t,s);mustOK(t,s.Close())
 original,e:=txnUnitsOf(d,format,false,nil);mustOK(t,e)
 if len(original)!=n{t.Fatal("need one retained unit per object")}
 dirs,e:=os.ReadDir(filepath.Join(d,segDirName));mustOK(t,e)
 var path string;var sc segScan
 for _,entry:=range dirs{
   if _,_,ok:=parseSegName(entry.Name());!ok||entry.IsDir(){continue}
   p:=filepath.Join(d,segDirName,entry.Name())
   x,e:=scanSegmentFile(p);mustOK(t,e)
   if len(x.units)==n{path,sc=p,x;break}
 }
 if path==""||sc.sealed||sc.badHdr{t.Fatal("need a genuine healthy active segment")}
 b,e:=os.ReadFile(path);mustOK(t,e)
 rh:=packRecHdr(sc.v2)
 j:=int64(sc.entries[len(sc.entries)/2].off)-rh
 if j<=packHeaderSize||j>=int64(len(b)){t.Fatal("split out of range")}
 firstUnit:=sc.entries[sc.units[0]]
 copyUnit:=b[int64(firstUnit.off)-rh:int64(firstUnit.off)+int64(firstUnit.stored)]
 head:=b[:packHeaderSize]
 // Reframe only the segment boundary; all original record bytes survive.
 mustOK(t,os.Remove(path))
 for i,data:=range [][]byte{head,b[:j],slices.Concat(head,b[j:]),slices.Concat(head,copyUnit)}{
   p:=segPath(d,uint64(19000+i),sc.v2)
   mustOK(t,os.WriteFile(p,data,0600))
 }
 actual,e:=txnUnitsOf(d,format,false,nil);mustOK(t,e)
 if len(actual)!=n{t.Fatalf("duplicate or empty segment changed population: %d",len(actual))}
 for i,x:=range original{
   y:=actual[i]
   if x.off!=y.off||x.n!=y.n||x.first!=y.first||!bytes.Equal(x.tail,y.tail)||!bytes.Equal(x.frames,y.frames){t.Fatalf("unit %d differs",i)}
 }
 o,e:=OpenStoreShared(d);mustOK(t,e);defer o.Close()
 if got:=nsDump(t,o);got!=want{t.Fatal("split warm namespace differs")}
 creds:=Credentials{AccessKeyID:"audit",SecretAccessKey:"audit-secret"}
 const region="us-east-1"
 ts:=httptest.NewServer(NewServer(o,creds,region));defer ts.Close()
 for i:=0;i<n;i+=16{
   got:=getSyncObjectBytes(t,ts,creds,region,"b",fmt.Sprintf("k/%04d",i))
   if string(got)!=val(i){t.Fatalf("signed body %d differs",i)}
 }
 t.Log("MA3430 exact: 512 independent units, two nonempty rosters, empty and duplicate controls, 32 signed bytes")
}
