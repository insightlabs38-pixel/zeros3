package main

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "slices"
 "strings"
 "testing"
)

// Straight dense reference that predates representation selection.
func ma3970DenseReference(boundary [32]byte,rows []projectionRow)*projectionTree{
 t:=&projectionTree{boundary:boundary,leaves:map[int][]projectionRow{},rows:len(rows)}
 for _,r:=range rows{id:=projectionLeafNumber(boundary,r.key);t.leaves[id]=append(t.leaves[id],r)}
 for level:=range t.levels{t.levels[level]=make([][32]byte,1<<(4*level))}
 for id,entries:=range t.leaves{
  slices.SortFunc(entries,func(a,b projectionRow)int{return strings.Compare(a.key,b.key)})
  t.levels[namespaceProjectionDepth][id]=projectionLeaf(entries)
 }
 for level:=namespaceProjectionDepth-1;level>=0;level--{
  for i:=range t.levels[level]{
   x:=i*namespaceProjectionWidth
   t.levels[level][i]=projectionBranch(level,(*[namespaceProjectionWidth][32]byte)(t.levels[level+1][x:]))
  }
 }
 return t
}
func TestMA3970ProjectionParity(t *testing.T){
 boundary:=[32]byte{3,8,2}
 for _,n:=range []int{0,1,32,128,129,4096}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   rows:=make([]projectionRow,n)
   for i:=range rows{key:=fmt.Sprintf("object/%07d.extension",i);rows[i]=newProjectionRow(boundary,key,sha256Sum([]byte(key)))}
   compare:=func(a,b *projectionTree){
      if a.root()!=b.root(){t.Fatal("computed root differs")}
      for level:=range namespaceProjectionDepth{
       lim:=1<<(4*level)
       ids:=[]int{0}
       if lim>1 {ids=append(ids,lim-1)}
       if len(rows)>0{
        part:=projectionLeafNumber(boundary,rows[len(rows)/2].key)>>(4*(namespaceProjectionDepth-level))
        ids=append(ids,part);slices.Sort(ids);ids=slices.Compact(ids)
       }
       for _,w:=range []int{4,32}{
        p:=binary.AppendUvarint(nil,uint64(level))
        p=binary.AppendUvarint(p,uint64(w));p=projectionAppendIDs(p,ids)
        q,e:=projectionQuery(&projectionCacheEntry{tree:a},projectionBranchesRequest,p);mustOK(t,e)
        r,e:=projectionQuery(&projectionCacheEntry{tree:b},projectionBranchesRequest,p);mustOK(t,e)
        if !bytes.Equal(q,r){t.Fatal("branch wire differs")}
       }
      }
   }
   a:=ma3970DenseReference(boundary,rows)
   b,e:=newProjectionTree(boundary,rows);mustOK(t,e)
   if b.sparseHashes!=(n<=128){t.Fatal("sparse selection bound")}
   compare(a,b)
   for _,wide:=range []bool{false,true}{
    var edits []projectionEdit
    if n>0 {key:=rows[n/2].key;edits=append(edits,projectionEdit{key:key,remove:true})}
    edits=append(edits,projectionEdit{key:"addition/current",sum:sha256Sum([]byte("first"))})
    if wide{ for i:=range 256{key:=fmt.Sprintf("new/%05d",i);edits=append(edits,projectionEdit{key:key,sum:sha256Sum([]byte(key))})} }
    slices.SortFunc(edits,func(a,b projectionEdit)int{return strings.Compare(a.key,b.key)})
    x,cx,nx,e:=a.affected(edits);mustOK(t,e)
    y,cy,ny,e:=b.affected(edits);mustOK(t,e)
    old, sparseBefore:=b.root(),b.sparseHashes
    if !bytes.Equal(cx,cy)||nx!=ny||a.fold(x,false)!=b.fold(y,false)||b.root()!=old||b.sparseHashes!=sparseBefore{t.Fatal("same dry reconciliation did not result")}
    if a.fold(x,true)!=b.fold(y,true){t.Fatal("same commit did not result")}
    a.rows,b.rows=nx,ny
    compare(a,b)
    if wide&&b.sparseHashes{t.Fatal("tree grew above bound without dense promotion")}
   }
   t.Logf("MA3970 exact: %d roots, branch responses, dry+commit promotion",n)
  })
 }
}
