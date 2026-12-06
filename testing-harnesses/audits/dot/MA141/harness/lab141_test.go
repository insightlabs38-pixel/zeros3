package main

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"slices"
	"testing"
)

func rows141(n int) []compactCandidate {
	in:=make([]compactCandidate,n)
	for i:=range in {
		binary.LittleEndian.PutUint64(in[i].sum[:],uint64(i))
		in[i].size=int64([]int{50,512,8<<10,64<<10,300<<10}[i%5])
		in[i].rank=uint32(i%8)
	}
	return in
}
func TestOwnership141(t *testing.T) {
	r:=rand.New(rand.NewSource(9520))
	for i:=0;i<6000;i++ {
		rows:=rows141(r.Intn(400))
		target,min:=int64(r.Intn(2<<20)-7),int64(r.Intn(3<<20)-4)
		for k:=range rows { if r.Intn(9)==0 {rows[k].size=int64(r.Intn(400)-5)} }
		base,tail:=planCopy(rows,target,min)
		got,rest:=planView(rows,target,min)
		if !reflect.DeepEqual(base,got) || !reflect.DeepEqual(tail,rest) {
			t.Fatal("planner ordering or boundaries changed",i,len(rows),target,min)
		}
		for _,v:=range got {if cap(v)!=len(v){t.Fatal("unclipped batch view")}}
		if cap(rest)!=len(rest){t.Fatal("unclipped tail view")}
		valid:=make([]bool,len(rows))
		marks:=&liveSet{marked:map[[32]byte]bool{}}
		for k:=range rows {
			valid[k]=r.Intn(100)<i%101
			if r.Intn(100)<(i*7)%101 {marks.marked[rows[k].sum]=true}
		}
		wantNeed:=needCopy(rows,valid)
		isolated:=slices.Clone(rows)
		if n:=needSmart(isolated,valid);!slices.Equal(n,wantNeed){t.Fatal("filter reordered or changed membership",i)}
		a,b:=splitCopy(rows,marks)
		x,y:=splitColdCarry(rows,marks)
		if !slices.Equal(a,x)||!slices.Equal(b,y){t.Fatal("bad partition",i)}
	}
	src:=rows141(8)
	b,_:=planView(src,160,0)
	saved:=src[1]
	_ = append(b[0],compactCandidate{})
	if src[1]!=saved || &b[0][0]!=&src[0]{t.Fatal("not a clipped original view")}
}
var sinkRows []compactCandidate
var sinkGroups [][]compactCandidate
func Benchmark141(b *testing.B) {
	for _,n:=range []int{4096,262144} {
		f:=rows141(n)
		for _,spec:=range []struct{key string;fn func([]compactCandidate,int64,int64)([][]compactCandidate,[]compactCandidate)}{
			{"copy",planCopy},{"view",planView},
		}{
			b.Run(fmt.Sprintf("Plan/%d/%s",n,spec.key),func(b *testing.B){
				b.ReportAllocs()
				for i:=0;i<b.N;i++ {sinkGroups,sinkRows=spec.fn(f,64<<20,4<<20)}
			})
		}
	}
	const n=262144
	original:=rows141(n)
	for _, pct:=range []int{0,5,50,80,100} {
		have:=make([]bool,n)
		for i:=range have {have[i] = (i%100)>=pct}
		for _,kind:=range []string{"copy","smart"} {
			b.Run(fmt.Sprintf("Filter/%d/%s",pct,kind),func(b *testing.B){
				b.ReportAllocs()
				work:=make([]compactCandidate,len(original))
				b.ResetTimer()
				for i:=0;i<b.N;i++ {
					copy(work,original) // equally charged; preserves original ordering across runs
					if kind=="copy" {sinkRows=needCopy(work,have)}else{sinkRows=needSmart(work,have)}
					runtime.KeepAlive(work)
				}
			})
		}
	}
	for _, pct:=range []int{0,1,50,100} {
		live:=&liveSet{marked:map[[32]byte]bool{}}
		for i,c:=range original{if i%100<pct {live.marked[c.sum]=true}}
		for _,kind:=range []string{"copy","smart"} {
			b.Run(fmt.Sprintf("Split/%d/%s",pct,kind),func(b *testing.B){
				b.ReportAllocs()
				for i:=0;i<b.N;i++ {
					var meta []compactCandidate
					if kind=="copy" {sinkRows,meta=splitCopy(original,live)}else{sinkRows,meta=splitColdCarry(original,live)}
					runtime.KeepAlive(meta)
				}
			})
		}
	}
}
