package main
import (
 "os"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestMA3432CandidateRanking(t *testing.T){
 defer ma3432SmallRank.Store(false)
 rounds,reps:=6,60
 if os.Getenv("MA3432_RACE")=="1"{rounds,reps=3,8}
 for _,n:=range []int{8,32,128,1024,8192}{
  for _,k:=range []int{1,4,8,16}{
   m:=&authMigrator{
      pol:AuthPolicy{Candidates:k,MaxDepth:3},
      order:make([]*authObj,n+1),depth:make(map[int]int,n/8),
      index:map[uint64][]int{},byKey:map[string][]int{},
   }
   for i:=0;i<=n;i++{
      o:=&authObj{bucket:"b",key:"current"};m.order[i]=o
      if i%97==0{o.man.TotalLength=xdMaxObject+1}
      if i%13==0{m.depth[i]=3}
      if i==n{continue}
      // Fixed sparse/tied/overlapping postings, the same score source in
      // both arms. Same-key adds a broader eligible history when large.
      if i%7==0 || n>1024 {m.byKey["b\x00current"]=append(m.byKey["b\x00current"],i)}
      if i<1024{
        m.index[uint64(i/64)]=append(m.index[uint64(i/64)],i)
        if i%11==0 {m.index[uint64(16+i/64)]=append(m.index[uint64(16+i/64)],i)}
      }
   }
   sk:=make([]uint64,32);for i:=range sk{sk[i]=uint64(i)}
   for _,win:=range []bool{false,true}{
    ma3432SmallRank.Store(false);want:=m.candidates(n,sk,win)
    ma3432SmallRank.Store(true)
    for i:=0;i<64;i++{if got:=m.candidates(n,sk,win);!slices.Equal(got,want){t.Fatalf("n=%d k=%d windowed=%t: %v != %v",n,k,win,got,want)}}
   }
   if k==16{continue}
   ma3432SmallRank.Store(false);want:=m.candidates(n,sk,false)
   for r:=0;r<rounds;r++{
    for _,arm:=range []int{r%2,1-r%2}{
      ma3432SmallRank.Store(arm!=0);runtime.GC()
      var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
      for i:=0;i<reps;i++{if !slices.Equal(m.candidates(n,sk,false),want){t.Fatal("changing mode changed final order")}}
      ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
      t.Logf("MA3432 sample n=%d k=%d round=%d mode=%d reps=%d ns=%d bytes=%d allocs=%d",n,k,r,arm,reps,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
  }
 }
 t.Log("MA3432 exact: stable total order across sparse, broad, depth-filtered, windowed and tie-heavy cases")
}
func TestMA3432RealPlanner(t *testing.T){
 ma3432SmallRank.Store(true);defer ma3432SmallRank.Store(false)
 t.Run("scope-fallback",TestAuthoritySimilarityIndexedCandidatesScopeAndFallback)
 t.Run("older-base",TestAuthoritySimilarityHotPostingsRetainOlderScopedBase)
 t.Run("analysis-cache",TestAuthorityPlannerReusesPlansAndReverts)
 t.Log("MA3432 exact: real similarity scope, older base and optimizer plan cache")
}
