package main

import("testing";"bytes";"time";"runtime";"os";"reflect";"sync/atomic";"fmt")
var ma1071Mode,ma1071FastL,ma1071FastB,ma1071MissL,ma1071MissB atomic.Int64
type ma1071Page struct{z []byte;want int64}
func ma1071Pages(t testing.TB,k string)(int,[]ma1071Page) {
 t.Helper()
 x,e:=os.ReadFile("../../ma863/source/testdata/p7/"+k+".parquet");if e!=nil{t.Fatal(e)}
 r:=bytes.NewReader(x);f,e:=repPQOpen(r,int64(len(x)),repPQLimits{});if e!=nil{t.Fatal(e)}
 var p []ma1071Page
 codec:=-1
 for _,g:=range f.RowGroups{
  for i:=range g.Chunks{
   c:=&g.Chunks[i]
   if c.Codec!=repPQCodecBrotli&&c.Codec!=repPQCodecLZ4Raw{continue}
   codec=c.Codec
   if e:=f.Pages(r,c,func(p0 *repPQPage,_ []byte)error{
    z,e:=repPQReadPayload(r,p0);if e!=nil{return e}
    n:=int64(p0.Uncomp)
    if p0.Type==repPQPageDataV2{
     if !p0.IsComp{return nil}
     a:=int(p0.DefLen+p0.RepLen);z=z[a:];n-=int64(a)
    }
    if n>0&&len(z)>0 {p=append(p,ma1071Page{z,n})}
    return nil
   });e!=nil{t.Fatal(e)}
  }
 }
 if len(p)<3 {t.Fatal("not enough real parquet pages")}
 return codec,p
}
type ma1071Out struct {body []byte;rec repPQCompRec}
func TestMA1071RealPages(t *testing.T){
 for _,file:=range []string{"pa_brotli","pa_brotli_q6","pa_lz4_raw"} {
  codec,p:=ma1071Pages(t,file)
  var want []ma1071Out
  for _,mode:=range []int64{0,1,2,4,7,0} {
   ma1071Mode.Store(mode);c:=repPQNewCompressor(codec,repPQLimits{})
   var out []ma1071Out
   for _,q:=range p{
    body,rec,e:=c.Analyze(q.z,q.want);if e!=nil{t.Fatalf("real %s m%d %v",file,mode,e)}
    raw,e:=c.Replay(rec,body);if e!=nil||!bytes.Equal(raw,q.z){t.Fatal("stored bytes change",e)}
    out=append(out,ma1071Out{body,rec})
   }
   if want==nil{want=out}
   if !reflect.DeepEqual(out,want){t.Fatalf("native recipes changed for %s mode %d",file,mode)}
  }
 }
}
func TestMA1071ValidLZ4OverlapTrace(t *testing.T){
 for _,s:=range []string{"x","abcde","the quick broad alignment region","x xy xyz xyy "}{
  raw:=bytes.Repeat([]byte(s),9700)
  z,ok:=hcLz4z3PredictBlock(hcLz4z3PredDefault,raw,1);if !ok||len(z)==0{t.Fatal("producer fail")}
  ma1071Mode.Store(0)
  want,seq,e:=hcLz4z3Decode(z,len(raw),hcLz4z3Limits{MaxDecoded:len(raw)});if e!=nil||!bytes.Equal(want,raw){t.Fatal(e)}
  ma1071Mode.Store(1)
  got,tape,e:=hcLz4z3Decode(z,len(raw),hcLz4z3Limits{MaxDecoded:len(raw)});if e!=nil||!bytes.Equal(want,got)||!reflect.DeepEqual(tape,seq){t.Fatal("bulk differs",e)}
 }
}
func TestMA1071NativeCost(t *testing.T){
 for _,file:=range []string{"pa_brotli","pa_brotli_q6","pa_lz4_raw"} {
  codec,p:=ma1071Pages(t,file)
  for round:=range 3{
   for _,mode:=range [][]int64{{0,1,2,4,7,0},{7,0,2,0,1,4},{0,4,2,1,7,0}}[round] {
    ma1071Mode.Store(mode);for _,x:=range []*atomic.Int64{&ma1071FastL,&ma1071FastB,&ma1071MissL,&ma1071MissB}{x.Store(0)}
    var m,n runtime.MemStats;runtime.ReadMemStats(&m);at:=time.Now()
    success:=0
    for range 7 {
     c:=repPQNewCompressor(codec,repPQLimits{})
     for _,q:=range p {if _,_,e:=c.Analyze(q.z,q.want);e!=nil{t.Fatal(e)};success++}
    }
    dt:=time.Since(at);runtime.ReadMemStats(&n)
    t.Logf("MA1071 file=%s r=%d mode=%d n=%d fast_l=%d fast_b=%d miss_l=%d miss_b=%d alloc=%d ns=%d",file,round,mode,success,ma1071FastL.Load(),ma1071FastB.Load(),ma1071MissL.Load(),ma1071MissB.Load(),n.TotalAlloc-m.TotalAlloc,dt.Nanoseconds())
   }
  }
 }
}
var _=fmt.Sprintf
