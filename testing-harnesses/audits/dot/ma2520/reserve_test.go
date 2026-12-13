package main
import(
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "maps"
 "os"
 "reflect"
 "slices"
 "testing"
)

func ma2520Borrow(rows []syncLocalChunk,total int64,arm int)syncPlan{
 n:=int(min(total/65536+1,4096))
 if arm>=3{n=int(min(total/262144+1,512))}
 mapcap:=n
 if arm==3{mapcap=0}
 p:=syncPlan{ordered:make([]syncChunkDescriptor,0,n),offsetBySHA:make(map[string]int64,mapcap)}
 duplicate:=false
 for _,r:=range rows{
  d:=syncChunkDescriptor{r.SHA256,r.Length}
  if _,seen:=p.offsetBySHA[d.SHA256];seen{
   if !duplicate{p.unique=slices.Clone(p.ordered);duplicate=true}
  }else{
   p.offsetBySHA[d.SHA256]=r.Offset
   if duplicate{p.unique=append(p.unique,d)}
  }
  p.ordered=append(p.ordered,d)
  p.logicalBytes+=d.Length
 }
 if !duplicate&&len(rows)!=0{p.unique=p.ordered}
 return p
}

var MA2520sink syncPlan
func TestMA2520Reservations(t *testing.T){
 root:=os.Getenv("MA2520_REFS")
 traces:=map[string][]syncLocalChunk{
  "empty":nil,"tiny":{{"aaa",9,0}},
 }
 for _,f:=range []string{"curl-8.23.0-gzip","curl-8.24.0-gzip","cmake-4.3.5-gzip","cmake-4.3.6-gzip","curl-8.24.0-plain","cmake-4.3.6-plain"}{
  raw,e:=os.ReadFile(root+"/"+f+".refs");if e!=nil||len(raw)%36!=0{t.Fatal(e,f)}
  var at int64
  for i:=0;i<len(raw);i+=36{
   n:=int64(binary.LittleEndian.Uint32(raw[i+32:i+36]))
   traces[f]=append(traces[f],syncLocalChunk{hex.EncodeToString(raw[i:i+32]),n,at});at+=n
  }
 }
 for _,lane:=range []string{"repeated","mixed","wide"}{
  for i:=range 640{
   k:=i
   if lane=="repeated"{k=0}else if lane=="mixed"{k=i%77}
   traces[lane]=append(traces[lane],syncLocalChunk{fmt.Sprintf("%064x",k),65536,int64(i)*65536})
  }
 }
 names:=make([]string,0,len(traces));for k:=range traces{names=append(names,k)};slices.Sort(names)
 for _,n:=range names{
  rows:=traces[n];var total int64
  for _,r:=range rows{total+=r.Length}
  want:=buildSyncPlan(rows,total)
  for arm:=2;arm<=4;arm++{
   q:=ma2520Borrow(rows,total,arm)
   if !reflect.DeepEqual(q.ordered,want.ordered)||!reflect.DeepEqual(q.unique,want.unique)||!maps.Equal(q.offsetBySHA,want.offsetBySHA)||q.logicalBytes!=total{
    t.Fatal("result differs",n,arm)
   }
  }
  for rep:=range 3{
   for j:=range 5{
    arm:=(rep+j)%5
    r:=testing.Benchmark(func(b *testing.B){for b.Loop(){
     if arm<=1{MA2520sink=buildSyncPlan(rows,total)}else{MA2520sink=ma2520Borrow(rows,total,arm)}
    }})
    t.Logf("MA2520 lane=%s refs=%d uniq=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",n,len(rows),len(want.unique),rep,arm,r.NsPerOp(),r.AllocedBytesPerOp(),r.AllocsPerOp())
   }
  }
 }
}
