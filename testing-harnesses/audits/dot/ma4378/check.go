package main
import("fmt";"reflect";"runtime";"syscall";"testing";"time")
func usageCPU4378(t *testing.T)int64{var q syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&q);e!=nil{t.Fatal(e)};return q.Utime.Nano()+q.Stime.Nano()}
func TestSparsePackRoster(t *testing.T){
 for _,n:=range []int{0,31,1024,4099}{
  for _,pct:=range []int{0,6,25,75,100}{
   p:=&packState{packs:make([]packInfo,n),gone:make([]uint64,(n+63)/64+1)}
   counts:=make([]usageCount,n)
   for i:=range p.packs{
    p.packs[i]=packInfo{id:fmt.Sprintf("%05d",i),path:fmt.Sprintf("physical/%d",i),size:64<<20,tier:[]tier{tierHot,tierCold,tierWarm}[i%3],records:63,deflated:41,dicts:i%2,dictBytes:int64(i%6+100),logical:119281,stored:51998,open:i%531==530,v2:i%2==1}
    counts[i]=usageCount{rec:i%49,manRec:i%5,stored:int64(i+31),logical:int64(i+47),manLogical:int64(i+12)}
    if (i*37)%100<pct{p.gone[i>>6]|=uint64(1)<<uint(i&63)}
   }
   // Bits beyond the published logical roster are ignored as in isGone.
   p.gone[len(p.gone)-1]=^uint64(0)
   want:=usagesFromCounts(p,counts)
   a,b:=usagesFromCountsSparse(p,counts,false),usagesFromCountsSparse(p,counts,true)
   if !reflect.DeepEqual(a,want)||!reflect.DeepEqual(b,want){t.Fatal("changed report",n,pct)}
   if n<1024{continue}
   for round:=range 5{for j:=range 3{
    arm:=(round+j)%3
    var x,y runtime.MemStats;runtime.ReadMemStats(&x);cpu,now:=usageCPU4378(t),time.Now()
    var got []packUsage
    for range 25{
     if arm==0{got=usagesFromCounts(p,counts)}else{got=usagesFromCountsSparse(p,counts,arm==2)}
    }
    ns,m:=time.Since(now).Nanoseconds(),usageCPU4378(t)-cpu;runtime.ReadMemStats(&y)
    if !reflect.DeepEqual(got,want){t.Fatal("changed selection input")}
    t.Logf("pack usage size=%d gone_pct=%d active=%d round=%d arm=%d allocated=%d cpu_ns=%d wall_ns=%d",n,pct,len(got),round,arm,y.TotalAlloc-x.TotalAlloc,m,ns)
   }}
  }
 }
 t.Log("MA4378 exact live usage rosters")
}
