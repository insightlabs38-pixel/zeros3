package main

import (
"archive/zip"
"bytes"
"encoding/binary"
"errors"
"fmt"
"io"
"net/http"
"net/http/httptest"
"os"
"path/filepath"
"runtime"
"sync/atomic"
"testing"
"time"
)

func TestMA3680SignedRawArchive(t *testing.T) {
	s,ts,sign:=z209Server(t,"us-east-1")
	mustOK(t,s.CreateBucket("bkt"))
	target:=genRandomBytes(3680,1400<<10)
	_,e:=s.PutObject("bkt","archive",target,"application/octet-stream",nil)
	mustOK(t,e)
	pin:=[]byte("authenticated reference, not read by this uncoded literal")
	digest,e:=g1Pin(s,pin);mustOK(t,e)
	refs:=[]xdBaseRef{{digest,int64(len(pin))}}
	const split=700<<10
	p:=append(binary.AppendUvarint([]byte{0},split),target[:split]...)
	q:=append(binary.AppendUvarint([]byte{0},split),target[split:]...)
	whole:=df106Envelope(int64(len(target)),sha256Sum(target),refs,[]int64{split,split},[][]byte{p,q})
	_,rec:=df106Delta(t,s,target,whole,refs,true)
	_,_,e=s.authProve(rec,4);mustOK(t,e)
	mustOK(t,s.authPublish(rec))
	stored,e:=s.authLoad(rec.SHA);mustOK(t,e)
	if stored==nil||stored.Form!=authFormDelta{t.Fatal("not the proved authority delta")}
	checked:=0
	for _,request:=range [][2]int{{0,1},{32<<10,256<<10},{split-400,16384},{split+1,480<<10},{split-11,700<<10},{len(target)-8191,8191},{0,len(target)}}{
		for range 3{
			off,n:=request[0],request[1]
			req:=mustSignedRequest(t,sign,http.MethodGet,ts.URL+"/bkt/archive",nil)
			status:=http.StatusOK
			if n!=len(target){
				status=http.StatusPartialContent
				req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
			}
			resp,e:=ts.Client().Do(req);mustOK(t,e)
			out,e:=io.ReadAll(resp.Body);mustOK(t,e);mustOK(t,resp.Body.Close())
			if resp.StatusCode!=status||!bytes.Equal(out,target[off:off+n]){t.Fatalf("wrong status or bytes %d+%d: %d",off,n,resp.StatusCode)}
			checked++
		}
	}
	t.Logf("MA3680 exact: %d signed range and whole responses from a verified published authority record",checked)
}

func ma3702Build(t *testing.T,refs []xdBaseRef,modes []byte)([]byte,[]byte){
	t.Helper()
	var target []byte
	spans:=make([]int,len(modes))
	progs:=make([][]byte,len(modes))
	for i,m:=range modes{
		in:=genRandomBytes(3676+int64(i),110<<10)
		if m!=0{in=append(in,bytes.Repeat([]byte("exact frame corpus for lzrc tests"),2500)...)}
		spans[i]=len(in)
		target=append(target,in...)
		p:=append(binary.AppendUvarint([]byte{0},uint64(len(in))),in...)
		if m!=0{
			p=xdLZRCPayload(p,nil,len(p))
			if len(p)<xdPieceSize{t.Fatal("compressed program did not cross an authenticated piece")}
		}
		progs[i]=p
	}
	sum:=sha256Sum(target)
	h:=append([]byte(xdMagic),xdVersionLZRC)
	h=binary.AppendUvarint(h,uint64(len(target)))
	h=append(h,sum[:]...)
	h=append(h,byte(len(refs)))
	for _,b:=range refs{h=append(h,b.SHA[:]...);h=binary.AppendUvarint(h,uint64(b.Size))}
	h=binary.AppendUvarint(h,uint64(len(progs)))
	for i,p:=range progs{h=binary.AppendUvarint(h,uint64(spans[i]));h=append(h,modes[i]);h=binary.AppendUvarint(h,uint64(len(p)))}
	for _,p:=range progs{h=append(h,p...)}
	return target,h
}


