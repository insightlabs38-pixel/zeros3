package main
import(
 "fmt"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA1752WholeAuthorityMarkPortfolio(t *testing.T) {
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 defer func(){agWanted,agTargetBytes=old,oldT;ma1738BinaryPieces=false;ma1747Inventory=0}()
 for _,mixed:=range []bool{false,true}{
  t.Run(fmt.Sprint(mixed),func(t *testing.T){
   agWanted,agTargetBytes=!mixed,64<<10
   l:=newAuthLab(t);defer l.close()
   s:=l.s
   for i:=range 480 {
    if mixed && i==160{agWanted=true}
    name:=fmt.Sprintf("versioned/k-%04d",i)
    l.put(name,b5Text(uint64(2000+i),12<<10+int((i%5)*4096)))
    if i%4==0{continue} // healthy CDC-only roots and absent authority probes
    _,m,e:=s.HeadObject("b",name);mustOK(t,e)
    d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:name}))
   }
   ma1738BinaryPieces=false
   ma1747Inventory=0
   want,e:=s.reachabilityScanOpts(reachOpts{dependencies:true});mustOK(t,e)
   if !want.OK()||want.AuthPins<350||want.AuthFiles<350{t.Fatalf("expected healthy substantial authority graph; got %d pins",want.AuthPins)}
   same:=func(a,b *digestTable)bool{
    if a==nil||b==nil{return a==b}
    if a.len()!=b.len(){return false}
    for i,k:=range a.keys{j:=b.find(k);if j<0||a.lens[i]!=b.lens[j]{return false}}
    return true
   }
   for pair:=range 9{for step:=range 4{
    arm:=(pair+step)%4
    ma1738BinaryPieces=arm&1!=0
    ma1747Inventory=0;if arm&2!=0{ma1747Inventory=2}
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now()
    got,e:=s.reachabilityScanOpts(reachOpts{dependencies:true})
    ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b);mustOK(t,e)
    if !same(want.tbl,got.tbl)||!same(want.manTbl,got.manTbl)||!same(want.directChunks,got.directChunks){t.Fatal("digest sets differ")}
    x,y:=want,got
    x.tbl,x.manTbl,x.directChunks,y.tbl,y.manTbl,y.directChunks=nil,nil,nil,nil,nil,nil
    if !reflect.DeepEqual(x,y){t.Fatal("native report differs")}
    t.Logf("MA1752 row mixed=%v pair=%d arm=%d ns=%d alloc=%d allocations=%d authority=%d checked_chunks=%d",mixed,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,got.AuthPins,got.ChunksChecked)
   }}
   l.exact("healthy mixed store")
  })
 }
}
