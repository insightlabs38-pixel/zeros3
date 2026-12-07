#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("LR278","LR279").replace('"runtime"','"runtime"\n"sort"')
s=s.replace("var offsets [64]int64","var offsets [128]int64").replace("[]int{1, 4, 16, 64}","[]int{16, 32, 48, 64, 96, 128}")
s=s.replace('[]string{"windows", "whole", "alias"}','[]string{"windows", "cover", "whole", "union", "alias"}').replace('[]string{"alias", "whole", "windows"}','[]string{"alias", "union", "whole", "cover", "windows"}')
p=s.index("var all []byte");q=s.index("wall, cpu :=",p)
s=s[:p]+'''var all []byte
var parts []lr279Interval
switch mode {
case "whole":
 all,e=seekRead(t,l.s,root,0,int64(len(input)));mustOK(t,e)
 if len(all)!=len(input){t.Fatal("whole replay length differs")}
case "cover","union":
 parts=lr279Intervals(offsets[:n],span,mode=="cover")
 for i:=range parts{
  p:=&parts[i]
  p.buf,e=seekRead(t,l.s,root,p.lo,p.hi-p.lo);mustOK(t,e)
  if int64(len(p.buf))!=p.hi-p.lo{t.Fatal("interval replay length differs")}
 }
}
for _,off:=range offsets[:n]{
 var got []byte
 switch mode{
 case "whole":
  got=all[off:off+span]
 case "cover","union":
  i:=sort.Search(len(parts),func(i int)bool{return parts[i].hi>off})
  if i==len(parts)||off<parts[i].lo||off+span>parts[i].hi{t.Fatal("interval does not cover original")}
  p:=&parts[i]
  got=p.buf[off-p.lo:off-p.lo+span]
 default:
  got,e=seekRead(t,l.s,root,off,span);mustOK(t,e)
 }
 if !bytes.Equal(got,input[off:off+span]){t.Fatal("exact range bytes differ")}
}
'''+s[q:]
p=s.index('t.Logf("LR279 file=%s shape=')
q=s.index("\n",p)
s=s[:p]+'''declared:=int64(n)*span
requests:=n
if mode=="whole"{declared=int64(len(input));requests=1}
if mode=="cover"||mode=="union"{
 declared=0;requests=len(parts)
 for _,p:=range parts{declared+=p.hi-p.lo}
}
t.Logf("LR279 file=%s shape=%s n=%d round=%d mode=%s cpuNS=%d wallNS=%d allocB=%d allocs=%d exact=%d reconstructedLogical=%d calls=%d",filepath.Base(path),shape,n,r,mode,cpu.Nanoseconds(),wall.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,n,declared,requests)'''+s[q:]
s+='''
type lr279Interval struct {lo,hi int64; buf []byte}
func lr279Intervals(off []int64,n int64,cover bool)[]lr279Interval{
 if cover{
  lo,hi:=off[0],off[0]
  for _,v:=range off[1:]{lo=min(lo,v);hi=max(hi,v)}
  return []lr279Interval{{lo:lo,hi:hi+n}}
 }
 ord:=append([]int64(nil),off...)
 sort.Slice(ord,func(i,j int)bool{return ord[i]<ord[j]})
 parts:=[]lr279Interval{{lo:ord[0],hi:ord[0]+n}}
 for _,x:=range ord[1:]{
  end:=&parts[len(parts)-1]
  if x<=end.hi{end.hi=max(end.hi,x+n)}else{parts=append(parts,lr279Interval{lo:x,hi:x+n})}
 }
 return parts
}
'''
Path(sys.argv[2]).write_text(s)
