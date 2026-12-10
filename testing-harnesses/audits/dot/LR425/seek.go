// LR425 static predecessor experiment; no engine changes.
package main

import (
 "fmt"
 "math/rand"
 "os"
 "path/filepath"
 "sort"
 "time"
)

type ref struct {h [32]byte; n uint32}
type bucket struct {i,off uint32}
type lookup struct {
 r []ref
 dense, p32,p16 []int64
 buckets []bucket
 shift uint
 admissible bool
 worst int
}
func makeL(r []ref)lookup{
 l:=lookup{r:r,dense:make([]int64,len(r)+1)}
 for i,x:=range r{l.dense[i+1]=l.dense[i]+int64(x.n)}
 for i:=range r{
  if i%32==0{l.p32=append(l.p32,l.dense[i])}
  if i%16==0{l.p16=append(l.p16,l.dense[i])}
 }
 total:=l.dense[len(r)]
 if total>1<<32{return l}
 var w int64=1
 for (total+w-1)/w>int64(len(l.p32)){w*=2;l.shift++}
 l.buckets=make([]bucket,(total+w-1)/w)
 j:=0
 for i:=range l.buckets{
  off:=int64(i)*w
  for l.dense[j+1]<=off{j++}
  l.buckets[i]=bucket{uint32(j),uint32(l.dense[j])}
 }
 for i,b:=range l.buckets{
  next:=len(l.r)-1
  if i+1<len(l.buckets){
   z:=l.buckets[i+1];next=int(z.i)
   if int64(z.off)==int64(i+1)*w{next--}
  }
  l.worst=max(l.worst,next-int(b.i)+1)
 }
 l.admissible=l.worst<=64
 return l
}
func (l lookup) scan(q int64,i int,p int64)(int,int64){
 for i<len(l.r){
  next:=p+int64(l.r[i].n)
  if next>q{return i,p}
  p=next;i++
 }
 panic("invalid query")
}
func(l lookup) seek(arm int,q int64)(int,int64){
 switch arm{
 case 0:
  i:=sort.Search(len(l.dense),func(i int)bool{return l.dense[i]>q})-1
  return i,l.dense[i]
 case 1:
  j:=sort.Search(len(l.p32),func(i int)bool{return l.p32[i]>q})-1
  return l.scan(q,j*32,l.p32[j])
 case 2:
  j:=sort.Search(len(l.p16),func(i int)bool{return l.p16[i]>q})-1
  return l.scan(q,j*16,l.p16[j])
 default:
  b:=l.buckets[uint64(q)>>l.shift]
  return l.scan(q,int(b.i),int64(b.off))
 }
}
var sink int64
func measure(name string,r []ref){
 l:=makeL(r)
 total:=l.dense[len(r)]
 fmt.Printf("shape\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%t\n",name,len(r),total,8*len(l.dense),8*len(l.p32),8*len(l.p16),8*len(l.buckets),l.worst,l.admissible)
 arms:=3
 if l.admissible{arms++}
 validate:=func(q int64){
  x,p:=l.seek(0,q)
  for a:=1;a<arms;a++{i,j:=l.seek(a,q);if x!=i||p!=j{panic("offset mismatch")}}
 }
 for _,p:=range l.dense[:len(r)]{validate(p);if p>0{validate(p-1)}}
 validate(total-1)
 rr:=rand.New(rand.NewSource(243))
 q:=make([]int64,65536)
 for _,kind:=range []string{"uniform","hot64k"}{
  for i:=range q{
   q[i]=rr.Int63n(total)
   if kind=="hot64k"&&i%10!=0{q[i]=total/3+rr.Int63n(min(65536,total/3))}
   validate(q[i])
  }
  for range 2{
   for a:=0;a<arms;a++{for _,x:=range q{i,p:=l.seek(a,x);sink+=int64(i)^p}}
  }
  for rep:=0;rep<9;rep++{
   for _,a:=range rr.Perm(arms){
    t:=time.Now()
    var sum int64
    for range 4 {for _,x:=range q{i,p:=l.seek(a,x);sum+=int64(i)^p}}
    dt:=time.Since(t)
    sink+=sum
    fmt.Printf("time\t%s\t%s\t%d\t%d\t%.2f\t%d\n",name,kind,rep,a,float64(dt.Nanoseconds())/(4*float64(len(q))),sum)
   }
  }
 }
}
func main(){
 for _,f:=range os.Args[1:]{
  data,err:=os.ReadFile(f);if err!=nil{panic(err)}
  var r []ref
  for len(data)>0{n:=findCDCBoundary(data);r=append(r,ref{n:uint32(n)});data=data[n:]}
  if len(r)>0{measure(filepath.Base(f),r)}
 }
 for _,mode:=range []string{"fixed","skew","over4g"}{
  n:=2048
  if mode=="over4g"{n=2080}
  r:=make([]ref,n)
  for i:=range r{
   r[i].n=65536
   if mode=="skew"{if i<n/2{r[i].n=16384}else{r[i].n=262144}}
   if mode=="over4g"{r[i].n=2<<20}
  }
  measure(mode,r)
 }
}
