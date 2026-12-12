package main

import(
 "slices"
 "testing"
)

func TestMA2127SealVerificationOrder(t *testing.T) {
 sizes:=[]int64{2090,1435100,1392900,2000,64<<10}
 var chain []*sealSegRef
 for i,z:=range sizes {chain=append(chain,&sealSegRef{meta:sealSegMeta{Start:int64(i),Size:z}})}
 saved:=slices.Clone(chain)
 var order []int64
 for s:=range sealVerifyWork(chain) {order=append(order,s.meta.Start)}
 if want:=[]int64{1,2,4,0,3};!slices.Equal(order,want){t.Fatal("bucket order or FIFO tie changed",order,want)}
 if !slices.Equal(chain,saved){t.Fatal("logical journal chain changed")}
 if sealVerifySizeClass(33)!=0||sealVerifySizeClass(1<<40)!=20 {t.Fatal("scratch bound changed")}
}
