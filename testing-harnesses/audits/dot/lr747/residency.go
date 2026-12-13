package main

import (
 "encoding/binary"
 "fmt"
 "log"
 "os"
)

type scope747 struct {name string; refs []string;copies int;distinct bool}
func build747(scope scope747)(*digestTable,[]wholeMember){
 ids:=map[[32]byte]uint32{}
 t:=&digestTable{}
 var ms []wholeMember
 var data [][]byte
 for _,p:=range scope.refs{b,e:=os.ReadFile(p);if e!=nil{log.Fatal(e)};if len(b)==0||len(b)%36!=0{log.Fatal("bad reference file")};data=append(data,b)}
 for u:=range scope.copies{
  for _,b:=range data{
   m:=wholeMember{k:int32(len(ms))}
   for i:=0;i<len(b);i+=36{
    key:=[32]byte(b[i:i+32])
    if scope.distinct{tag:=binary.LittleEndian.Uint32(key[:4]);binary.LittleEndian.PutUint32(key[:4],tag^uint32(u+1))}
    z:=int64(binary.LittleEndian.Uint32(b[i+32:i+36]))
    idx,ok:=ids[key]
    if !ok{idx=uint32(len(t.lens));ids[key]=idx;t.lens=append(t.lens,z)}
    if z<=0||z!=t.lens[idx]{log.Fatal("bad digest length")}
    m.total+=z;m.refs=append(m.refs,idx)
   }
   ms=append(ms,m)
  }
 }
 return t,ms
}
func measure747(t *digestTable,p *wholePlan,w int)(int,int64,int64,int64){
 first,last,seen:=make([]int,len(p.reads)),make([]int,len(p.reads)),make([]int,len(p.reads))
 for i:=range first{first[i]=-1}
 next:=0
 for q,id:=range p.seqR{
  r:=int(id)
  if first[r]<0{
   if r!=next{log.Fatal("read order differs",q,r,next)}
   next++;first[r]=q
  }
  last[r]=q;seen[r]++
 }
 if next!=len(p.reads){log.Fatal("incomplete read schedule")}
 slots,decoded:=make([]int,len(p.seqR)+1),make([]int64,len(p.seqR)+1)
 for i,d:=range p.reads{
  if seen[i]!=int(p.uses[i])||first[i]>last[i]{log.Fatal("mismatched use count",i)}
  start:=first[i]
  if w>1{
   window:=2*w
   if i<window{start=0}else{start=first[i-window]}
  }
  // The new claim can race with the old slot's final use in the same
  // scheduler event; include both through that boundary.
  slots[start]++;slots[last[i]+1]--
  weight:=t.lens[d]
  decoded[start]+=weight;decoded[last[i]+1]-=weight
 }
 var n,peak int
 var body,bodyPeak int64
 for i,s:=range slots{n+=s;body+=decoded[i];if n<0||body<0{log.Fatal("negative interval state")};peak=max(peak,n);bodyPeak=max(bodyPeak,body)}
 if n!=0||body!=0{log.Fatal("unclosed intervals")}
 slotBytes:=int64(40)
 if w>1{slotBytes++}
 old:=int64(len(p.reads))*slotBytes
 mapped:=int64(len(p.reads))*4+int64(peak)*slotBytes
 return peak,bodyPeak,old,mapped
}
func main(){
 if len(os.Args)!=2{log.Fatal("expected mode")}
 mode:=os.Args[1]
 var r []string
 for i:=19;i<=24;i++{r=append(r,fmt.Sprintf("lr737/tmp/curl-%d-%s.refs",i,mode))}
 cm:=[]string{fmt.Sprintf("lr735/tmp/cmake-4.3.5-%s.refs",mode),fmt.Sprintf("lr735/tmp/cmake-4.3.6-%s.refs",mode)}
 for _,scope:=range []scope747{
  {"curl-six",r,1,false},{"cmake-pair",cm,1,false},
  {"curl-aliases",r,24,false},{"curl-shards",r,96,true},{"cmake-shards",cm,96,true},
 }{
  t,m:=build747(scope)
  at:=make([]packLoc,len(m))
  for _,cap:=range []int64{0,256<<10,4<<20,64<<20}{
   p:=planWhole(t,m,at,cap)
   for _,w:=range []int{1,2,8,16}{
    peak,body,orig,plan:=measure747(t,p,w)
    fmt.Printf("LR747 lane=%s-%s budget=%d workers=%d roots=%d refs=%d reads=%d slots=%d decoded-envelope=%d dense=%d mapped=%d\n",scope.name,mode,cap,w,len(m),len(p.seqR),len(p.reads),peak,body,orig,plan)
   }
  }
 }
}
