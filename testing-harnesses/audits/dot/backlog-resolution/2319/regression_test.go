package main
import(
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "testing"
)
type artifactRef2319 struct{Tree string;Generation uint64;Commitment string;SHA [32]byte}
func TestBacklogDependencyReceipt2319(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 dir:=t.TempDir();s,e:=OpenStore(dir);must(e);must(s.CreateBucket("receipts"))
 var refs []artifactRef2319;var roots []*FileTreeRoot
 var data [][]byte
 put:=func(r *FileTreeRoot,b []byte)*FileTreeRoot{
  op:=FileTreeOp{Op:"put",Path:"artifact",Data:b}
  a,e:=s.FileTreeApply(r.Tree,FileTreeApplyOptions{Expect:r.Gen,Commitment:r.commit},func(fn func(int,*FileTreeOp)error)error{return fn(1,&op)});must(e);return a.Root
 }
 for _,id:=range []int{2273,2279,2287,2288,2293,2308,2311,2312}{
  p,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/native.patch",id));must(e)
  q,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/regression_test.go",id));must(e)
  // Real source artifacts, canonical concatenated receipt input bytes.
  b,e:=json.Marshal(struct{Study int;Patch,Test [32]byte}{id,sha256.Sum256(p),sha256.Sum256(q)});must(e)
  r,e:=s.FileTreeCreate();must(e);r=put(r,b);roots=append(roots,r);data=append(data,b);refs=append(refs,artifactRef2319{r.Tree,r.Gen,fmt.Sprintf("%x",r.commit),sha256.Sum256(b)})
 }
 deps:=[][]int{{},{},{0},{0,1},{2},{3,4},{1},{6}}
 closure:=func(i int)[]int{seen:=map[int]bool{};var walk func(int);walk=func(j int){if seen[j]{return};seen[j]=true;for _,p:=range deps[j]{walk(p)}};walk(i);var out []int;for j:=range refs{if seen[j]{out=append(out,j)}};return out}
 publish:=func(i int,key string)(bool,error){
  var conditions []TransactionCondition;var bindings []artifactRef2319
  for _,j:=range closure(i){r:=refs[j];conditions=append(conditions,TransactionCondition{Tree:r.Tree,Generation:r.Generation,Commitment:r.Commitment});bindings=append(bindings,r)}
  b,e:=json.Marshal(bindings);must(e)
  res,e:=s.Transact(t.Context(),TransactionRequest{Version:2,If:conditions,Do:[]TransactionChange{{Put:"s3://receipts/"+key,Base64:b,ContentType:"application/json"}}})
  if e!=nil{return false,e};if res.Written!=1{t.Fatal("expected real output receipt",res)};return true,nil
 }
 for i:=range refs{ok,e:=publish(i,fmt.Sprintf("before-%d",i));must(e);if !ok{t.Fatal("initial valid inputs")}}
 // Controlled ordinary content version change, independent of historical identity.
 var edited []byte;edited=append(edited,data[1]...);edited=append(edited,'\n')
 latest:=put(roots[1],edited);if latest.Gen<=roots[1].Gen{t.Fatal("native head did not move")}
 affected,unaffected,directMiss:=0,0,0
 for i:=range refs{
  stale:=false;for _,j:=range closure(i){if j==1{stale=true}}
  direct:=i==1;for _,j:=range deps[i]{if j==1{direct=true}}
  if stale&&!direct{directMiss++}
  key:=fmt.Sprintf("after-%d",i);ok,e:=publish(i,key)
  if stale{
   if e==nil||ok{t.Fatal("stale actual source accepted",i)}
   if _,_,e=s.GetObject("receipts",key);e==nil{t.Fatal("rejected receipt published",i)}
   affected++
  }else{must(e);if !ok{t.Fatal("unrelated root caused refusal",i)};unaffected++}
 }
 if affected==0||unaffected==0||directMiss==0{t.Fatal("graph control not attained")}
 must(s.Close());s,e=OpenStore(dir);must(e);defer s.Close()
 for i,r:=range refs{
  q,e:=s.FileTreeOpenReader(r.Tree,r.Generation);must(e);f,e:=q.Open("artifact");must(e);b,e:=io.ReadAll(io.NewSectionReader(f,0,f.Info.Size));must(e);must(q.Close());if sha256.Sum256(b)!=r.SHA{t.Fatal("historical identity changed",i)}
  _,receipt,e:=s.GetObject("receipts",fmt.Sprintf("before-%d",i));must(e);var bound []artifactRef2319;must(json.Unmarshal(receipt,&bound));for k,j:=range closure(i){if bound[k]!=refs[j]{t.Fatal("historical receipt bind")}}
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 t.Logf("actual roots=%d direct-only missed stale=%d exact conditional stale refused=%d unaffected eligible=%d global refresh unnecessary=%d",len(refs),directMiss,affected,unaffected,unaffected)
}
