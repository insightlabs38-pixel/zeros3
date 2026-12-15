package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
