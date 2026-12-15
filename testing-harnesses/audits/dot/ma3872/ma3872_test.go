package main

import (
 "encoding/binary"
 "fmt"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

var ma3872Mode int

func ma3872Wide(n int)*reconFamily{
 f:=&reconFamily{pieces:make(map[[32]byte]*reconPiece,n)}
 pins:=&authRecord{Form:authFormPin}
 delta:=&authRecord{Form:authFormDelta}
 f.recs=[]*authRecord{pins,delta}
 for i:=range n{
  sum:=sha256Sum(binary.AppendUvarint(nil,uint64(i)))
  p:=&reconPiece{coord:int64(i*113803),depth:i%5}
  rec:=pins
  if i%3!=0{
   rec=delta
   p.coord=-1;p.probesOfBody=32;p.reads=i%33
   if i%29!=0 {p.anchors=[]int64{int64((i%97)*4021),int64((i%67)*1951),int64((i%13)*20131)}}
  }
  rec.Pieces=append(rec.Pieces,authPiece{SHA:sum,Len:4096})
  if i%151==0{rec.Pieces=append(rec.Pieces,authPiece{SHA:sum,Len:4096})}
  f.pieces[sum]=p;f.order=append(f.order,sum)
 }
 for i:=range 320{
  v:=make([][32]byte,0,91)
  for j:=range (1+i%91){v=append(v,f.order[(i*31+(j/2)*53)%n])}
  f.probes=append(f.probes,v)
 }
 return f
}

func TestMA3872ReconScratch(t *testing.T) {
 defer func(){ma3872Mode=0}()
 for _,n:=range []int{64,4096,32768}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   f:=ma3872Wide(n)
   for _,mode:=range []int{reconInterleave,reconPinsApart}{
    ma3872Mode=0
    want:=f.layoutAs(mode,reconCluster)
    w1,w2:=f.crossCluster()
    rounds:=5;if testRace{rounds=1}
    for j:=range rounds{
     for i:=range 4{
      arm:=(j+i)%4;ma3872Mode=arm
      var x,y runtime.MemStats
      runtime.ReadMemStats(&x);start:=time.Now()
      got:=f.layoutAs(mode,reconCluster);g1,g2:=f.crossCluster()
      ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&y)
      if !slices.Equal(want,got)||w1!=g1||w2!=g2{t.Fatal("ranking or cross-cluster count differs")}
      t.Logf("MA3872 price n=%d arm=%d round=%d pinmode=%d ns=%d alloc=%d mallocs=%d",n,arm,j,mode,ns,y.TotalAlloc-x.TotalAlloc,y.Mallocs-x.Mallocs)
     }
    }
   }
   t.Logf("MA3872 exact: wide synthetic family %d for both layout modes",n)
  })
 }
}
func TestMA3872RealPlan(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 defer func(){ma3872Mode=0}()
 l:=b5Family(t);s:=l.s
 live:=b5Live(t,s)
 ma3872Mode=0;p,e:=s.planRecon(live,true);mustOK(t,e)
 if p.Families==0||p.Records==0||p.Probes==0{t.Fatal("real reconstruction family missing")}
 for arm:=1;arm<4;arm++{
  ma3872Mode=arm
  q,e:=s.planRecon(live,true);mustOK(t,e)
  if !reflect.DeepEqual(p,q){t.Fatal("actual family plan or cost changed")}
 }
 l.exact("reconstruction plan arms")
 t.Log("MA3872 exact: actual pin/delta layout window estimate and replay")
}
