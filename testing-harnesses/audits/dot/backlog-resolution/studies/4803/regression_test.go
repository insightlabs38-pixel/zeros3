package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestPostgresLZ4Value4803(t *testing.T){
 var m []struct{File,WireSHA,SHA string;Codec int;WireBytes,Raw int64;Ranges []struct{Offset,Count int64;SHA string}}
 v,e:=os.ReadFile("/tmp/zs-resume/studies/4802/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(v,&m);e!=nil{t.Fatal(e)}
 ctx:=context.Background();values,ranges,seqs:=0,0,0;var rawBytes,wireBytes int64
 for _,a:=range m{if a.Codec!=1{continue};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4802_ROOT"),a.File));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(b);if hex.EncodeToString(h[:])!=a.WireSHA{t.Fatal("original source")};raw,d,e:=ReadPostgresLZ4Value(ctx,bytes.NewReader(b),a.WireBytes,h,a.WireBytes,a.Raw);if e!=nil||d.RawBytes!=a.Raw||hex.EncodeToString(d.RawSHA[:])!=a.SHA{t.Fatal(a.File,d,e)};for _,x:=range a.Ranges{sum:=sha256.Sum256(raw[x.Offset:x.Offset+x.Count]);if hex.EncodeToString(sum[:])!=x.SHA{t.Fatal(a.File,x)};ranges++};values++;seqs+=d.Sequences;rawBytes+=a.Raw;wireBytes+=a.WireBytes
 if _,_,e=ReadPostgresLZ4Value(ctx,bytes.NewReader(b),a.WireBytes,h,a.WireBytes,a.Raw-1);e==nil{t.Fatal("decoded budget")}
 }
 if values!=16||ranges!=64||rawBytes!=217600||wireBytes!=99426{t.Fatal(values,ranges,rawBytes,wireBytes)};t.Logf("actual native LZ4 values=%d ranges=%d decoded=%d stored=%d sequences=%d",values,ranges,rawBytes,wireBytes,seqs)
}
