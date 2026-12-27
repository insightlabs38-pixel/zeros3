package main
import("bytes";"crypto/sha256";"fmt";"io";"math/rand";"os";"runtime";"sync/atomic";"testing";"time")
type exeMeter2386 struct{io.ReaderAt;bytes,calls atomic.Int64}
func(m *exeMeter2386) ReadAt(p []byte,off int64)(int,error){n,e:=m.ReaderAt.ReadAt(p,off);m.bytes.Add(int64(n));m.calls.Add(1);return n,e}
func TestBacklogExecutableClip2386(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 root:="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/"
 files:=[]struct{name,path,sum string}{{"gofmt","bin/gofmt","fe5c6dadec9921086c88f00a9b27dfd130b45c4bd331d7aed45ac20f41b77b8b"},{"link","pkg/tool/linux_amd64/link","8a4b726d6e4a303289febe748c9296d02fae59bf9c4b06d0cc30d61edcf9788c"},{"go","bin/go","1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8"}}
 for _,f:=range files{t.Run(f.name,func(t *testing.T){
  raw,e:=os.ReadFile(root+f.path);must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!=f.sum{t.Fatal("producer binary fixture")}
  store,e:=OpenStore(t.TempDir());must(e);defer store.Close()
  man:=manifestV1{ManifestUUID:"ma69-2386",TotalLength:int64(len(raw)),ObjectSHA256:f.sum}
  rr,canon,e:=store.repConstructCanon(man,bytes.NewReader(raw),0,nil,true);must(e);defer canon.close()
  body:=&exeMeter2386{ReaderAt:canon.File}
  env:=&repEnv{Src:store.newRepSource(rr.Descs,nil),Limits:repProdLimits,Cache:newRepReadCache(64<<20),Body:func(h [32]byte,n int64)(io.ReaderAt,error){if h!=canon.SHA||n!=canon.Size{return nil,errRepMissing};return body,nil}}
  call,e:=env.open(rr.Rep);must(e);tab,_,e:=exeLoad(call);must(e)
  type span struct{name string;a,n int64}
  var panel []span
  add:=func(label string,a,n int64){a=min(max(0,a),int64(len(raw))-1);panel=append(panel,span{label,a,min(n,int64(len(raw))-a)})}
  add("raw",0,4096);haveCode:=false
  for _,r:=range tab.regions{if r.code&&r.size>6*exeBlock&&!haveCode{haveCode=true;add("early",r.off+2*exeBlock+512,4096);add("middle",r.off+2*exeBlock+31<<10,4096);add("late",r.off+2*exeBlock+58<<10,4096);add("cross",r.off+3*exeBlock-512,4096);add("tail",r.off+r.size-2048,2048);add("64k",r.off+4*exeBlock+300,65536)}else if r.columns()&&r.size>4096{add("pcln",r.off+77,4096)}else if !r.code&&r.size>8192{add("pointer",r.off+29,4096)}}
  if !haveCode{t.Fatal("no actual code region")}
  run:=func(arm int,p span,w io.Writer)error{if arm==0{return stockExeReadRange2386(call,p.a,p.n,w)};return exeReadRange(call,p.a,p.n,w)}
  for _,p:=range panel{
   for rep:=0;rep<2;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;body.bytes.Store(0);body.calls.Store(0);runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();var got bytes.Buffer;must(run(arm,p,&got));wall:=time.Since(start);runtime.ReadMemStats(&b);if !bytes.Equal(got.Bytes(),raw[p.a:p.a+p.n]){t.Fatal("exact range",p)}
    t.Logf("fixture=%s range=%s output=%d arm=%d rep=%d source_bytes=%d calls=%d alloc=%d wall=%s",f.name,p.name,p.n,arm,rep,body.bytes.Load(),body.calls.Load(),b.TotalAlloc-a.TotalAlloc,wall)
    if arm==1&&p.name=="early"&&body.bytes.Load()>8192{t.Fatal("unclipped code body")}
   }}
  }
  rng:=rand.New(rand.NewSource(2386));checked:=0
  for i,r:=range tab.regions{if !r.code{continue};points:=[]int64{0,1,r.size-1};for k,delta:=range tab.restart[i]{if k%max(1,len(tab.restart[i])/24)==0{points=append(points,int64(k)*exeBlock+int64(delta))}}
   for _,p:=range points{for _,shift:=range []int64{-9,-4,-1,0,1,4,9}{a:=min(max(0,r.off+p+shift),int64(len(raw))-1);n:=min(int64(1+rng.Intn(96)),int64(len(raw))-a);for arm:=range 2{var got bytes.Buffer;must(run(arm,span{"boundary",a,n},&got));if !bytes.Equal(got.Bytes(),raw[a:a+n]){t.Fatal("exact boundary",a,n,arm)}};checked++}}
  }
  n,sum,e:=env.reconstruct(rr.Rep,io.Discard);must(e);if n!=int64(len(raw))||sum!=sha256.Sum256(raw){t.Fatal("native whole reconstruction")}
  t.Logf("fixture=%s boundaries=%d canonical=%x recipe=%x source=%s",f.name,checked,canon.SHA,rr.Rep,f.sum)
 })}
}
