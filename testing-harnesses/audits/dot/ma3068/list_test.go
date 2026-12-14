package main

import (
    "bytes"
    "encoding/xml"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "reflect"
    "runtime"
    "strings"
    "syscall"
    "testing"
    "time"
)

type ma3068Query struct { name,prefix,delim,start string; n int }

func ma3068CPU() int64 {
    var r syscall.Rusage
    if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil { panic(err) }
    return r.Utime.Nano()+r.Stime.Nano()
}

func TestMA3068GroupedList(t *testing.T) {
    srv, signer := newTestServerAndSigner(t)
    s:=srv.store
    must:=func(err error){ t.Helper(); if err!=nil {t.Fatal(err)} }
    must(s.CreateBucket("bkt"))
    put:=func(k string) { t.Helper(); _,err:=s.PutObject("bkt",k,[]byte("stored content"),"application/octet-stream",nil); must(err) }
    for g:=0;g<44;g++ {
        for j:=0;j<33;j++ { put(fmt.Sprintf("dense/%03d-日本/%03d+file",g,j)) }
        for j:=0;j<g%9+2;j++ { put(fmt.Sprintf("mixed/%03d<#>%03d",g,j)) }
        put(fmt.Sprintf("spr/%03d/unique",g))
    }
    for j:=0;j<325;j++ { put(fmt.Sprintf("flat/%04d%s",j,strings.Repeat("abcd",110))) }
    must(s.nsConsolidate(true))
    for g:=0;g<44;g+=2 {
        must(s.DeleteObject("bkt",fmt.Sprintf("dense/%03d-日本/001+file",g)))
        put(fmt.Sprintf("dense/%03d-日本/001&new",g))
        put(fmt.Sprintf("mixed/%03d<#>%03d",g,0))
    }
    st:=httptest.NewServer(srv); defer st.Close(); defer ma3068Arm.Store(0)
    cases:=[]ma3068Query{
       {"dense","dense/","/","",44},
       {"late","dense/","/","dense/030-日本/002+file",7},
       {"mixed","mixed/","<#>","",11},
       {"sparse","spr/","/","",44},
       {"flat","flat/","","",300},
       {"flat-late","flat/","","flat/0300",9},
       {"empty","gone/","/","",100},
       {"zero","dense/","/","",0},
       {"root","","/","",2},
    }
    captured:=0
    for _,q:=range cases {
        params:=url.Values{"list-type":{"2"},"prefix":{q.prefix},"delimiter":{q.delim},"start-after":{q.start},"encoding-type":{"url"},"max-keys":{fmt.Sprint(q.n)}}
        for pg:=0;pg<128;pg++ {
            var stock []byte
            var decoded listBucketResult
            for arm:=uint32(0);arm<5;arm++ {
                ma3068Arm.Store(arm)
                res:=doSignedRequest(t,st.Client(),st.URL,signer,http.MethodGet,"/bkt?"+params.Encode(),nil,nil)
                buf,err:=io.ReadAll(res.Body); res.Body.Close();must(err)
                if res.StatusCode!=http.StatusOK { t.Fatalf("%s status=%d %.200s",q.name,res.StatusCode,buf) }
                if arm==0 { stock=buf;must(xml.Unmarshal(buf,&decoded)) } else if !bytes.Equal(stock,buf) { t.Fatalf("%s page=%d arm=%d XML differs",q.name,pg,arm) }
                captured++
            }
            if !decoded.IsTruncated { break }
            if pg==127 || decoded.NextContinuationToken==params.Get("continuation-token") {t.Fatalf("%s nonprogressing cursor",q.name)}
            params.Set("continuation-token",decoded.NextContinuationToken)
        }
        ma3068Arm.Store(0)
        want,err:=s.ListObjectsV2("bkt",q.prefix,q.delim,q.start,q.n);must(err)
        for arm:=uint32(1);arm<5;arm++ {
            ma3068Arm.Store(arm)
            got,err:=s.ListObjectsV2("bkt",q.prefix,q.delim,q.start,q.n);must(err)
            if !reflect.DeepEqual(want,got) {t.Fatalf("%s exact method cursor differs arm=%d",q.name,arm)}
        }
    }
    t.Logf("MA3068 exact signed HTTP pages=%d shapes=%d arms=5",captured,len(cases))
    if !ma3068Timing() {return}
    orders:=[5][5]uint32{{0,2,4,1,3},{3,4,1,0,2},{2,1,3,4,0},{4,0,3,2,1},{1,3,0,2,4}}
    for _,q:=range cases[:7] {
        for rep,order:=range orders {
            for _,arm:=range order {
                ma3068Arm.Store(arm)
                const n=140
                for range 6 { _,err:=s.ListObjectsV2("bkt",q.prefix,q.delim,q.start,q.n);must(err) }
                runtime.GC()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a); c:=ma3068CPU(); now:=time.Now()
                for range n { _,err:=s.ListObjectsV2("bkt",q.prefix,q.delim,q.start,q.n);must(err) }
                wall,cpu:=time.Since(now).Nanoseconds(),ma3068CPU()-c
                runtime.ReadMemStats(&b)
                t.Logf("MA3068_PAIR shape=%s rep=%d arm=%d cpu-ns=%d wall-ns=%d bytes=%d allocs=%d",q.name,rep,arm,cpu/n,wall/n,(b.TotalAlloc-a.TotalAlloc)/n,(b.Mallocs-a.Mallocs)/n)
            }
        }
    }
}

func ma3068Timing() bool {return os.Getenv("MA3068_TIMING")=="1"}
