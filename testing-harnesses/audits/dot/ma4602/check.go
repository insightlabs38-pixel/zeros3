package main
import(
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestMA4602DirectoryMix(t *testing.T){
	base:=os.Getenv("MA4602_WORKSPACE")
	if base==""{t.Fatal("missing workspace-backed fixture path")}
	for _,v:=range []struct{name,path string}{{"workspace-ext4",base},{"temporary",os.TempDir()}}{
		t.Run(v.name,func(t *testing.T){ma4602OnMount(t,v.path,v.name)})
	}
}
func ma4602OnMount(t *testing.T,mount,label string){
 for _,s:=range []struct{name string;dirs,files int}{
  {"packed",4,23},{"dir-dense",256,300},{"loose-wide",4,8192},
 } {
  t.Run(s.name,func(t *testing.T){
   root,e:=os.MkdirTemp(mount,"zs-directory-holdout-");if e!=nil{t.Fatal(e)}
   defer os.RemoveAll(root)
   must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
   rosters:=make([]string,s.dirs)
   for i:=range rosters {
    rosters[i]=filepath.Join(root,fmt.Sprintf("d%04d",i))
    must(os.Mkdir(rosters[i],0700))
   }
   for i:=0;i<s.files;i++ {
    dir:=root
    if i%3==0||s.name=="dir-dense"{dir=rosters[i%s.dirs]}
    f,e:=os.Create(filepath.Join(dir,fmt.Sprintf("obj-%06d",i)));must(e);must(f.Close())
   }
   var a,b []string
   ma4602Seen=func(path string){a=append(a,path)}
   must(syncTreeStock4602(root))
   ma4602Seen=func(path string){b=append(b,path)}
   must(syncTreeCandidate4602(root))
   if !slices.Equal(a,b)||len(a)!=s.dirs+1{t.Fatal("different required directory order",len(a),len(b))}
   ma4602Seen=func(string){}
   arms:=[]func(string)error{syncTreeStock4602,syncTreeCandidate4602}
   // Late per-round same-work allocation measurement; order alternates.
   for round:=0;round<8;round++{
    for j:=range arms{
     candidate:=(j+round)%len(arms)
     runtime.GC()
     var x,y runtime.MemStats
     runtime.ReadMemStats(&x)
     tick:=time.Now()
     for range 4 {must(arms[candidate](root))}
     dt:=time.Since(tick)
     runtime.ReadMemStats(&y)
     t.Logf("MA4602 fs=%s shape=%s round=%d candidate=%t files=%d dirs=%d alloc_per=%d us_per=%d",label,s.name,round,candidate==1,s.files,s.dirs+1,(y.TotalAlloc-x.TotalAlloc)/4,dt.Microseconds()/4)
    }
   }
  })
 }
}
