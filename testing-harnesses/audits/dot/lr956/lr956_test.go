package main

import (
 "cmp"
 "fmt"
 "maps"
 "slices"
 "testing"
)

func TestLR956NativeProjectionCosts(t *testing.T){
 profiles:=[]int{512,8192,65536}
 if testRace{profiles=[]int{512,4096}}
 for _,n:=range profiles{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   keys:=make([]string,n);v:=make(map[string][32]byte,n)
   for i:=range keys{keys[i]=fmt.Sprintf("subdir/%04d/object-%08d.data",i/128,i);v[keys[i]]=sha256Sum([]byte(keys[i]))}
   ordered:=slices.Clone(keys)
   slices.SortFunc(ordered,func(a,b string)int{
    return cmp.Or(cmp.Compare(projectionLeafNumber([32]byte{},a),projectionLeafNumber([32]byte{},b)),cmp.Compare(a,b))
   })
   stock:=fb16ProjectionMap(t,v)
   for _,count:=range []int{0,1,16,128,1024}{
    if count>n/2 {continue}
    for _,p:=range []struct{shape string; keys []string}{{"lexical",keys},{"leaf-cluster",ordered}}{
      vv:=maps.Clone(v)
      leaves:=map[int]bool{}
      for _,k:=range p.keys[:count]{vv[k]=sha256Sum([]byte("new/"+k));leaves[projectionLeafNumber([32]byte{},k)]=true}
      target:=stock
      if count!=0 {target=fb16ProjectionMap(t,vv)}
      d,dWire:=fb16ProjectionPeer(stock,projectionScope{bucket:"to",prefix:"root"},nil)
      s,sWire:=fb16ProjectionPeer(target,projectionScope{bucket:"from",prefix:"prefix"},nil)
      var destDiscovery, sourceDiscovery int64
      track:=func(p *projectionPeer,w *fb16ProjectionWire, own *int64){
        orig:=p.exchange
        p.exchange=func(op byte, token [16]byte,data []byte)([]byte,error){
           before:=w.bytes
           out,e:=orig(op,token,data)
           if op==projectionBranchesRequest||op==projectionHintsRequest{*own+=w.bytes-before}
           return out,e
        }
      }
      track(&d,dWire,&destDiscovery);track(&s,sWire,&sourceDiscovery)
      plan,e:=projectionCompare(&d,&s,false);mustOK(t,e)
      fb16CheckProjectionPlan(t,plan,fb16ExactDiff(v,vv))
      if len(plan.edits)!=count{t.Fatal("unexpected exact edit count")}
      discovery:=destDiscovery+sourceDiscovery
      if count==0&&(plan.rounds!=1||discovery!=0){t.Fatal("cached equal roots should bypass discovery")}
      // Pricing reference only, not a protocol or a proven decoder threshold.
      // A modified entity contributes remove+insert fingerprints.
      syntheticSketchBytes:=2*((3*(2*count)+1)/2)*44
      t.Logf("LR956 price rows=%d updated=%d shape=%s touchedleaves=%d rounds=%d actualdiscovery=%d fullapp=%d hypotheticalsketch=%d coldmembership=%d",n,count,p.shape,len(leaves),plan.rounds,discovery,dWire.bytes+sWire.bytes,syntheticSketchBytes,2*n)
    }
   }
   t.Logf("LR956 exact: %d native projection rows and independent diff",n)
  })
 }
}
