package main

import(
    "encoding/binary"
    "runtime"
    "slices"
    "testing"
    "time"
)
func ma3326ID(i int)(x [32]byte){binary.LittleEndian.PutUint64(x[:],uint64(i));return}
func TestMA3326RetirementCost(t *testing.T){
    for _,n:=range []int{2048,180000}{
        base:=make([]historyVersionEntry,n)
        kept:=make([]*historyVersionEntry,n)
        for i:=range n{
            base[i].manifestSHA256=ma3326ID(i+1)
            kept[i]=&base[i]
        }
        for _,d:=range []int{1,4,8,128,n/2}{
            for _,overlap:=range []bool{false,true}{
                gone:=make([][32]byte,d)
                for i:=range gone{
                    if overlap&&i%3==0{gone[i]=ma3326ID(i+1)}else{gone[i]=ma3326ID(n+i+2)}
                }
                if d>1 {gone[len(gone)-1]=[32]byte{}}
                if d>4 {gone[3]=ma3326ID(n+1);gone[4]=gone[0]}
                cur:=ma3326ID(n+1)
                want:=ma3326Retire(kept,slices.Clone(gone),cur,0)
                for r:=range 3{
                    for _,lane:=range []int32{0,1,2,3}{
                        if lane==1&&d>8{continue}
                        b:=slices.Clone(gone)
                        runtime.GC()
                        var m0,m1 runtime.MemStats
                        runtime.ReadMemStats(&m0)
                        now:=time.Now()
                        got:=ma3326Retire(kept,b,cur,lane)
                        ns:=time.Since(now).Nanoseconds()
                        runtime.ReadMemStats(&m1)
                        if !slices.Equal(want,got){t.Fatal("different retired order",n,d,overlap,lane)}
                        t.Logf("MA3326 sample kept=%d gone=%d overlap=%v round=%d arm=%d ns=%d bytes=%d",n,d,overlap,r,lane,ns,m1.TotalAlloc-m0.TotalAlloc)
                    }
                }
            }
        }
    }
    t.Log("MA3326 exact retired order, alias, current, zero sentinel and duplicates")
}
func TestMA3326NativePreciseRetirement(t *testing.T){
    defer ma3326Arm.Store(0)
    for _,c:=range []struct{name string;arm int32}{{"bounded-direct",1},{"inverted-map",2}}{
        ma3326Arm.Store(c.arm)
        t.Run(c.name+"/cache",TestDF50PrecisePurgeOnPrune)
        t.Run(c.name+"/alias",TestPrune_SharedAndRestoredRootsStayPinned)
    }
    t.Log("MA3326 exact native serving cache purge and restored roots")
}
