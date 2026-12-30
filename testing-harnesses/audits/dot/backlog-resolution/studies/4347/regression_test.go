package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"math";"math/big";"reflect";"testing";"time";"math/rand")
func TestBacklogNativeMiniSEED3NominalIndex4347(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var source struct{Rows []struct{File,SourceSHA string;Records []struct{SID string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4326/out/result.json");must(e);must(json.Unmarshal(b,&source))
 var reference struct{Results []struct{SID,Lo,Hi string;Records [][]json.RawMessage}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4331/out/result.json");must(e);must(json.Unmarshal(b,&reference))
 view:=&MiniSEED3View{SourceSHA:sha256.Sum256([]byte("actual corpus record-index reference, individual views verified"))};offsets:=map[string]int{}
 for _,f:=range source.Rows{src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4325_INPUT"),f.File));must(e);dig,e:=hex.DecodeString(f.SourceSHA);must(e);var h [32]byte;copy(h[:],dig);v,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),9000,len(f.Records));must(e);offsets[f.File]=len(view.Records);view.Records=append(view.Records,v.Records...)}
 parse:=func(s string)MiniSEED3Instant{x,ok:=new(big.Int).SetString(s,10);if !ok{t.Fatal("instant")};q,r:=new(big.Int),new(big.Int);q.DivMod(x,big.NewInt(1000000000),r);return MiniSEED3Instant{q.Int64(),uint32(r.Uint64())}}
 idx,e:=BuildMiniSEED3NominalIndex(ctx,view,len(view.Records));must(e)
 leaves,nodes,entries,hits:=0,0,0,0
 for _,q:=range reference.Results{
  lo,hi:=parse(q.Lo),parse(q.Hi)
  stock,e:=PlanMiniSEED3NominalRanges(ctx,view,q.SID,lo,hi,len(view.Records),1<<32);must(e)
  got,st,e:=idx.Query(ctx,q.SID,lo,hi,1<<32);must(e)
  if !reflect.DeepEqual(stock,got){t.Fatal("exact index vs prior planner",q.SID,stock,got)}
  expected:=map[int][2]uint32{};for _,x:=range q.Records{var f string;var r int;var a,b uint32;must(json.Unmarshal(x[0],&f));must(json.Unmarshal(x[1],&r));must(json.Unmarshal(x[2],&a));must(json.Unmarshal(x[3],&b));expected[offsets[f]+r]=[2]uint32{a,b}}
  if len(expected)!=len(got.Ranges){t.Fatal("reference count")};for _,r:=range got.Ranges{if expected[r.Record]!=([2]uint32{r.Start,r.End}){t.Fatal("original sample interval")}}
  leaves+=st.LeavesChecked;nodes+=st.NodesVisited;entries+=st.Entries;hits+=len(got.Ranges)
 }
 if len(reference.Results)!=1004||hits!=1523||entries!=34804||leaves!=2373||nodes!=14546{t.Fatal(hits,entries,leaves,nodes)}
 // Controlled geometry: clone 52 genuine record headers across disjoint
 // chronological groups (no claim original data exists at shifted times).
 groups:=map[string][]MiniSEED3Record{};for _,r:=range view.Records{if r.Samples>0&&r.Encoding!=0&&math.Float64frombits(r.RateBits)!=0{groups[r.SID]=append(groups[r.SID],r)}}
 var template []MiniSEED3Record;for _,g:=range groups{if len(g)>len(template){template=g}}
 if len(template)!=52{t.Fatal("template")}
 var minStart,maxStart int64;for i,r:=range template{v,_:=miniSEED3NominalStart(r);if i==0||v.Seconds<minStart{minStart=v.Seconds};if i==0||v.Seconds>maxStart{maxStart=v.Seconds}}
 stride:=maxStart-minStart+86400*3
 stress:=&MiniSEED3View{SourceSHA:view.SourceSHA};for k:=0;k<200;k++{for _,r:=range template{
  s,_:=miniSEED3NominalStart(r);u:=time.Unix(s.Seconds+int64(k)*stride,int64(s.Nanoseconds)).UTC();if u.Year()<0||u.Year()>65535{t.Fatal("controlled date")}
  r.Year=uint16(u.Year());r.DayOfYear=uint16(u.YearDay());r.Hour=uint8(u.Hour());r.Minute=uint8(u.Minute());r.Second=uint8(u.Second());r.Nanosecond=uint32(u.Nanosecond());stress.Records=append(stress.Records,r)
 }}
 // Add five two-sample very-low-rate overlap controls. They span many
 // physically distinct groups; no proportional sample enumeration is needed.
 first:=stress.Records[0];for i:=0;i<5;i++{r:=first;r.Samples=2;r.RateBits=math.Float64bits(-float64(stride*int64(180-i*15)));stress.Records=append(stress.Records,r)}
 ti,e:=BuildMiniSEED3NominalIndex(ctx,stress,len(stress.Records));must(e)
 rng:=rand.New(rand.NewSource(4347));largeEntries,largeNodes,largeLeaves:=0,0,0
 for i:=0;i<96;i++{r:=stress.Records[rng.Intn(len(stress.Records)-5)];lo,_:=miniSEED3NominalStart(r);hi:=MiniSEED3Instant{lo.Seconds+1,lo.Nanoseconds}
  a,e:=PlanMiniSEED3NominalRanges(ctx,stress,r.SID,lo,hi,len(stress.Records),1<<32);must(e)
  z,s,e:=ti.Query(ctx,r.SID,lo,hi,1<<32);must(e);if !reflect.DeepEqual(a,z){t.Fatal("controlled overlap")}
  largeEntries+=s.Entries;largeNodes+=s.NodesVisited;largeLeaves+=s.LeavesChecked
 }
 if largeLeaves>=largeEntries/10||largeNodes>=largeEntries/10{t.Fatal("index ineffective",largeEntries,largeNodes,largeLeaves)}
 t.Logf("actual 1004 queries, %d logical linear entries vs %d index nodes/%d checked leaves, %d exact matches; controlled %d records, 96 queries linear=%d nodes=%d leaves=%d",entries,nodes,leaves,hits,len(stress.Records),largeEntries,largeNodes,largeLeaves)
}
