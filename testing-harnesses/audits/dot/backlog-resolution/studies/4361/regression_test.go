package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"math/big";"reflect";"testing";"time";"math")
func TestBacklogNativeMiniSEED3Adaptive4361(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{Rows []struct{File,SourceSHA string;Records []struct{SID string}}}
 parse:=func(s string)MiniSEED3Instant{x,ok:=new(big.Int).SetString(s,10);if !ok{t.Fatal("instant")};q,r:=new(big.Int),new(big.Int);q.DivMod(x,big.NewInt(1000000000),r);return MiniSEED3Instant{q.Int64(),uint32(r.Uint64())}}
 load:=func(path,base string)*MiniSEED3View{
  b,e:=os.ReadFile(path);must(e);var p fixture;must(json.Unmarshal(b,&p));v:=&MiniSEED3View{SourceSHA:sha256.Sum256([]byte("individual field/corpus source receipts verified"))}
  for _,f:=range p.Rows{src,e:=os.ReadFile(filepath.Join(base,f.File));must(e);d,e:=hex.DecodeString(f.SourceSHA);must(e);var h [32]byte;copy(h[:],d);w,e:=OpenMiniSEED3Physical(ctx,bytes.NewReader(src),int64(len(src)),h,int64(len(src)),9000,len(f.Records));must(e);v.Records=append(v.Records,w.Records...)}
  return v
 }
 small:=load("/tmp/zs-resume/studies/4326/out/result.json",os.Getenv("ZS4325_INPUT"))
 field:=load("/tmp/zs-resume/studies/4355/out/physical.json",os.Getenv("ZS4354_INPUT"))
 type query struct{SID,Lo,Hi string}
 var a,b struct{Results []query}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4331/out/result.json");must(e);must(json.Unmarshal(p,&a));p,e=os.ReadFile("/tmp/zs-resume/studies/4359/out/result.json");must(e);must(json.Unmarshal(p,&b))
 for i:=range b.Results{b.Results[i].SID=field.Records[0].SID}
 for _,set:=range []struct{v *MiniSEED3View;q []query;direct,nodes,leaves,matches int}{{small,a.Results,3534,2058,449,1523},{field,b.Results,6270,0,0,6270}}{
  idx,e:=BuildMiniSEED3NominalIndex(ctx,set.v,len(set.v.Records));must(e);d,n,l,m:=0,0,0,0
  for _,q:=range set.q{lo,hi:=parse(q.Lo),parse(q.Hi);old,_,e:=idx.Query(ctx,q.SID,lo,hi,1<<32);must(e);got,st,e:=idx.QueryAdaptive(ctx,q.SID,lo,hi,1<<32);must(e);if !reflect.DeepEqual(old,got){t.Fatal("exact adaptive selection",q.SID)};d+=st.DirectChecked;n+=st.NodesVisited;l+=st.LeavesChecked;m+=len(got.Ranges)}
  if d!=set.direct||n!=set.nodes||l!=set.leaves||m!=set.matches{t.Fatal(d,n,l,m,set.direct,set.nodes,set.leaves,set.matches)}
  t.Logf("actual %d queries adaptive direct=%d nodes=%d leaves=%d exact matches=%d",len(set.q),d,n,l,m)
 }
 // Sparse extremely long interval overlaps ordinary small intervals. Use
 // exact controlled geometry and compare both index paths without fabricating
 // external sources or waveform values.
 v:=&MiniSEED3View{SourceSHA:small.SourceSHA};base:=time.Date(2000,1,1,0,0,0,0,time.UTC)
 for i:=0;i<4000;i++{t:=base.Add(time.Duration(i)*time.Second);v.Records=append(v.Records,MiniSEED3Record{SID:"controlled",Year:uint16(t.Year()),DayOfYear:uint16(t.YearDay()),Hour:uint8(t.Hour()),Minute:uint8(t.Minute()),Second:uint8(t.Second()),Encoding:3,Samples:20,RateBits:math.Float64bits(20)})}
 v.Records=append(v.Records,MiniSEED3Record{SID:"controlled",Year:2000,DayOfYear:1,Encoding:3,Samples:2,RateBits:math.Float64bits(-4000)})
 idx,e:=BuildMiniSEED3NominalIndex(ctx,v,len(v.Records));must(e);lo:=MiniSEED3Instant{base.Unix()+3000,0};hi:=MiniSEED3Instant{base.Unix()+3001,0}
 old,_,e:=idx.Query(ctx,"controlled",lo,hi,100);must(e);got,st,e:=idx.QueryAdaptive(ctx,"controlled",lo,hi,100);must(e)
 if !reflect.DeepEqual(old,got)||st.NodesVisited>=100||len(got.Ranges)!=1{t.Fatal("long overlap",got,st)}
 if p,s,e:=idx.QueryAdaptive(ctx,"controlled",lo,hi,1);e==nil||len(p.Ranges)!=0||s!=(MiniSEED3AdaptiveStats{}){t.Fatal("budget")}
}
