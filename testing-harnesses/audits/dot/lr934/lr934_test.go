package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLR934WheelRestart(t *testing.T) {
	defer func(){lr934Restart=0}()
	for _,name:=range []string{"pydantic-core","sqlglot"}{
		t.Run(name,func(t *testing.T){
			zipBytes,e:=os.ReadFile(filepath.Join("..","fixtures",name+".whl"))
			mustOK(t,e)
			l:=newAuthLab(t)
			_,c,_,done:=f34ZipCall(t,l,"wheel",zipBytes)
			defer done()
			segs,e:=zipParse(c);mustOK(t,e)
			best,totalUnits,totalBytes:=-1,0,0
			var after [3]int
			for i:=range segs{
				s:=&segs[i]
				if len(s.index)==0{continue}
				bits,e:=zipIndexBits(s,len(s.units));mustOK(t,e)
				if best<0||len(segs[best].units)<len(s.units){best=i}
				totalUnits+=len(bits);totalBytes+=len(s.index)
				for j,stride:=range []int{2,4,8}{
					var out []byte
					var last int64
					for k:=0;k<len(bits);k+=stride{out=binary.AppendUvarint(out,uint64(bits[k]-last));last=bits[k]}
					after[j]+=len(out)
				}
			}
			t.Logf("LR934 index family=%s zip=%d units=%d actualBytes=%d hypotheticalStride2=%d hypotheticalStride4=%d hypotheticalStride8=%d",name,len(zipBytes),totalUnits,totalBytes,after[0],after[1],after[2])
			if best<0{
				for i:=0;i<16;i++{off:=int64(len(zipBytes)/16*i);f34Range(t,c,zipBytes,off,min(4096,int64(len(zipBytes))-off))}
				if name=="pydantic-core"{t.Fatal("no actual indexed multi-unit binary entry")}
				t.Log("LR934 exact: no stored restart index in small-entry control")
				return
			}
			s:=&segs[best]
			bits,e:=zipIndexBits(s,len(s.units));mustOK(t,e)
			rng:=rand.New(rand.NewPCG(934,657))
			type req struct{off,n int64}
			trace:=map[string][]req{}
			for range 24{
				off:=rng.Int64N(s.outLen)
				trace["scattered"]=append(trace["scattered"],req{s.out+off,min(4096,s.outLen-off)})
			}
			for _,bit:=range bits{
				if bit&7!=0||bit==0||bit/8>=s.outLen{continue}
				for _,delta:=range []int64{-1,0,1}{
					off:=min(s.outLen-1,max(0,bit/8+delta))
					trace["aligned-neighbors"]=append(trace["aligned-neighbors"],req{s.out+off,min(1024,s.outLen-off)})
				}
				if len(trace["aligned-neighbors"])>=24{break}
			}
			for _,shape:=range []string{"scattered","aligned-neighbors"}{
				q:=trace[shape]
				if len(q)==0 {continue}
				rounds:=5
				if os.Getenv("LR934_RACE")=="1"{rounds=1}
				for r:=0;r<rounds;r++{
					arms:=[]int{0,1,2,4,8,9}
					if r%2!=0{arms=[]int{9,8,4,2,1,0}}
					for _,arm:=range arms{
						lr934Restart=arm
						var tr repCodecTrace
						c.trace=&tr
						var out bytes.Buffer
						out.Grow(4096)
						var a,b runtime.MemStats;runtime.ReadMemStats(&a)
						start:=time.Now()
						for _,p:=range q{
							out.Reset()
							mustOK(t,zipReadRange(c,p.off,p.n,&out))
							if !bytes.Equal(out.Bytes(),zipBytes[p.off:p.off+p.n]){t.Fatal("not the original compressed byte range")}
						}
						ns:=time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						t.Logf("LR934 price family=%s shape=%s r=%d arm=%d requests=%d ns=%d alloc=%d units=%d plain=%d regen=%d",name,shape,r,arm,len(q),ns,b.TotalAlloc-a.TotalAlloc,tr.Units,tr.PlainBytes,tr.OutBytes)
					}
				}
			}
			c.trace=nil
			t.Logf("LR934 exact: %s %s, %d indexed units in selected entry",name,fmt.Sprint(len(zipBytes)),len(bits))
		})
	}
}
