package main

import (
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)
type ma1952Marker struct{
 Graph [32]byte
 Domain [32]byte
 Entries map[string][32]byte
 Qualified int
}
func TestMA1952CrossExecutableCache(t *testing.T){
 mode,root:=os.Getenv("MA1952_ROLE"),os.Getenv("MA1952_ROOT")
 if mode==""{t.Skip("requires the pinned baseline and candidate executables")}
 if root==""||mode!="seed"&&mode!="upgrade"&&mode!="warm"{t.Fatal("invalid cross-executable fixture mode")}
 l:=&authLab{t:t,dir:filepath.Join(root,"store"),want:map[string][]byte{}}
 l.open()
 defer l.close()
 if mode=="seed"{
  if e:=l.s.CreateBucket("b");e!=nil{t.Fatal(e)}
  common:=b5Text(313,256<<10)
  for fam:=range 4{
   target:=append(b5Text(uint64(720+fam),48<<10),common...)
   for v:=range 4{
    l.put(fmt.Sprintf("family-%d",fam),target)
    target=b5Mutate(target,uint64(fam*111+v),9)
   }
  }
  l.reclaim()
 }
 pol:=OptimizePolicy{Discovery:"region",Profile:"archive",AuthPolicy:AuthPolicy{Order:"oldest",Candidates:2}}
 g:=df24Graph(t,l.s,pol)
 value:=ma1952Marker{Graph:df24Sig(g),Domain:g.pc.params['D'],Entries:map[string][32]byte{}}
 byKey:=map[string][]int32{}
 for i,node:=range g.nodes{if node.obj!=nil{key:=node.obj.bucket+"\x00"+node.obj.key;byKey[key]=append(byKey[key],int32(i))}}
 for i,node:=range g.nodes{
  if node.obj==nil||node.sk==nil{continue}
  q:=g.regionRank(int32(i),byKey)
  if len(q)>=2&&len(q[0].share)>128{value.Qualified++}
 }
 if value.Qualified==0{t.Fatal("fixture did not exercise shared region candidate lists")}
 dir:=filepath.Join(l.s.root,rgPlanCacheDir)
 es,e:=os.ReadDir(dir);if e!=nil{t.Fatal(e)}
 for _,ent:=range es{
  if len(ent.Name())!=65||ent.Name()[0]!='D'{continue}
  b,e:=os.ReadFile(filepath.Join(dir,ent.Name()));if e!=nil{t.Fatal(e)}
  value.Entries[ent.Name()]=sha256.Sum256(b)
 }
 if len(value.Entries)==0{t.Fatal("no shortlist cache entries")}
 t.Logf("MA1952 role=%s graph=%x domain=%x entries=%d applicable=%d hits=%d misses=%d",mode,value.Graph,value.Domain,len(value.Entries),value.Qualified,g.pc.st.ShortlistHits,g.pc.st.ShortlistMisses)
 baseline:=filepath.Join(root,"baseline.json")
 upgraded:=filepath.Join(root,"upgraded.json")
 decode:=func(p string)ma1952Marker{
  b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
  var out ma1952Marker
  if e=json.Unmarshal(b,&out);e!=nil{t.Fatal(e)}
  return out
 }
 encode:=func(p string){
  b,e:=json.Marshal(value);if e!=nil{t.Fatal(e)}
  if e=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}
 }
 switch mode{
 case "seed":encode(baseline)
 case "upgrade","warm":
  older:=decode(baseline)
  // Old entries may remain on disk while their domain is cold.
  for name:=range older.Entries{delete(value.Entries,name)}
  t.Logf("MA1952 new-domain role=%s entries=%d",mode,len(value.Entries))
  if older.Graph!=value.Graph||older.Qualified!=value.Qualified||older.Domain==value.Domain||len(value.Entries)==0{
   t.Fatal("upgrade should keep exact planning and use a separately stamped cache domain")
  }
  if mode=="upgrade"{
   if g.pc.st.ShortlistHits!=0||g.pc.st.ShortlistMisses==0{
    t.Fatalf("expected a one-time shortlist cache miss after producer change: %+v",g.pc.st)
   }
   encode(upgraded)
  }else{
   want:=decode(upgraded)
   if !reflect.DeepEqual(want,value)||g.pc.st.ShortlistHits==0||g.pc.st.ShortlistMisses!=0{
    t.Fatalf("new-domain warm reproducibility failed: keys %d expected %d graph %x expected %x %+v",len(value.Entries),len(want.Entries),value.Graph,want.Graph,g.pc.st)
   }
  }
 }
}
