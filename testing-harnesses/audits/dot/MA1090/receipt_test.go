package main

import(
 "bytes"
 "crypto/sha256"
 "syscall"
 "math/rand/v2"
 "os"
 "reflect"
 "sync/atomic"
 "testing"
 "time"
)
var ma1079Mode atomic.Int64
func TestMA1090CutterStateExact(t *testing.T){
 r:=rand.New(rand.NewPCG(553,736))
 for _,target:= range []int{0,1,4,8,63,510,2048,8000,8191,8192,10923,16384,32751,93001,1<<30,1<<33}{
  for _,cut:=range []repPQCutMode{repPQCutContent,repPQCutRecord,repPQCutPage,repPQCutFixed}{
   var c [5]repPQcutter
   for j:=range c {
    ma1079Mode.Store(int64(j));c[j]=repPQnewCutter(&repPQOptions{Target:target,Cut:cut,FixedCount:17})
   }
   for i:=0;i<3000;i++{
    b:=make([]byte,r.IntN(60));for j:=range b{b[j]=byte(r.Uint32())}
    want:=c[0].feed(b)
    for j:=1;j<5;j++{
     same:=c[j].feed(b)
     if same!=want||c[0].h!=c[j].h||c[0].cur!=c[j].cur||c[0].n!=c[j].n {t.Fatal("changed cuts or state",cut,target,i,j)}
    }
   }
  }
 }
}
type ma1079Emission struct { class string; id [32]byte }
func TestMA1090NativeEncode(t *testing.T){
 for _,file:=range []string{"ma863/data/wide_snappy.parquet","ma863/data/wide_plain.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet","ma863/source/testdata/p7/pa_brotli_q6.parquet"}{
  b,e:=os.ReadFile("../../"+file);mustOK(t,e)
  for _,target:=range []int{4096,32768}{
   var base []byte;var baseEmit []ma1079Emission;var stockSize repPQSizes;var stockStats repPQStats
   for r,modes:=range [][]int64{{0,1,4,0},{4,0,1,0},{0,4,1,0},{1,0,0,4},{0,4,0,1}}{
    for _,m:=range modes{
     ma1079Mode.Store(m)
     var emit []ma1079Emission
     st:=time.Now();cu:=ma1090CPU()
     z,sz,stats,err:=repPQEncode(bytes.NewReader(b),int64(len(b)),repPQOptions{Target:target,Limits:repPQLimits{Hard:true}},func(class string,id repPQID,data []byte)error{
       if id!=sha256.Sum256(data){t.Fatal("invalid emitted digest")}
       emit=append(emit,ma1079Emission{class,id});return nil
     })
     ns:=time.Since(st).Nanoseconds();cpu:=ma1090CPU()-cu;mustOK(t,err)
     if base==nil {base,baseEmit,stockSize,stockStats=z,emit,sz,stats}
     if !bytes.Equal(z,base)||!reflect.DeepEqual(emit,baseEmit)||!reflect.DeepEqual(sz,stockSize)||!reflect.DeepEqual(stockStats,stats){t.Fatal("native builder exact receipt differs",file,target,m)}
     t.Logf("native file=%s t=%d r=%d m=%d ns=%d cpu=%d emitted=%d recipe=%x",file,target,r,m,ns,cpu,len(emit),sha256.Sum256(z))
    }
   }
  }
 }
}

func ma1090CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
