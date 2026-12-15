package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3678ExactHeads(t *testing.T) {
	defer func(){ma3678SparseHead=false}()
	for _,b:=range []int64{0,1<<32-5000}{
		data:=genRandomBytes(3678,15<<10)
		v:=repZSblockView{buf:data,base:b,start:b,end:b+int64(len(data))}
		ma3678SparseHead=false
		a:=repZSnewMatchModelSpan(1<<20,16<<10)
		ma3678SparseHead=true
		z:=repZSnewMatchModelSpan(1<<20,16<<10)
		if z.sparse==nil{t.Fatal("sparse route absent")}
		for p:=int64(32);p<15000;p+=117{
			a.advance(&v,b+p);z.advance(&v,b+p)
			get:=func(x *repZSmatchModel)[]int64{
				var v0 []int64
				x.walk(&v,b+p,func(p int64)bool{v0=append(v0,p);return false})
				return v0
			}
			if !reflect.DeepEqual(get(a),get(z)){t.Fatal("rank sequence changed")}
		}
		for h,value:=range a.head{got:=uint32(0);if z.sparse!=nil{got=z.ma3678Get(uint32(h))}else{got=z.head[h]};if got!=value{t.Fatal("stored position changed")}}
	}
	m:=&repZSmatchModel{sparse:make([]uint64,8),sparseBits:3,hbits:8}
	for i:=uint32(0);i<16;i++{
		if m.sparse!=nil{m.ma3678Put(i,18+i)}else{m.head[i]=18+i}
	}
	for i:=uint32(0);i<16;i++{if m.head[i]!=18+i{t.Fatal("promotion lost a positioned head")}}
	t.Log("MA3678 exact: fully matched hash state, walk ordering and overflow-to-dense")
}

func TestMA3678RangePricing(t *testing.T) {
	defer func(){ma3678SparseHead=false}()
	for _,family:=range []string{"text","binary"}{
		t.Run(family,func(t *testing.T){
			data,e:=os.ReadFile(filepath.Join("..","..","ma3674","fixtures",family+".zst"));mustOK(t,e)
			l:=newAuthLab(t)
			l.put("a.zst",data)
			root,_:=reachRoot(t,l,"a.zst")
			sk:=seekOf(t,l.s,root).(*zsSeek)
			if len(sk.segs)<10{t.Fatal("need genuine seekable frame geometry")}
			var where []int64
			for k:=4;k<len(sk.segs)&&len(where)<10;k+=max(1,len(sk.segs)/12){
				if sk.segs[k].block>=0{where=append(where,sk.segs[k].off)}
			}
			rounds:=4
			if os.Getenv("MA3678_RACE")=="1"{rounds=1}
			for r:=0;r<rounds;r++{
				arms:=[]int{0,1,2}
				if r%2==1{arms=[]int{2,1,0}}
				for _,m:=range arms{
					ma3678SparseHead=m==1
					before,promo:=ma3678Routed.Load(),ma3678Promoted.Load()
					runtime.GC()
					var a,z runtime.MemStats;runtime.ReadMemStats(&a)
					start:=time.Now()
					for _,off:=range where{
						l.s.purgeReadCaches();l.s.rep.rc.Store(nil)
						n:=min(4096,int64(len(data))-off)
						got,e:=seekRead(t,l.s,root,off,n);mustOK(t,e)
						if !bytes.Equal(got,data[off:off+n]){t.Fatal("compressed response bytes changed")}
					}
					ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
					t.Logf("MA3678 price family=%s r=%d arm=%d ranges=%d ns=%d bytes=%d actualRoutes=%d promotions=%d",family,r,m,len(where),ns,z.TotalAlloc-a.TotalAlloc,ma3678Routed.Load()-before,ma3678Promoted.Load()-promo)
				}
			}
			t.Logf("MA3678 exact: native compressed ranges over %s",fmt.Sprint(family))
		})
	}
}
