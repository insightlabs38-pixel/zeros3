package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"io";"runtime";"testing")
func TestSQLite4372SingleCold(t *testing.T){
 src:=sqlite4364Src{}
 page:=bytes.Repeat([]byte{83},4096)
 sum:=sha256.Sum256(page);src[sum]=page
 const n=4096
 geom:=append([]byte(sqliteRecipeTag),binary.AppendUvarint(nil,4096)...);geom=binary.AppendUvarint(geom,2);geom=binary.AppendUvarint(geom,n*8192)
 rep:=&repObject{Kind:repKindSQLite,Recipe:geom,Size:n*8192}
 for j:=0;j<n;j++{
  // One content address per node, with legal two-page framing and
  // isolated chosen page. A valid delta varies, but first entry is raw.
  node:=append([]byte{0},sum[:]...);node=append(node,1)
  node=binary.AppendUvarint(node,sqliteZig(int64(j)))
  pg:=bytes.Repeat([]byte{83},4092);sd:=sha256.Sum256(pg);src[sd]=pg
  node=append(node,sd[:]...);id:=sha256.Sum256(node);src[id]=node
  rep.Members=append(rep.Members,repMember{Role:repStored,SHA:id,Size:int64(len(node))})
 }
 mk:=func()*repCall{return &repCall{Rep:rep,env:&repEnv{Src:src}}}
 for _,q:=range [][2]int64{{0,64},{n*8192-8,8},{8190,16},{2048*8192,400}}{
  a,b:=new(bytes.Buffer),new(bytes.Buffer);c,d:=mk(),mk()
  x,y:=sqliteMemberViewRange(c,q[0],q[1],a),sqliteColdRosterRange(d,q[0],q[1],b)
  if x!=nil||y!=nil||!bytes.Equal(a.Bytes(),b.Bytes()){t.Fatal(q,x,y)}
  if q[0]/8192==(q[0]+q[1]-1)/8192&&d.declared!=nil{t.Fatal("kept cold map")}
 }
 for _,repeat:=range []bool{false,true}{for _,off:=range []int64{0,(n-1)*8192}{for arm:=0;arm<2;arm++{
  var a,b runtime.MemStats;c:=mk();runtime.ReadMemStats(&a)
  for j:=0;j<64;j++{
   if !repeat{c=mk()}
   var e error
   if arm==0{e=sqliteMemberViewRange(c,off,32,io.Discard)}else{e=sqliteColdRosterRange(c,off,32,io.Discard)}
   if e!=nil{t.Fatal(e)}
  }
  runtime.ReadMemStats(&b)
  t.Logf("cold roster off=%d same_call=%t arm=%d alloc=%d calls=64",off,repeat,arm,b.TotalAlloc-a.TotalAlloc)
 }}}
 // Exact last-declaration policy even when two members share a node.
 original:=rep.Members[n-1]
 rep.Members[n-1]=rep.Members[0]
 a,b:=mk(),mk()
 if e:=sqliteMemberViewRange(a,0,12,io.Discard);e!=nil{t.Fatal(e)}
 if e:=sqliteColdRosterRange(b,0,12,io.Discard);e!=nil{t.Fatal(e)}
 rep.Members[n-1].Size++
 e0:=sqliteMemberViewRange(mk(),0,12,io.Discard);e1:=sqliteColdRosterRange(mk(),0,12,io.Discard)
 if e0==nil||fmt.Sprint(e0)!=fmt.Sprint(e1){t.Fatal("declared-size handling changed",e0,e1)}
 rep.Members[n-1]=original
}
