package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestCheckedXZFilters3617(t *testing.T){
 type row struct{Name string;Size int64;Raw string `json:"raw_sha"`}
 var bcj struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3524/out/producer.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&bcj);e!=nil{t.Fatal(e)}
 roots:=map[string][]row{"/workspace/scratch/59970b1bf780/zs-squashfs3511/bcj3524":bcj.Rows}
 for _,n:=range []string{"3615","3616"}{var rows []row;b,e:=os.ReadFile("/tmp/zs-resume/studies/"+n+"/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)};roots["/workspace/scratch/59970b1bf780/zs-xz-delta"+n]=rows}
 ctx:=context.Background();count:=0;var decoded int64
 for root,rows:=range roots{for _,x:=range rows{p,e:=os.ReadFile(filepath.Join(root,x.Name+".xz"));if e!=nil{t.Fatal(e)};h:=sha256.New();r,e:=decodeXZOneFilter3617(ctx,bytes.NewReader(p),int64(len(p)),x.Size,4<<20,patchMaxDict,x.Raw,h)
  if e!=nil||r.Decoded!=x.Size||fmt.Sprintf("%x",h.Sum(nil))!=x.Raw||fmt.Sprintf("%x",r.SHA256)!=x.Raw{t.Fatal(root,x.Name,r,e)};count++;decoded+=r.Decoded
 }}
 t.Logf("actual official x86 BCJ/Delta filter-chain containers=%d decoded=%d exact",count,decoded)
}
