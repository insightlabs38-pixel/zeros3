package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"maps";"math/rand/v2";"os";"path/filepath";"runtime";"slices";"testing";"time")
type post1527 struct{f uint64;i uint32}
type inv1527 struct{off []uint64;file *os.File;size int64;meta int64}
const shift1527=36
const buckets1527=1<<12
func buildInv1527(t *testing.T,path string,rs []kinSketch)*inv1527{
 var ps []post1527
 n:=0;for _,k:=range rs{n+=len(k.fps)};ps=make([]post1527,0,n)
 for i,k:=range rs{for _,f:=range k.fps{ps=append(ps,post1527{f,uint32(i)})}}
 slices.SortFunc(ps,func(a,b post1527)int{if a.f<b.f{return -1};if a.f>b.f{return 1};if a.i<b.i{return -1};if a.i>b.i{return 1};return 0})
 off:=make([]uint64,buckets1527+1);var body []byte;i:=0
 for k:=0;k<buckets1527;k++{
  off[k]=uint64(len(body));last:=uint64(k)<<shift1527
  for i<len(ps)&&ps[i].f>>shift1527==uint64(k){
   j:=i+1;for j<len(ps)&&ps[j].f==ps[i].f{j++}
   body=binary.AppendUvarint(body,ps[i].f-last);body=binary.AppendUvarint(body,uint64(j-i));last=ps[i].f
   var prev uint32;for _,p:=range ps[i:j]{body=binary.AppendUvarint(body,uint64(p.i-prev));prev=p.i}
   i=j
  }
 }
 off[buckets1527]=uint64(len(body))
 // Exact serialized prototype includes directory and reference SHA/level
 // table (metadata used by a production caller for candidate identities).
 var header []byte;for _,x:=range off{header=binary.LittleEndian.AppendUint64(header,x)}
 for _,r:=range rs{header=append(header,r.sha[:]...);header=append(header,r.lvl)}
 f,e:=os.Create(path);if e!=nil{t.Fatal(e)};if _,e=f.Write(header);e!=nil{t.Fatal(e)};if _,e=f.Write(body);e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 f,e=os.Open(path);if e!=nil{t.Fatal(e)}
 return &inv1527{off,f,int64(len(header)+len(body)),int64(len(header))}
}
func scoreForward1527(t *testing.T,path string,at []kinSketch)map[[2]int32]int64{
 b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};j:=newKinJoin(at);n:=int32(0);out:=map[[2]int32]int64{}
 if !kinEach(b,func(k kinSketch,_ []byte){j.cover(k,func(a int32,c int64){out[[2]int32{a,n}]=c});n++}){t.Fatal("native cache not valid")}
 return out
}
func scoreInv1527(t *testing.T,iv *inv1527,at,rs []kinSketch)(map[[2]int32]int64,int64,int64){
 j:=newKinJoin(at);used:=map[uint64]bool{};for f:=range j.post{used[f>>shift1527]=true}
 counts:=map[[2]int32]int32{};var bytesRead,pages int64;var buf []byte
 for k:=range used{
  start,end:=iv.off[k],iv.off[k+1];if start==end{continue}
  n:=int(end-start);if cap(buf)<n{buf=make([]byte,n)}else{buf=buf[:n]}
  if _,e:=iv.file.ReadAt(buf,iv.meta+int64(start));e!=nil{t.Fatal(e)}
  bytesRead+=int64(n);pages+=int64((iv.meta+int64(end)-1)/4096-(iv.meta+int64(start))/4096+1)
  f:=k<<shift1527;b:=buf
  for len(b)>0{
   d,z:=binary.Uvarint(b);if z<=0{t.Fatal("key")};b=b[z:];f+=d
   count,z:=binary.Uvarint(b);if z<=0{t.Fatal("count")};b=b[z:]
   var id uint64;post:=j.post[f]
   for i:=uint64(0);i<count;i++{v,z:=binary.Uvarint(b);if z<=0{t.Fatal("ordinal")};b=b[z:];id+=v;if id>=uint64(len(rs)){t.Fatal("ordinal bounds")};for _,a:=range post{counts[[2]int32{a,int32(id)}]++}}
  }
 }
 out:=map[[2]int32]int64{};for k,n:=range counts{if n>=kinShared{out[k]=int64(n)<<min(max(at[k[0]].lvl,rs[k[1]].lvl),48)}}
 return out,bytesRead,pages
}
func TestBacklogKinPostings1527(t *testing.T){
 p:=rsDefaultParams();var real []kinSketch
 for _,name:=range []string{"/tmp/zs-base191/zeros3.go","/tmp/zs-base195/zeros3.go","/usr/bin/git","/usr/bin/python3","/usr/bin/bash",filepath.Join(runtime.GOROOT(),"bin/go")}{
  b,e:=os.ReadFile(name);if e!=nil{t.Fatal(e)}
  for i:=0;i<8;i++{a,z:=i*len(b)/8,(i+1)*len(b)/8;if z-a<kinMin{continue};f,l:=p.features(b[a:z]);if len(f)>0{real=append(real,newKinSketch(sha256.Sum256(b[a:z]),f,l))}}
 }
 for _,co:=range []struct{name string;n int;cluster bool}{{"real",len(real),false},{"uniform",120000,false},{"clustered",120000,true}}{
  t.Run(co.name,func(t *testing.T){
   rs:=real
   if co.name!="real"{
    rs=make([]kinSketch,co.n);rnd:=rand.New(rand.NewPCG(1527,195));clusters:=make([][]uint64,co.n/16+1)
    if co.cluster{for i:=range clusters{for k:=0;k<40;k++{clusters[i]=append(clusters[i],(rnd.Uint64()&((1<<42)-1))<<6|12)}}}
    for i:=range rs{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:12};if co.cluster{k.fps=append(k.fps,clusters[i/16]...)};for len(k.fps)<64{k.fps=append(k.fps,(rnd.Uint64()&((1<<42)-1))<<6|12)};if i%4096==0{k.fps[63]=k.fps[0]};rs[i]=k}
   }
   at:=make([]kinSketch,8);for i:=range at{k:=rs[(i*7919)%len(rs)];k.fps=slices.Clone(k.fps);for j:=0;j<len(k.fps)/4;j++{k.fps[j]^=1<<25};at[i]=k}
   var payload []byte;for _,k:=range rs{payload=k.append(payload)};forward:=kinFrame([]byte(kinMagic),payload)
   dir:=t.TempDir();fwd:=filepath.Join(dir,"forward.kin");if e:=os.WriteFile(fwd,forward,0644);e!=nil{t.Fatal(e)};sz:=len(forward);payload=nil;forward=nil
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();iv:=buildInv1527(t,filepath.Join(dir,"posting.ref"),rs);build:=time.Since(st);runtime.ReadMemStats(&b);defer iv.file.Close()
   want:=scoreForward1527(t,fwd,at);got,read,pages:=scoreInv1527(t,iv,at,rs);if !maps.Equal(want,got){t.Fatalf("coverage mismatch %s %d vs %d",co.name,len(want),len(got))}
   t.Logf("kin1527 cohort=%s records=%d forward=%d inverted=%d meta=%d build_ms=%d build_alloc=%d scores=%d bucket_bytes=%d page_upper=%d",co.name,len(rs),sz,iv.size,iv.meta,build.Milliseconds(),b.TotalAlloc-a.TotalAlloc,len(want),read,pages)
   for rep:=0;rep<3;rep++{arms:=[]string{"forward","inverted"};if rep&1!=0{slices.Reverse(arms)};for _,arm:=range arms{runtime.GC();runtime.ReadMemStats(&a);st:=time.Now();var out map[[2]int32]int64;if arm=="forward"{out=scoreForward1527(t,fwd,at)}else{out,_,_=scoreInv1527(t,iv,at,rs)};dt:=time.Since(st);runtime.ReadMemStats(&b);if !maps.Equal(want,out){t.Fatal("coverage")};t.Logf("kin1527 timing cohort=%s arm=%s rep=%d ns=%d alloc=%d",co.name,arm,rep,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)}}
  })
 }
 _=bytes.Equal
 _=fmt.Sprintf
}
