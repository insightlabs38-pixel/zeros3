package main
import(
 "bytes"
 "errors"
 "io"
 "math/rand/v2"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)
type sketch75Reader struct{b []byte;chunk int}
func(r sketch75Reader)ReadAt(p []byte,off int64)(int,error){
 if off>=int64(len(r.b)){return 0,io.EOF}
 n:=min(len(p),r.chunk,len(r.b)-int(off));copy(p,r.b[off:off+int64(n)])
 if n<len(p){return n,io.EOF};return n,nil
}
func TestBacklogSketch75Exact(t *testing.T){
 p:=rsDefaultParams()
 rng:=rand.New(rand.NewPCG(75,2))
 for _,n:=range []int{0,1,15,16,17,31,32,33,4095,1<<20-1,1<<20,1<<20+1,2<<20+31}{
  b:=make([]byte,n);for i:=range b{b[i]=byte(rng.Uint32())}
  for _,step:=range []int{1,7,15,17,32,4096,1<<20}{
   if n>4095&&step<4096{continue}
   k:=16;want:=authFeatures(b,k);wf,wl:=p.features(b)
   r:=sketch75Reader{b,step}
   sk,e:=authSketchAt(r,int64(n),k);if e!=nil||!slices.Equal(sk,want){t.Fatalf("sketch n=%d step=%d %v",n,step,e)}
   sk,fs,l,e:=p.sketchFeaturesAt(r,int64(n),k);if e!=nil||!slices.Equal(sk,want)||!slices.Equal(fs,wf)||l!=wl{t.Fatalf("combined n=%d step=%d %v",n,step,e)}
  }
 }
 b:=make([]byte,32)
 if _,e:=authSketchAt(bytes.NewReader(b),33,16);!errors.Is(e,io.EOF){t.Fatalf("short source %v",e)}
 if _,_,_,e:=p.sketchFeaturesAt(bytes.NewReader(b),33,16);!errors.Is(e,io.EOF){t.Fatalf("short combined source %v",e)}
}
func TestBacklogSketch75Panel(t *testing.T){
 root:=os.Getenv("ZEROS3_SKETCH75_ROOT");if root==""{t.Fatal("supply actual corpus")}
 type panel struct{name string;b []byte}
 var panels []panel
 files,_:=filepath.Glob(filepath.Join(root,"wholetrace47/corpus","*.go.txt"));slices.Sort(files)
 for _,p:=range files[:min(len(files),3)]{b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};panels=append(panels,panel{filepath.Base(p),b})}
 pbin:=filepath.Join(root,"exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3")
 if b,e:=os.ReadFile(pbin);e==nil{panels=append(panels,panel{"Go-real-binary",b})}
 // Concatenate a deterministic immutable real locale corpus into one 8MiB source.
 var data []byte;var paths []string
 e:=filepath.WalkDir(filepath.Join(root,"ref64-structured/cldr-dates"),func(path string,de os.DirEntry,e error)error{if e!=nil{return e};if !de.IsDir(){paths=append(paths,path)};return nil});if e!=nil{t.Fatal(e)};slices.Sort(paths)
 for _,path:=range paths{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};data=append(data,b...);if len(data)>=8<<20{break}}
 if len(data)>0{panels=append(panels,panel{"real-CLDR",data})}
 p:=rsDefaultParams()
 for _,a:=range panels{t.Run(a.name,func(t *testing.T){
  want:=authFeatures(a.b,16);wf,wl:=p.features(a.b)
  for trial:=0;trial<4;trial++{for arm:=0;arm<2;arm++{
   // Prime the shared sketch buffer before measuring; allocation traffic
   // from the actual streaming query is the subject.
   runtime.GC();_,_=authSketchAt(bytes.NewReader(a.b[:min(len(a.b),16)]),int64(min(len(a.b),16)),16)
   var x,y runtime.MemStats;runtime.ReadMemStats(&x);at:=time.Now()
   if arm==0{sk,e:=authSketchAt(bytes.NewReader(a.b),int64(len(a.b)),16);if e!=nil||!slices.Equal(sk,want){t.Fatal("plain differs")}}else{sk,fs,l,e:=p.sketchFeaturesAt(bytes.NewReader(a.b),int64(len(a.b)),16);if e!=nil||!slices.Equal(sk,want)||!slices.Equal(fs,wf)||l!=wl{t.Fatal("combined differs")}}
   elapsed:=time.Since(at);runtime.ReadMemStats(&y)
   t.Logf("trial=%d mode=%d bytes=%d elapsed=%s alloc=%d",trial,arm,len(a.b),elapsed,y.TotalAlloc-x.TotalAlloc)
  }}
 })}
}
