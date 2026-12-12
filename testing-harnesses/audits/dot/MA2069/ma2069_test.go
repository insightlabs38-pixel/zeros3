package main
import "testing"
func TestMA2069BorrowableDictionarySegments(t *testing.T){
 for i:=range ma2069Stats{ma2069Stats[i].Store(0)}
 TestMA2063SignedReleaseLifecycle(t)
 var a [6]int64
 for i:=range ma2069Stats{a[i]=ma2069Stats[i].Load()}
 if a[0]==0||a[5]!=0{t.Fatal("must exercise verified dictionary bytes",a)}
 t.Logf("MA2069 row total=%d one_segment=%d from_pin=%d single_verified_span=%d bytes=%d mismatches=%d",a[0],a[1],a[2],a[3],a[4],a[5])
}
