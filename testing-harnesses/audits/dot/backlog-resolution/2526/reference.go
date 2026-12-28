package main
import ("fmt";"maps";"slices";"math";"math/rand";"runtime";"time")
type protGeom struct{k,m int}
type protDomainConf struct{Group,ID string}
func(d protDomainConf)group()string{return d.Group}
type protectConfig struct{Domains []protDomainConf;K,M int}
func protTolerates(loads map[string]int, m int) (n int) {
	for _, l := range slices.Backward(slices.Sorted(maps.Values(loads))) {
		if m -= l; m < 0 {
			return n
		}
		n++
	}
	return math.MaxInt
}

// tolerates is how many groups a set of g survives the loss of where every column is placed as protEncodePack places it.
func (c *protectConfig) tolerates(g protGeom) int {
	room, loads := map[string]int{}, map[string]int{}
	for _, d := range c.Domains {
		room[d.group()]++
	}
	for range g.k + g.m {
		best := ""
		for _, n := range slices.Sorted(maps.Keys(room)) {
			if loads[n] < room[n] && (best == "" || loads[n] < loads[best]) {
				best = n
			}
		}
		if best == "" {
			return 0
		}
		loads[best]++
	}
	return protTolerates(loads, g.m)
}

func (c *protectConfig) classDataLimit(m int) int {
	k := min(c.K, len(c.Domains)-m)
	if m > 0 && m != c.M {
		for k > 0 && c.tolerates(protGeom{k: k, m: m}) == 0 {
			k--
		}
	}
	return k
}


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