func TestMA3702ActualFrames(t *testing.T){
	s:=newTestStore(t)
	base:=[]byte("verified referenced base")
	bsha,e:=g1Pin(s,base);mustOK(t,e)
	refs:=[]xdBaseRef{{bsha,int64(len(base))}}
	for _,shape:=range []string{"none","one","two","one-warm"}{
		t.Run(shape,func(t *testing.T){
			modes:=[]byte{0,0,0}
			if shape!="none"{modes[1]=xdModeLZRC}
			if shape=="two"||shape=="one-warm"{modes[2]=xdModeLZRC}
			target,blob:=ma3702Build(t,refs,modes)
			c,rec:=df106Delta(t,s,target,blob,refs,false)
			b,_,e:=c.body(rec.SHA,0,1);mustOK(t,e)
			d:=b.(*authDeltaBody)
			if shape=="one-warm"{_,e=d.loadFrame(1);mustOK(t,e)}
			read0,prog0:=c.st.pieceBytes.Load(),c.st.progs.Load()
			d.prefetchFrames(0,len(modes)-1)
			rb,decoded:=c.st.pieceBytes.Load()-read0,c.st.progs.Load()-prog0
			if shape=="two"{if decoded!=2||rb==0{t.Fatal("two-frame path not exercised")}}else if decoded!=0||rb!=0{
				t.Fatal("prefetch did work when fewer than two jobs were available")
			}
			got:=make([]byte,len(target));mustOK(t,df106ReadAll(d,got,0))
			if !bytes.Equal(got,target){t.Fatal("verified body changed")}
		})
	}
	t.Log("MA3702 exact: zero, one, two and cached frame cases")
}

func TestMA3702SignedArchive(t *testing.T){
	s,ts,sign:=z209Server(t,"us-east-1")
	mustOK(t,s.CreateBucket("bkt"))
	base:=[]byte("verified referenced base")
	d,e:=g1Pin(s,base);mustOK(t,e)
	refs:=[]xdBaseRef{{d,int64(len(base))}}
	targ,blob:=ma3702Build(t,refs,[]byte{0,xdModeLZRC,xdModeLZRC})
	_,e=s.PutObject("bkt","archive",targ,"application/octet-stream",nil);mustOK(t,e)
	_,rec:=df106Delta(t,s,targ,blob,refs,true)
	_,_,e=s.authProve(rec,4);mustOK(t,e);mustOK(t,s.authPublish(rec))
	read0,ran0,fall0:=s.auth.reads.Load(),s.auth.rangeReads.Load(),s.auth.fallbacks.Load()
	for _,q:=range [][2]int{{0,len(targ)},{65000,44000},{110000,300000},{len(targ)-33000,33000}}{
		h:=mustSignedRequest(t,sign,http.MethodGet,ts.URL+"/bkt/archive",nil)
		code:=http.StatusOK
		if q[1]!=len(targ){h.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",q[0],q[0]+q[1]-1));code=http.StatusPartialContent}
		r,e:=ts.Client().Do(h);mustOK(t,e)
		data,e:=io.ReadAll(r.Body);mustOK(t,e);mustOK(t,r.Body.Close())
		if r.StatusCode!=code||!bytes.Equal(data,targ[q[0]:q[0]+q[1]]){t.Fatal("authoritative signed response changed")}
	}
	if s.auth.reads.Load()-read0!=1||s.auth.rangeReads.Load()-ran0!=3||s.auth.fallbacks.Load()!=fall0{t.Fatal("did not exercise verified authority serving")}
	t.Log("MA3702 exact: signed authority whole and ranged body paths")
}

func TestMA3690SignedArchive(t *testing.T){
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
	t.Logf("MA3690 exact: %d signed whole or interior responses over %d actual ZIP representations",signed,proved)
}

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
