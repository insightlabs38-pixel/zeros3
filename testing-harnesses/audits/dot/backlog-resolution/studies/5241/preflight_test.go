package main
import("bytes";"fmt";"os";"path/filepath";"testing")
func TestActualCanonicalFields(t *testing.T){
 root:=os.Getenv("ZS_CUT5241");for v:=1;v<=3;v++{b,e:=os.ReadFile(filepath.Join(root,fmt.Sprintf("v%d.manifest.json",v)));if e!=nil{t.Fatal(e)};p,e:=parseCheckpointCut(b);if e!=nil||p.receipt.Step!=uint64(v-1){t.Fatal("actual canonical",e)}
  for _,x:=range [][2]string{{`"format"`,`"Format"`},{`"step"`,`"Step"`},{`"path"`,`"Path"`},{`"sha256"`,`"SHA256"`},{`"version":1`,`"version":1,"Version":1`}}{m:=bytes.Replace(b,[]byte(x[0]),[]byte(x[1]),1);if bytes.Equal(b,m){t.Fatal("control unchanged")};_,e=parseCheckpointCut(m);t.Logf("actual step=%d case=%q refused=%t",v-1,x[0],e!=nil);if e==nil&&os.Getenv("ZS_REQUIRE_CANONICAL5241")=="1"{t.Fatal("noncanonical key admitted")}}
 }
}
