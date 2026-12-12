package main
import(
 "bytes"
 "crypto/sha256"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)
type lr671Member struct{
 release int
 name string
 data []byte
 sha [32]byte
 sig map[uint64]bool
}
type lr671Base struct{
 m lr671Member
 score int
}
func TestLR671NewPathsHistoricalBeforeSameRelease(t *testing.T){
 root:=os.Getenv("LR631_CORPUS")
 for _,family:=range []string{"curl","nginx","zstd"}{
  paths,e:=filepath.Glob(filepath.Join(root,family+"-*.tar.gz"))
  if e!=nil||len(paths)!=4{t.Fatal("official four-release corpus required")}
  var rr [4]map[string][]byte
  var all []lr671Member
  for ix,p:=range paths{
   rr[ix]=lr651Tar(t,p)
   for name,b:=range rr[ix]{
    if len(b)<4096||len(b)>250000{continue}
    m:=lr671Member{release:ix,name:name,data:b,sha:sha256.Sum256(b),sig:map[uint64]bool{}}
    for _,x:=range authFeatures(b,16){m.sig[x]=true}
    all=append(all,m)
   }
  }
  var targets []lr671Member
  for _,m:=range all{
   if m.release==3&&rr[0][m.name]==nil&&rr[1][m.name]==nil&&rr[2][m.name]==nil{
    duplicate:=false
    for _,old:=range all{if old.release<3&&old.sha==m.sha{duplicate=true;break}}
    if !duplicate{targets=append(targets,m)}
   }
  }
  slices.SortFunc(targets,func(a,b lr671Member)int{
   if n:=len(a.data)-len(b.data);n!=0{return n};return strings.Compare(a.name,b.name)
  })
  n:=min(len(targets),20)
  t.Logf("LR671 panel %s available=%d selected=%d",family,len(targets),n)
  for j:=range n{
   target:=targets[j*(len(targets)-1)/max(1,n-1)]
   var candidates []lr671Base
   for _,m:=range all{
    if m.sha==target.sha{continue}
    n:=0
    for f:=range target.sig{if m.sig[f]{n+=2}}
    if n==0{continue}
    if m.name==target.name{n++}
    candidates=append(candidates,lr671Base{m,n})
   }
   slices.SortFunc(candidates,func(a,b lr671Base)int{
    if a.score!=b.score{return b.score-a.score}
    if c:=bytes.Compare(a.m.sha[:],b.m.sha[:]);c!=0{return c}
    return a.m.release-b.m.release
   })
   uniq:=map[[32]byte]bool{}
   var ranked []lr671Base
   for _,c:=range candidates{if !uniq[c.m.sha]{ranked=append(ranked,c);uniq[c.m.sha]=true}}
   if len(ranked)==0{t.Logf("LR671 no shortlist family=%s path=%q",family,target.name);continue}
   prop:=slices.Clone(ranked)
   slices.SortStableFunc(prop,func(a,b lr671Base)int{
    if (a.m.release<3)==(b.m.release<3){return 0}
    if a.m.release<3{return -1};return 1
   })
   seen:=map[[32]byte]int{}
   independent:=min(len(target.data),len(xdDeflate(target.data,6)))
   eval:=func(seq []lr671Base)(best, from, attempts int){
    best=independent
    from=-1
    for _,c:=range seq[:min(len(seq),4)]{
     attempts++
     size,ok:=seen[c.m.sha]
     if !ok{
      src:=[][]byte{c.m.data}
      ix,e:=dwDcoreBuildIndex(src,dwDcoreDefaultParams())
      if e!=nil{t.Fatal(e)}
      o:=xdEncOpts{span:16<<10,program:12<<10,coding:true,resid:true,demote:true}
      b,refs,e:=xdEncodeOpsPol(df16Srcs(src),xdFromDw(ix.MatchLocal(target.data,32)),target.data,target.sha,o)
      if e!=nil{t.Fatal(e)}
      if len(refs)>1||len(refs)==1&&refs[0].SHA!=c.m.sha{t.Fatal("unexpected base")}
      restored,e:=df16EngineDecode(b,src[:len(refs)])
      if e!=nil||!bytes.Equal(restored,target.data){t.Fatal("exact restore",e)}
      size=len(b)
      seen[c.m.sha]=size
     }
     if size<best{best,from=size,c.m.release}
    }
    return
   }
   a,b,ac:=eval(ranked);c,d,cc:=eval(prop)
   t.Logf("LR671 row family=%s path=%q bytes=%d independent=%d baseline=%d base_release=%d hist_first=%d hist_base_release=%d num_baseline=%d num_hist=%d",family,target.name,len(target.data),independent,a,b,c,d,ac,cc)
  }
 }
}
