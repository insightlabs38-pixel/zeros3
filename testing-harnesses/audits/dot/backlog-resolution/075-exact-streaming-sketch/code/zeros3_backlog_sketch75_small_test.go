package main
import ("bytes";"os";"path/filepath";"runtime";"slices";"testing";"time")
func TestBacklogSketch75Small(t *testing.T){
 root:=os.Getenv("ZEROS3_SKETCH75_ROOT")
 for _,group:=range []string{"cldr-dates","certmgr-crd","promop-crd","gateway-crd"}{t.Run(group,func(t *testing.T){
  var names []string
  err:=filepath.WalkDir(filepath.Join(root,"ref64-structured",group),func(path string,de os.DirEntry,e error)error{if e!=nil{return e};if !de.IsDir(){names=append(names,path)};return nil});if err!=nil{t.Fatal(err)}
  slices.Sort(names)
  type item struct{b []byte;s []uint64;f []rsFeat;l uint8}
  var items []item;var size int64
  p:=rsDefaultParams()
  for _,name:=range names{
   b,e:=os.ReadFile(name);if e!=nil{t.Fatal(e)}
   f,l:=p.features(b);items=append(items,item{b,authFeatures(b,16),f,l});size+=int64(len(b))
  }
  if len(items)<10{t.Fatal("real group missing")}
  for i:=0;i<3;i++{
   runtime.GC();var x,y runtime.MemStats;runtime.ReadMemStats(&x);at:=time.Now()
   for _,v:=range items{sk,f,l,e:=p.sketchFeaturesAt(bytes.NewReader(v.b),int64(len(v.b)),16);if e!=nil||!slices.Equal(sk,v.s)||!slices.Equal(f,v.f)||l!=v.l{t.Fatal("exact features differ",e)}}
   elapsed:=time.Since(at);runtime.ReadMemStats(&y)
   t.Logf("trial=%d objects=%d bytes=%d total_alloc=%d mallocs=%d elapsed=%s",i,len(items),size,y.TotalAlloc-x.TotalAlloc,y.Mallocs-x.Mallocs,elapsed)
  }
 })}
}
