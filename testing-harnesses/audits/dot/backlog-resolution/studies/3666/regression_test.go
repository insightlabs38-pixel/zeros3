package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"reflect";"testing";"time";"runtime")
func TestParquetEncodingArena3666(t *testing.T){
for _, m:=range []string{"/tmp/zs-resume/studies/3639/out/producers.json","/tmp/zs-resume/studies/3640/out/medium.json","/tmp/zs-resume/studies/3640/out/holdouts.json","/tmp/zs-resume/studies/3665/out/mixed.json"}{
 b,e:=os.ReadFile(m);if e!=nil{t.Fatal(e)}
 var rows []struct{Name,Path,SHA string; Physical,Footer,Rowgroups,Cols int};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 for _,p:=range rows{t.Run(p.Name,func(t *testing.T){
  raw,e:=os.ReadFile(p.Path);if e!=nil{t.Fatal(e)};if fmt.Sprintf("%x",sha256.Sum256(raw))!=p.SHA{t.Fatal("source mismatch")}
  for _,lim:=range []repPQLimits{repStructuredParquetLimits(),{}} {
   stock,e:=repPQOpenStock3663(bytes.NewReader(raw),int64(len(raw)),lim);got,g:=repPQOpen(bytes.NewReader(raw),int64(len(raw)),lim)
   if fmt.Sprint(e)!=fmt.Sprint(g)||!reflect.DeepEqual(stock,got){t.Fatalf("metadata differs: %v %v",e,g)}
   if e!=nil{t.Logf("existing limit retained %v",e);continue}
   run:=func(older bool)(uint64,uint64,time.Duration){runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();for i:=0;i<4;i++{var x *repPQFile;var err error;if older{x,err=repPQOpenStock3663(bytes.NewReader(raw),int64(len(raw)),lim)}else{x,err=repPQOpen(bytes.NewReader(raw),int64(len(raw)),lim)};if err!=nil||len(x.RowGroups)!=p.Rowgroups{t.Fatal(err)};runtime.KeepAlive(x)};elapsed:=time.Since(start);runtime.ReadMemStats(&z);return (z.TotalAlloc-a.TotalAlloc)/4,(z.Mallocs-a.Mallocs)/4,elapsed/4}
   a,n,at:=run(true);c,k,ct:=run(false);d,l,dt:=run(false);v,o,vt:=run(true)
   t.Logf("physical=%d footer=%d groups=%d cols=%d alloc old=%d/%d new=%d/%d objects old=%d/%d new=%d/%d time old=%v/%v new=%v/%v",p.Physical,p.Footer,p.Rowgroups,p.Cols,a,v,c,d,n,o,k,l,at,vt,ct,dt)
  }
 })}}
}
func TestParquetEncodingDisjoint3666(t *testing.T){
b,e:=os.ReadFile("/tmp/zs-resume/studies/3640/out/medium.json");if e!=nil{t.Fatal(e)}
var rows []struct{Path string};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
for _,p:=range rows{raw,e:=os.ReadFile(p.Path);if e!=nil{t.Fatal(e)};f,e:=repPQOpen(bytes.NewReader(raw),int64(len(raw)),repStructuredParquetLimits());if e!=nil{t.Fatal(e)}
for _,rg:=range f.RowGroups{for i:=0;i+1<len(rg.Chunks);i++{cur,next:=rg.Chunks[i].Encodings,rg.Chunks[i+1].Encodings
if len(cur)==0||len(next)==0{continue};want:=append([]int32(nil),next...);a:=append(cur,999);if a[len(a)-1]!=999||!reflect.DeepEqual(next,want){t.Fatal("adjacent list changed")}}}}
}
