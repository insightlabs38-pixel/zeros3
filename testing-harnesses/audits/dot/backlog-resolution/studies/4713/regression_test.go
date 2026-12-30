package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestLevelDBLegacyWALRange4713(t *testing.T){
 var m struct{Rows []struct{Profile string;Queries,OutputBytes,FullRecordInput,SelectedFragmentInput int64;Rows []struct{Key,SHA string;Offset,Bytes,ValueBytes,SelectedFragmentInput,FullRecordInput int64;Sequence uint64}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4712/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{x,e:=hex.DecodeString(s);if e!=nil{t.Fatal(e)};return [32]byte(x)};ctx:=context.Background();var queries,logical,physical,baseline int64
 for _,r:=range m.Rows{z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4707_ROOT"),r.Profile,"000012.log"));if e!=nil{t.Fatal(e)};catalog,e:=ReadLevelDBLegacyCatalog(ctx,bytes.NewReader(z),int64(len(z)),sha256.Sum256(z),false,2<<20,2<<20,1024,1000,1000,10000);if e!=nil{t.Fatal(e)};table:=map[string][2]int{};for i,a:=range catalog.Batches{for j,x:=range a.Entries{table[hex.EncodeToString(x.Key)]=[2]int{i,j}}}
 for _,p:=range r.Rows{ij,ok:=table[p.Key];if !ok{t.Fatal("missing selected key")};x:=catalog.Batches[ij[0]].Entries[ij[1]];if x.Sequence!=p.Sequence||x.ValueBytes!=p.ValueBytes{t.Fatal("value metadata")};a,e:=ReadLevelDBLegacyWALRange(ctx,bytes.NewReader(z),catalog,ij[0],ij[1],p.Offset,p.Bytes,p.SelectedFragmentInput,p.Bytes);if e!=nil||int64(len(a.Data))!=p.Bytes||a.SHA!=id(p.SHA)||a.PhysicalBytes!=p.SelectedFragmentInput{t.Fatal(p.Key,p.Offset,e)};queries++;logical+=p.Bytes;physical+=a.PhysicalBytes;baseline+=p.FullRecordInput}
 p:=r.Rows[0];ij:=table[p.Key];if a,e:=ReadLevelDBLegacyWALRange(ctx,bytes.NewReader(z),catalog,ij[0],ij[1],p.ValueBytes+1,0,1<<20,1<<20);e==nil||a.Data!=nil{t.Fatal("past EOF")}
 if a,e:=ReadLevelDBLegacyWALRange(ctx,bytes.NewReader(z),catalog,ij[0],ij[1],p.Offset,p.Bytes,p.SelectedFragmentInput-1,p.Bytes);e==nil||a.Data!=nil{t.Fatal("selected physical budget")}
 }
 if queries!=688||logical!=249102||physical!=17198233||baseline!=379837232{t.Fatal("oracle totals",queries,logical,physical,baseline)};t.Logf("actual WAL selected queries=%d logical=%d verified physical=%d full record input=%d",queries,logical,physical,baseline)
}
