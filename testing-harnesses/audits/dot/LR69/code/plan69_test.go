package main

import (
	"maps"
	"testing"
)

func TestLR69PlanSamples(t *testing.T){
	for _, x:=range assets116(t){
		c:=x.context(t)
		n,e:=repCLtableSlotCount(x.f)
		if e!=nil{t.Fatal(e)}
		q,e:=repCLcompactTableSlots(x.f,x.buf,make([]repCLSlot,0,n))
		if e!=nil{t.Fatal(e)}
		// Blob stage kind and table semantics are checked against the same
		// exact physical signature descriptors used by the native reader.
		blobs:=repCLcompactBlobSlots(x.f,x.buf,c.Blobs,c.Marks,make([]repCLSlot,0,n))
		for _,il:=range []int{0,1}{
			a:=lr69PlanReference(c,q,blobs,il)
			b:=repCLPlanDirLife(c,q,blobs,il)
			if (a==nil)!=(b==nil){t.Fatal(x.name,il,"unexpected eligibility")}
			if a==nil{continue}
			if a.heap!=b.heap||a.pre!=b.pre||a.all!=b.all||!maps.Equal(a.row,b.row)||!maps.Equal(a.alias,b.alias){
				t.Fatal(x.name,il,"first-row descriptor plan differs from full scan")
			}
			t.Logf("sample-plan69 %s %d %d %d %d",x.name,il,len(q),len(b.row),len(b.alias))
		}
	}
}
