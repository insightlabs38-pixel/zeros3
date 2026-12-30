package main
import("context";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestLMDB09ReceiptOrder4697(t *testing.T){
 var archives []struct{Profile,Path,SourceSHA string;SourceBytes int64};b,e:=os.ReadFile("/tmp/zs-resume/studies/4689/out/archives.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&archives);e!=nil{t.Fatal(e)}
 type row struct{Profile string;Pages []uint64};out:=[]row{}
 for _,q:=range archives{id,e:=hex.DecodeString(q.SourceSHA);if e!=nil{t.Fatal(e)};f,e:=os.Open(filepath.Join(os.Getenv("ZS4689_BASE"),q.Path));if e!=nil{t.Fatal(e)};d,e:=BuildLMDB09Directory(context.Background(),f,q.SourceBytes,[32]byte(id),q.SourceBytes,16<<20,2<<20,5000,50000,32);f.Close();if e!=nil{t.Fatal(e)};r:=row{Profile:q.Profile};for _,p:=range d.Pages{r.Pages=append(r.Pages,p.Page)};out=append(out,r)}
 b,e=json.Marshal(out);if e!=nil{t.Fatal(e)};if os.Getenv("ZS4697_RECORD")=="1"{if e=os.WriteFile("/tmp/zs-resume/studies/4697/out/incumbent-order.json",b,0644);e!=nil{t.Fatal(e)};return};want,e:=os.ReadFile("/tmp/zs-resume/studies/4697/out/incumbent-order.json");if e!=nil||string(b)!=string(want){t.Fatal("incumbent receipt order differs",e)}
}
