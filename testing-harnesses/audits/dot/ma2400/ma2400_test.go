package main

import (
 "fmt"
 "math/rand"
 "reflect"
 "slices"
 "testing"
)

func ma2400Graph(n int, family int, skew bool) *rgGraph {
 g:=&rgGraph{nodes:make([]*rgNode,n),cphys:make([]int64,n),csha:make([][32]byte,n)}
 rng:=rand.New(rand.NewSource(int64(n*31+family)))
 if n==0{return g}
 perm:=rng.Perm(n)
 for i:=range g.nodes {g.nodes[i]=&rgNode{}}
 for k,v:=range perm {
    // Mixed candidate edges and shared components. The first member of a
    // shuffled family need not be the component's minimum actual ordinal.
    group:=k/family
    groupStart:=group*family
    shared:=int32(group + n/2)
    if skew {shared=int32(v+n/2)%int32(n)}
    o:=&rgOpt{comps:[]int32{int32(group),shared}}
    if k>groupStart{o.bases=[]int32{int32(perm[k-1])}}
    if skew&&k>0&&k%17==0{o.comps=append(o.comps,0)}
    if n<=family*2{o.comps=o.comps[:1]}
    // For the many-singleton lane remove all accidental overlaps.
    if family==1{o.comps=[]int32{int32(v)}}
    g.nodes[v].opts=[]*rgOpt{o}
 }
 return g
}

// ma2400Reference constructs the explicit undirected graph for small
// controls, then enumerates actual reachable sets by BFS rather than DSU.
func ma2400Reference(g *rgGraph) [][]int32 {
 n:=len(g.nodes)
 adj:=make([][]int32,n)
 join:=func(a,b int32){adj[a]=append(adj[a],b);adj[b]=append(adj[b],a)}
 owner:=map[int32]int32{}
 for i,node:=range g.nodes {
    for _,o:=range node.opts {
       for _,v:=range o.bases {join(int32(i),v)}
       for _,c:=range o.comps {
           if v,ok:=owner[c];ok {join(int32(i),v)} else {owner[c]=int32(i)}
       }
    }
 }
 seen:=make([]bool,n)
 var parts [][]int32
 for i:=range seen {
    if seen[i]{continue}
    seen[i]=true
    q:=[]int32{int32(i)}
    for next:=0;next<len(q);next++ {
       for _,v:=range adj[q[next]] {
          if !seen[v]{seen[v]=true;q=append(q,v)}
       }
    }
    slices.Sort(q)
    parts=append(parts,q)
 }
 return parts
}

func TestMA2400PartitionExactOrder(t *testing.T){
 defer func(){ma2400PartitionMode=0}()
 for _,n:=range []int{0,1,128,8192}{
 for _,family:=range []int{1,8,128}{
 for _,skew:=range []bool{false,true}{
 for _,joint:=range []bool{false,true}{
   g:=ma2400Graph(n,family,skew);g.pol.JointPlacement=joint
   ma2400PartitionMode=0;g.partition()
   want:=g.parts;ids:=slices.Clone(g.partOf);layout:=slices.Clone(g.layoutOrder)
   if !joint&&n<=128&&!reflect.DeepEqual(want,ma2400Reference(g)){t.Fatal("stock partition differs from explicit BFS",n,family,skew)}
   for _,mode:=range []int{1,2}{
      ma2400PartitionMode=mode;g.partition()
      if !reflect.DeepEqual(want,g.parts)||!slices.Equal(ids,g.partOf)||!slices.Equal(layout,g.layoutOrder){t.Fatal("partition order changed",n,family,skew,joint,mode)}
      if mode==2&&!joint {
         for _,span:=range g.parts {if cap(span)!=len(span){t.Fatal("partition members can overwrite another partition")}}
      }
   }
 }}}}
}

func TestMA2400OptimizerControls(t *testing.T){
 defer func(){ma2400PartitionMode=0}()
 for _,mode:=range []int{1,2}{t.Run(fmt.Sprint(mode),func(t *testing.T){
    ma2400PartitionMode=mode
    TestDF3CompiledOptimizer(t)
 })}
}

func BenchmarkMA2400Partition(b *testing.B) {
 defer func(){ma2400PartitionMode=0}()
 for _,lane:=range []struct{name string; family int; skew bool}{
   {"independent",1,false},{"grouped",8,false},{"giant",65536,true},{"cross",64,true},
 }{for _,m:=range []int{0,1,2}{b.Run(fmt.Sprintf("%s/%d",lane.name,m),func(b *testing.B){
     g:=ma2400Graph(65536,lane.family,lane.skew);ma2400PartitionMode=m
     b.ReportAllocs();b.ResetTimer()
     for i:=0;i<b.N;i++{g.partition()}
     if len(g.parts)==0{b.Fatal("no partitions")};b.ReportMetric(float64(len(g.parts)),"parts")
 })}
 }
}
