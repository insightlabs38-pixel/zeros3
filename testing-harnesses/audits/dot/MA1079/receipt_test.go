package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "math/rand/v2"
 "os"
 "reflect"
 "sync/atomic"
 "testing"
 "time"
)
var ma1079Mode atomic.Int64
func TestMA1079CutterStateExact(t *testing.T){
 r:=rand.New(rand.NewPCG(553,736))
 for _,target:= range []int{0,1,4,8,63,510,2048,8000,8191,8192,10923,16384,32751,93001,1<<30,1<<33}{
  for _,cut:=range []repPQCutMode{repPQCutContent,repPQCutRecord,repPQCutPage,repPQCutFixed}{
   var c [4]repPQcutter
   for j:=range c {
    ma1079Mode.Store(int64(j));c[j]=repPQnewCutter(&repPQOptions{Target:target,Cut:cut,FixedCount:17})
   }
   for i:=0;i<3000;i++{
    b:=make([]byte,r.IntN(60));for j:=range b{b[j]=byte(r.Uint32())}
    want:=c[0].feed(b)
    for j:=1;j<4;j++{
     same:=c[j].feed(b)
     if same!=want||c[0].h!=c[j].h||c[0].cur!=c[j].cur||c[0].n!=c[j].n {t.Fatal("changed cuts or state",cut,target,i,j)}
    }
   }
  }
 }
}
type ma1079Emission struct { class string; id [32]byte }
func TestMA1079NativeEncode(t *testing.T){
 for _,file:=range []string{"ma863/data/wide_snappy.parquet","ma863/data/wide_plain.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet","ma863/source/testdata/p7/pa_brotli_q6.parquet"}{
  b,e:=os.ReadFile("../../"+file);mustOK(t,e)
  for _,target:=range []int{4096,19001,32768}{
   var base []byte;var baseEmit []ma1079Emission;var stockSize repPQSizes;var stockStats repPQStats
   for r,modes:=range [][]int64{{0,1,2,3,0},{3,0,1,0,2},{0,2,3,1,0}}{
    for _,m:=range modes{
     ma1079Mode.Store(m)
     var emit []ma1079Emission
     st:=time.Now()
     z,sz,stats,err:=repPQEncode(bytes.NewReader(b),int64(len(b)),repPQOptions{Target:target,Limits:repPQLimits{Hard:true}},func(class string,id repPQID,data []byte)error{
       if id!=sha256.Sum256(data){t.Fatal("invalid emitted digest")}
       emit=append(emit,ma1079Emission{class,id});return nil
     })
     ns:=time.Since(st).Nanoseconds();mustOK(t,err)
     if base==nil {base,baseEmit,stockSize,stockStats=z,emit,sz,stats}
     if !bytes.Equal(z,base)||!reflect.DeepEqual(emit,baseEmit)||!reflect.DeepEqual(sz,stockSize)||!reflect.DeepEqual(stockStats,stats){t.Fatal("native builder exact receipt differs",file,target,m)}
     t.Logf("native file=%s t=%d r=%d m=%d ns=%d emitted=%d recipe=%x",file,target,r,m,ns,len(emit),sha256.Sum256(z))
    }
   }
  }
 }
}
func BenchmarkMA1079FixedWidths(b *testing.B){
 for _,w:=range []int{1,4,8,23,101}{
  r:=rand.New(rand.NewPCG(611,18));buf:=make([]byte,w*32768);for j:=range buf{buf[j]=byte(r.Uint32())}
  for j,m:=range []int64{0,1,2,3,0}{
   b.Run(fmt.Sprintf("w%d/%d-m%d",w,j,m),func(b *testing.B){
    ma1079Mode.Store(m);b.SetBytes(int64(len(buf)));b.ReportAllocs()
    for b.Loop(){
     c:=repPQnewCutter(&repPQOptions{Target:4096,Cut:repPQCutContent})
     for k:=0;k<len(buf);k+=w{_ = c.feed(buf[k:k+w])}
    }
   })
  }
 }
}
