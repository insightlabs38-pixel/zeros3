package main
import(
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
type hdfRow2327 struct{Dataset string;Slice []json.RawMessage;SHA256 string;Raw int}
func TestBacklogNativeHDFMultiSlice2327(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/tmp/zs-resume/studies/2326"
 b,e:=os.ReadFile(base+"/native-manifest.json");must(e);var manifest map[string]string;must(json.Unmarshal(b,&manifest))
 for k,h:=range manifest{p,e:=os.ReadFile(filepath.Join(base,"native-zarr",k));must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=h{t.Fatal("exact real fixture",k)}}
 b,e=os.ReadFile(base+"/results.json");must(e);var fixture struct{Rows []hdfRow2327;ArrayResponses int `json:"array_responses"`};must(json.Unmarshal(b,&fixture));if len(fixture.Rows)!=fixture.ArrayResponses||len(fixture.Rows)!=22{t.Fatal("actual all response count")}
 dir:=t.TempDir();s,e:=OpenStore(dir);must(e);defer func(){s.Close()}();r,e:=s.ArrayImportDir(t.Context(),base+"/native-zarr","","");must(e);must(s.Close());s,e=OpenStore(dir);must(e)
 type rect struct{start,count int}
 ranges:=func(row hdfRow2327,merge bool)([]rect,rect){
  if len(row.Slice)!=2{t.Fatal("rank")};var col [2]int;must(json.Unmarshal(row.Slice[1],&col));var a [2]int
  var out []rect
  if json.Unmarshal(row.Slice[0],&a)==nil{out=append(out,rect{a[0],a[1]})}else{
   var x [2][]int;must(json.Unmarshal(row.Slice[0],&x));if len(x[0])!=len(x[1]){t.Fatal("actual slice shape")}
   for i,v:=range x[0]{q:=rect{v,x[1][i]};if i>0&&v<x[0][i-1]+x[1][i-1]{t.Fatal("nonascending")}
    if merge&&len(out)>0&&out[len(out)-1].start+out[len(out)-1].count==v{out[len(out)-1].count+=q.count}else{out=append(out,q)}
   }
  };return out,rect{col[0],col[1]}
 }
 for rep:=0;rep<3;rep++{for j:=0;j<3;j++{arm:=(rep+j)%3;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now();var calls,cells,chunks int;var logical,outBytes int64
  for _,row:=range fixture.Rows{
   name:=path.Base(row.Dataset);rs,col:=ranges(row,arm==2);var all []byte
   var f *arrayFiles;var a *arrayNode
   if arm>0{f,e=s.arrayOpen(r.Tree,r.Generation);must(e);a,e=f.array(name);must(e);if arm==2{f.dec=&arrayDecoded{m:map[string][]byte{}}}}
   for _,q:=range rs{
    region:=fmt.Sprintf("%d:%d,%d:%d",q.start,q.start+q.count,col.start,col.start+col.count);var p []byte;var st ArrayReadStats
    if arm==0{p,st,e=s.ArrayRead(r.Tree,r.Generation,name,region,false)}else{sel,err:=parseArraySel(region,a.shape,true);must(err);p,st,e=f.readSel(a,sel)};must(e)
    all=append(all,p...);calls++;cells+=st.Cells;chunks+=st.Chunks;logical+=st.Bytes;outBytes+=st.Out
   }
   if f!=nil{f.close()};if len(all)!=row.Raw||fmt.Sprintf("%x",sha256.Sum256(all))!=row.SHA256{t.Fatal("exact producer output",name,row.Slice,arm)}
  }
  wall:=time.Since(start);runtime.ReadMemStats(&after);t.Logf("arm=%d rep=%d responses=%d calls=%d cells=%d chunks_decoded=%d native_decoded_input_bytes=%d returned=%d alloc=%d wall=%s",arm,rep,len(fixture.Rows),calls,cells,chunks,logical,outBytes,after.TotalAlloc-before.TotalAlloc,wall)
 }}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
