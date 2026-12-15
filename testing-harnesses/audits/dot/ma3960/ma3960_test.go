package main

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "runtime"
 "slices"
 "strings"
 "testing"
 "time"
)

var ma3960Mode=1

func TestMA3960SparseProjection(t *testing.T){
 defer func(){ma3960Mode=1}()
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
   ma3960Mode=0;a,e:=newProjectionTree(boundary,rows);mustOK(t,e)
   ma3960Mode=1;b,e:=newProjectionTree(boundary,rows);mustOK(t,e)
   if b.ma3960Sparse!=(n<=128){t.Fatal("sparse selection bound")}
   compare(a,b)
   for _,wide:=range []bool{false,true}{
    var edits []projectionEdit
    if n>0 {key:=rows[n/2].key;edits=append(edits,projectionEdit{key:key,remove:true})}
    edits=append(edits,projectionEdit{key:"addition/current",sum:sha256Sum([]byte("first"))})
    if wide{ for i:=range 256{key:=fmt.Sprintf("new/%05d",i);edits=append(edits,projectionEdit{key:key,sum:sha256Sum([]byte(key))})} }
    slices.SortFunc(edits,func(a,b projectionEdit)int{return strings.Compare(a.key,b.key)})
    x,cx,nx,e:=a.affected(edits);mustOK(t,e)
    y,cy,ny,e:=b.affected(edits);mustOK(t,e)
    old, sparseBefore:=b.root(),b.ma3960Sparse
    if !bytes.Equal(cx,cy)||nx!=ny||a.fold(x,false)!=b.fold(y,false)||b.root()!=old||b.ma3960Sparse!=sparseBefore{t.Fatal("same dry reconciliation did not result")}
    if a.fold(x,true)!=b.fold(y,true){t.Fatal("same commit did not result")}
    a.rows,b.rows=nx,ny
    compare(a,b)
    if wide&&b.ma3960Sparse{t.Fatal("tree grew above bound without dense promotion")}
   }
   niter:=7;if testRace{niter=1}
   for j:=range niter{
    for _,m:=range []int{j%2,1-j%2}{
     ma3960Mode=m
     var start,end runtime.MemStats
     runtime.ReadMemStats(&start);clock:=time.Now()
     x,e:=newProjectionTree(boundary,rows);ns:=time.Since(clock).Nanoseconds();runtime.ReadMemStats(&end)
     mustOK(t,e)
     if x==nil{t.Fatal("missing candidate")}
     t.Logf("MA3960 price rows=%d round=%d arm=%d ns=%d alloc=%d calls=%d",n,j,m,ns,end.TotalAlloc-start.TotalAlloc,end.Mallocs-start.Mallocs)
    }
   }
   t.Logf("MA3960 exact: %d roots, branch responses, dry+commit promotion",n)
  })
 }
}
