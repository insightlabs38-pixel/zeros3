package main
import("encoding/binary";"fmt";"log";"os")
func width754(m uint32)int{if m<=255{return 1};if m<=65535{return 2};return 4}
func store754(b []byte,v uint32){
 switch len(b){case 1:b[0]=byte(v);case 2:binary.LittleEndian.PutUint16(b,uint16(v));case 4:binary.LittleEndian.PutUint32(b,v);default:log.Fatal("invalid width")}
}
func load754(b []byte)uint32{
 switch len(b){case 1:return uint32(b[0]);case 2:return uint32(binary.LittleEndian.Uint16(b));case 4:return binary.LittleEndian.Uint32(b)};panic("invalid width")
}
func column754(n int,value func(int)uint32)(int,int){
 var maxv uint32
 for i:=range n{maxv=max(maxv,value(i))}
 w:=width754(maxv)
 b:=make([]byte,n*w)
 for i:=range n{store754(b[i*w:(i+1)*w],value(i))}
 for i:=range n{if load754(b[i*w:(i+1)*w])!=value(i){log.Fatal("roundtrip changed ordinal")}}
 return w,len(b)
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
   row:=encode753(p);check753(p,row)
   wm,sm:=column754(len(p.seqM),func(i int)uint32{return p.seqM[i]})
   wr,sr:=column754(len(p.seqR),func(i int)uint32{return uint32(p.seqR[i])})
   wu,su:=column754(len(p.uses),func(i int)uint32{return uint32(p.uses[i])})
   // Preserve the digest/read array. A sparse count/ordinal can be
   // smaller still; price only already screened exact shapes.
   digest:=4*len(p.reads)
   old:=4*(len(p.seqM)+len(p.seqR)+len(p.uses))+digest
   split:=min(sm,8*len(row.members))+min(sr,8*len(row.replays))+min(su,8*len(row.hot))+digest
   fmt.Printf("LR754 lane=%s-%s roots=%d budget=%d refs=%d member_width=%d ordinal_width=%d count_width=%d flat=%d narrow=%d hybrid=%d\n",
    lane.name,mode,len(m),budget,len(p.seqM),wm,wr,wu,old,sm+sr+su+digest,split)
  }
 }
}
