package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogSync63(t *testing.T) {
	for _, mode := range []string{"loose", "pack"} {
		t.Run(mode,func(t *testing.T){
			s,err:=OpenStore(t.TempDir()); if err!=nil {t.Fatal(err)};defer s.Close()
			if err=s.CreateBucket("b");err!=nil{t.Fatal(err)}
			r:=rand.New(rand.NewPCG(63,1))
			random:=func(n int)[]byte{b:=make([]byte,n); for i:=range b{b[i]=byte(r.Uint32())};return b}
			var whole []byte
			var desc []syncChunkDescriptor
			if mode=="loose" {
				for i:=0;i<128;i++{
					b:=random(16<<10 + (i%4)*(32<<10))
					sum,e:=s.casWrite(b);if e!=nil{t.Fatal(e)}
					if _,e=os.Stat(s.chunkPath(sum));e!=nil{t.Fatal("expected loose",e)}
					whole=append(whole,b...)
					desc=append(desc,syncChunkDescriptor{SHA256:hex.EncodeToString(sum[:]),Length:int64(len(b))})
				}
			} else {
				whole=random(8<<20)
				ing,e:=s.ingestStream(bytes.NewReader(whole),true,ingestOptions{size:int64(len(whole)),overlapFlush:true});if e!=nil{t.Fatal(e)}
				if _,e=s.commitIngested("b","seed",ing,"application/octet-stream",nil,putCondition{});e!=nil{t.Fatal(e)}
				packed:=0
				for _, c:=range ing.chunks { desc=append(desc,syncChunkDescriptor{SHA256:c.SHA256,Length:c.Length});sum,_:=decodeHexSHA256(c.SHA256);if _,ok:=s.packLookup(sum);ok{packed++} }
				if packed==0{t.Fatal("no packed chunks")}
			}
			srv:=NewServer(s,Credentials{},"us-east-1")
			sum:=sha256.Sum256(whole); etag:=md5.Sum(whole)
			req:=syncCommitRequest{Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,Bucket:"b",Key:"out",Chunks:desc,IfUnchanged:true,ObjectSHA256:hex.EncodeToString(sum[:])}
			commit:=func()syncCommitResponse {
				defer s.beginOp()()
				w:=httptest.NewRecorder();srv.commitSyncRequest(w,req)
				if w.Code!=200 {t.Fatalf("ordinary commit: %d %s",w.Code,w.Body.String())}
				var ack syncCommitResponse
				if e:=json.Unmarshal(w.Body.Bytes(),&ack);e!=nil{t.Fatal(e)}
				if ack.ETag!=hex.EncodeToString(etag[:]) || ack.Size!=int64(len(whole)){t.Fatal("different hash or length")}
				return ack
			}
			first:=commit()
			for trial:=0;trial<6;trial++{
				runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);at:=time.Now()
				for range 3 {ack:=commit();if !ack.Unchanged||ack.VersionID!=first.VersionID{t.Fatal("idempotence differs")}}
				elapsed:=time.Since(at);runtime.ReadMemStats(&b)
				t.Logf("mode=%s trial=%d chunks=%d bytes=%d elapsed=%s alloc=%d mallocs=%d",mode,trial,len(desc),len(whole),elapsed,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
			}
			_,m,e:=s.HeadObject("b","out");if e!=nil{t.Fatal(e)}
			rd:=s.openObjectReader(m,byteRange{start:0,end:int64(len(whole))-1});defer rd.close()
			var got []byte
			for {b,e:=rd.next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};got=append(got,b...)}
			if !bytes.Equal(got,whole){t.Fatal("restored bytes differ")}
			v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatalf("verify %v %v",e,v.Issues)}
		})
	}
}

func TestBacklogSync63Concurrent(t *testing.T) {
	s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
	if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
	srv:=NewServer(s,Credentials{},"us-east-1")
	type lane struct{req syncCommitRequest; etag string}
	lanes:=make([]lane,4)
	for i:=range lanes {
		lanes[i].req=syncCommitRequest{Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,Bucket:"b",Key:string(rune('a'+i)),IfUnchanged:true}
		var all []byte
		for j:=0;j<8;j++ {
			b:=bytes.Repeat([]byte{byte(i),byte(j),byte(i+j),byte(127-j)},2048+j*17)
			a,e:=s.casWrite(b);if e!=nil{t.Fatal(e)}
			lanes[i].req.Chunks=append(lanes[i].req.Chunks,syncChunkDescriptor{SHA256:hex.EncodeToString(a[:]),Length:int64(len(b))})
			all=append(all,b...)
		}
		a:=sha256.Sum256(all);b:=md5.Sum(all)
		lanes[i].req.ObjectSHA256=hex.EncodeToString(a[:]);lanes[i].etag=hex.EncodeToString(b[:])
	}
	for range 3 {
		done:=make(chan bool,len(lanes))
		for _, l:=range lanes{go func(){
			defer func(){done<-true}();defer s.beginOp()()
			w:=httptest.NewRecorder();srv.commitSyncRequest(w,l.req)
			var a syncCommitResponse
			if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&a)!=nil||a.ETag!=l.etag{t.Errorf("concurrent commit mismatch on ordinary key %s",l.req.Key)}
		}()}
		for range lanes{<-done}
	}
	v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatalf("deep verify %v %v",e,v.Issues)}
}
