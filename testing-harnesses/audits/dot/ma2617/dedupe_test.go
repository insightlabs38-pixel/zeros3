package main
import(
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA2617LocalPlanMembership(t *testing.T){
 for _,caseName:=range []string{"cmake","curl","one","distinct8192","repeat8192"}{
  var chunks []syncLocalChunk
  var total int64
  add:=func(sum []byte,n int64){chunks=append(chunks,syncLocalChunk{hex.EncodeToString(sum),n,total});total+=n}
  switch caseName{
  case "cmake","curl":
   raw,e:=os.ReadFile(os.Getenv("MA2617_"+caseName));if e!=nil||len(raw)%36!=0||len(raw)==0{t.Fatal("native recipe unavailable",caseName,e)}
   for i:=0;i<len(raw);i+=36{add(raw[i:i+32],int64(binary.LittleEndian.Uint32(raw[i+32:i+36])))}
  default:
   uniq,n:=8192,8192
   if caseName=="repeat8192"{uniq=40}else if caseName=="one"{uniq,n=1,1}
   for i:=range n{
    var p [8]byte
    binary.LittleEndian.PutUint64(p[:],uint64(i%uniq))
    h:=sha256.Sum256(p[:]);add(h[:],65536+int64(i&7))
   }
  }
  want:=buildSyncPlan(chunks,total)
  plans:=[]func([]syncLocalChunk,int64)syncPlan{buildSyncPlan,buildSyncPlan,collapsedPlan,smallHintPlan}
  for rep:=range 7{for j:=range plans{
   arm:=(rep+j)%len(plans)
   var a,b runtime.MemStats;runtime.ReadMemStats(&a)
   now:=time.Now();got:=plans[arm](chunks,total);elapsed:=time.Since(now)
   runtime.ReadMemStats(&b)
   if !reflect.DeepEqual(want,got){t.Fatal("descriptor order, first offset or stats changed",caseName,arm)}
   t.Logf("MA2617 fixture=%s refs=%d uniq=%d rep=%d arm=%d ns=%d alloc=%d",caseName,len(chunks),len(got.unique),rep,arm,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
  }}
 }
}
