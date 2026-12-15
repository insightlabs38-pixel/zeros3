package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3682Directory(t *testing.T){
	defer func(){ma3682Mode=0}()
	for _,family:=range []string{"pydantic-core","sqlglot"}{
		t.Run(family,func(t *testing.T){
			data,e:=os.ReadFile(filepath.Join("..","..","lr934","fixtures",family+".whl"));mustOK(t,e)
			l:=newAuthLab(t);_,c,_,done:=f34ZipCall(t,l,"wheel",data);defer done()
			ma3682Mode=0
			want,e:=zipParse(c);mustOK(t,e)
			n:=0
			for _,s:=range want{
				if s.kind!=zipSegDeflate{continue}
				for _,p:=range [][]byte{s.skel,s.skel[:len(s.skel)-1],append(bytes.Clone(s.skel),0)}{
					og,e:=repIRParseSkeleton(p,int(max(s.plainLen,1)))
					var slim ma3682Summary
					_,ne:=ma3682ReadSkeleton(p,int(max(s.plainLen,1)),&slim)
					if e!=nil{if ne==nil||ne.Error()!=e.Error(){t.Fatal("error diagnostics differ")}}else{
						sum:=0
						for _,u:=range og.Units{sum+=u.PlainLen}
						if slim!=(ma3682Summary{og.StreamLen,len(og.Units),sum}){t.Fatal("summary differs")}
					}
					n++
				}
			}
			if n==0{t.Fatal("not an archive with represented DEFLATE entries")}
			rounds:=5
			if os.Getenv("MA3682_RACE")=="1"{rounds=1}
			for _,warm:=range []bool{false,true}{
				for r:=0;r<rounds;r++{
					arms:=[]int{0,1,2,3,4}
					if r%2!=0{arms=[]int{4,3,2,1,0}}
					for _,m:=range arms{
						ma3682Mode=m%4
						eEnv:=*c.env
						if !warm{eEnv.Cache=nil}
						cc:=*c;cc.env=&eEnv
						runtime.GC()
						var a,z runtime.MemStats;runtime.ReadMemStats(&a)
						start:=time.Now()
						var got []zipSeg
						for range 12{
							got,e=zipParse(&cc);mustOK(t,e)
						}
						ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
						if !reflect.DeepEqual(got,want){t.Fatal("ZIP directory or exact unit spans changed")}
						t.Logf("MA3682 price family=%s warm=%t r=%d arm=%d segments=%d ns=%d bytes=%d allocs=%d",family,warm,r,m,len(want),ns,z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
					}
				}
			}
			for m:=0;m<4;m++{
				ma3682Mode=m
				cold:=*c.env;cold.Cache=nil;cc:=*c;cc.env=&cold
				for _,pos:=range []int64{0,31,int64(len(data))/2,int64(len(data))-1010}{
					f34Range(t,&cc,data,pos,min(4096,int64(len(data))-pos))
				}
			}
			t.Logf("MA3682 exact: %s has %d direct summary comparisons and byte-identical cold ranges",family,n)
		})
	}
}
