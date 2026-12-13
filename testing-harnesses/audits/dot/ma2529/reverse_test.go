package main

import(
 "encoding/binary"
 "fmt"
 "os"
 "testing"
)

type row2529 = [32]byte
type roster2529 struct {
 active [32][]row2529
 reverseIdx map[row2529]uint32
}
func ma2529Direct(r *roster2529,query []row2529)uint32 {
 want:=make(map[row2529]bool,len(query))
 for _,d:=range query{want[d]=true}
 var matched uint32
 for i,ids:=range r.active{
  for _,d:=range ids{if want[d]{matched|=1<<i;break}}
 }
 return matched
}
func (r *roster2529) replace(slot int, ids []row2529){
 bit:=uint32(1)<<slot
 if r.reverseIdx!=nil{
  for _,d:=range r.active[slot]{
   m:=r.reverseIdx[d]&^bit
   if m==0{delete(r.reverseIdx,d)}else{r.reverseIdx[d]=m}
  }
  for _,d:=range ids{r.reverseIdx[d]|=bit}
 }
 r.active[slot]=ids
}
func ma2529Indexed(r *roster2529,query []row2529)uint32{
 var mask uint32
 for _,d:=range query{mask|=r.reverseIdx[d]}
 return mask
}
var ma2529Result uint32
func TestMA2529MembershipCost(t *testing.T){
 buf,e:=os.ReadFile(os.Getenv("MA2529_REFS"))
 if e!=nil||len(buf)%36!=0 {t.Fatal(e)}
 refs:=make([]row2529,len(buf)/36)
 for i:=range refs{copy(refs[i][:],buf[i*36:i*36+32])}
 for _,scale:=range []struct{name string;flights,width,qwidth int}{
  {"few",2,24,16},{"wide",8,96,128},{"deep",32,160,512},
 }{
  t.Run(scale.name,func(t *testing.T){
   var rosters [][]row2529
   queries:=make([][]row2529,24)
   for phase:=range 64{
    ids:=make([]row2529,scale.width)
    for i:=range ids{
     ids[i]=refs[(phase*47+i*13)%len(refs)]
     if i%3!=0{binary.LittleEndian.PutUint16(ids[i][30:],uint16(phase))}
    }
    rosters=append(rosters,ids)
   }
   for phase:=range queries{
    queries[phase]=make([]row2529,scale.qwidth)
    for i:=range queries[phase]{
     queries[phase][i]=rosters[(phase*7+i*11)%len(rosters)][(i*11+phase)%scale.width]
     if phase%3==0{queries[phase][i][27]^=255}
    }
   }
   makeRoster:=func(reverse bool)*roster2529{
    r:=&roster2529{}
    if reverse{r.reverseIdx=make(map[row2529]uint32)}
    for i:=range scale.flights{r.replace(i,rosters[i])}
    return r
   }
   a,b:=makeRoster(false),makeRoster(true)
   for x:=range 160{
    slot:=x%scale.flights
    a.replace(slot,rosters[x%64]);b.replace(slot,rosters[x%64])
    for _,q:=range queries{if ma2529Direct(a,q)!=ma2529Indexed(b,q){t.Fatal("set mismatch",x,fmt.Sprintf("%08x",ma2529Indexed(b,q)))}}
   }
   for _,qpr:=range []int{1,4,16,64}{
    for rep:=range 3{
     for j:=range 3{
      arm:=(rep+j)%3
      r:=makeRoster(arm==2)
      n:=0
      timing:=testing.Benchmark(func(b *testing.B){
       for b.Loop(){
        r.replace(n%scale.flights,rosters[(n+23)%64])
        for i:=range qpr{
         q:=queries[(n+i)%len(queries)]
         if arm==2{ma2529Result=ma2529Indexed(r,q)}else{ma2529Result=ma2529Direct(r,q)}
        }
        n++
       }
      })
      t.Logf("MA2529 lane=%s queries=%d rep=%d arm=%d ns=%d allocs=%d bytes=%d reverse-keys=%d",scale.name,qpr,rep,arm,timing.NsPerOp(),timing.AllocsPerOp(),timing.AllocedBytesPerOp(),len(r.reverseIdx))
     }
    }
   }
  })
 }
}
