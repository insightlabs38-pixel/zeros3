package main

import (
	"bytes"
	"encoding/binary"
"fmt"
"io"
"net/http"
			"testing"
	)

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
