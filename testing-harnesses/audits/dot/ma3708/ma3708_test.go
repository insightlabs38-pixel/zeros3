package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
"slices"
	"testing"
	"time"
)

func TestMA3708ZipScratch(t *testing.T) {
	defer func(){ma3692Tiny=false}()
	for _,family:=range []string{"pydantic-core","sqlglot"}{
		t.Run(family,func(t *testing.T){
			var data []byte
			if family=="many-native"{
				data=b8Zip(t,b8Tree(21,37))
			}else{
				var e error
				data,e=os.ReadFile(filepath.Join("..","..","lr934","fixtures",family+".whl"))
				mustOK(t,e)
			}
			l:=newAuthLab(t)
			_,c,_,done:=f34ZipCall(t,l,"zip",data);defer done()
			ss,e:=zipParse(c);mustOK(t,e)
			small,large:=0,0
			for _,s:=range ss{if s.kind==zipSegDeflate{if s.plainLen<=124<<10{small++}else{large++}}}
			t.Logf("MA3708 fixture family=%s small=%d large=%d compressed=%d",family,small,large,len(data))
			if small==0{t.Fatal("expected small stored structural ZIP streams")}
			shapes:=[][2]int64{{0,int64(len(data))},{100,int64(len(data))/3}}
			rounds:=5
			if os.Getenv("MA3708_RACE")=="1"{rounds=1}
			for si,q:=range shapes{
				for r:=0;r<rounds;r++{
					seq:=[]int{0,1,2}
					if r%2!=0{seq=[]int{2,1,0}}
					for _,arm:=range seq{
						ma3692Tiny=arm==1
						var out bytes.Buffer;out.Grow(int(q[1]))
						runtime.GC()
						var a,b runtime.MemStats;runtime.ReadMemStats(&a)
						before,clear0:=ma3692Used.Load(),ma3708ClearElided.Load()
						start:=time.Now()
						mustOK(t,zipReadRange(c,q[0],q[1],&out))
						ns:=time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						if !bytes.Equal(out.Bytes(),data[q[0]:q[0]+q[1]]){t.Fatal("ZIP stream changed")}
						t.Logf("MA3708 price family=%s shape=%d r=%d arm=%d ns=%d bytes=%d allocs=%d tiny=%d avoidedClear=%d",family,si,r,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ma3692Used.Load()-before,ma3708ClearElided.Load()-clear0)
					}
				}
			}
			t.Log("MA3708 exact: source compressed bytes matched each whole and interior range")
		})
	}
}

func TestMA3708Integrity(t *testing.T) {
	defer func(){ma3692Tiny=false}()
	ma3692Tiny=true
	TestDF107ZipSeekIntegrity(t)
	TestDF107ZipDeclaredSizeHint(t)
	for i:=int64(0);i<16;i++{
		p:=genRandomBytes(i+3692,1024+int(i))
		prof:=&repIRProfiles[0]
		ma3692Tiny=false
		a:=repIRnewWindowMode(p,0,len(p),prof,false)
		ma3692Tiny=true
		b:=repIRnewWindowMode(p,0,len(p),prof,false)
		if !b.tinyHead{t.Fatal("simple profile did not exercise the tiny pool")}
		for j:=0;j<len(p);j+=7{
			x,l,ok:=a.search(j,min(258,len(p)-j))
			y,m,ok2:=b.search(j,min(258,len(p)-j))
			if !slices.Equal(x,y)||l!=m||ok!=ok2{t.Fatal("pool reuse changed candidate chain")}
		}
		a.release();b.release()
	}
	t.Log("MA3708 exact: original ZIP rejection, declared length and tiny pool isolation")
}
