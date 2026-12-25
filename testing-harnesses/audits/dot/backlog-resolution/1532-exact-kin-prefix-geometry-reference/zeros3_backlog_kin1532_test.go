package main
import("crypto/sha256";"encoding/binary";"maps";"math/rand/v2";"os";"path/filepath";"runtime";"testing";"time")
func TestBacklogKinPrefix1532(t *testing.T){
 p:=rsDefaultParams();var real []kinSketch
 for _,name:=range []string{"/tmp/zs-base191/zeros3.go","/tmp/zs-base195/zeros3.go","/usr/bin/git","/usr/bin/python3","/usr/bin/bash",filepath.Join(runtime.GOROOT(),"bin/go")}{
  b,e:=os.ReadFile(name);if e!=nil{t.Fatal(e)};for i:=0;i<8;i++{a,z:=i*len(b)/8,(i+1)*len(b)/8;if z-a<kinMin{continue};f,l:=p.features(b[a:z]);if len(f)>0{real=append(real,newKinSketch(sha256.Sum256(b[a:z]),f,l))}}
 }
 for _,co:=range []struct{name string;n int;cluster bool}{{"real",len(real),false},{"uniform",120000,false},{"clustered",120000,true}}{
  t.Run(co.name,func(t *testing.T){
   rs:=real;prefixes:=[]uint{0,4,8,12}
   if co.name!="real"{prefixes=[]uint{10,12,14,16};rs=make([]kinSketch,co.n);rnd:=rand.New(rand.NewPCG(1527,195));clusters:=make([][]uint64,co.n/16+1);if co.cluster{for i:=range clusters{for k:=0;k<40;k++{clusters[i]=append(clusters[i],(rnd.Uint64()&((1<<42)-1))<<6|12)}}}
    for i:=range rs{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:12};if co.cluster{k.fps=append(k.fps,clusters[i/16]...)};for len(k.fps)<64{k.fps=append(k.fps,(rnd.Uint64()&((1<<42)-1))<<6|12)};if i%4096==0{k.fps[63]=k.fps[0]};rs[i]=k}}
   at:=make([]kinSketch,8);for i:=range at{k:=rs[(i*7919)%len(rs)];k.fps=append([]uint64(nil),k.fps...);for j:=0;j<len(k.fps)/4;j++{k.fps[j]^=1<<25};at[i]=k}
   var payload []byte;for _,k:=range rs{payload=k.append(payload)};forward:=kinFrame([]byte(kinMagic),payload);sz:=len(forward);dir:=t.TempDir();fwd:=filepath.Join(dir,"forward.kin");if e:=os.WriteFile(fwd,forward,0644);e!=nil{t.Fatal(e)};payload=nil;forward=nil
   want:=scoreForward1527(t,fwd,at)
   for _,prefix:=range prefixes{
    path:=filepath.Join(dir,"index");runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();iv:=buildDynamicInv1532(t,path,rs,prefix);build:=time.Since(st);runtime.ReadMemStats(&b)
    got,read,pages:=scoreDynamic1532(t,iv,at,rs);if !maps.Equal(want,got){t.Fatal("exact coverage")}
    t.Logf("kin1532 cohort=%s prefix=%d records=%d forward=%d inverted=%d directory=%d build_ms=%d build_alloc=%d bytes_read=%d unique_pages=%d scores=%d",co.name,prefix,len(rs),sz,iv.size,len(iv.off)*8,build.Milliseconds(),b.TotalAlloc-a.TotalAlloc,read,pages,len(got))
    for rep:=0;rep<3;rep++{runtime.GC();runtime.ReadMemStats(&a);st:=time.Now();g,_,_:=scoreDynamic1532(t,iv,at,rs);dt:=time.Since(st);runtime.ReadMemStats(&b);if !maps.Equal(want,g){t.Fatal("query exact")};t.Logf("kin1532 timing cohort=%s prefix=%d rep=%d ns=%d alloc=%d",co.name,prefix,rep,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)}
    iv.file.Close();os.Remove(path)
   }
  })
 }
}
