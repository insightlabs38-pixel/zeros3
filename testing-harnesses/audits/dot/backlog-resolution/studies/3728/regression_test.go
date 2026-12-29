package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"reflect";"testing")
func TestActualChunkBudget3728(t *testing.T){
 for _,m:=range []string{"3639/out/producers.json","3640/out/medium.json","3640/out/holdouts.json","3665/out/mixed.json"}{
  src,e:=os.ReadFile("/tmp/zs-resume/studies/"+m);if e!=nil{t.Fatal(e)}
  var rows []struct{Name,Path,SHA string;Physical,Footer,Rowgroups,Cols int}
  if e=json.Unmarshal(src,&rows);e!=nil{t.Fatal(e)}
  for _,p:=range rows{t.Run(p.Name,func(t *testing.T){
   b,e:=os.ReadFile(p.Path);if e!=nil||fmt.Sprintf("%x",sha256.Sum256(b))!=p.SHA{t.Fatal("source identity",e)}
   lim:=repStructuredParquetLimits();stock,stockErr:=repPQOpen(bytes.NewReader(b),int64(len(b)),lim)
   lim.Thrift.MaxValues=1<<24
   broad,e:=repPQOpen(bytes.NewReader(b),int64(len(b)),lim);if e!=nil{t.Fatal(e)}
   stats:=auditWork;hist:=auditHistogram
   if stats[4]!=broad.FooterLen||stats[0]<stats[3]||stats[0]>2*broad.FooterLen{t.Fatal("accounting",stats)}
   if stockErr==nil{stock.lim=broad.lim;if !reflect.DeepEqual(stock,broad){t.Fatal("stock metadata")}}
   chunks:=0;for _,rg:=range broad.RowGroups{chunks+=len(rg.Chunks)}
   if chunks!=stats[1]{t.Fatal("actual scope count",chunks,stats)}
   for _,credit:=range []int{16,32,48,64,96}{
    covered:=0;for n,c:=range hist{covered+=min(n,credit)*c}
    // Credits are consumed only in their own actual chunk; unused credits are discarded.
    if credit==64&&covered!=stats[3]{t.Fatal("credit accounting")}
    t.Logf("actual chunks=%d values=%d per-chunk-max=%d credit=%d covered=%d base-charge=%d fits-current-base=%v histogram=%v",chunks,stats[0],stats[2],credit,covered,stats[0]-covered,stats[0]-covered<=262144,hist)
   }
   lim.Thrift.MaxValues=stats[0];q,e:=repPQOpen(bytes.NewReader(b),int64(len(b)),lim);if e!=nil{t.Fatal(e)}
   broad.lim=q.lim;if !reflect.DeepEqual(broad,q)||auditWork!=stats||!reflect.DeepEqual(hist,auditHistogram){t.Fatal("exact repeated metadata")}
  })}
 }
}
