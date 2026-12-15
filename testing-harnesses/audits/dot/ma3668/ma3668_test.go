package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA3668ZipScratch(t *testing.T) {
	defer func(){ma3668Mode=0}()
	for _,family:=range []string{"pydantic-core","sqlglot","many-native"}{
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
			t.Logf("MA3668 fixture family=%s small=%d large=%d compressed=%d",family,small,large,len(data))
			if small==0{t.Fatal("expected small stored structural ZIP streams")}
			shapes:=[][2]int64{{0,int64(len(data))},{100,int64(len(data))/3}}
			rounds:=5
			if os.Getenv("MA3668_RACE")=="1"{rounds=1}
			for si,q:=range shapes{
				for r:=0;r<rounds;r++{
					seq:=[]int{0,1,2,3,4}
					if r%2!=0{seq=[]int{4,3,2,1,0}}
					for _,arm:=range seq{
						ma3668Mode=arm%4
						var out bytes.Buffer;out.Grow(int(q[1]))
						runtime.GC()
						var a,b runtime.MemStats;runtime.ReadMemStats(&a)
						start:=time.Now()
						mustOK(t,zipReadRange(c,q[0],q[1],&out))
						ns:=time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						if !bytes.Equal(out.Bytes(),data[q[0]:q[0]+q[1]]){t.Fatal("ZIP stream changed")}
						t.Logf("MA3668 price family=%s shape=%d r=%d arm=%d ns=%d bytes=%d allocs=%d",family,si,r,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
					}
				}
			}
			t.Log("MA3668 exact: source compressed bytes matched each whole and interior range")
		})
	}
}

func TestMA3668Integrity(t *testing.T) {
	defer func(){ma3668Mode=0}()
	ma3668Mode=3
	TestDF107ZipSeekIntegrity(t)
	TestDF107ZipDeclaredSizeHint(t)
	t.Log("MA3668 exact: original ZIP rejection and declared-length controls")
}
