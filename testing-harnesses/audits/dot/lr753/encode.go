package main
import("fmt";"log";"os";"slices")
type ordinal struct{a,b uint32}
type eventCompression struct{ members,replays,hot []ordinal }
func encode753(p *wholePlan)eventCompression{
 var o eventCompression
 var next int32
 for q,j:=range p.seqM{
  if z:=len(o.members);z!=0&&o.members[z-1].a==j{o.members[z-1].b++}else{o.members=append(o.members,ordinal{j,1})}
  r:=p.seqR[q]
  switch{case r==next:next++;case r>=0&&r<next:o.replays=append(o.replays,ordinal{uint32(q),uint32(r)});default:log.Fatal("plan out of order")}
 }
 if int(next)!=len(p.reads){log.Fatal("not every read scheduled")}
 for i,c:=range p.uses{
  if c<1{log.Fatal("unused read")}
  if c>1{o.hot=append(o.hot,ordinal{uint32(i),uint32(c)})}
 }
 return o
}
func check753(p *wholePlan, o eventCompression){
 q,k,next:=0,0,uint32(0)
 active:=make([]int32,len(p.reads))
 for _,run:=range o.members{
  for range run.b{
   id:=next
   if k<len(o.replays)&&int(o.replays[k].a)==q{id=o.replays[k].b;k++}else{next++}
   if int(id)>=len(active)||id!=uint32(p.seqR[q])||run.a!=p.seqM[q]{log.Fatal("decoded event mismatch")}
   active[id]++
   q++
  }
 }
 if q!=len(p.seqM)||k!=len(o.replays)||int(next)!=len(p.reads)||!slices.Equal(active,p.uses){log.Fatal("schedule summary differs")}
 k=0
 for i,c:=range active{
  if k<len(o.hot)&&int(o.hot[k].a)==i{
   if uint32(c)!=o.hot[k].b{log.Fatal("sparse remaining count differs")};k++
  }else if c!=1{log.Fatal("implicit remaining count differs")}
 }
 if k!=len(o.hot){log.Fatal("undecoded counts")}
}
func main(){
 if len(os.Args)!=2{log.Fatal("scanner mode required")}
 mode:=os.Args[1]
 var curl []string
 for i:=19;i<=24;i++{curl=append(curl,fmt.Sprintf("lr737/tmp/curl-%d-%s.refs",i,mode))}
 cm:=[]string{fmt.Sprintf("lr735/tmp/cmake-4.3.5-%s.refs",mode),fmt.Sprintf("lr735/tmp/cmake-4.3.6-%s.refs",mode)}
 for _,lane:=range []scope747{{"curl-six",curl,1,false},{"cmake-pair",cm,1,false},{"curl-alias",curl,24,false},{"curl-shard",curl,96,true},{"cmake-shard",cm,96,true}}{
  t,m:=build747(lane)
  for _,budget:=range []int64{0,256<<10,4<<20,64<<20}{
   p:=planWhole(t,m,make([]packLoc,len(m)),budget)
   o:=encode753(p);check753(p,o)
   old:=4*(len(p.seqM)+len(p.seqR)+len(p.uses)+len(p.reads))
   mLen:=min(4*len(p.seqM),8*len(o.members))
   rLen:=min(4*len(p.seqR),8*len(o.replays))
   uLen:=min(4*len(p.uses),8*len(o.hot))
   fmt.Printf("LR753 lane=%s-%s roots=%d budget=%d refs=%d reads=%d member_runs=%d repeated_events=%d reused_reads=%d exact_flat_bytes=%d bounded_choice_bytes=%d member_bytes=%d ordinal_bytes=%d use_bytes=%d\n",
    lane.name,mode,len(m),budget,len(p.seqM),len(p.reads),len(o.members),len(o.replays),len(o.hot),old,mLen+rLen+uLen+4*len(p.reads),mLen,rLen,uLen)
  }
 }
}
