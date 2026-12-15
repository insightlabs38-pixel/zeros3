package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type ma3706CountingPlain struct { body io.ReaderAt; total *atomic.Int64 }
func (r ma3706CountingPlain) ReadAt(p []byte,off int64)(int,error){
	r.total.Add(int64(len(p)))
	return r.body.ReadAt(p,off)
}

func TestMA3706StoredWhole(t *testing.T) {
	wheel,e:=os.ReadFile(filepath.Join("..","..","lr934","fixtures","pydantic-core.whl"));mustOK(t,e)
	for _,big:=range []bool{false,true}{
		t.Run(fmt.Sprint(big),func(t *testing.T){
			var raw bytes.Buffer
			zw:=zip.NewWriter(&raw)
			for i:=0;i<37;i++{
				method:=uint16(zip.Deflate)
				if i%3==0{method=zip.Store}
				w,e:=zw.CreateHeader(&zip.FileHeader{Name:fmt.Sprintf("entries/%03d.bin",i),Method:method})
				mustOK(t,e)
				multi:=1
				part:=wheel[i*1000:i*1000+500]
				if i==18 && big{part=wheel;multi=11}
				for range multi{_,e=w.Write(part);mustOK(t,e)}
			}
			mustOK(t,zw.Close())
			data:=raw.Bytes()
			l:=newAuthLab(t)
			_,c,_,done:=f34ZipCall(t,l,"stored",data)
			defer done()
			var plainReads atomic.Int64
			body:=c.env.Body
			c.env.Body=func(id [32]byte,size int64)(io.ReaderAt,error){
				b,e:=body(id,size)
				if e!=nil{return nil,e}
				return ma3706CountingPlain{b,&plainReads},nil
			}
			s,e:=zipParse(c);mustOK(t,e)
			fat:=-1
			for i,seg:=range s{if seg.kind==zipSegStored&&seg.outLen>=zipAheadBytes{fat=i}}
			if big!=(fat>=0){t.Fatal("incorrect stored geometry")}
			ranges:=[][2]int64{{0,int64(len(data))},{130,1700}}
			if big{ranges=append(ranges,[2]int64{s[fat].out+400,s[fat].outLen-800},[2]int64{s[fat].out-64,4096},[2]int64{s[fat].out+s[fat].outLen/2,4096},[2]int64{s[fat].out+s[fat].outLen-4096,8192})}
			rounds:=1
			if os.Getenv("MA3706_RACE")=="1"{rounds=1}
			for j,q:=range ranges{
				for r:=0;r<rounds;r++{
					arms:=[]int{0}
					if r%2==1{arms=[]int{0}}
					for _,m:=range arms{
						var out bytes.Buffer;out.Grow(int(q[1]))
						runtime.GC()
						var a,b runtime.MemStats;runtime.ReadMemStats(&a)
						plain0:=plainReads.Load()
						start:=time.Now();mustOK(t,zipReadRange(c,q[0],q[1],&out))
						ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
						if !bytes.Equal(out.Bytes(),data[q[0]:q[0]+q[1]]){t.Fatal("ZIP bytes changed")}
						t.Logf("MA3706 price big=%t shape=%d r=%d arm=%d requested=%d ns=%d bytes=%d allocs=%d requestedPlain=%d",big,j,r,m,q[1],ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,plainReads.Load()-plain0)
					}
				}
			}
			t.Log("MA3706 exact: whole and clipped ZIP ranges match byte-for-byte")
		})
	}
}
type ma3706ShortReader struct{}
func (ma3706ShortReader) ReadAt(p []byte,off int64)(int,error){return min(len(p),1),io.EOF}
func TestMA3706WriteFailure(t *testing.T){
	for _,m:=range []int{0}{
		var w bytes.Buffer
		body:=&zipAhead{ra:ma3706ShortReader{},size:24<<20}
		e:=zipWrite(nil,0,&zipSeg{kind:zipSegStored},body,0,18<<20,&w)
		if !errors.Is(e,errRepShort)||w.Len()!=0{t.Fatalf("mode %d: short input escaped to writer: %d %v",m,w.Len(),e)}
	}
	t.Log("MA3706 exact: no output from a short stored segment; same error class")
}
