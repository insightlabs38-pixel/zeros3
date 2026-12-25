package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

func stockOwn1515(x *rsIndex) []byte {
 alone:=map[uint64]bool{}
 for i:=0;i<len(x.hs); {
  j:=i+1
  for j<len(x.hs)&&x.hs[j]==x.hs[i] {j++}
  if x.nodes[i]==x.nodes[j-1] {alone[x.hs[i]]=true}
  i=j
 }
 out:=make([]byte,0,len(x.hs))
 for _,fs:=range x.feats {for _,f:=range fs {out=append(out,byte(btoi(alone[f.h])))}}
 return out
}
func postingOwn1515(x *rsIndex) []byte {
 out:=make([]byte,0,len(x.hs))
 for _,fs:=range x.feats {for _,f:=range fs {ns:=x.postings(f.h);out=append(out,byte(btoi(len(ns)>0&&ns[0]==ns[len(ns)-1])))}}
 return out
}
func TestBacklogPackHeldOwn1515(t *testing.T) {
 p:=rsDefaultParams()
 root:=os.Getenv("ZS1515_GOROOT")
 paths:=[]string{"/tmp/zs-base195/zeros3.go",filepath.Join(root,"bin/go"),filepath.Join(root,"bin/gofmt"),"/usr/bin/python3","/usr/bin/git","/usr/bin/bash","/usr/bin/ld"}
 for _,dir:=range []string{"src/bytes","src/io","src/encoding/json","src/net/http","src/database/sql","src/crypto/sha256"} {
  es,err:=os.ReadDir(filepath.Join(root,dir));if err!=nil {t.Fatal(err)}
  for _,e:=range es {if filepath.Ext(e.Name())==".go"&&!e.IsDir(){paths=append(paths,filepath.Join(root,dir,e.Name()))}}
 }
 var small,large [][]rsFeat;var sl,ll []uint8
 for _,n:=range paths {
  b,e:=os.ReadFile(n);if e!=nil {t.Fatal(e)};f,l:=p.features(b)
  if len(f)==0{continue}
  if len(b)<=512<<10 {small=append(small,f);sl=append(sl,l)}else{large=append(large,f);ll=append(ll,l)}
  t.Logf("input=%s bytes=%d features=%d sha=%x",filepath.Base(n),len(b),len(f),sha256.Sum256(b))
 }
 for name, data:=range map[string]struct{fs [][]rsFeat;lv []uint8}{"small":{small,sl},"large":{large,ll},"mixed":{append(slices.Clone(small),large...),append(slices.Clone(sl),ll...)}} {
  x:=newRSIndex(p,data.fs,data.lv);want:=stockOwn1515(x);if !slices.Equal(want,postingOwn1515(x)){t.Fatal("mismatch")}
  n:=0;for _,v:=range want{n+=int(v)}
  for rep:=0;rep<4;rep++ {
   names:=[]string{"stock","posting"};if rep&1!=0{slices.Reverse(names)}
   for _,which:=range names{
    fn:=stockOwn1515;if which=="posting"{fn=postingOwn1515}
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
    var got []byte;for j:=0;j<4;j++{got=fn(x)}
    dt:=time.Since(start);runtime.ReadMemStats(&b)
    if !slices.Equal(want,got){t.Fatal("mismatch")}
    t.Logf("own1515 cohort=%s nodes=%d postings=%d alone=%d rep=%d arm=%s ns=%d alloc=%d sha=%s",name,len(data.fs),len(x.hs),n,rep,which,dt.Nanoseconds()/4,(b.TotalAlloc-a.TotalAlloc)/4,fmt.Sprintf("%x",sha256.Sum256(got)))
   }
  }
 }
}
