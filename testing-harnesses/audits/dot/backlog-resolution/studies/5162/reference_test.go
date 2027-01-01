package main
import("testing";"fmt")
func TestCalibrationRankIdentity5162(t *testing.T){
 // Controlled calibration rows, not actual owner per-effort table.
 l:=[]VectorRecall{{K:10,Effort:16,Questions:200,Recall:.99,Least:.97},{K:10,Effort:32,Questions:200,Recall:1,Least:.985},{K:50,Effort:16,Questions:200,Recall:.92,Least:.9}}
 check:=func(label string,q VectorQuery,k int,wantE int,wantR float64,wantNo bool){
  e,r,no:=sameK5162(l,&q,k);if e!=wantE||r!=wantR||(no!="")!=wantNo{t.Fatalf("%s corrected %d %g %q",label,e,r,no)}
  a,b,c:=vqEffort(l,&q,k);t.Logf("%s k=%d source %d %.3f %q, exact-K reference %d %.3f %q",label,k,a,b,c,e,r,no)
 }
 check("explicit at exact k",VectorQuery{Effort:16},10,16,.99,false)
 check("explicit under unseen k",VectorQuery{Effort:16},1,16,0,false)
 check("explicit over unseen k",VectorQuery{Effort:16},100,16,0,false)
 check("explicit existing second calibration k",VectorQuery{Effort:16},50,16,.92,false)
 check("explicit unmeasured effort",VectorQuery{Effort:17},10,17,0,false)
 check("recall exact k",VectorQuery{Recall:.95},10,16,.99,false)
 check("recall unseen smaller rank",VectorQuery{Recall:.95},1,0,0,true)
 check("recall unseen larger rank",VectorQuery{Recall:.95},100,0,0,true)
 check("recall measured low k insufficient",VectorQuery{Recall:.95},50,0,0,true)
 oldE,oldR,oldNo:=vqEffort(l,&VectorQuery{Effort:16},100)
 if oldE!=16||oldR!=.99||oldNo!=""{t.Fatal("source comparison changed")}
 oldE,oldR,oldNo=vqEffort(l,&VectorQuery{Recall:.95},1)
 if oldE!=16||oldR!=.99||oldNo!=""{t.Fatal("missing source rank mismatch")}
 // Counterexample: exact order 0..99; approximate order 1..100 (same stable distance order, misses true nearest).
 actual:=func(k int)float64{hit:=0;for i:=1;i<=k;i++{if i<k{hit++}};return float64(hit)/float64(k)}
 for _,k:=range []int{1,2,10,50,100}{
  got:=actual(k);want:=float64(k-1)/float64(k);if got!=want{t.Fatal(k,got,want)}
  t.Logf("ordered witness recall@%d %.3f",k,got)
 }
 // For a table containing only one matching K, no change across explicit/recall policy.
 panels:=0
 for _,K:=range []int{1,10,50,100}{
  rows:=[]VectorRecall{{K:K,Effort:16,Recall:.8,Least:.75},{K:K,Effort:32,Recall:.95,Least:.9},{K:K,Effort:64,Recall:1,Least:.98}}
  for _,ef:=range []int{0,1,16,17,32,64,65}{for _,r:=range []float64{0,.7,.85,.95,.99}{
   q:=VectorQuery{Effort:ef,Recall:r};a,b,c:=vqEffort(rows,&q,K);d,e,f:=sameK5162(rows,&q,K);if a!=d||b!=e||c!=f{t.Fatal(fmt.Sprint(q),K)};panels++
  }}
 }
 t.Log("matching-rank identical decision panels",panels)
}
