package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type noLength4566 struct{http.ResponseWriter}
func (w noLength4566) WriteHeader(code int){
	w.Header().Del("Content-Length")
	w.ResponseWriter.WriteHeader(code)
	if f,ok:=w.ResponseWriter.(http.Flusher);ok {f.Flush()}
}

func TestMA4566SignedRepairManifest(t *testing.T) {
	p:=t.TempDir()
	s,e:=OpenStore(p);if e!=nil{t.Fatal(e)}
	defer s.Close()
	creds:=Credentials{AccessKeyID:"MA4566",SecretAccessKey:"loopback-only"}
	for j,n:=range []int{16,8192,36864}{
		id:=fmt.Sprintf("%08x-0058-4ff0-9000-%012x",j+1,j+1)
		sha:=fmt.Sprintf("%x",sha256.Sum256([]byte(id)))
		m:=manifestV1{ManifestFormatVersion:manifestFormatVersion,CDCFormatVersion:cdcFormatVersion,
			HashAlgorithm:"sha256",ManifestUUID:id,TotalLength:int64(n*32768),ObjectSHA256:sha,CreatedAt:time.Unix(0,0).UTC(),
			Chunks:make([]chunkRef,n)}
		for i:=range m.Chunks{m.Chunks[i]=chunkRef{SHA256:sha,Length:32768}}
		wire,e:=encodeBinaryManifest(m);if e!=nil{t.Fatal(e)}
		path:=filepath.Join(p,"manifests",id+".json")
		if e=os.WriteFile(path,wire,0600);e!=nil{t.Fatal(e)}
		sum:=sha256.Sum256(wire)
		for _,known:=range []bool{true,false}{
			name:=fmt.Sprintf("%d/known=%t",n,known)
			t.Run(name,func(t *testing.T){
				h:=NewServer(s,creds,"us-east-1")
				r:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
					if !known {w=noLength4566{w}}
					h.ServeHTTP(w,r)
				}))
				defer r.Close()
				cfg:=syncClientConfig{Endpoint:r.URL,Creds:creds,Region:"us-east-1",HTTPClient:r.Client()}
				get:=func(){
					x,e:=fetchRepairManifest(t.Context(),cfg,id,sum)
					if e!=nil||!bytes.Equal(x,wire){t.Fatal("signed peer and verified body",e,len(x),len(wire))}
				}
				get()
				runtime.GC()
				var before,after runtime.MemStats
				runtime.ReadMemStats(&before)
				start:=time.Now()
				for range 12 {get()}
				dt:=time.Since(start)
				runtime.ReadMemStats(&after)
				t.Logf("MA4566 declared=%t rows=%d wire=%d iterations=12 alloc=%d ms=%d",known,n,len(wire),after.TotalAlloc-before.TotalAlloc,dt.Milliseconds())
				x,e:=fetchRepairManifest(t.Context(),cfg,"00000099-0058-4ff0-9000-000000000099",sha256.Sum256(nil))
				if e==nil||x!=nil{t.Fatal("missing source unexpectedly verified")}
			})
		}
	}
}
