package main

import (
 "os"
 "testing"
)
func TestMA2605BodyProofClosesBeforePermitRelease(t *testing.T){
 l:=authHistoryLab(t,2605,3,900_000)
 l.migrate(AuthPolicy{MinSaving:.05,MaxDepth:2,AllowDelta:true})
 l.reclaim()
 rr:=df87Scan(t,l.s)
 if len(rr.AuthLive)==0{t.Fatal("no physical authority body")}
 zeros,n:=0,0
 ma2605GateAtClose=func(used int64){n++;if used==0{zeros++}}
 defer func(){ma2605GateAtClose=nil}()
 ver,issues:=df87Bodies(t,l.s,rr,0,"1")
 t.Logf("MA2605 contexts=%d zero_charge_at_close=%d verified=%d",n,zeros,ver)
 if n==0||len(issues)!=0||ver!=len(rr.AuthLive){t.Fatal("did not exercise healthy verified bodies",n,ver,issues)}
 want:=0
 if os.Getenv("MA2605_BASE")=="1"{want=n}
 if zeros!=want{t.Fatalf("contexts that lost charge before close=%d, want %d",zeros,want)}
}
