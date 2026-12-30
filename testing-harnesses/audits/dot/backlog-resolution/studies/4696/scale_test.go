package main
import("context";"encoding/hex";"encoding/json";"os";"testing")
func TestLMDB09Large4696(t *testing.T){
 var ref struct{SourceSHA,LogicalSHA string;SourceBytes,Count,LogicalBytes int64}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4696/out/source.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&ref);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil{t.Fatal(e)};return [32]byte(b)}
 f,e:=os.Open(os.Getenv("ZS4696_FILE"));if e!=nil{t.Fatal(e)};defer f.Close()
 d,e:=BuildLMDB09Directory(context.Background(),f,ref.SourceBytes,id(ref.SourceSHA),ref.SourceBytes,64<<20,32<<20,20000,50000,32);if e!=nil{t.Fatal(e)}
 var got bool;for _,r:=range d.DBs{if r.Name=="objects"{got=true;if r.Count!=uint64(ref.Count)||r.LogicalBytes!=uint64(ref.LogicalBytes)||r.SHA!=id(ref.LogicalSHA){t.Fatal("exact value stream receipt")}}};if !got||d.ReachablePages+d.FreePages!=8019{t.Fatal("page coverage")};t.Logf("actual source bytes=%d directory physical=%d pages=%d free=%d",ref.SourceBytes,d.PhysicalBytes,d.ReachablePages,d.FreePages)
}
func BenchmarkLMDB09Large4696(b *testing.B){
 var ref struct{SourceSHA string;SourceBytes int64};p,e:=os.ReadFile("/tmp/zs-resume/studies/4696/out/source.json");if e!=nil{b.Fatal(e)};if e=json.Unmarshal(p,&ref);e!=nil{b.Fatal(e)};id,e:=hex.DecodeString(ref.SourceSHA);if e!=nil{b.Fatal(e)};f,e:=os.Open(os.Getenv("ZS4696_FILE"));if e!=nil{b.Fatal(e)};defer f.Close();ctx:=context.Background();b.ReportAllocs();b.SetBytes(ref.SourceBytes);b.ResetTimer()
 for i:=0;i<b.N;i++{d,e:=BuildLMDB09Directory(ctx,f,ref.SourceBytes,[32]byte(id),ref.SourceBytes,64<<20,32<<20,20000,50000,32);if e!=nil||d==nil{b.Fatal(e)}}
}
