package main
import (
 "fmt"
 "maps"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)
type ma2450Outcome struct{kind,detail string;skipped bool}
func ma2450Stock(dir string,m,f map[string]bool)([]string,[]ma2450Outcome){
 uuids:=slices.Sorted(maps.Keys(m))
 out:=make([]ma2450Outcome,len(uuids))
 var listed map[string]bool
 if ents,e:=os.ReadDir(dir);e==nil||os.IsNotExist(e){
  listed=make(map[string]bool,len(ents))
  for _,x:=range ents{if k,ok:=strings.CutSuffix(x.Name(),".root");ok{listed[k]=true}}
 }
 for i,u:=range uuids{
  if _,bad:=f[u];bad||(listed!=nil&&!listed[u]){out[i].skipped=true}
 }
 return uuids,out
}
func ma2450Select(dir string,m,f map[string]bool)([]string,[]ma2450Outcome){
 var uuids []string
 if ents,e:=os.ReadDir(dir);e==nil||os.IsNotExist(e){
  uuids=make([]string,0,min(len(ents),len(m)))
  for _,x:=range ents{
   k,ok:=strings.CutSuffix(x.Name(),".root");if !ok{continue}
   if _,ok:=m[k];!ok{continue}
   if _,bad:=f[k];bad{continue}
   uuids=append(uuids,k)
  }
  slices.Sort(uuids)
 }else{
  // Preserve fallback work and existing faults; the actual root reader
  // still validates each path and treats absent files as skips.
  uuids=make([]string,0,len(m))
  for k:=range m{if _,bad:=f[k];!bad{uuids=append(uuids,k)}}
  slices.Sort(uuids)
 }
 return uuids,make([]ma2450Outcome,len(uuids))
}
func ma2450Key(i int)string{return fmt.Sprintf("019abc00-0000-7000-8000-%012x",i)}
func ma2450Setup(t testing.TB,n,roots int)(string,map[string]bool,map[string]bool){
 p:=filepath.Join(t.TempDir(),"roots")
 m,f:=make(map[string]bool,n),make(map[string]bool,n/43)
 for i:=range n {k:=ma2450Key(i);m[k]=i%11!=0;if i%43==0{f[k]=false}}
 if roots<0{if e:=os.WriteFile(p,nil,0600);e!=nil{t.Fatal(e)};return p,m,f}
 if roots==0{return p,m,f}
 if e:=os.Mkdir(p,0700);e!=nil{t.Fatal(e)}
 for i:=range roots{
  idx:=i*3;if roots==n{idx=i}
  k:=ma2450Key(idx)
  if e:=os.WriteFile(filepath.Join(p,k+".root"),nil,0600);e!=nil{t.Fatal(e)}
 }
 if e:=os.WriteFile(filepath.Join(p,"discard.bak"),nil,0600);e!=nil{t.Fatal(e)}
 return p,m,f
}

func TestMA2450DeepRepresentationJobSelection(t *testing.T){
 for _,c:=range [][2]int{{0,0},{1024,0},{1024,1024},{1024,-1},{1024,64}}{
  d,m,f:=ma2450Setup(t,c[0],c[1])
  base,ob:=ma2450Stock(d,m,f)
  want:=make([]string,0,len(base))
  for i,o:=range ob{if !o.skipped{want=append(want,base[i])}}
  got,oc:=ma2450Select(d,m,f)
  if len(got)!=len(oc)||!slices.Equal(want,got){t.Fatal("selected exact job order differs",c,len(want),len(got))}
 }
}
var ma2450IDs []string
var ma2450Results []ma2450Outcome

func BenchmarkMA2450(b *testing.B){
 for _,lane:=range []struct{name string;n,p int}{{"absent",120000,0},{"few",120000,512},{"dense",16384,16384},{"mostly-unreferenced",2048,16384},{"fallback",16384,-1}}{
  d,m,f:=ma2450Setup(b,lane.n,lane.p)
  for _,mode:=range []string{"all","selected"}{
   b.Run(lane.name+"/"+mode,func(b *testing.B){
    fn:=ma2450Stock;if mode=="selected"{fn=ma2450Select}
    b.ReportAllocs()
    for b.Loop(){ma2450IDs,ma2450Results=fn(d,m,f)}
    ma2450IDs=nil;ma2450Results=nil
   })
  }
 }
}
