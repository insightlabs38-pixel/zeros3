package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3666PointPricing(t *testing.T) {
	defer func(){ma3666UseProjection=false}()
	for _,width:=range []int{1,8,64,512,2048}{
		t.Run(fmt.Sprint(width),func(t *testing.T){
			s,_:=df48Store(t)
			for i:=0;i<=width;i++{
				_,e:=s.PutObject("b","old/path",b4Body(20001+i,100+i%80),"application/octet-stream",nil)
				mustOK(t,e)
			}
			mustOK(t,s.nsConsolidate(true))
			ck:=nsKey("b","old/path")
			if p,ok,e:=s.ns.hist.get(ck);e!=nil||!ok||len(p)<1{t.Fatal("not actual stored row",e)}
			for _,layer:=range []string{"persisted","overlay"}{
				if layer=="overlay"{
					_,e:=s.PutObject("b","old/path",[]byte("new current"),"text/plain",nil);mustOK(t,e)
				}
				_,hasOverlay:=s.ns.histMut.find(ck)
				if hasOverlay!=(layer=="overlay"){t.Fatal("wrong fixture layer")}
				hist,_,e:=s.ListVersions("b","old/path");mustOK(t,e)
				vs:=[]*historyVersionEntry{hist[0],hist[len(hist)/2],hist[len(hist)-1],nil}
				rounds:=5
				if os.Getenv("MA3666_RACE")=="1"{rounds=1}
				for r:=0;r<rounds;r++{
					arms:=[]int{0,1,2}
					if r%2==1{arms=[]int{2,1,0}}
					for _,m:=range arms {
						ma3666UseProjection=m==1
						runtime.GC()
						var a,z runtime.MemStats;runtime.ReadMemStats(&a)
						start:=time.Now()
						for range 40{
							for _,want:=range vs{
								id:="definitely missing"
								if want!=nil{id=want.versionID}
								got,e:=s.findHistoryVersion("b","old/path",id)
								if want==nil{
									if !errors.Is(e,errNoSuchVersion)||got!=nil{t.Fatal("missing result mismatch",e)}
								}else if e!=nil||!reflect.DeepEqual(got,want){t.Fatal("chosen result mismatch",e)}
							}
						}
						ns:=time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&z)
						t.Logf("MA3666 price width=%d layer=%s r=%d mode=%d ns=%d bytes=%d allocs=%d",width,layer,r,m,ns/160,(z.TotalAlloc-a.TotalAlloc)/160,(z.Mallocs-a.Mallocs)/160)
					}
				}
			}
		})
	}
	t.Log("MA3666 exact: every actual persisted and mutable lookup matched first/middle/last and miss oracles")
}
