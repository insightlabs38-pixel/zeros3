package main
import(
 "fmt"
 "os"
 "runtime"
 "strconv"
 "strings"
 "testing"
)
func TestFilterRetention141(t *testing.T){
 k:=os.Getenv("LAB141_FILTER")
 if k==""{t.Skip("filter retention receipt")}
 v:=strings.Split(k,":")
 pct,e:=strconv.Atoi(v[1])
 if e!=nil{t.Fatal(e)}
 sinkRows=nil;sinkGroups=nil
 runtime.GC();runtime.GC()
 var m0,m1 runtime.MemStats
 runtime.ReadMemStats(&m0)
 buildFilter141(v[0],pct)
 runtime.GC();runtime.ReadMemStats(&m1)
 fmt.Printf("FILTERHEAP141\t%s\t%d\t%d\t%d\n",k,len(sinkRows),cap(sinkRows),int64(m1.HeapAlloc)-int64(m0.HeapAlloc))
 if len(sinkRows)!=262144*pct/100 {t.Fatal("wrong count")}
}
func buildFilter141(mode string,pct int){
 in:=rows141(262144)
 have:=make([]bool,len(in))
 // Sets masked row ownership with a permutation, not a contiguous prefix.
 for i:=range have{have[i]=((i*65537)&262143)>=len(in)*pct/100}
 if mode=="copy"{sinkRows=needCopy(in,have)} else {sinkRows=needSmart(in,have)}
}
