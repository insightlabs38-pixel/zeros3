package main

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "io"
    "net/http"
    "runtime"
    "strings"
    "testing"
    "time"
    "unsafe"
)

func TestMA3090WireAndSizing(t *testing.T){
    t.Logf("MA3090 native request bytes=%d",unsafe.Sizeof(rootCommitReq{}))
    s,ts,sign:=z209Server(t,"us-east-1")
    if err:=s.CreateBucket("bkt");err!=nil{t.Fatal(err)}
    payload:=[]byte("body routed through the actual publication queue")
    wire:=sha256.New()
    const path="/bkt/source"
    rr:=doSignedRequest(t,ts.Client(),ts.URL,sign,http.MethodPut,path,payload,map[string]string{"Content-Type":"application/octet-stream"})
    if rr.StatusCode!=200{t.Fatalf("PUT code %d",rr.StatusCode)}
    wantETag:=rr.Header.Get("ETag");rr.Body.Close()
    rr=doSignedRequest(t,ts.Client(),ts.URL,sign,http.MethodGet,path,nil,nil)
    got,err:=io.ReadAll(rr.Body);rr.Body.Close()
    if err!=nil||rr.StatusCode!=200||!bytes.Equal(got,payload)||rr.Header.Get("ETag")!=wantETag||rr.Header.Get("Content-Type")!="application/octet-stream"{t.Fatalf("GET response changed %d %v",rr.StatusCode,err)}
    for _,x:=range []string{wantETag,rr.Header.Get("Content-Type"),string(got)}{_,_=io.WriteString(wire,x+"\x00")}
    bodies:=map[string][]byte{}
    keys:=make([]string,1000)
    for i:=range keys{keys[i]=fmt.Sprintf("absent/%04d",i)}
    bodies["missing1000"]=deleteRequestXML(false,keys...)
    keys=keys[:128]
    for i:=range keys{keys[i]=fmt.Sprintf("present/%04d",i)}
    bodies["existing128"]=deleteRequestXML(false,keys...)
    for _,shape:=range []string{"missing1000","existing128"}{
        want:=""
        for rep:=0;rep<7;rep++{
            if shape=="existing128"{for _,k:=range keys{if _,err:=s.PutObject("bkt",k,payload,"",nil);err!=nil{t.Fatal(err)}}}
            if rep<1{runtime.GC()}
            var a,b runtime.MemStats
            runtime.ReadMemStats(&a);begin:=time.Now()
            c,raw:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",bodies[shape])
            elapsed:=time.Since(begin)
            runtime.ReadMemStats(&b)
            if c!=200||strings.Contains(raw,"<Error>"){t.Fatalf("signed delete rejected %d",c)}
            if want==""{want=raw}
            if raw!=want{t.Fatal("signed byte response differed")}
            _,_=io.WriteString(wire,raw)
            t.Logf("MA3090_PAIR shape=%s rep=%d bytes=%d allocs=%d ns=%d",shape,rep,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,elapsed.Nanoseconds())
        }
    }
    if err:=s.Close();err!=nil{t.Fatal(err)}
    re,e:=OpenStore(s.root);if e!=nil{t.Fatal(e)};defer re.Close()
    for _,k:=range []string{keys[0],keys[len(keys)-1]}{
        if _,_,e:=re.HeadObject("bkt",k);!errors.Is(e,errNoSuchKey){t.Fatalf("deleted root visible: %v",e)}
        vs,cur,e:=re.ListVersions("bkt",k)
        if e!=nil||cur!=nil||len(vs)!=7 {t.Fatalf("history size after reopen: %d %v",len(vs),e)}
        for _,v:=range vs{
            m,e:=re.readVerifiedManifest(v.manifestUUID,v.manifestSHA256)
            if e!=nil{t.Fatal(e)}
            b,e:=re.readManifestRange(m,byteRange{start:0,end:v.size-1})
            if e!=nil||!bytes.Equal(b,payload){t.Fatal("archived read differs",e)}
        }
    }
    t.Logf("MA3090 exact wire digest=%s and archived content",hex.EncodeToString(wire.Sum(nil)))
}
