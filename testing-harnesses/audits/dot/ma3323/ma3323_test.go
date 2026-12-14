package main

import (
    "math/rand/v2"
    "runtime"
    "slices"
    "testing"
    "time"
)

func TestMA3323SelectionParity(t *testing.T){
    base:=time.Unix(100,0)
    rng:=rand.New(rand.NewPCG(71,91))
    for shape:=range 320 {
        rows:=make([]*historyVersionEntry,rng.IntN(700))
        for i:=range rows{
            seq:=i
            if shape%3==1 {seq=len(rows)-i}
            if shape%3==2 {seq=rng.IntN(max(1,len(rows)))}
            rows[i]=&historyVersionEntry{seq:uint64(seq+1),archivedAt:base.Add(time.Duration(rng.IntN(60))*time.Second)}
        }
        original:=slices.Clone(rows)
        for _,keep:=range []*int{nil,new(0),new(5),new(500),new(800)}{
            for _,cut:=range []*time.Time{nil,new(base),new(base.Add(22*time.Second)),new(base.Add(time.Minute))}{
                want:=selectPruneVersions(rows,keep,cut)
                for _,arm:=range []int{1,2}{
                    got:=ma3323Select(rows,keep,cut,arm)
                    if (got==nil)!=(want==nil) || !slices.Equal(got,want)||!slices.Equal(rows,original){
                        t.Fatalf("shape=%d arm=%d kept slice or input order changed",shape,arm)
                    }
                }
            }
        }
    }
    t.Log("MA3323 exact 12800 variant comparisons including equal seq, unsorted and cutoff")
}
func TestMA3323SelectionPrice(t *testing.T){
    base:=time.Unix(100,0)
    limit:=base.Add(time.Second)
    type c struct{ name string; cutoff *time.Time; mode int }
    for _,c:=range []c{{"keep-only",nil,0},{"prefix",&limit,1},{"reversed",&limit,2},{"scatter",&limit,3},{"no-hit",&limit,4}}{
        const n=360000
        rows:=make([]*historyVersionEntry,n)
        for i:=range rows{
            seq:=i
            if c.mode==2{seq=n-i}
            when:=base
            if c.mode==1 && i>=n/2 || c.mode==3 && i%4!=0 || c.mode==4 {when=limit}
            rows[i]=&historyVersionEntry{seq:uint64(seq),archivedAt:when}
        }
        keep:=300
        want:=selectPruneVersions(rows,&keep,c.cutoff)
        for round:=range 3{
            for arm:=range 4{
                runtime.GC()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a)
                now:=time.Now()
                got:=ma3323Select(rows,&keep,c.cutoff,arm)
                ns:=time.Since(now).Nanoseconds()
                runtime.ReadMemStats(&b)
                if !slices.Equal(want,got){t.Fatal("root selection differs",c.name,round,arm)}
                t.Logf("MA3323 sample shape=%s round=%d arm=%d selected=%d ns=%d bytes=%d",c.name,round,arm,len(got),ns,b.TotalAlloc-a.TotalAlloc)
            }
        }
    }
}
func TestMA3323NativeHistoryPlan(t *testing.T){
    ma3323Arm.Store(2)
    defer ma3323Arm.Store(0)
    t.Run("snapshot",TestPrune_SnapshotSurvivesPruneThenGC)
    t.Run("native",TestDF100PruneCheckpoint)
    t.Run("plan",TestPrune_PlanScopeAndValidation)
    t.Log("MA3323 exact native prune plan, checkpoint, snapshot and current-object replay")
}
