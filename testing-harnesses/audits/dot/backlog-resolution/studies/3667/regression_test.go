package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"reflect";"testing";"runtime";"time")
func TestParquetBudgetReference3667(t *testing.T){
for _,m:=range []string{"3639/out/producers.json","3640/out/medium.json","3640/out/holdouts.json","3665/out/mixed.json"}{
 b,e:=os.ReadFile("/tmp/zs-resume/studies/"+m);if e!=nil{t.Fatal(e)};var rows []struct{Name,Path,SHA string;Physical,Footer,Rowgroups,Cols int};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 for _,p:=range rows{t.Run(p.Name,func(t *testing.T){
 raw,e:=os.ReadFile(p.Path);if e!=nil{t.Fatal(e)};if fmt.Sprintf("%x",sha256.Sum256(raw))!=p.SHA{t.Fatal("source mismatch")}
 stockLim:=repStructuredParquetLimits()
 _,stockErr:=repPQOpen(bytes.NewReader(raw),int64(len(raw)),stockLim)
 lim:=stockLim;lim.Thrift.MaxValues=1<<24
 f,e:=repPQOpen(bytes.NewReader(raw),int64(len(raw)),lim);if e!=nil{t.Fatalf("existing other native limit: %v",e)}
 expected:=*f;other:=*f
 // Compare cross-budget result's entire logical decoded representation after excluding the configured caller limit.
 lo,hi:=1,lim.Thrift.MaxValues
 for lo<hi{mid:=lo+(hi-lo)/2; l:=stockLim;l.Thrift.MaxValues=mid;z,err:=repPQOpen(bytes.NewReader(raw),int64(len(raw)),l);if err!=nil{lo=mid+1}else{if z==nil{t.Fatal("nil metadata")};hi=mid}}
 lim.Thrift.MaxValues=lo
 runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a);now:=time.Now();got,e:=repPQOpen(bytes.NewReader(raw),int64(len(raw)),lim);dur:=time.Since(now);runtime.ReadMemStats(&z);if e!=nil{t.Fatal(e)}
 other=*got;expected.lim=other.lim;if !reflect.DeepEqual(expected,other){t.Fatal("metadata changed across value budget")}
 if lo>1{lim.Thrift.MaxValues=lo-1;if _,e=repPQOpen(bytes.NewReader(raw),int64(len(raw)),lim);e==nil{t.Fatal("threshold not exact")}}
 if (stockErr==nil)!=(lo<=stockLim.Thrift.MaxValues){t.Fatal("stock admission boundary changed")}
 spans,e:=got.Spans();if e!=nil{t.Fatal(e)}
 var chunks,nonempty int;for _,g:=range got.RowGroups{for _,c:=range g.Chunks{chunks++;if c.TotalComp>0{nonempty++}}}
 t.Logf("source=%d footer=%d chunks=%d nonempty=%d spans=%d minValues=%d values/footer=%.3f heapTraffic=%d allocations=%d parse=%v incumbent=%v",p.Physical,p.Footer,chunks,nonempty,len(spans),lo,float64(lo)/float64(p.Footer),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs,dur,stockErr)
 })}
}}
