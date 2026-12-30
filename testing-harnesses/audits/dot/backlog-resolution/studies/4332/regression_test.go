package main
import("bytes";"context";"crypto/sha256";"encoding/json";"encoding/hex";"fmt";"os";"path/filepath";"math/big";"sort";"testing";"time";"math")
func TestBacklogNativeMiniSEED3Nominal4332(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var physical struct{Rows []struct{File,SourceSHA string;Records []struct{SID string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4326/out/result.json");must(e);must(json.Unmarshal(b,&physical))
 var reference struct{Results []struct{SID,Lo,Hi,Kind string;Records [][]json.RawMessage}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4331/out/result.json");must(e);must(json.Unmarshal(b,&reference))
 type view struct{Name string;V *MiniSEED3View};var views []view
 for _,f:=range physical.Rows{
  src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4325_INPUT"),f.File));must(e)
  digest,e:=hex.DecodeString(f.SourceSHA);must(e);if len(digest)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],digest)
  v,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),9000,len(f.Records));must(e);views=append(views,view{f.File,v})
 }
 parse:=func(s string)MiniSEED3Instant{x,ok:=new(big.Int).SetString(s,10);if !ok{t.Fatal("integer instant")};q,r:=new(big.Int),new(big.Int);q.DivMod(x,big.NewInt(1000000000),r);if !q.IsInt64(){t.Fatal("seconds")};return MiniSEED3Instant{q.Int64(),uint32(r.Uint64())}}
 type hit struct{File string;Record int;Start,End uint32}
 sortHits:=func(v []hit){sort.Slice(v,func(i,j int)bool{if v[i].File!=v[j].File{return v[i].File<v[j].File};return v[i].Record<v[j].Record})}
 total,samples:=0,int64(0)
 for _,q:=range reference.Results{
  lo,hi:=parse(q.Lo),parse(q.Hi);var got,want []hit
  for _,v:=range views{
   p,e:=PlanMiniSEED3NominalRanges(ctx,v.V,q.SID,lo,hi,len(v.V.Records),1<<32);must(e)
   last:=-1;var n int64
   for _,r:=range p.Ranges{if r.Record<=last{t.Fatal("source order")};last=r.Record;got=append(got,hit{v.Name,r.Record,r.Start,r.End});n+=int64(r.End-r.Start)}
   if n!=p.Samples{t.Fatal("count")}
   for _,i:=range p.Opaque{if v.V.Records[i].SID!=q.SID{t.Fatal("opaque SID")}}
  }
  for _,x:=range q.Records{if len(x)!=4{t.Fatal("receipt")};var h hit;must(json.Unmarshal(x[0],&h.File));must(json.Unmarshal(x[1],&h.Record));must(json.Unmarshal(x[2],&h.Start));must(json.Unmarshal(x[3],&h.End));want=append(want,h)}
  sortHits(got);sortHits(want);if len(got)!=len(want){t.Fatal("selection count",q.Kind,q.SID,len(got),len(want))};for i,h:=range got{if h!=want[i]{t.Fatal("selection",q.Kind,h,want[i])};samples+=int64(h.End-h.Start)}
  total+=len(got)
 }
 if len(reference.Results)!=1004||total!=1523||samples!=31161{t.Fatal(len(reference.Results),total,samples)}
 // Split seconds support years beyond UnixNano without an overflow; a 60th
 // second is explicitly opaque until a leap-second model is supplied.
 sid:="FDSN:XX_TEST__B_H_Z";r:=MiniSEED3Record{SID:sid,Year:65000,DayOfYear:365,Encoding:3,Samples:3,RateBits:math.Float64bits(3)}
 first,ok:=miniSEED3NominalStart(r);if !ok||first.Seconds!=time.Date(65000,1,365,0,0,0,0,time.UTC).Unix(){t.Fatal("far time")}
 leap:=r;leap.Second=60;v:=&MiniSEED3View{SourceSHA:sha256.Sum256([]byte("controlled nominal geometry")),Records:[]MiniSEED3Record{r,leap}}
 p,e:=PlanMiniSEED3NominalRanges(ctx,v,sid,MiniSEED3Instant{first.Seconds,333333334},MiniSEED3Instant{first.Seconds,666666667},2,1);must(e)
 if len(p.Ranges)!=1||p.Ranges[0]!=(MiniSEED3NominalRange{0,2,3})||len(p.Opaque)!=1||p.Opaque[0]!=1{t.Fatal("exact rational and leap scope",p)}
 if p,e:=PlanMiniSEED3NominalRanges(ctx,v,sid,MiniSEED3Instant{first.Seconds,0},MiniSEED3Instant{first.Seconds+1,0},2,2);e==nil||len(p.Ranges)!=0{t.Fatal("budget")}
 canceled,stop:=context.WithCancel(ctx);stop();if p,e:=PlanMiniSEED3NominalRanges(canceled,v,sid,first,MiniSEED3Instant{first.Seconds+1,0},2,3);e==nil||len(p.Ranges)!=0{t.Fatal("cancel")}
 t.Logf("1004 exact nominal queries, %d selected record intervals and %d sample indices, no leap-second inference",total,samples);fmt.Sprint(total)
}
