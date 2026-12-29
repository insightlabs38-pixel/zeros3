package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"reflect";"testing")
func TestActualMetadataWork3727(t *testing.T){
 for _,m:=range []string{"3639/out/producers.json","3640/out/medium.json","3640/out/holdouts.json","3665/out/mixed.json"}{
  src,e:=os.ReadFile("/tmp/zs-resume/studies/"+m);if e!=nil{t.Fatal(e)}
  var rows []struct{Name,Path,SHA string;Physical,Footer,Rowgroups,Cols int}
  if e=json.Unmarshal(src,&rows);e!=nil{t.Fatal(e)}
  for _,p:=range rows{t.Run(p.Name,func(t *testing.T){
   b,e:=os.ReadFile(p.Path);if e!=nil||fmt.Sprintf("%x",sha256.Sum256(b))!=p.SHA{t.Fatal("source identity",e)}
   lim:=repStructuredParquetLimits();stock,stockErr:=repPQOpen(bytes.NewReader(b),int64(len(b)),lim);prior:=auditMetaStats
   lim.Thrift.MaxValues=1<<24
   broad,e:=repPQOpen(bytes.NewReader(b),int64(len(b)),lim);if e!=nil{t.Fatal(e)}
   stats:=auditMetaStats
   if stats[4]!=broad.FooterLen||stats[0]<stats[1]+stats[2]||stats[0]>2*broad.FooterLen{t.Fatal("known physical/value accounting",stats)}
   if stockErr==nil{stock.lim=broad.lim;if !reflect.DeepEqual(stock,broad){t.Fatal("stock metadata")}} else if prior[0]!=262145{t.Fatal("unexpected stock failure",stockErr,prior)}
   // Test actual exact measured threshold, not merely a configured generous cap.
   lim.Thrift.MaxValues=stats[0];q,e:=repPQOpen(bytes.NewReader(b),int64(len(b)),lim);if e!=nil{t.Fatal(e)}
   broad.lim=q.lim;if !reflect.DeepEqual(broad,q)||auditMetaStats!=stats{t.Fatal("exact budget replay")}
   chunks:=0;for _,rg:=range q.RowGroups{chunks+=len(rg.Chunks)}
   t.Logf("actual chunks=%d footer=%d counted=%d skipped-count=%d top-skip=%d direct-skipped-bools=%d approximate-known=%d",chunks,q.FooterLen,stats[0],stats[1],stats[2],stats[3],stats[0]-stats[1]-stats[2])
  })}
 }
}
