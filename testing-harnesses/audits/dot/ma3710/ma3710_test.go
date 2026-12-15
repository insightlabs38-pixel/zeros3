package main

import (
	"bytes"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type ma3710Reader struct{r io.ReaderAt; calls *atomic.Int64}
func (r ma3710Reader) ReadAt(p []byte,off int64)(int,error){r.calls.Add(1);return r.r.ReadAt(p,off)}

func TestMA3710SeekAhead(t *testing.T){
	defer func(){ma3710Mode=0}()
	for _,family:=range []string{"pydantic-core","sqlglot"}{
		t.Run(family,func(t *testing.T){
			raw,e:=os.ReadFile(filepath.Join("..","..","lr934","fixtures",family+".whl"));mustOK(t,e)
			l:=newAuthLab(t)
			env,c,_,done:=f34ZipCall(t,l,"wheel",raw);defer done()
			original:=env.Body
			var calls atomic.Int64
			env.Body=func(id [32]byte,size int64)(io.ReaderAt,error){
				r,e:=original(id,size);if e!=nil{return nil,e};return ma3710Reader{r,&calls},nil
			}
			segments,e:=zipParse(c);mustOK(t,e)
			k:=-1
			for i,s:=range segments{if len(s.index)>0&&(k<0||s.outLen>segments[k].outLen){k=i}}
			if k<0{t.Fatal("no real stored restart positions")}
			seg:=segments[k]
			for _,shape:=range []string{"small-scatter","small-nearby","wide-control"}{
				if shape=="wide-control"&&seg.outLen<=16<<10{t.Log("wide control unavailable for this entry");continue}
				prng:=rand.New(rand.NewPCG(3710,29))
				type req struct{a,n int64}
				var trace []req
				for r:=0;r<18;r++{
					n:=int64(4096)
					a:=prng.Int64N(seg.outLen)
					if shape=="small-nearby"{a=min(seg.outLen-1,seg.outLen/2+int64(r*1021));if r%2==0{n=1}}
					if shape=="wide-control"{n=min(64<<10,seg.outLen);a=prng.Int64N(seg.outLen-n+1)}
					trace=append(trace,req{seg.out+a,min(n,seg.outLen-a)})
				}
				rounds:=5;if os.Getenv("MA3710_RACE")=="1"{rounds=1}
				for r:=0;r<rounds;r++{
					arms:=[]int{0,1,2,3};if r%2==1{arms=[]int{3,2,1,0}}
					for _,a:=range arms {
						ma3710Mode=a%3
						var tr repCodecTrace
						c.trace=&tr
						var out bytes.Buffer;out.Grow(64<<10)
						var x,y runtime.MemStats;runtime.ReadMemStats(&x)
						start,c0:=time.Now(),calls.Load()
						for _,q:=range trace{
							out.Reset();mustOK(t,zipReadRange(c,q.a,q.n,&out))
							if !bytes.Equal(out.Bytes(),raw[q.a:q.a+q.n]){t.Fatal("exact compressed range changed")}
						}
						dur:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&y)
						t.Logf("MA3710 price family=%s shape=%s r=%d arm=%d ns=%d alloc=%d plaintext=%d calls=%d units=%d",family,shape,r,a,dur,y.TotalAlloc-x.TotalAlloc,tr.PlainBytes,calls.Load()-c0,tr.Units)
					}
				}
			}
			t.Log("MA3710 exact: original compressed bytes for every real wheel range and control")
		})
	}
}
