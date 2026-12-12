package main
import ("bytes";"encoding/binary";"encoding/hex";"encoding/json";"fmt";"os";"reflect";"testing")
type leanPlan struct {
 ordered,unique []syncChunkDescriptor
 offsets map[string]int64
 total int64
}
func lr739Remote(xs []syncChunkDescriptor,n int64) leanPlan {
 p:=leanPlan{ordered:xs,total:n}
 if p.ordered==nil{p.ordered=[]syncChunkDescriptor{}}
 seen:=make(map[string]struct{},len(xs))
 for _,c:=range xs{
  if _,ok:=seen[c.SHA256];ok{continue}
  seen[c.SHA256]=struct{}{}
  p.unique=append(p.unique,c)
 }
 return p
}
func lr739Local(xs []syncLocalChunk,n int64) leanPlan {
 p:=leanPlan{ordered:make([]syncChunkDescriptor,len(xs)),offsets:make(map[string]int64,len(xs)),total:n}
 for i,x:=range xs{
  c:=syncChunkDescriptor{SHA256:x.SHA256,Length:x.Length}
  p.ordered[i]=c
  if _,ok:=p.offsets[c.SHA256];ok{continue}
  p.offsets[c.SHA256]=x.Offset
  p.unique=append(p.unique,c)
 }
 return p
}
func lr739StockRemote(xs []syncChunkDescriptor,n int64) leanPlan {
 cs:=make([]syncLocalChunk,len(xs))
 for i,c:=range xs{cs[i]=syncLocalChunk{SHA256:c.SHA256,Length:c.Length}}
 p:=buildSyncPlan(cs,n)
 return leanPlan{ordered:stockCommitRows(p),unique:p.unique,offsets:p.offsetBySHA,total:p.logicalBytes}
}
func lr739StockLocal(xs []syncLocalChunk,n int64) leanPlan {
 p:=buildSyncPlan(xs,n)
 return leanPlan{ordered:stockCommitRows(p),unique:p.unique,offsets:p.offsetBySHA,total:p.logicalBytes}
}
func lr739Data(shape string,n int)([]syncChunkDescriptor,[]syncLocalChunk,int64){
 var d []syncChunkDescriptor
 if shape=="release"{
  bytes,err:=os.ReadFile(os.Getenv("LR739_FIXTURE"));if err!=nil||len(bytes)%36!=0{panic(fmt.Sprint("fixture: ",err))}
  for i:=0;i<len(bytes);i+=36{
   d=append(d,syncChunkDescriptor{hex.EncodeToString(bytes[i:i+32]),int64(binary.LittleEndian.Uint32(bytes[i+32:]))})
  }
 }else if n>0{
  d=make([]syncChunkDescriptor,n)
  for i:=range d{
   k:=i
   if shape=="repeat"{k=i%17}
   if shape=="mix"&&i%4==0{k=i%127}
   d[i]=syncChunkDescriptor{fmt.Sprintf("%064x",k),int64(4096+(k%17)*4096)}
  }
 }
 var total int64
 local:=make([]syncLocalChunk,len(d))
 for i,c:=range d{
  local[i]=syncLocalChunk{SHA256:c.SHA256,Length:c.Length,Offset:total}
  total+=c.Length
 }
 return d,local,total
}
var lr739Sink leanPlan
func TestLR739Exact(t *testing.T){
 for _,c:=range []struct{s string;n int}{{"empty",0},{"repeat",1024},{"mix",4096},{"unique",4096},{"release",0}}{
  d,l,n:=lr739Data(c.s,c.n)
  got,want:=lr739Remote(d,n),lr739StockRemote(d,n);want.offsets=nil
  if !reflect.DeepEqual(got,want){t.Fatal("remote plan differs",c.s)}
  a,_:=json.Marshal(got.ordered);b,_:=json.Marshal(want.ordered)
  if !bytes.Equal(a,b){t.Fatal("remote JSON rows differ",c.s)}
  if local,want:=lr739Local(l,n),lr739StockLocal(l,n);!reflect.DeepEqual(local,want){t.Fatal("local plan differs",c.s)}
  if len(d)>0&&(&got.ordered[0]!=&d[0]){t.Fatal("source descriptor copy")}
 }
}
func TestLR739Method(t *testing.T){
 for _,c:=range []struct{s string;n int}{{"repeat",131072},{"unique",131072},{"release",0}}{
  d,l,n:=lr739Data(c.s,c.n)
  for _,path:=range []string{"remote","local"}{
   for rep:=range 4{for i:=range 3{
    arm:=(rep+i)%3
    var f func()leanPlan
    switch{
    case path=="remote"&&arm<2:f=func()leanPlan{return lr739StockRemote(d,n)}
    case path=="remote": f=func()leanPlan{return lr739Remote(d,n)}
    case arm<2:f=func()leanPlan{return lr739StockLocal(l,n)}
    default:f=func()leanPlan{return lr739Local(l,n)}
    }
    r:=testing.Benchmark(func(b *testing.B){
      b.ReportAllocs(); for b.Loop(){lr739Sink=f()}
    })
    t.Logf("LR739 row shape=%s path=%s refs=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",c.s,path,len(d),rep,arm,r.NsPerOp(),r.AllocedBytesPerOp(),r.AllocsPerOp())
   }}
  }
 }
}
