package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestPostgresAlignedVarlena4872(t *testing.T){
 var a struct{SourceSHA string;SourceBytes int64;Rows int;Payloads map[string][]*struct{Bytes int;SHA string}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4871/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&a);e!=nil{t.Fatal(e)};p,e=os.ReadFile(filepath.Join(os.Getenv("ZS4869_ROOT"),"heap.bin"));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=a.SourceSHA{t.Fatal("original source")};r:=bytes.NewReader(p);ctx:=context.Background();d,e:=BuildPostgresPageDirectory(ctx,r,a.SourceBytes,h,0,a.SourceBytes,100);if e!=nil{t.Fatal(e)};hd,e:=BuildPostgresHeapDirectory(ctx,r,d,a.SourceBytes,1000);if e!=nil{t.Fatal(e)}
 n,failOld:=0,0;for c,w:=range a.Payloads{var b uint32;var lp uint16;if _,e=fmt.Sscanf(c,"(%d,%d)",&b,&lp);e!=nil{t.Fatal(e)};tu,e:=ReadPostgresHeapTuple(ctx,r,d,hd,b,lp,8192);if e!=nil{t.Fatal(e)};k:=[]PostgresScalarKind{PostgresScalarInt4,PostgresScalarInlineBytes,PostgresScalarInlineBytes8,PostgresScalarInlineBytes};v,e:=ProjectPostgresHeapScalars(tu,k,[]bool{false,true,true,true},8192);if e!=nil||len(v)!=3{t.Fatal(c,e)};for j,x:=range v{q:=w[j];if q==nil{if !x.Null{t.Fatal("null")};continue};h:=sha256.Sum256(x.Bytes);if x.Null||len(x.Bytes)!=q.Bytes||hex.EncodeToString(h[:])!=q.SHA{t.Fatal("actual raw payload",c,j)};n++}
 k[2]=PostgresScalarInlineBytes;if _,e=ProjectPostgresHeapScalars(tu,k,[]bool{false,true,true,true},8192);e!=nil{failOld++}
 };if n!=15||failOld!=5{t.Fatal(n,failOld)};t.Logf("actual large array payloads=%d original explicit 4-byte misalignment errors=%d",n,failOld)
}
