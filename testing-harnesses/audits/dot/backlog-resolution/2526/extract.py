import pathlib,re,subprocess,tempfile,hashlib
p=pathlib.Path(__file__).parent
base=pathlib.Path('/tmp/zs-base235/zeros3.go');assert hashlib.sha256(base.read_bytes()).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
with tempfile.TemporaryDirectory(dir='/workspace/scratch/59970b1bf780/zs-native-stage-tmp') as d:
 f=pathlib.Path(d)/'base.go';f.write_bytes(base.read_bytes());subprocess.run(['patch','--fuzz=0',str(f),str(p.parent/'2522/native.patch')],check=True,stdout=subprocess.DEVNULL)
 s=f.read_text()
 a=s.index('func protTolerates(');z=s.index('func (c *protectConfig) local()',a)
 t=s[a:z]
 a=s.index('func (c *protectConfig) classDataLimit(');z=s.index('// geomFor',a)
 t+=s[a:z]
 main='''package main
import ("fmt";"maps";"slices";"math";"math/rand";"runtime";"time")
type protGeom struct{k,m int}
type protDomainConf struct{Group,ID string}
func(d protDomainConf)group()string{return d.Group}
type protectConfig struct{Domains []protDomainConf;K,M int}
'''
 runner=r'''
func closed(c *protectConfig,m int) int {
 k:=min(c.K,len(c.Domains)-m)
 if m>0&&m!=c.M{
  count:=map[string]int{}
  for _,d:=range c.Domains{count[d.group()]++}
  capacity:=0;for _,n:=range count{capacity+=min(n,m)}
  k=min(k,capacity-m);if k<0{k=0}
 }
 return k
}
func config(p []int) *protectConfig {c:=&protectConfig{M:0};for i,n:=range p{for j:=0;j<n;j++{c.Domains=append(c.Domains,protDomainConf{Group:fmt.Sprint(i)})}};return c}
func check(p []int)(count int){
 c:=config(p)
 for m:=1;m<=4;m++{if len(c.Domains)<=m{continue};for k:=1;k<=16;k++{c.K=k;a,b:=c.classDataLimit(m),closed(c,m);if a!=b{panic(fmt.Sprintf("m=%d k=%d p=%v a=%d b=%d",m,k,p,a,b))};if b>0&&c.tolerates(protGeom{k:b,m:m})<1{panic("unsafe")};if b<min(k,len(c.Domains)-m)&&c.tolerates(protGeom{k:b+1,m:m})>0{panic("not maximum")};count++}}
 return
}
func main(){
 cases,total:=0,0
 var walk func(n,cap int,p []int)
 walk=func(n,cap int,p []int){if n==0{total+=check(p);cases++;return};for j:=min(n,cap);j>=1;j--{walk(n-j,j,append(p,j))}}
 for n:=2;n<=24;n++{walk(n,n,nil)}
 rng:=rand.New(rand.NewSource(2526))
 for i:=0;i<1000;i++{n:=2+rng.Intn(127);nGroup:=1+rng.Intn(n);p:=make([]int,nGroup);for j:=0;j<n;j++{p[rng.Intn(nGroup)]++};total+=check(p);cases++}
 fmt.Printf("exact native placement cases=%d geometry=%d\n",cases,total)
 for _,p:=range [][]int{{2,2,2},{3,3,1,1},{3,3,3,3,3,3},{16,4,2,1,1},{1,1,1,1,1,1,1,1}}{
  c:=config(p);c.K=16
  for rep:=0;rep<3;rep++{for step:=0;step<2;step++{arm:=(rep+step)%2;var x int;var m0,m1 runtime.MemStats;runtime.GC();runtime.ReadMemStats(&m0);t:=time.Now();for j:=0;j<10000;j++{m:=1+j%min(4,len(c.Domains)-1);if arm==0{x+=c.classDataLimit(m)}else{x+=closed(c,m)}};elapsed:=time.Since(t);runtime.ReadMemStats(&m1);fmt.Printf("groups=%v rep=%d arm=%d result=%d time=%s alloc=%d\n",p,rep,arm,x,elapsed,m1.TotalAlloc-m0.TotalAlloc)}}
 }
}
'''
 g=main+t+runner;(p/'reference.go').write_text(g);print('exact extract',hashlib.sha256(g.encode()).hexdigest(),flush=True)
 subprocess.run(['go','run',str(p/'reference.go')],check=True)
