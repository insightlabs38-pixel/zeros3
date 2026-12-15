package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
"net/http"
"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA3698StoredWhole(t *testing.T) {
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
			s,e:=zipParse(c);mustOK(t,e)
			fat:=-1
			for i,seg:=range s{if seg.kind==zipSegStored&&seg.outLen>=zipAheadBytes{fat=i}}
			if big!=(fat>=0){t.Fatal("incorrect stored geometry")}
			ranges:=[][2]int64{{0,int64(len(data))},{130,1700}}
			if big{ranges=append(ranges,[2]int64{s[fat].out+400,s[fat].outLen-800},[2]int64{s[fat].out-64,4096})}
			rounds:=1
			if os.Getenv("MA3698_RACE")=="1"{rounds=1}
			for j,q:=range ranges{
				for r:=0;r<rounds;r++{
					arms:=[]int{0}
					if r%2==1{arms=[]int{0}}
					for _,m:=range arms{
						var out bytes.Buffer;out.Grow(int(q[1]))
						runtime.GC()
						var a,b runtime.MemStats;runtime.ReadMemStats(&a)
						start:=time.Now();mustOK(t,zipReadRange(c,q[0],q[1],&out))
						ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
						if !bytes.Equal(out.Bytes(),data[q[0]:q[0]+q[1]]){t.Fatal("ZIP bytes changed")}
						t.Logf("MA3698 price big=%t shape=%d r=%d arm=%d requested=%d ns=%d bytes=%d allocs=%d",big,j,r,m,q[1],ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
					}
				}
			}
			t.Log("MA3698 exact: whole and clipped ZIP ranges match byte-for-byte")
		})
	}
}
type ma3698ShortReader struct{}
func (ma3698ShortReader) ReadAt(p []byte,off int64)(int,error){return min(len(p),1),io.EOF}
func TestMA3698WriteFailure(t *testing.T){
	for _,m:=range []int{0}{
		var w bytes.Buffer
		body:=&zipAhead{ra:ma3698ShortReader{},size:24<<20}
		e:=zipWrite(nil,0,&zipSeg{kind:zipSegStored},body,0,18<<20,&w)
		if !errors.Is(e,errRepShort)||w.Len()!=0{t.Fatalf("mode %d: short input escaped to writer: %d %v",m,w.Len(),e)}
	}
	t.Log("MA3698 exact: no output from a short stored segment; same error class")
}

func TestMA3698SignedArchive(t *testing.T){
	l:=newAuthLab(t)
	tree:=b8Tree(7,18)
	l.put("rel/a.zip",b8Zip(t,tree))
	l.put("rel/a.tar",b8Tar(t,tree,1700000000))
	l.put("rel/b.zip",b8Zip(t,b8Edit(b8Tree(7,18),3)))
	p:=OptimizePolicy{}
	p.noLZRCFrames=true
	out:=b8Optimize(t,l,p)
	if out.Failed!=0{t.Fatal("optimizer did not publish the fixture")}
	creds:=Credentials{AccessKeyID:"AKIATESTACCESSKEY0001",SecretAccessKey:"TestSecretKeyForZeroS3UnitTests0123456789"}
	ts:=httptest.NewServer(NewServer(l.s,creds,"us-east-1"));defer ts.Close()
	sign:=testSigner{accessKey:creds.AccessKeyID,secretKey:creds.SecretAccessKey,region:"us-east-1"}
	whole0,range0,fall0:=l.s.auth.reads.Load(),l.s.auth.rangeReads.Load(),l.s.auth.fallbacks.Load()
	proved,signed:=0,0
	for k,r:=range b8Forms(t,l){
		if r.Form!=authFormRep||r.Root==nil{continue}
		need,e:=l.s.repRootReplay(r.Root);mustOK(t,e)
		if !need.canon||!need.codec||!need.zipSeek{continue}
		proved++
		data:=l.want[k]
		for _,q:=range [][2]int{{0,len(data)},{0,4096},{53,100},{len(data)/2,4096},{len(data)-4096,4096}}{
			for range 2{
				h:=mustSignedRequest(t,sign,http.MethodGet,ts.URL+"/b/"+k,nil)
				code:=http.StatusOK
				if q[1]!=len(data){h.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",q[0],q[0]+q[1]-1));code=http.StatusPartialContent}
				resp,e:=ts.Client().Do(h);mustOK(t,e)
				b,e:=io.ReadAll(resp.Body);mustOK(t,e);mustOK(t,resp.Body.Close())
				if resp.StatusCode!=code||!bytes.Equal(b,data[q[0]:q[0]+q[1]]){t.Fatal("signed ZIP bytes or status changed")}
				signed++
			}
		}
	}
	if proved<1{t.Fatal("fixture had no proved indexed ZIP representation")}
	if l.s.auth.reads.Load()-whole0!=int64(2*proved) ||
		l.s.auth.rangeReads.Load()-range0!=int64(8*proved) ||
		l.s.auth.fallbacks.Load()!=fall0 {
		t.Fatal("signed requests did not exercise the actual authority ZIP path")
	}
	t.Logf("MA3698 exact: %d signed whole or interior responses over %d actual ZIP representations",signed,proved)
}
