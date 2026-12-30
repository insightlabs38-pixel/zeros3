package main
import("crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestPostgresArrayWide4873(t *testing.T){
 var m []struct{File,SHA,WireSHA string;Bytes,WireBytes int;OID uint32};p,e:=os.ReadFile("/tmp/zs-resume/studies/4873/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)};elements,nulls:=0,0
 for _,a:=range m{p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4873_ROOT"),a.File));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if len(p)!=a.Bytes||hex.EncodeToString(h[:])!=a.SHA{t.Fatal("original raw payload")};x,e:=DecodePostgresArrayInline(p,2000,a.WireBytes);if e!=nil||x.ElementOID!=a.OID||len(x.Wire)!=a.WireBytes||hex.EncodeToString(x.SHA[:])!=a.WireSHA{t.Fatal(a,x,e)};elements+=x.Elements;nulls+=x.NullElements};if len(m)!=15||elements!=11900||nulls!=1219{t.Fatal(len(m),elements,nulls)};t.Logf("actual wide array receipts=%d elements=%d nulls=%d",len(m),elements,nulls)
}
