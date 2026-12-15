package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"testing"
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
