package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "runtime"
 "sort"
 "strings"
 "syscall"
)

type key struct{ tier uint8; id string }
func less(a,b key)bool{return a.tier<b.tier || a.tier==b.tier && a.id<b.id}
func nib(b byte)int{if b<='9'{return int(b-'0')};return int(b-'a')+10}
func pre(k key,bits int)int{
 j:=nib(k.id[0])*16+nib(k.id[1])
 if bits==12{j=j*16+nib(k.id[2])}
 return j+int(k.tier)*(1<<bits)
}

func build(s []key, arm int)func(key)int{
 switch arm {
 case 0:
  m:=make(map[key]int,len(s))
  for i,k:=range s{m[k]=i+1}
  return func(k key)int{return m[k]-1}
 case 1:
  return func(k key)int{
   i:=sort.Search(len(s),func(i int)bool{return less(k,s[i])})-1
   if i>=0&&s[i]==k{return i};return -1
  }
 default:
  bits:=8;if arm==3{bits=12}
  b:=make([]uint32,3*(1<<bits)+1);last:=0
  for i,k:=range s{
   j:=pre(k,bits)
   for last<=j{b[last]=uint32(i);last++}
  }
  for last<len(b){b[last]=uint32(len(s));last++}
  return func(k key)int{
   p:=pre(k,bits)
   lo,hi:=int(b[p]),int(b[p+1])
   if hi-lo<=8{
    for i:=hi-1;i>=lo;i--{if s[i]==k{return i}}
    return -1
   }
   i:=lo+sort.Search(hi-lo,func(j int)bool{return less(k,s[lo+j])})-1
   if i>=lo&&s[i]==k{return i};return -1
  }
 }
}

func cpu()int64{var u syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&u);return u.Utime.Nano()+u.Stime.Nano()}
var sink int
func digest(p []byte)string{h:=sha256.Sum256(p);return hex.EncodeToString(h[:])}

func main(){
 runtime.GOMAXPROCS(2)
 var data []byte
 for _,f:=range os.Args[1:]{b,e:=os.ReadFile(f);if e!=nil{panic(e)};data=append(data,b...)}
 if len(data)<65536*128+31{panic("not enough release bytes")}
 all:=make([]key,65536)
 for i:=range all{all[i]=key{uint8(i%11%3),digest(data[64*i:64*(i+1)])}}
 for _,n:=range []int{256,4096,65536}{
  s:=append([]key{},all[:n]...)
  s[n-1]=s[3]
  sort.Slice(s,func(i,j int)bool{return less(s[i],s[j])})
  for _,q:=range []int{n/32,2*n}{
   probes:=make([]key,q)
   for i:=range probes{
    k:=s[(i*3527+19)%n]
    if i%8==1{k.tier=(k.tier+1)%3}
    if i%8==3{
     id:=digest(data[n*64+i%(n*64):n*64+i%(n*64)+32])
     k.id=k.id[:3]+id[3:] // same tier and prefix, different full ID
    }
    probes[i]=k
   }
   for arm:=1;arm<=3;arm++{
    a,z:=build(s,0),build(s,arm)
    for j,k:=range append(s,probes...){if a(k)!=z(k){panic(fmt.Sprint(n," ",arm," ",j))}}
   }
   reps:=max(12,32768/n)
   for rep:=range 7{
    for step:=range 4{
     arm:=(rep+step)%4
     runtime.GC()
     var a,z runtime.MemStats;runtime.ReadMemStats(&a)
     t:=cpu();ans:=0
     for j:=0;j<reps;j++{f:=build(s,arm);for _,k:=range probes{ans+=f(k)}}
     dt:=cpu()-t;runtime.ReadMemStats(&z);sink=ans
     fmt.Printf("LR807 n=%d q=%d pair=%d arm=%s cpu=%d alloc=%d exact=%d\n",n,q,rep,strings.Split("map,binary,fence8,fence12",",")[arm],dt,z.TotalAlloc-a.TotalAlloc,ans)
    }
   }
  }
 }
}
