//go:build linux

package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)

type lr620File struct{
 n string
 b []byte
 sum [32]byte
 release int
}
func lr620Read(t *testing.T,file string,release int)[]lr620File{
 t.Helper()
 f,e:=os.Open(file);if e!=nil{t.Fatal(e)}; defer f.Close()
 gz,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer gz.Close()
 r:=tar.NewReader(gz)
 var all []lr620File
 for{
  h,e:=r.Next()
  if e==io.EOF{break}
  if e!=nil{t.Fatal(e)}
  _,name,ok:=strings.Cut(h.Name,"/")
  if !ok||h.Typeflag!=tar.TypeReg||h.Size<8<<10||h.Size>128<<10{continue}
  switch path.Ext(name){case ".c",".h": default:continue}
  if !strings.HasPrefix(name,"src/")&&!strings.HasPrefix(name,"lib/"){continue}
  b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("archive member read failed",name,e)}
  all=append(all,lr620File{name,b,sha256.Sum256(b),release})
 }
 slices.SortFunc(all,func(a,b lr620File)int{return strings.Compare(a.n,b.n)})
 return all
}
func lr620Verify(t *testing.T,want lr620File,patch []byte,base *lr620File)int{
 t.Helper()
 h,more,e:=xdParseHeader(patch)
 if e!=nil||more||h.sha!=want.sum||h.size!=int64(len(want.b)){t.Fatal("delta header mismatch",want.n,e)}
 got:=make([]byte,h.size)
 for i,f:=range h.frames{
  ops,e:=xdDecodeFrame(&h,i,patch[f.poff:f.poff+f.plen]);if e!=nil{t.Fatal(e)}
  for _,o:=range ops{
   if o.base<0{copy(got[o.tpos:o.tpos+o.n],o.lit)}else{
    if base==nil||h.bases[o.base].SHA!=base.sum{t.Fatal("unexpected delta dependency")}
    copy(got[o.tpos:o.tpos+o.n],base.b[o.off:o.off+o.n])
   }
  }
 }
 if !bytes.Equal(got,want.b){t.Fatal("reconstructed source bytes differ",want.n)}
 if len(h.bases)==0{return 0}
 return len(base.b)
}
func TestLR620HistoricalCandidateBudget(t *testing.T){
 root:=os.Getenv("LR620_CORPUS")
 if root==""{t.Fatal("release archives required")}
 archives:=map[string][]string{
  "nginx":{"nginx-1.24.0","nginx-1.26.3","nginx-1.28.0","nginx-1.28.3"},
  "curl":{"curl-8.14.1","curl-8.15.0","curl-8.16.0","curl-8.17.0"},
 }
 p:=rsDefaultParams()
 const budget=4
 for _,family:=range []string{"nginx","curl"}{
 t.Run(family,func(t *testing.T){
  var unique []lr620File
  seen:=map[[32]byte]bool{}
  previous:=map[string]lr620File{}
  changes:=map[int][]int32{}
  controls:=map[int][]int32{}
  for generation,name:=range archives[family]{
   rows:=lr620Read(t,filepath.Join(root,name+".tar.gz"),generation)
   if len(rows)<15{t.Fatal("too few eligible source files",name,len(rows))}
   for _,r:=range rows{
    prior,existed:=previous[r.n]
    if !seen[r.sum]{
     id:=int32(len(unique))
     seen[r.sum]=true
     unique=append(unique,r)
     if existed&&prior.sum!=r.sum{changes[generation]=append(changes[generation],id)}
     if !existed {controls[generation]=append(controls[generation],id)}
    }
    previous[r.n]=r
   }
  }
  feats:=make([][]rsFeat,len(unique));lvls:=make([]uint8,len(unique))
  history:=map[string][]int32{}
  for i,r:=range unique{feats[i],lvls[i]=p.features(r.b);history[r.n]=append(history[r.n],int32(i))}
  index:=newRSIndex(p,feats,lvls)
  give:=func(ids []int32,patch int32)[]int32{
   if patch<0||slices.Contains(ids,patch){return ids}
   ans:=slices.Clone(ids)
   if len(ans)<budget{return append(ans,patch)}
   ans[len(ans)-1]=patch
   return ans
  }
  for gen:=range 4{
   if gen<1{continue}
   type result struct{ bytes,baseBytes,winnerPrior,winnerSamePath,trials,changed int }
   for _,lane:=range []string{"updated","new-path"}{
    targets:=slices.Clone(changes[gen])
    if lane=="new-path"{targets=slices.Clone(controls[gen])}
    // Deterministic SHA rank, fixed cap, no selection by delta outcome.
    slices.SortFunc(targets,func(i,j int32)int{return bytes.Compare(unique[i].sum[:],unique[j].sum[:])})
    targets=targets[:min(len(targets),64)]
    if len(targets)==0{t.Logf("LR620 empty family=%s release=%d lane=%s",family,gen,lane);continue}
    var scores [3]result
    for _,v:=range targets{
     target:=unique[v]
     ok:=func(u int32)bool{return u!=v&&unique[u].release<=gen}
     ranked:=index.rank(v,int64(len(target.b)),ok,history[target.n],nil)
     var baseline []int32
     var priorAny,priorPath int32=-1,-1
     for _,c:=range ranked{
      if len(baseline)<budget{baseline=append(baseline,c.u)}
      b:=unique[c.u]
      if b.release<gen{
       if priorAny<0{priorAny=c.u}
       if b.n==target.n&&priorPath<0{priorPath=c.u}
      }
     }
     generationPreferred:=baseline
     if !slices.ContainsFunc(baseline,func(u int32)bool{return unique[u].release<gen}){generationPreferred=give(baseline,priorAny)}
     samePath:=give(baseline,priorPath)
     literal,_,e:=xdEncodeOps(nil,[]xdOp{{n:int64(len(target.b)),base:-1,lit:target.b}},target.b,64<<10)
     if e!=nil{t.Fatal(e)}
     lr620Verify(t,target,literal,nil)
     type trial struct{ bytes,baseBytes int }
     memo:=map[int32]trial{}
     for m,list:=range [3][]int32{baseline,generationPreferred,samePath}{
      best,baseLen,win:=len(literal),0,int32(-1)
      scores[m].trials+=len(list)
      if !slices.Equal(list,baseline){scores[m].changed++}
      for _,u:=range list{
       a,known:=memo[u]
       if !known{
        b:=unique[u]
        payload,_,e:=xdEncode([]xdSrc{{sha:b.sum,data:b.b}},target.b,64<<10)
        if e!=nil{t.Fatal(e)}
        a=trial{len(payload),lr620Verify(t,target,payload,&b)}
        memo[u]=a
       }
       if a.bytes<best{best,baseLen,win=a.bytes,a.baseBytes,u}
      }
      s:=&scores[m];s.bytes+=best;s.baseBytes+=baseLen
      if win>=0&&unique[win].release<gen&&baseLen>0{
       s.winnerPrior++
       if unique[win].n==target.n{s.winnerSamePath++}
      }
     }
    }
    t.Logf("LR620 rows family=%s release=%d lane=%s targets=%d unique=%d budget=%d",family,gen,lane,len(targets),len(unique),budget)
    for m,s:=range scores{t.Logf("LR620 mode family=%s release=%d lane=%s mode=%d envelope=%d base_if_full_read=%d prior=%d same_path=%d trials=%d changed=%d",family,gen,lane,m,s.bytes,s.baseBytes,s.winnerPrior,s.winnerSamePath,s.trials,s.changed)}
   }
  }
 })
 }
}
