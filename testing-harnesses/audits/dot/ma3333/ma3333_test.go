package main
import(
    "testing"
)
func TestMA3333OrderedBroadPrune(t *testing.T){
    dir,s:=pruneFixture(t,[]string{"g/b","x/a","g/c","g/a"},5)
    plan:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",Prefix:"g/",KeepLast:new(2)})
    if plan.KeysMatched!=3||plan.HistoricalSelected!=9||plan.HistoricalRetained!=6||plan.HistoricalExamined!=15 {
        t.Fatal("plan counters changed",plan.KeysMatched,plan.HistoricalSelected,plan.HistoricalRetained,plan.HistoricalExamined)
    }
    for i,key:=range []string{"g/a","g/b","g/c"}{
        ids:=pruneHistoryIDs(t,s,"b",key)
        for j:=range 3{
            row:=plan.Versions[3*i+j]
            if row.Key!=key||row.VersionID!=ids[j]{
                t.Fatal("prefix plan ordering or selected row changed",i,j)
            }
        }
    }
    mustOK(t,s.ApplyHistoryPrune(&plan))
    mustOK(t,s.Close())
    got,e:=OpenStore(dir)
    mustOK(t,e)
    defer got.Close()
    for _,key:=range []string{"g/a","g/b","g/c","x/a"}{
        want:=2
        if key=="x/a"{want=5}
        if ids:=pruneHistoryIDs(t,got,"b",key);len(ids)!=want{t.Fatal("prefix leaked across rows",key,len(ids),want)}
    }
    t.Log("MA3333 exact native prefix ordering, eligibility and reopen")
}
