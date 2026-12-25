package main
import(
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
 "time"
)
type chunk1034 struct{Offset,Bytes int64}
type geo1034 struct{Source string;Chunks []chunk1034}
func TestBacklogDatasetGroup1034(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1034_ROOT")
 paths:=[]string{"hdfgeometry923-study/geometry.json","declaredcuts1028-holdout/geometry-full.json"}
 var g []geo1034
 for _,f:=range paths{b,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)};var x []geo1034;if e=json.Unmarshal(b,&x);e!=nil{t.Fatal(e)};for _,v:=range x{if len(v.Chunks)>0{g=append(g,v)}}}
 if len(g)<3{t.Fatal("multiple actual catalog geometries")}
 for _,n:=range []int{1,4,8,64,256}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   var refs []datasetRef;urls:=make([]string,n);sizes:=make([]int64,n)
   for i:=range n{
    url:=fmt.Sprintf("s3://b/f%06d",i);urls[i]=url
    x:=g[i%len(g)];var max int64
    for j,c:=range x.Chunks{refs=append(refs,datasetRef{key:fmt.Sprintf("g%06d/%06d",i,j),url:url,off:c.Offset,n:c.Bytes});if e:=c.Offset+c.Bytes;e>max{max=e}}
    // Catalogs can also refer to whole source or inline metadata.
    refs=append(refs,datasetRef{key:"whole",url:url,n:-1},datasetRef{key:"metadata",n:-1,data:[]byte("opaque")})
    sizes[i]=max+128
   }
   // Vary reference order independently from source order, preserving it in both arms.
   for i:=1;i<len(refs);i++{j:=(i*7919+31)%(i+1);refs[i],refs[j]=refs[j],refs[i]}
   var baseline [][]ComposeRange
   for i,url:=range urls{x,e:=datasetCutsStock1034(refs,url,sizes[i]);if e!=nil{t.Fatal(e)};baseline=append(baseline,x)}
   var oldN,newN int
   for trial:=range 5{for phase:=range 2{
    arm:=(trial+phase)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now()
    var got [][]ComposeRange;var indexes map[string][]int
    if arm==1&&n>4{indexes=datasetCutIndexes(refs)}
    for i,url:=range urls{var r []ComposeRange;var e error;if arm==0{r,e=datasetCutsStock1034(refs,url,sizes[i])}else{r,e=datasetCutsIndexed(refs,url,sizes[i],indexes[url],indexes!=nil)};if e!=nil{t.Fatal(e)};got=append(got,r)}
    ns:=time.Since(st);runtime.ReadMemStats(&b)
    if !reflect.DeepEqual(got,baseline){t.Fatal("exact ranges differ")}
    cnt:=0;for _,r:=range got{cnt+=len(r)}
    if arm==0{oldN=cnt}else{newN=cnt}
    t.Logf("datasetgroup1034 sources=%d refs=%d trial=%d arm=%d ranges=%d plan_ns=%d alloc=%d",n,len(refs),trial,arm,cnt,ns.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }}
   if oldN!=newN{t.Fatal("range count")}
  })
 }
}
