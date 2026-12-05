package main

import (
	"math/rand"
	"slices"
	"testing"
)

func TestLR35PeriodGate(t *testing.T) {
	r:=rand.New(rand.NewSource(3953))
	cases:=0
	for _,period:= range []int{1,2,3,7,31,63,64,65,71,127,128,129} {
		pattern:=make([]byte,period);r.Read(pattern)
		for _,size:=range []int{4095,4096,4097,131119} {
			b:=make([]byte,size)
			for j:=range b {b[j]=pattern[j%period]}
			for _,changed:=range []bool{false,true} {
				b[len(b)-1]=pattern[(len(b)-1)%period]
				if changed {b[len(b)-1]^=1}
				eligible:= !changed&&period<=128&&size>=4096
				if got:=dwDcoreAnchorPeriod(b);(got!=0)!=eligible {
					t.Fatalf("period=%d size=%d changed=%t detected=%d",period,size,changed,got)
				}
				for _,window:=range []int{4,16,64} {
					// A dissimilar first base changes occupancy before the
					// periodic base. Small probe/anchor limits force collisions.
					p:=dwDcoreDefaultParams()
					p.Window,p.MinSampleBits,p.MaxProbe,p.MaxAnchors,p.Slots=window,window%7,2,8192,1
					q:=make([]byte,2591);r.Read(q)
					x,e:=dwDcoreBuildIndex([][]byte{q,b},p)
					if e!=nil {t.Fatal(e)}
					table,a,d:=lr35Oracle(x)
					if !slices.Equal(table,lr35Words(x))||x.Anchors!=a||x.Dropped!=d {
						t.Fatalf("period=%d size=%d changed=%t w=%d counts %d/%d %d/%d",period,size,changed,window,x.Anchors,a,x.Dropped,d)
					}
					cases++
				}
			}
		}
	}
	t.Logf("LR35PERIOD period/gate/oracle cases=%d",cases)
}
