package main
import("crypto/sha256";"encoding/binary";"maps";"math/rand/v2";"path/filepath";"runtime";"slices";"testing";"time")
func TestBacklogKinPackedRunCache1535(t *testing.T){
 for _,co:=range []struct{name string;cluster bool}{{"uniform",false},{"clustered",true}}{
  t.Run(co.name,func(t *testing.T){
   const n=120000;rs:=make([]kinSketch,n);rnd:=rand.New(rand.NewPCG(1527,195));clusters:=make([][]uint64,n/16+1)
   if co.cluster{for i:=range clusters{for k:=0;k<40;k++{clusters[i]=append(clusters[i],(rnd.Uint64()&((1<<42)-1))<<6|12)}}}
   for i:=range rs{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:12};if co.cluster{k.fps=append(k.fps,clusters[i/16]...)};for len(k.fps)<64{k.fps=append(k.fps,(rnd.Uint64()&((1<<42)-1))<<6|12)};if i%4096==0{k.fps[63]=k.fps[0]};rs[i]=k}
   at:=make([]kinSketch,8);for i:=range at{k:=rs[(i*7919)%len(rs)];k.fps=append([]uint64(nil),k.fps...);for j:=0;j<len(k.fps)/4;j++{k.fps[j]^=1<<25};at[i]=k}
   dir:=t.TempDir();base:=buildPackedInv1530(t,filepath.Join(dir,"grouped"),rs);defer base.file.Close();iv:=buildAdaptive1533(t,filepath.Join(dir,"adaptive"),rs);defer iv.file.Close()
   want,_,_:=scoreInv1527(t,base,at,rs);old,ob,op:=queryAdaptive1533(t,iv,at,rs);new,nb,np:=queryAdaptiveCached1535(t,iv,at,rs);if !maps.Equal(want,old)||!maps.Equal(old,new)||ob!=nb||op!=np{t.Fatal("exact coverage and page bytes")}
   t.Logf("kin1535 cohort=%s grouped=%d packed=%d read=%d pages=%d scores=%d",co.name,base.size,iv.size,nb,np,len(new))
   for rep:=0;rep<4;rep++{arms:=[]string{"grouped","packed","cached"};if rep&1!=0{slices.Reverse(arms)};for _,arm:=range arms{
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();var g map[[2]int32]int64
    switch arm{case "grouped":g,_,_=scoreInv1527(t,base,at,rs);case "packed":g,_,_=queryAdaptive1533(t,iv,at,rs);default:g,_,_=queryAdaptiveCached1535(t,iv,at,rs)}
    dt:=time.Since(st);runtime.ReadMemStats(&b);if !maps.Equal(want,g){t.Fatal("exact")}
    t.Logf("kin1535 cohort=%s arm=%s rep=%d ns=%d alloc=%d",co.name,arm,rep,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }}
  })
 }
}
