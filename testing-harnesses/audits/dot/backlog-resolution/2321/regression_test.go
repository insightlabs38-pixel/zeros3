package main
import(
 "bytes"
 "compress/flate"
 "encoding/binary"
 "fmt"
 "io"
 "math"
 "os"
 "path/filepath"
 "slices"
 "syscall"
 "testing"
 "time"
)
type costRow2321 struct{k [16]byte;s,w uint64;whole bool}
func parseCosts2321(raw []byte)([]costRow2321,error){
 r:=rgPR{b:raw};n:=r.n(18);rows:=make([]costRow2321,0,n)
 for range n{if len(r.b)<16{return nil,fmt.Errorf("record")};var x costRow2321;copy(x.k[:],r.b[:16]);r.b=r.b[16:];x.s=r.u();x.w=r.u();x.whole=r.bool();rows=append(rows,x)}
 if !r.done(){return nil,fmt.Errorf("invalid R map")};return rows,nil
}
func originalCosts2321(rows []costRow2321)[]byte{var w rgPW;w.u(uint64(len(rows)));for _,r:=range rows{w.b=append(w.b,r.k[:]...);w.u(r.s);w.u(r.w);w.bool(r.whole)};return w.b}
func exactDecimal2321(v uint64,scale float64)(int64,bool){
 x:=math.Float64frombits(v);y:=x*scale
 if math.IsNaN(y)||math.IsInf(y,0)||y>=float64(math.MaxInt64)||y<float64(math.MinInt64){return 0,false}
 n:=int64(y);return n,math.Float64bits(float64(n)/scale)==v
}
func columnCosts2321(rows []costRow2321,scale int64)([]byte,bool){
 var b []byte;b=binary.AppendUvarint(b,uint64(len(rows)));b=binary.AppendUvarint(b,uint64(scale))
 for _,r:=range rows{b=append(b,r.k[:]...)}
 for _,which:=range []int{0,1}{for _,r:=range rows{v:=r.s;if which==1{v=r.w};if scale==0{b=binary.AppendUvarint(b,v)}else{n,ok:=exactDecimal2321(v,float64(scale));if !ok{return nil,false};b=binary.AppendVarint(b,n)}}}
 for i:=0;i<len(rows);i+=8{var v byte;for j:=0;j<8&&i+j<len(rows);j++{if rows[i+j].whole{v|=1<<j}};b=append(b,v)}
 return b,true
}
func decodeColumn2321(b []byte)([]costRow2321,error){
 n,z:=binary.Uvarint(b);if z<=0||n>rgReadTabMax{return nil,fmt.Errorf("count")};b=b[z:];scale,z:=binary.Uvarint(b);if z<=0||len(b)-z<int(n)*16{return nil,fmt.Errorf("scale")};b=b[z:];rows:=make([]costRow2321,int(n));for i:=range rows{copy(rows[i].k[:],b[:16]);b=b[16:]}
 for which:=range 2{for i:=range rows{var v uint64;var k int;if scale==0{v,k=binary.Uvarint(b)}else{var x int64;x,k=binary.Varint(b);v=math.Float64bits(float64(x)/float64(scale))};if k<=0{return nil,fmt.Errorf("column")};b=b[k:];if which==0{rows[i].s=v}else{rows[i].w=v}}}
 if len(b)!=(len(rows)+7)/8{return nil,fmt.Errorf("flags")};for i:=range rows{rows[i].whole=b[i/8]&(1<<(i%8))!=0};return rows,nil
}
func TestBacklogActualReadCostMap2321(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base227/zeros3.go");must(e)
 for _,count:=range []int{64,192}{
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e);must(s.CreateBucket("history"));must(s.KeepVersions("history"))
  var mans []manifestV1;var bodies [][]byte
  for i:=0;i<count/4;i++{at:=i*97313%(len(raw)-(48<<10));p:=bytes.Clone(raw[at:at+(48<<10)])
   for j:=0;j<4;j++{p=bytes.Clone(p);for k:=j*53;k<len(p);k+=4096{p[k]^=byte(j+1)}
    en,e:=s.PutObject("history",fmt.Sprintf("family/%04d",i),p,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);mans=append(mans,m);bodies=append(bodies,p)
   }
  }
  for _,profile:=range []string{"mixed","archive"}{
   pol:=OptimizePolicy{AuthPolicy:AuthPolicy{Apply:false,AllowDelta:true,Candidates:4,MinObject:4096,MaxDepth:2,MaxBases:2,Workers:2,Order:"newest",Bucket:"history"},Profile:profile,Discovery:"region",MaxEvals:3000}
   _,e=s.AuthorityOptimize(t.Context(),pol);must(e)
  }
  pc:=s.newPlanCache(OptimizePolicy{}.norm());if pc==nil{t.Fatal("native plan cache unavailable")}
  pc.mu.Lock();pc.loadSmall();var names []string;for k:=range pc.small{if len(k)==65&&k[0]=='R'{names=append(names,k)}};pc.mu.Unlock()
  files,e:=os.ReadDir(pc.dir);must(e);for _,f:=range files{n:=f.Name();if len(n)==65&&n[0]=='R'{names=append(names,n)}};slices.Sort(names);names=slices.Compact(names)
  if len(names)==0{t.Fatal("no actual native R entry")}
  for _,name:=range names{
   k,e:=decodeHexSHA256(name[1:]);must(e);b:=pc.get('R',k);if b==nil{t.Fatal("native R cache entry refused")};rows,e:=parseCosts2321(b);must(e);if len(rows)==0||!bytes.Equal(originalCosts2321(rows),b){t.Fatal("exact original native R rows")}
   for _,scale:=range []int64{-1,0,1,1000,1000000}{
    var input []byte;start:=time.Now()
    if scale<0{input=b}else{var ok bool;input,ok=columnCosts2321(rows,scale);if !ok{t.Logf("actual_objects=%d rows=%d scale=%d eligible=false probe=%s",count,len(rows),scale,time.Since(start));continue};parsed,e:=decodeColumn2321(input);must(e);if !slices.Equal(rows,parsed)||!bytes.Equal(originalCosts2321(parsed),b){t.Fatal("exact column reconstruction")}}
    probe:=time.Since(start)
    for rep:=0;rep<3;rep++{var z bytes.Buffer;start:=time.Now();w:=xdFlateGet(flate.BestSpeed,&z);_,e=w.Write(input);must(e);must(w.Close());xdFlatePut(flate.BestSpeed,w);wall:=time.Since(start)
     rd:=flate.NewReader(bytes.NewReader(z.Bytes()));got,e:=io.ReadAll(rd);must(e);must(rd.Close());if !bytes.Equal(input,got){t.Fatal("exact compressed bytes")}
     f:=filepath.Join(dir,"test-only-cost-frame");must(os.WriteFile(f,append(make([]byte,45),z.Bytes()...),0600));fi,e:=os.Stat(f);must(e);physical:=fi.Sys().(*syscall.Stat_t).Blocks*512
     t.Logf("actual_objects=%d rows=%d scale=%d rep=%d raw=%d compressed=%d allocated_frame=%d probe=%s compression=%s",count,len(rows),scale,rep,len(input),z.Len(),physical,probe,wall);must(os.Remove(f))
    }
   }
  }
  for i,m:=range mans{p,e:=s.manifestBytes(m);must(e);if !bytes.Equal(p,bodies[i]){t.Fatal("exact source history")}}
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(s.Close())
 }
}
