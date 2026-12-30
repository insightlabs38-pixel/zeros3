package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"math/rand";"os";"path/filepath";"sort";"testing")
type tessBatchRange4348 struct{stream,start,width,original,index int}
type tessBatchSpan4348 struct{stream,start,end int;members []tessBatchRange4348}
func tessBatchPlan4348(ranges []tessBatchRange4348,gap,cap int)[]tessBatchSpan4348{
 sorted:=append([]tessBatchRange4348(nil),ranges...)
 sort.SliceStable(sorted,func(i,j int)bool{a,b:=sorted[i],sorted[j];if a.stream!=b.stream{return a.stream<b.stream};if a.start!=b.start{return a.start<b.start};return a.index<b.index})
 var result []tessBatchSpan4348
 for _,r:=range sorted{
  if len(result)>0{last:=&result[len(result)-1];end:=max(last.end,r.start+r.width);if last.stream==r.stream&&r.start-last.end<=gap&&end-last.start<=cap{last.end=end;last.members=append(last.members,r);continue}}
  result=append(result,tessBatchSpan4348{r.stream,r.start,r.start+r.width,[]tessBatchRange4348{r}})
 };return result
}
func TestBacklogTESSBatchReference4348(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type column struct{Offset,Width int};type fixture struct{File,SHA string;Size,Rows,RowBytes,DataOffset int;Columns []column}
 var files []fixture;b,e:=os.ReadFile("/tmp/zs-resume/studies/4252/out/result.json");must(e);must(json.Unmarshal(b,&files))
 singles:=make([][]int,20);for i:=range singles{singles[i]=[]int{i}};families:=[][]int{{0,2,7,8,9},{1,3,4,5,6},{10,11,12,13,14,15,16,17,18,19}}
 type mode struct{name string;group int;fields [][]int}
 type result struct{Mode,File,Query string;Gap,Calls,Selected,Fetched,Peak int;OutputSHA string}
 var results []result
 for _,mode:=range []mode{{"ordinary",0,nil},{"column-stream",0,singles},{"column4096",4096,singles},{"family512",512,families}}{
  for _,f:=range files{
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4252_INPUT"),f.File));must(e);if len(raw)!=f.Size||fmt.Sprintf("%x",sha256.Sum256(raw))!=f.SHA{t.Fatal("source")}
   group:=mode.group;if group==0{group=f.Rows};streamFor,before,widths:=make([]int,20),make([]int,20),make([]int,len(mode.fields));var streams [][]byte
   if mode.name=="ordinary"{streams=[][]byte{raw}}else{
    table:=raw[f.DataOffset:f.DataOffset+f.Rows*f.RowBytes]
    for j,fs:=range mode.fields{
     for _,k:=range fs{streamFor[k]=j;before[k]=widths[j];widths[j]+=f.Columns[k].Width}
     stream:=make([]byte,0,f.Rows*widths[j])
     for a:=0;a<f.Rows;a+=group{n:=min(group,f.Rows-a);for _,k:=range fs{c:=f.Columns[k];for r:=a;r<a+n;r++{stream=append(stream,table[r*f.RowBytes+c.Offset:r*f.RowBytes+c.Offset+c.Width]...)}}}
     streams=append(streams,stream)
    }
   }
   rng:=rand.New(rand.NewSource(4255))
   for _,query:=range []struct{name string;count int;random bool}{{"tiny",32,false},{"window",256,false},{"large",4096,false},{"random",64,true}}{
    ord:=make([]int,query.count);if query.random{for i:=range ord{ord[i]=rng.Intn(f.Rows)}}else{a:=(f.Rows-query.count)/2;for i:=range ord{ord[i]=a+i}}
    var ranges []tessBatchRange4348;var expected []byte
    for _,r:=range ord{for _,k:=range []int{0,7,9}{c:=f.Columns[k];original:=f.DataOffset+r*f.RowBytes+c.Offset;j,off:=0,original
     if mode.name!="ordinary"{j=streamFor[k];a:=r/group*group;n:=min(group,f.Rows-a);off=a*widths[j]+before[k]*n+(r-a)*c.Width}
     ranges=append(ranges,tessBatchRange4348{j,off,c.Width,original,len(ranges)});expected=append(expected,raw[original:original+c.Width]...)
    }}
    for _,gap:=range []int{-1,0,32,128,512}{
     var spans []tessBatchSpan4348;if gap<0{for _,r:=range ranges{spans=append(spans,tessBatchSpan4348{r.stream,r.start,r.start+r.width,[]tessBatchRange4348{r}})}}else{spans=tessBatchPlan4348(ranges,gap,65536)}
     copies:=make([][]byte,len(ranges));fetched,peak:=0,0
     for _,s:=range spans{data:=streams[s.stream][s.start:s.end];fetched+=len(data);peak=max(peak,len(data));for _,r:=range s.members{copies[r.index]=data[r.start-s.start:r.start-s.start+r.width]}}
     got:=bytes.Join(copies,nil);if !bytes.Equal(got,expected){t.Fatal("exact ordered selection",mode.name,f.File,query.name,gap)}
     results=append(results,result{mode.name,f.File,query.name,gap,len(spans),len(expected),fetched,peak,fmt.Sprintf("%x",sha256.Sum256(got))})
    }
   }
  }
 }
 if len(results)!=240{t.Fatal(len(results))}
 data,e:=json.Marshal(results);must(e);must(os.WriteFile(os.Getenv("ZS4348_OUTPUT"),append(data,'\n'),0600))
}
