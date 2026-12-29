package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"reflect";"testing")
func TestBacklogNativeParquetCredit3732(t *testing.T){
 for _,m:=range []string{"3639/out/producers.json","3640/out/medium.json","3640/out/holdouts.json","3665/out/mixed.json","3731/out/producer.json"}{
  src,e:=os.ReadFile("/tmp/zs-resume/studies/"+m);if e!=nil{t.Fatal(e)}
  var rows []struct{Name,Path,SHA string;Physical,Footer,Rowgroups,Cols int}
  if e=json.Unmarshal(src,&rows);e!=nil{t.Fatal(e)}
  for _,p:=range rows{t.Run(p.Name,func(t *testing.T){
   b,e:=os.ReadFile(p.Path);if e!=nil||fmt.Sprintf("%x",sha256.Sum256(b))!=p.SHA{t.Fatal("source identity",e)}
   lim:=repStructuredParquetLimits()
   // The uncredited, explicit offline parser is the exact full metadata oracle.
   reference:=lim;reference.metadataChunkCredit=0;reference.Thrift.MaxValues=1<<24
   expected,e:=repPQOpen(bytes.NewReader(b),int64(len(b)),reference);if e!=nil{t.Fatal(e)}
   actual,e:=repPQOpen(bytes.NewReader(b),int64(len(b)),lim);if e!=nil{t.Fatal("native scoped budget refused actual producer",e)}
   expected.lim=actual.lim;if !reflect.DeepEqual(expected,actual){t.Fatal("exact whole footer")}
   stock:=lim;stock.metadataChunkCredit=0
   old,oldErr:=repPQOpen(bytes.NewReader(b),int64(len(b)),stock)
   if oldErr==nil{old.lim=actual.lim;if !reflect.DeepEqual(old,actual){t.Fatal("existing metadata changed")}}
   chunks,pages:=0,0
   for ri:=range actual.RowGroups{for ci:=range actual.RowGroups[ri].Chunks{
    c:=&actual.RowGroups[ri].Chunks[ci];chunks++
    e=actual.Pages(bytes.NewReader(b),c,func(_ *repPQPage,_ []byte)error{pages++;return nil});if e!=nil{t.Fatal(e)}
   }}
   if chunks>lim.MaxChunks{t.Fatal("other native chunk limit")}
   if p.Name=="cols256-rg8-mixed.parquet"{if pages!=98304||pages<=lim.MaxPages{t.Fatal("page budget control",pages)}}else if pages>lim.MaxPages{t.Fatal("unexpected page count",pages)}
   // An explicit alternate value budget must not silently acquire native credits.
   lim.Thrift.MaxValues=1
   if _,e=repPQOpen(bytes.NewReader(b),int64(len(b)),lim);e==nil{t.Fatal("explicit budget ignored")}
   t.Logf("actual chunks=%d pages=%d footer=%d previous admission=%v",chunks,pages,actual.FooterLen,oldErr)
  })}
 }
}
func TestBacklogNativeParquetCreditControl3732(t *testing.T){
 r:=repTCNewReader(nil,repTCLimits{MaxValues:4})
 r.metadataCreditPerChunk=2;r.metadataCreditMaxChunks=2
 must:=func(){t.Helper();if e:=r.count();e!=nil{t.Fatal(e)}}
 r.beginMetadataChunkCredit();must();r.endMetadataChunkCredit() // unused credit discarded
 must();must() // outside any scope
 r.beginMetadataChunkCredit();must();must();must();r.endMetadataChunkCredit() // excess costs base
 r.beginMetadataChunkCredit();must();r.endMetadataChunkCredit() // max scopes reached, costs base
 if r.metadataCreditUsed!=3||r.values!=7{t.Fatal("accounting",r.metadataCreditUsed,r.values)}
 if e:=r.count();e==nil{t.Fatal("uncredited budget not enforced")}
 // Generic Compact reader unaffected.
 plain:=repTCNewReader(nil,repTCLimits{MaxValues:1})
 if e:=plain.count();e!=nil{t.Fatal(e)};if e:=plain.count();e==nil{t.Fatal("generic limit not enforced")}
}
