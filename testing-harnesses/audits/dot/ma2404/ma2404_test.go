package main

import (
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "slices"
 "testing"
)

func TestMA2404ExactSnapshotLayout(t *testing.T){
 seed:=[]int32{9,7,2,1,8,5,4,3}
 for _,k:=range []struct{part,want []int32}{
    {[]int32{1,5,7},[]int32{7,5,3}},
    {[]int32{0,1,2,3,4,5,6,7},seed},
    {[]int32{2,3,4,5},[]int32{2,1,8,5}},
    {[]int32{5},[]int32{5}},
    {nil,nil},
 }{
    e:=&rgEval{sel:slices.Clone(seed)}
    saved:=snapshotSel(e,k.part)
    if !slices.Equal(saved,k.want){t.Fatal("snapshot differed",k.part,saved,k.want)}
    for i:=range e.sel{e.sel[i]=-3}
    if !slices.Equal(saved,k.want){t.Fatal("snapshot aliases live choices",k.part)}
 }
}

func TestMA2404OptimizeRecordMatches(t *testing.T) {
 for _,n:=range []int{6,24}{t.Run(fmt.Sprint(n),func(t *testing.T){
    l:=newAuthLab(t)
    for i:=range n{
       key:=fmt.Sprintf("family-%02d/item",i)
       data:=genRandomBytes(int64(240100+i),112<<10)
       for v:=range 4{
          if v>0{data=b5Mutate(data,uint64(i*10+v),5)}
          l.put(key,data)
       }
    }
    pol:=defaultServeOptimizePolicy();pol.Workers=2
    rep:=l.optimize(pol)
    if rep.Applied==0||rep.Failed>0||rep.Partitions!=n{t.Fatalf("wrong planner coverage applied=%d partitions=%d",rep.Applied,rep.Partitions)}
    l.exact("clean local selection");l.verifyOK("clean local selection")
    h:=sha256.New()
    for _,record:=range df84Records(t,l.s){
       _,_ = h.Write(binary.AppendUvarint(nil,uint64(len(record))))
       _,_ = h.Write(record)
    }
    want:=map[int]string{6:"5a9dcbb7d9f7262ac74c305bdc920784a76b088290f7de7296d3ac33a360092e",24:"88f30738fc8aefc12d1308406c8098080da18af66670ddb1522c3b7d6c7bfa16"}[n]
    if got:=fmt.Sprintf("%x",h.Sum(nil));got!=want{t.Fatal("serialized authority fingerprint differs",got,want)}
    t.Logf("MA2404 histories=%d nodes=%d partitions=%d sha=%s",n,rep.Nodes,rep.Partitions,want)
 })}
}
